//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p101"
	"unsafe"
)

func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bg, b, bh, I, J, Z, K, bi, bj, r, B, bk, bl, bm, C int32
	var aa, c, ab, s, bn, L, t, bo, ac, N, D, bp, bq, br, ad, ae int32
	var af, O, ag, bs, x, g, h, bt, ah, bu, ai, bv, bw, v, aj, bx int32
	var by, bz, ak, al, E, am, an, ao, ap, aq, ar, P, as, bA, at, bB int32
	var bC, d, y, Q, au, av, bD, aw, bE, ax, bF, bG, f, bH, ay, bI int32
	var az, bJ, bK, w, aA, aB, bL, bM, u, aC, aD, aE, aF, aG, aH, bN int32
	var aI, bO, aJ, bP, bQ, aK, aL, aM, aN, bR, aO, bS, aP, bT, bU, R int32
	var S, aQ, aR, T, aS, aT, U, aU, aV, aW, V, i, j, k, l, F int32
	var aX, aY, e, n, o, z, G, aZ, a0, H, a1, a2, a3, a4, a5, W int32
	var a6, a7, a8, a9, ba, bb, X, bc, p, q, bd, be, bf, A int32
	var bV int64
	_, _ = bm, br
	Y = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	bh = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	if l3 == Y {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 48573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 104795
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, D+104387, b)
	a = m.M
a:
	bf = m.G1
	Fn225(m, bf+48556, 222, bf+2828)
	a = m.M
	A = 0
c:
	m.G0 = b + 80
	return A
p:
	bt = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ai == 0 {
		goto B
	}
	bv = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	v = bv
C:
	if v != 0 {
		goto D
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	bx = m.G4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn224(m, s, by)
	a = m.M
	if bz != 0 {
		goto E
	}
	Fn227(m, s, g, x, h)
	a = m.M
	ak = 0
	e = ak
	n = ak
	o = aj
	z = 226
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if e == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto e
	}
	W = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		a7 = W
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6
F:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if n == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	bb = m.G1
	Fn225(m, bb+48556, z, bb+2828)
	a = m.M
	X = 0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc == X {
		A = X
		goto c
	}
	p = bc
	q = X
b:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		A = q
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		A = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	A = q
	goto c
G:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
I:
	bs = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	x = t
	g = O
	h = bs
	goto p
J:
	if r == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
k:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(s)+92))
	L = bn
K:
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if t == 0 {
		goto L
	}
	bo = m.G5
	if t != bo {
		goto G
	}
L:
	ac = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ac != 0 {
		L = ac
		goto K
	}
	N = 0
	x = N
	g = N
	h = N
	goto p
n:
	if l2 != 1 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto k
o:
	K = 0
	bi = m.G1
	bj = Fn351(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, bi+48573, K)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj < K {
		goto J
	}
	if l2 != 0 {
		c = r
		goto k
	}
	if r != 0 {
		c = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 48573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 104795
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, B+104387, b+32)
	a = m.M
	goto a
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto o
B:
	bw = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	v = bw
	goto C
E:
	P = m.G1
	Fn225(m, P+48556, 226, P+2828)
	a = m.M
	Fn226(m, s, b+76, b+72, b+68)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if at == 0 {
		goto O
	}
	bB = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	d = bB
P:
	y = 228
	Q = 0
	if d != 0 {
		goto Q
	}
	au = 0
	i = au
	j = au
	k = Q
	l = y
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn227(m, s, g, x, h)
	a = m.M
	if F == 0 {
		e = i
		n = j
		o = k
		z = l
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		e = i
		n = j
		o = k
		z = l
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		e = i
		n = j
		o = k
		z = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = i
	n = j
	o = k
	z = l
	goto d
D:
	al = *(*int32)(unsafe.Add(a, uint32(s)+92))
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = x
	if E == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		p = c
		q = v
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		p = c
		q = v
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		p = c
		q = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = c
	q = v
	goto b
O:
	bC = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	d = bC
	goto P
Q:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
R:
	bD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[3])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ax == 0 {
		goto S
	}
	bF = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	f = bF
T:
	if f != 0 {
		goto U
	}
	i = d
	j = 0
	k = Q
	l = y
	goto f
S:
	bG = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	f = bG
	goto T
U:
	bH = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if az == 0 {
		goto V
	}
	bJ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, ay)
	a = m.M
	w = bJ
W:
	if w == 0 {
		i = d
		j = f
		k = Q
		l = y
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bM, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if u == 0 {
		aW = y
		goto u
	}
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if aJ == 0 {
		goto X
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, u)
	a = m.M
	aK = bP
Y:
	aL = 0
	if aL <= aK {
		goto Z
	}
	i = 0
	j = aL
	k = u
	l = y
	goto f
V:
	bK = m.Env.PyObject_GetAttr(m, f, ay)
	a = m.M
	w = bK
	goto W
u:
	V = 0
	i = V
	j = V
	k = V
	l = aW
	goto f
X:
	bQ = m.Env.PyObject_SetAttr(m, c, aI, u)
	a = m.M
	aK = bQ
	goto Y
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	bR = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aP == 0 {
		goto aa
	}
	bT = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	R = bT
ab:
	if R != 0 {
		goto ac
	}
	aW = 229
	goto u
aa:
	bU = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	R = bU
	goto ab
ac:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	Fn227(m, s, g, x, h)
	a = m.M
	p = c
	q = R
	goto b
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bi, b, bj, Q, R, ab, S, bk, bl, l, z, bm, bn, bo, A int32
	var ac, f, bp, ad, bq, ae, br, B, bs, bt, bu, af, ag, bv, n, ah int32
	var bw, T, bx, t, ai, aj, by, bz, bA, ak, p, al, am, an, ao, bB int32
	var C, bC, ap, bD, bE, d, aq, bF, bG, ar, as, at, D, bH, au, bI int32
	var E, U, F, G, av, c, H, u, i, o, bJ, bK, aw, bL, V, ax int32
	var W, ay, X, az, Y, aA, aB, bM, bN, bO, aC, aD, aE, aF, aG, e int32
	var aH, aI, aJ, aK, aL, bP, bQ, h, aM, aN, aO, bR, bS, bT, bU, aP int32
	var aQ, aR, aS, bV, aT, bW, aU, bX, aV, bY, bZ, b0, aW, b1, b2, g int32
	var aX, aY, b3, b4, aZ, a0, a1, Z, a2, a3, a4, a5, a6, a7, q, v int32
	var w, x, a8, a9, I, J, K, ba, bb, j, k, bc, L, N, r, O int32
	var bd, be, s, P, bf, bg, bh, y int32
	var b5 int64
	_, _ = bo, bu
	aa = 0
	bi = m.G0
	b = bi - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bj = m.G1
	b5 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	if l3 == aa {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 47133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104795
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, B+104387, b)
	a = m.M
b:
	bh = m.G1
	Fn225(m, bh+47116, 511, bh+2828)
	a = m.M
	y = 0
c:
	m.G0 = b + 64
	return y
m:
	if n != 0 {
		goto G
	}
	j = 0
	k = 514
a:
	bc = m.G1
	Fn225(m, bc+47116, k, bc+2828)
	a = m.M
	L = j
	N = 0
n:
	if L == 0 {
		s = N
		goto o
	}
	r = L
	O = N
f:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = O
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		y = s
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		y = s
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		y = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	y = s
	goto c
H:
	bv = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	n = bv
	goto m
I:
	if l == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	bp = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ae == 0 {
		goto H
	}
	br = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	n = br
	goto m
k:
	if l2 != 1 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	f = A
	goto g
l:
	S = 0
	bk = m.G1
	bl = Fn351(m, l3, l1+l2<<2, b+56, S, b+52, l2, Q, bk+47133, S)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bl < S {
		goto I
	}
	if l2 != 0 {
		f = l
		goto g
	}
	if l != 0 {
		f = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 47133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104795
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+104387, b+32)
	a = m.M
	goto b
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto l
G:
	ah = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	T = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bw, T, bx)
	a = m.M
	if t == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		p = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	p = t
q:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if n != p {
		goto M
	}
	bC = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[8])))
	if C == 0 {
		goto N
	}
	bD = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	d = bD
O:
	if d != 0 {
		goto P
	}
	j = 0
	k = 516
	goto a
t:
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		j = J
		k = K
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		j = J
		k = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	j = J
	k = K
	goto a
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if v == 0 {
		j = w
		k = x
		goto a
	}
	I = v
	J = w
	K = x
	goto t
v:
	q = a5
	v = 0
	w = a6
	x = a7
	goto d
w:
	a5 = n
	a6 = 0
	a7 = 514
	goto v
L:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Q
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, aj, bz)
	a = m.M
	if bA == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ak = Fn244(m, T)
	a = m.M
	if ak == 0 {
		goto w
	}
	p = ak
	goto q
M:
	b0 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[3])))
	if C == 0 {
		goto R
	}
	b1 = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f, aW)
	a = m.M
	g = b1
S:
	aX = 520
	if g != 0 {
		goto T
	}
	j = 0
	k = aX
	goto a
N:
	bE = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	d = bE
	goto O
P:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G37
	if aq == bF {
		goto U
	}
	bG = m.G32
	if aq != bG {
		goto V
	}
U:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar <= 1073741823 {
		goto W
	}
	c = d
	H = 0
	u = 0
h:
	i = 0
	o = H
X:
	if u != 0 {
		goto Y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G37
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ != bK {
		goto Z
	}
	if aw <= o {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bL+o<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if ax < 1073741824 {
		X = V
		az = ax
		goto x
	}
	Y = V
y:
	e = Y
	aH = o + 1
aa:
	if i == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
ab:
	aL = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	h = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aO = 517
	if h != 0 {
		goto ac
	}
	q = c
	v = 0
	w = e
	x = aO
	goto d
A:
	if 1073741823 < U {
		c = E
		H = F
		u = G
		goto h
	}
	av = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		c = E
		H = F
		u = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = E
	H = F
	u = G
	goto h
V:
	D = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if D != 0 {
		goto ad
	}
	I = d
	J = 0
	K = 516
	goto t
W:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	at = 0
	E = d
	U = as
	F = at
	G = at
	goto A
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bH)+112))
	if au == 0 {
		q = D
		v = d
		w = 0
		x = 516
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D
	U = bI
	F = -1
	G = au
	goto A
ae:
	bV = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aT {
		goto af
	}
	bW = m.G12
	*(*int32)(unsafe.Add(a, uint32(bW))) = aT + 1
af:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = m.G12
	if aU <= 1073741823 {
		goto ag
	}
	r = e
	O = bX
	goto f
e:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aE = m.G11
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		L = i
		N = aE
		goto n
	}
	aG = m.G11
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	L = i
	N = aG
	goto n
Y:
	aA = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aA != 0 {
		e = aA
		aH = o
		goto aa
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto e
	}
	bM = m.G27
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = Fn263(m, aB, bN)
	a = m.M
	if bO != 0 {
		goto ah
	}
	a5 = c
	a6 = i
	a7 = 516
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
	Y = X
	goto y
Z:
	if aw <= o {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16+o<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		Y = W
		goto y
	}
	X = W
	az = ay
	goto x
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ac:
	bR = m.G12
	if h == bR {
		goto C
	}
	bS = m.G11
	if h == bS {
		goto C
	}
	bT = m.G5
	if h != bT {
		goto ai
	}
C:
	bU = m.G12
	aQ = base.B2i32(h == bU)
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if aQ == 0 {
		i = e
		o = aH
		goto X
	}
	goto ae
ai:
	aP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aP {
		aQ = aP
		goto aj
	}
	q = c
	v = h
	w = e
	x = aO
	goto d
ag:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	bY = m.G12
	if aV != 0 {
		r = e
		O = bY
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bZ = m.G12
	r = e
	O = bZ
	goto f
R:
	b2 = m.Env.PyObject_GetAttr(m, f, aW)
	a = m.M
	g = b2
	goto S
T:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aZ = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483646), aZ)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto j
	}
	Z = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		a3 = Z
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2
al:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if a0 != 0 {
		s = a0
		goto o
	}
	j = aZ
	k = aX
	goto a
}
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bb, b, ab, t, ac, H, ad, I, ae, J, af, K, bc, bd, L int32
	var ag, N, ah, O, ai, u, be, bf, bg, P, bh, bi, aj, ak, Q, R int32
	var bj, S, T, j, k, bk, bl, bm, bn, al, U, l, am, v, bo, bp int32
	var c, an, ao, bq, ap, br, aq, bs, bt, ar, as, at, bu, V, bv, o int32
	var au, av, bw, bx, by, aw, d, bz, ax, bA, ay, bB, bC, n, bD, bE int32
	var p, q, az, aA, W, X, aB, aC, e, h, w, x, aD, f, aE, aF int32
	var aG, aH, aI, aJ, Y, bF, aK, bG, aL, bH, bI, aM, y, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, i, aV, bJ, z, Z, aW, aX, g, A, aY, aZ int32
	var B, a0, a1, C, a2, a3, r, D, bK, bL, bM, E, a4, a5, F, a6 int32
	var a7, G, a8, a9, ba, s int32
	var bN, bO int64
	_, _ = bg, bM
	aa = 0
	bb = m.G0
	b = bb - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ab = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == aa {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto o
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+104387, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	ba = m.G1
	Fn225(m, ba+183, 1022, ba+2828)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21106
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, D+104387, b+32)
	a = m.M
	goto c
B:
	r = k + 2
	goto b
C:
	r = k + 3
	goto b
D:
	r = l2 + R
	goto b
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = am + 1
E:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if c == 0 {
		goto F
	}
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[15])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if aq == 0 {
		goto G
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, U)
	a = m.M
	ar = bs
H:
	as = 0
	if as <= ar {
		goto I
	}
	i = 1024
a:
	aV = m.G1
	Fn225(m, aV+183, i, aV+2828)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	z = as
	Z = bJ
J:
	if 1073741823 < Z {
		g = z
		goto g
	}
	aW = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		g = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		s = g
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		s = g
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = g
	goto e
s:
	aj = 3
	ak = l2 & aj
	if ak == aj {
		T = l2
		goto K
	}
	Q = b + 80 + l2<<2
	R = 0
L:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bj == 0 {
		goto D
	}
	S = R + 1
	if ak^S != 3 {
		Q = Q + 4
		R = S
		goto L
	}
	T = l2 + S
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + T<<2
	k = T
M:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if bk == 0 {
		r = k
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bl != 0 {
		goto N
	}
	r = k + 1
	goto b
y:
	P = 0
	bh = m.G1
	bi = Fn351(m, l3, ac, b+64, P, b+80, l2, t, bh+196, P)
	a = m.M
	if bi < P {
		goto c
	}
	goto s
o:
	if l2 != 3 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto f
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	bc = m.G1
	bd = Fn351(m, l3, ac, b+64, K, b+80, l2, t, bc+196, K)
	a = m.M
	if bd < K {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto p
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto q
N:
	bm = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bm == 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bn == 0 {
		goto C
	}
	al = k + 4
	if al != 3 {
		j = j + 16
		k = al
		goto M
	}
	goto f
F:
	aX = m.G1
	Fn225(m, aX+183, 1023, aX+2828)
	a = m.M
	g = 0
	goto g
G:
	bt = m.Env.PyObject_SetAttr(m, c, ap, U)
	a = m.M
	ar = bt
	goto H
I:
	at = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[16])))
	bv = *(*int32)(unsafe.Add(a, uint32(V)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bu, V, bv)
	a = m.M
	if o == 0 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = au + 1
	d = o
t:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[17])))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ay == 0 {
		goto V
	}
	bB = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, v, ax)
	a = m.M
	n = bB
W:
	if n == 0 {
		goto X
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G22
	if bD == bE {
		goto Y
	}
	e = 0
	h = d
	w = b + 68
	x = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aD = 0
	f = Fn236(m, h, w, x, aD)
	a = m.M
	if e == aD {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	Y = 1025
	if f == 0 {
		i = Y
		goto a
	}
	bF = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[18])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if aL == 0 {
		goto Z
	}
	bH = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, f)
	a = m.M
	aM = bH
aa:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM < 0 {
		goto ab
	}
	if 1073741823 < y {
		goto w
	}
	aN = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO <= 1073741823 {
		goto ac
	}
	g = c
	goto g
n:
	i = 1025
	goto a
U:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ad
	}
	bw = m.G17
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, av, bx)
	a = m.M
	if by == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aw = Fn244(m, V)
	a = m.M
	if aw == 0 {
		goto n
	}
	d = aw
	goto t
V:
	bC = m.Env.PyObject_GetAttr(m, v, ax)
	a = m.M
	n = bC
	goto W
x:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto n
X:
	aR = 1025
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		i = aR
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		i = aR
		goto a
	}
	aU = d
	goto x
Y:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
af:
	W = 3
	X = b + 64
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		e = q
		h = p
		w = X
		x = W
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		e = q
		h = p
		w = X
		x = W
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
	h = p
	w = X
	x = W
	goto l
Z:
	bI = m.Env.PyObject_SetAttr(m, c, aK, f)
	a = m.M
	aM = bI
	goto aa
ab:
	if 1073741823 < y {
		i = Y
		goto a
	}
	aQ = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ == 0 {
		aU = f
		goto x
	}
	i = Y
	goto a
ac:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	z = c
	Z = aP
	goto J
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bB, b, bC, Y, Z, al, bD, bE, l, E, bF, bG, bH, F, am int32
	var g, an, o, bI, bJ, e, ao, ap, G, bK, bL, bM, aq, ar, bN, as int32
	var bO, at, bP, bQ, j, au, av, aw, d, H, ax, ay, bR, bS, bT, az int32
	var bU, bV, aA, I, aB, aC, aD, aE, aF, u, bW, aG, bX, aH, bY, bZ int32
	var c, aI, b0, b1, aJ, aK, aL, J, b2, aM, aN, aO, v, aP, f, aa int32
	var K, h, i, b3, b4, aQ, b5, ab, aR, ac, aS, aT, ad, ae, aU, aV int32
	var b6, b7, b8, aW, aX, p, L, aY, aZ, a0, b9, ca, w, x, a1, a2 int32
	var af, ag, a3, a4, n, k, N, O, P, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, y, z, bg, bh, bi, A, B, C, bj, bk, bl, bm int32
	var bn, bo, Q, R, S, ah, ai, aj, T, U, V, W, bp, q, r, s int32
	var t, bq, br, bs, bt, bu, bv, bw, bx, X, by, bz, bA, D int32
	var cb int64
	_, _ = bH, bM
	ak = 0
	bB = m.G0
	b = bB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	bC = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	if l3 == ak {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto a
	}
	if Y == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 14812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 104795
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, G+104387, b)
	a = m.M
a:
	bA = m.G1
	Fn886(m, bA+14794, 1843, bA+2447)
	a = m.M
	D = 0
b:
	m.G0 = b + 64
	return D
g:
	if e == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if t == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		D = r
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < by {
		D = r
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bz
	if bz != 0 {
		D = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	D = r
	goto b
c:
	bp = m.G1
	Fn886(m, bp+14794, W, bp+2447)
	a = m.M
	q = T
	r = 0
	s = U
	t = V
	goto g
H:
	d = Fn896(m, j, -1, 1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto I
	}
	if 1073741823 < H {
		goto u
	}
	ax = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G47
	if ay == bR {
		goto J
	}
	bS = m.G47
	bT = m.Env.PyType_IsSubtype(m, ay, bS)
	a = m.M
	if bT == 0 {
		goto K
	}
J:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aA = 0
	I = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483646), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if I != 0 {
		goto M
	}
	ah = aA
	ai = 0
	aj = 1847
w:
	T = ah
	U = ai
	V = d
	W = aj
	goto c
x:
	aw = 0
	T = o
	U = aw
	V = aw
	W = av
	goto c
N:
	bN = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[21])))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if at == 0 {
		goto O
	}
	bP = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	j = bP
P:
	au = 1845
	if j != 0 {
		goto H
	}
	av = au
	goto x
Q:
	if l == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
l:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
R:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483647), o)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto y
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if e != 0 {
		goto N
	}
	av = 1844
	goto x
s:
	if l2 != 1 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	g = F
	goto l
t:
	bD = m.G1
	bE = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, Y, bD+14812)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bE < 0 {
		goto Q
	}
	if l2 != 0 {
		g = l
		goto l
	}
	if l != 0 {
		g = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 14812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 104795
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, E+104387, b+32)
	a = m.M
	goto a
F:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto t
O:
	bQ = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	j = bQ
	goto P
d:
	ah = Q
	ai = R
	aj = S
	goto w
z:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	Q = bm
	R = bn
	S = bo
	goto d
m:
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		Q = B
		R = c
		S = C
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		Q = B
		R = c
		S = C
		goto d
	}
	bl = A
	bm = B
	bn = c
	bo = C
	goto z
e:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh <= 1073741823 {
		goto U
	}
	q = y
	r = bg
	s = z
	t = d
	goto g
A:
	y = be
	z = bf
	goto e
B:
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	be = bc
	bf = bd
	goto A
n:
	h = 0
	i = aa
o:
	if K != 0 {
		goto V
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = m.G37
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b3 != b4 {
		goto W
	}
	if aQ <= i {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b5+i<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aR < 1073741824 {
		aT = aR
		ad = ab
		goto C
	}
	ae = ab
D:
	p = ae
	L = i + 1
X:
	if h == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G22
	if b9 == ca {
		goto Z
	}
	n = c
	k = 0
	N = -2147483647
	O = b + 60
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	P = Fn895(m, n, O, N)
	a = m.M
	if k == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if P != 0 {
		goto aa
	}
	A = f
	B = p
	C = 1851
	goto m
I:
	aN = 0
	if 1073741823 < H {
		T = o
		U = aN
		V = aN
		W = au
		goto c
	}
	aO = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	v = 0
	aP = 1845
	if aO != 0 {
		T = v
		U = v
		V = v
		W = aP
		goto c
	}
	bl = j
	bm = v
	bn = v
	bo = aP
	goto z
K:
	bW = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[23])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aH == 0 {
		goto ab
	}
	bY = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bY
ac:
	if c != 0 {
		goto ad
	}
	ah = o
	ai = 0
	aj = 1849
	goto w
M:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aE {
		y = aD
		z = aD
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	u = 0
	if aF == u {
		bb = I
		bc = u
		bd = u
		goto B
	}
	y = u
	z = u
	goto e
ab:
	bZ = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	c = bZ
	goto ac
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G37
	if aI == b0 {
		goto ae
	}
	b1 = m.G32
	if aI != b1 {
		goto af
	}
ae:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		f = e
		aa = aJ
		K = aJ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
	aL = 0
	f = e
	aa = aL
	K = aL
	goto n
af:
	J = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if J == 0 {
		Q = o
		R = c
		S = 1850
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b2)+112))
	if aM != 0 {
		f = J
		aa = -1
		K = aM
		goto n
	}
	A = J
	B = 0
	C = 1850
	goto m
f:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		be = h
		bf = c
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		y = h
		z = c
		goto e
	}
	bb = f
	bc = h
	bd = c
	goto B
V:
	aU = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aU != 0 {
		p = aU
		L = i
		goto X
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto f
	}
	b6 = m.G27
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = Fn924(m, aV, b7)
	a = m.M
	if b8 != 0 {
		goto ag
	}
	A = f
	B = h
	C = 1850
	goto m
C:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aT + 1
	ae = ad
	goto D
W:
	if aQ <= i {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f+16+i<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		ae = ac
		goto D
	}
	aT = aS
	ad = ac
	goto C
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
Z:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 1
ai:
	af = 2
	ag = b + 56
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		n = w
		k = x
		N = af
		O = ag
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		n = w
		k = x
		N = af
		O = ag
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = w
	k = x
	N = af
	O = ag
	goto q
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a9 {
		h = p
		i = L
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	if ba != 0 {
		h = p
		i = L
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = p
	i = L
	goto o
U:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	q = y
	r = bi
	s = z
	t = d
	goto g
}
func Fn2009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aV, b, H, o, I, w, J, x, K, y, L, aW, aX, z, N int32
	var A, O, B, P, p, aY, aZ, a0, a1, a2, Q, R, C, D, a3, E int32
	var F, g, h, a4, a5, a6, a7, S, a8, T, i, j, c, a9, U, ba int32
	var bb, V, W, bc, X, bd, Y, be, bf, Z, bg, aa, bh, ab, bi, bj int32
	var bk, bl, ac, bm, ad, bn, ae, bo, bp, bq, br, af, bs, ag, bt, ah int32
	var bu, bv, bw, bx, ai, by, aj, bz, ak, bA, bB, bC, bD, al, bE, am int32
	var bF, an, bG, bH, bI, bJ, ao, e, bK, ap, bL, aq, bM, bN, ar, as int32
	var at, f, bO, au, bP, av, bQ, bR, aw, ax, ay, bS, az, bT, aA, bU int32
	var bV, bW, bX, aB, aC, aD, aE, q, r, aF, aG, d, aH, k, aI, aJ int32
	var aK, aL, aM, aN, l, s, bY, bZ, b0, t, aO, aP, u, aQ, aR, v int32
	var aS, aT, aU, n int32
	var b1, b2 int64
	_, _ = a0, b0
	G = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	b1 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == G {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, p+104387, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aU = m.G1
	Fn1960(m, aU+73258, 85, aU+2131)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21106
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, s+104387, b+32)
	a = m.M
	goto c
u:
	l = h + 2
	goto b
v:
	l = h + 3
	goto b
w:
	l = l2 + D
	goto b
f:
	a8 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[26])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if U == 0 {
		goto x
	}
	ba = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, j)
	a = m.M
	V = ba
y:
	W = 0
	if W <= V {
		goto z
	}
	d = 90
a:
	aH = m.G1
	Fn1960(m, aH+73258, d, aH+2131)
	a = m.M
	k = W
m:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		n = k
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		n = k
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = k
	goto e
o:
	Q = 3
	R = l2 & Q
	if R == Q {
		F = l2
		goto A
	}
	C = b + 80 + l2<<2
	D = 0
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a3 == 0 {
		goto w
	}
	E = D + 1
	if R^E != 3 {
		C = C + 4
		D = E
		goto B
	}
	F = l2 + E
A:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + F<<2
	h = F
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a4 == 0 {
		l = h
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a5 != 0 {
		goto D
	}
	l = h + 1
	goto b
r:
	a1 = m.G1
	a2 = Fn2001(m, l3, I, b+64, b+80, l2, o, a1+77019)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto o
j:
	if l2 != 3 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	aW = m.G1
	aX = Fn2001(m, l3, I, b+64, b+80, l2, o, aW+77019)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto k
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto l
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a6 == 0 {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a7 == 0 {
		goto v
	}
	S = h + 4
	if S != 3 {
		g = g + 16
		h = S
		goto C
	}
	goto f
x:
	bb = m.Env.PyObject_SetAttr(m, c, T, j)
	a = m.M
	V = bb
	goto y
z:
	bc = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[27])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if Y == 0 {
		goto K
	}
	be = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, i)
	a = m.M
	Z = be
L:
	if 0 <= Z {
		goto M
	}
	d = 94
	goto a
K:
	bf = m.Env.PyObject_SetAttr(m, c, X, i)
	a = m.M
	Z = bf
	goto L
M:
	bg = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[28])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bh)+76))
	if ab == 0 {
		goto N
	}
	bi = m.G5
	bj = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, bi)
	a = m.M
	ac = bj
O:
	if 0 <= ac {
		goto P
	}
	d = 108
	goto a
N:
	bk = m.G5
	bl = m.Env.PyObject_SetAttr(m, c, aa, bk)
	a = m.M
	ac = bl
	goto O
P:
	bm = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[29])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if ae == 0 {
		goto Q
	}
	bo = m.G11
	bp = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, bo)
	a = m.M
	af = bp
R:
	if 0 <= af {
		goto S
	}
	d = 116
	goto a
Q:
	bq = m.G11
	br = m.Env.PyObject_SetAttr(m, c, ad, bq)
	a = m.M
	af = br
	goto R
S:
	bs = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[30])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if ah == 0 {
		goto T
	}
	bu = m.G11
	bv = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, bu)
	a = m.M
	ai = bv
U:
	if 0 <= ai {
		goto V
	}
	d = 125
	goto a
T:
	bw = m.G11
	bx = m.Env.PyObject_SetAttr(m, c, ag, bw)
	a = m.M
	ai = bx
	goto U
V:
	by = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[31])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if ak == 0 {
		goto W
	}
	bA = m.G11
	bB = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, bA)
	a = m.M
	al = bB
X:
	if 0 <= al {
		goto Y
	}
	d = 129
	goto a
W:
	bC = m.G11
	bD = m.Env.PyObject_SetAttr(m, c, aj, bC)
	a = m.M
	al = bD
	goto X
Y:
	bE = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[32])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if an == 0 {
		goto Z
	}
	bG = m.G11
	bH = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, bG)
	a = m.M
	ao = bH
aa:
	if 0 <= ao {
		goto ab
	}
	d = 130
	goto a
Z:
	bI = m.G11
	bJ = m.Env.PyObject_SetAttr(m, c, am, bI)
	a = m.M
	ao = bJ
	goto aa
ab:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e == 0 {
		d = 135
		goto a
	}
	bK = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[33])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if aq == 0 {
		goto ac
	}
	bM = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, e)
	a = m.M
	ar = bM
ad:
	if 0 <= ar {
		goto ae
	}
	q = 135
	r = e
af:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		d = q
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = q
	goto a
ac:
	bN = m.Env.PyObject_SetAttr(m, c, ap, e)
	a = m.M
	ar = bN
	goto ad
ae:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		d = 139
		goto a
	}
	bO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[34])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if av == 0 {
		goto ag
	}
	bQ = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, f)
	a = m.M
	aw = bQ
ah:
	if 0 <= aw {
		goto ai
	}
	q = 139
	r = f
	goto af
ag:
	bR = m.Env.PyObject_SetAttr(m, c, au, f)
	a = m.M
	aw = bR
	goto ah
ai:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	bS = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[35])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aA == 0 {
		goto aj
	}
	bU = m.G11
	bV = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, bU)
	a = m.M
	aB = bV
ak:
	if 0 <= aB {
		goto al
	}
	d = 142
	goto a
aj:
	bW = m.G11
	bX = m.Env.PyObject_SetAttr(m, c, az, bW)
	a = m.M
	aB = bX
	goto ak
al:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		k = aC
		goto m
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	k = aE
	goto m
}
func Fn2730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, V, bc, w, W, G, X, H, Y, bd, be, I, Z, J, aa int32
	var x, bf, bg, bh, bi, bj, ab, K, L, ac, bk, ad, ae, N, q, r int32
	var bl, bm, bn, bo, af, bp, ag, bq, f, br, ah, bs, bt, c, ai, bu int32
	var O, bv, s, aj, ak, bw, bx, by, al, g, bz, am, bA, an, bB, bC int32
	var h, P, ao, ap, bD, aq, bE, ar, bF, bG, y, as, at, i, au, bH int32
	var bI, Q, d, av, aw, bJ, bK, ax, ay, az, bL, z, R, aA, o, e int32
	var aB, aC, aD, aE, bM, aF, bN, bO, S, aG, bP, bQ, bR, bS, aH, aI int32
	var A, aJ, aK, aL, aM, aN, T, U, aO, aP, aQ, aR, aS, j, k, l int32
	var n, aT, aU, aV, aW, aX, aY, aZ, a0, t, a1, p, B, a2, a3, C int32
	var a4, a5, u, D, bT, bU, bV, E, a6, a7, F, a8, a9, ba, v int32
	var bW int64
	_, _ = bh, bV
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bW = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 95829
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+104387, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	ba = m.G1
	Fn2460(m, ba+95778, 493, ba+2690)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 95829
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21106
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+104387, b+32)
	a = m.M
	goto c
H:
	u = q + 2
	goto a
I:
	u = q + 3
	goto a
f:
	bp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[38])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ah == 0 {
		goto J
	}
	bs = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bs
K:
	if c != 0 {
		goto L
	}
	t = 493
g:
	a1 = m.G1
	Fn2460(m, a1+95778, t, a1+2690)
	a = m.M
	p = 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		v = p
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		v = p
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = p
	goto e
q:
	ab = (2 - l2) & 3
	if ab == 0 {
		N = l2
		goto M
	}
	K = l2
	L = b + 72 + l2<<2
	ac = ab
N:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if bk == 0 {
		u = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		K = ad
		L = L + 4
		ac = ae
		goto N
	}
	N = ad
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = N
	r = b + 72 + N<<2
O:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if bl == 0 {
		u = q
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bm != 0 {
		goto P
	}
	u = q + 1
	goto a
E:
	bi = m.G1
	bj = Fn2662(m, l3, W, b+56, b+72, l2, w, bi+95829)
	a = m.M
	if bj < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bd = m.G1
	be = Fn2662(m, l3, W, b+56, b+72, l2, w, bd+95829)
	a = m.M
	if be < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
P:
	bn = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bn == 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bo == 0 {
		goto I
	}
	af = q + 4
	if af != 2 {
		q = af
		r = r + 16
		goto O
	}
	goto f
J:
	bt = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bt
	goto K
L:
	ai = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[39])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, O, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		g = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	g = s
r:
	bz = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[41])))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if an == 0 {
		goto V
	}
	bB = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	h = bB
W:
	P = 494
	if h == 0 {
		aO = g
		aP = P
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[42])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ar == 0 {
		goto X
	}
	bF = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	y = bF
Y:
	if y != 0 {
		goto Z
	}
	aQ = h
	aR = 0
	aS = P
aa:
	j = aQ
	k = aR
	l = 0
	n = aS
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if l == 0 {
		t = n
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		t = n
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		t = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = n
	goto g
s:
	aQ = 0
	aR = aO
	aS = aP
	goto aa
v:
	aO = 0
	aP = 494
	goto s
U:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ab
	}
	bw = m.G17
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ak, bx)
	a = m.M
	if by == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	al = Fn2463(m, O)
	a = m.M
	if al == 0 {
		goto v
	}
	g = al
	goto r
V:
	bC = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	h = bC
	goto W
X:
	bG = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	y = bG
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		aN = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Q = 0
	d = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483646), Q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if d != 0 {
		goto ad
	}
	j = i
	k = 0
	l = Q
	n = P
	goto b
m:
	j = T
	k = U
	l = 0
	n = 493
	goto b
x:
	T = 0
	U = aN
	goto m
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G32
	if bJ != bK {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto af
	}
	o = d
n:
	e = m.Env.PyNumber_Add(m, i, o)
	a = m.M
	if e != 0 {
		goto ag
	}
	j = i
	k = 0
	l = o
	n = 493
	goto b
z:
	if 1073741823 < R {
		o = z
		goto n
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		o = z
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = z
	goto n
ae:
	az = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if az != 0 {
		goto ah
	}
	j = i
	k = d
	l = Q
	n = 493
	goto b
af:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	z = d
	R = ay
	goto z
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	z = az
	R = bL
	goto z
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+64))
	if aF == 0 {
		goto ai
	}
	bN = m.G1
	bO = m.Env.Py_EnterRecursiveCall(m, bN+8445)
	a = m.M
	if bO != 0 {
		aN = e
		goto x
	}
	S = 0
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, e, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		A = aG
		goto C
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		T = S
		U = e
		goto m
	}
	bQ = m.G1
	bR = m.G18
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+40250)
	a = m.M
	T = S
	U = e
	goto m
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto D
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		p = A
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		p = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto i
ai:
	aH = 0
	aI = m.Env.PyObject_Call(m, c, e, aH)
	a = m.M
	if aI != 0 {
		A = aI
		goto C
	}
	j = 0
	k = e
	l = aH
	n = 493
	goto b
}
func Fn2731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, V, bc, w, W, G, X, H, Y, bd, be, I, Z, J, aa int32
	var x, bf, bg, bh, bi, bj, ab, K, L, ac, bk, ad, ae, N, q, r int32
	var bl, bm, bn, bo, af, bp, ag, bq, f, br, ah, bs, bt, c, ai, bu int32
	var O, bv, s, aj, ak, bw, bx, by, al, g, bz, am, bA, an, bB, bC int32
	var h, P, ao, ap, bD, aq, bE, ar, bF, bG, y, as, at, i, au, bH int32
	var bI, Q, d, av, aw, bJ, bK, ax, ay, az, bL, z, R, aA, o, e int32
	var aB, aC, aD, aE, bM, aF, bN, bO, S, aG, bP, bQ, bR, bS, aH, aI int32
	var A, aJ, aK, aL, aM, aN, T, U, aO, aP, aQ, aR, aS, j, k, l int32
	var n, aT, aU, aV, aW, aX, aY, aZ, a0, t, a1, p, B, a2, a3, C int32
	var a4, a5, u, D, bT, bU, bV, E, a6, a7, F, a8, a9, ba, v int32
	var bW int64
	_, _ = bh, bV
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bW = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 95000
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+104387, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	ba = m.G1
	Fn2460(m, ba+94949, 496, ba+2690)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 95000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21106
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+104387, b+32)
	a = m.M
	goto c
H:
	u = q + 2
	goto a
I:
	u = q + 3
	goto a
f:
	bp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[38])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ah == 0 {
		goto J
	}
	bs = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bs
K:
	if c != 0 {
		goto L
	}
	t = 496
g:
	a1 = m.G1
	Fn2460(m, a1+94949, t, a1+2690)
	a = m.M
	p = 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		v = p
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		v = p
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = p
	goto e
q:
	ab = (2 - l2) & 3
	if ab == 0 {
		N = l2
		goto M
	}
	K = l2
	L = b + 72 + l2<<2
	ac = ab
N:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if bk == 0 {
		u = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		K = ad
		L = L + 4
		ac = ae
		goto N
	}
	N = ad
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = N
	r = b + 72 + N<<2
O:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if bl == 0 {
		u = q
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bm != 0 {
		goto P
	}
	u = q + 1
	goto a
E:
	bi = m.G1
	bj = Fn2662(m, l3, W, b+56, b+72, l2, w, bi+95000)
	a = m.M
	if bj < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bd = m.G1
	be = Fn2662(m, l3, W, b+56, b+72, l2, w, bd+95000)
	a = m.M
	if be < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
P:
	bn = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bn == 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bo == 0 {
		goto I
	}
	af = q + 4
	if af != 2 {
		q = af
		r = r + 16
		goto O
	}
	goto f
J:
	bt = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bt
	goto K
L:
	ai = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[39])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, O, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		g = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	g = s
r:
	bz = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[41])))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if an == 0 {
		goto V
	}
	bB = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	h = bB
W:
	P = 497
	if h == 0 {
		aO = g
		aP = P
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[44])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ar == 0 {
		goto X
	}
	bF = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	y = bF
Y:
	if y != 0 {
		goto Z
	}
	aQ = h
	aR = 0
	aS = P
aa:
	j = aQ
	k = aR
	l = 0
	n = aS
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if l == 0 {
		t = n
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		t = n
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		t = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = n
	goto g
s:
	aQ = 0
	aR = aO
	aS = aP
	goto aa
v:
	aO = 0
	aP = 497
	goto s
U:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ab
	}
	bw = m.G17
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ak, bx)
	a = m.M
	if by == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	al = Fn2463(m, O)
	a = m.M
	if al == 0 {
		goto v
	}
	g = al
	goto r
V:
	bC = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	h = bC
	goto W
X:
	bG = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	y = bG
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		aN = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Q = 0
	d = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483646), Q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if d != 0 {
		goto ad
	}
	j = i
	k = 0
	l = Q
	n = P
	goto b
m:
	j = T
	k = U
	l = 0
	n = 496
	goto b
x:
	T = 0
	U = aN
	goto m
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G32
	if bJ != bK {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto af
	}
	o = d
n:
	e = m.Env.PyNumber_Add(m, i, o)
	a = m.M
	if e != 0 {
		goto ag
	}
	j = i
	k = 0
	l = o
	n = 496
	goto b
z:
	if 1073741823 < R {
		o = z
		goto n
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		o = z
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = z
	goto n
ae:
	az = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if az != 0 {
		goto ah
	}
	j = i
	k = d
	l = Q
	n = 496
	goto b
af:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	z = d
	R = ay
	goto z
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	z = az
	R = bL
	goto z
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+64))
	if aF == 0 {
		goto ai
	}
	bN = m.G1
	bO = m.Env.Py_EnterRecursiveCall(m, bN+8445)
	a = m.M
	if bO != 0 {
		aN = e
		goto x
	}
	S = 0
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, e, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		A = aG
		goto C
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		T = S
		U = e
		goto m
	}
	bQ = m.G1
	bR = m.G18
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+40250)
	a = m.M
	T = S
	U = e
	goto m
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto D
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		p = A
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		p = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto i
ai:
	aH = 0
	aI = m.Env.PyObject_Call(m, c, e, aH)
	a = m.M
	if aI != 0 {
		A = aI
		goto C
	}
	j = 0
	k = e
	l = aH
	n = 496
	goto b
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, V, aX, w, W, E, X, F, Y, aY, aZ, G, Z, H, aa int32
	var x, a0, a1, a2, a3, a4, ab, I, J, ac, a5, ad, ae, K, k, l int32
	var a6, a7, a8, a9, af, f, c, ag, ba, bb, ah, bc, bd, be, e, bf int32
	var o, bg, bh, L, bi, bj, bk, g, bl, bm, bn, bo, bp, N, ai, aj int32
	var bq, p, ak, al, am, an, br, bs, ao, bt, bu, bv, n, bw, bx, ap int32
	var aq, ar, as, at, au, by, bz, av, bA, bB, bC, d, bD, q, bE, bF int32
	var O, bG, bH, bI, aw, h, bJ, bK, bL, bM, bN, P, ax, ay, bO, r int32
	var az, aA, aB, bP, bQ, aC, bR, bS, bT, Q, aD, aE, aF, aG, aH, s int32
	var t, aI, aJ, aK, aL, i, aM, R, aN, S, y, bU, z, T, U, aO int32
	var j, A, aP, aQ, u, B, bV, bW, bX, C, aR, aS, D, aT, aU, aV int32
	var v int32
	var bY int64
	_, _ = a2, bX
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bY = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 66361
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+104387, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	aV = m.G1
	Fn2460(m, aV+66325, 2820, aV+2690)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 66361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21106
	bV = m.G13
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, B+104387, b+32)
	a = m.M
	goto c
E:
	u = k + 2
	goto b
F:
	u = k + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G10
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[47])))
	if ag == ba {
		goto G
	}
	bc = m.G38
	if ag != bc {
		goto H
	}
G:
	bd = Fn2446(m, c, ah)
	a = m.M
	e = bd
I:
	if e != 0 {
		goto J
	}
	i = 2821
a:
	aM = m.G1
	Fn2460(m, aM+66325, i, aM+2690)
	a = m.M
	R = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == R {
		j = R
		goto g
	}
	S = R
	y = aN
p:
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	z = S
	T = y
	U = bU
K:
	if 1073741823 < U {
		j = z
		goto g
	}
	aO = U + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if aO != 0 {
		j = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = j
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		v = j
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		v = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = j
	goto e
q:
	ab = (2 - l2) & 3
	if ab == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 72 + l2<<2
	ac = ab
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a5 == 0 {
		u = I
		goto b
	}
	ad = I + 1
	ae = ac + -1
	if ae != 0 {
		I = ad
		J = J + 4
		ac = ae
		goto M
	}
	K = ad
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 72 + K<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a6 == 0 {
		u = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a7 != 0 {
		goto O
	}
	u = k + 1
	goto b
B:
	a3 = m.G1
	a4 = Fn2662(m, l3, W, b+56, b+72, l2, w, a3+66361)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto q
n:
	if l2 != 2 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aY = m.G1
	aZ = Fn2662(m, l3, W, b+56, b+72, l2, w, aY+66361)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto o
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a8 == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a9 == 0 {
		goto F
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto N
	}
	goto f
H:
	be = m.Env.PyObject_GetItem(m, c, ah)
	a = m.M
	e = be
	goto I
J:
	bf = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[48])))
	bg = m.G5
	if o != bg {
		goto T
	}
	bh = m.G5
	if e != bh {
		goto h
	}
	p = 1
i:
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
	if p == 0 {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G10
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[49])))
	if an == br {
		goto W
	}
	bt = m.G38
	if an != bt {
		goto X
	}
W:
	bu = Fn2446(m, c, ao)
	a = m.M
	n = bu
Y:
	if n == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ap = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if ap != 0 {
		S = ap
		y = c
		goto p
	}
	i = 2822
	goto a
u:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	i = aL
	goto a
m:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		i = t
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		i = t
		goto a
	}
	aK = s
	aL = t
	goto u
v:
	s = e
	t = 2821
	goto m
aa:
	bq = m.Env.PyUnicode_Equal(m, e, o)
	a = m.M
	p = base.B2i32(bq != 0)
	goto i
h:
	g = m.Env.PyObject_RichCompare(m, e, o, int32(2))
	a = m.M
	if g == 0 {
		goto v
	}
	bl = m.G12
	if g == bl {
		goto w
	}
	bm = m.G11
	if g == bm {
		goto w
	}
	bn = m.G5
	if g != bn {
		goto ab
	}
w:
	bo = m.G12
	N = base.B2i32(g == bo)
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if N < 0 {
		goto v
	}
	p = N
	goto i
T:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G23
	if L == bi {
		goto h
	}
	bj = m.G24
	if L != bj {
		goto ad
	}
	if e != o {
		goto h
	}
	p = 1
	goto i
ad:
	bk = m.G25
	if L != bk {
		goto h
	}
	if e != o {
		goto aa
	}
	p = 1
	goto i
ab:
	bp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	N = bp
	goto ac
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF <= 1073741823 {
		goto ae
	}
	i = 2822
	goto a
U:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G10
	bz = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[47])))
	if au == by {
		goto af
	}
	bA = m.G38
	if au != bA {
		goto ag
	}
af:
	bB = Fn2446(m, c, av)
	a = m.M
	d = bB
ah:
	if d != 0 {
		goto ai
	}
	i = 2823
	goto a
X:
	bv = m.Env.PyObject_GetItem(m, c, ao)
	a = m.M
	n = bv
	goto Y
ag:
	bC = m.Env.PyObject_GetItem(m, c, av)
	a = m.M
	d = bC
	goto ah
ai:
	bD = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[51])))
	bE = m.G5
	if q != bE {
		goto aj
	}
	bF = m.G5
	if d != bF {
		goto j
	}
	r = 1
k:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if r == 0 {
		goto ak
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G10
	bQ = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[52])))
	if aB == bP {
		goto al
	}
	bR = m.G38
	if aB != bR {
		goto am
	}
al:
	bS = Fn2446(m, c, aC)
	a = m.M
	Q = bS
an:
	if Q != 0 {
		S = Q
		y = c
		goto p
	}
	i = 2824
	goto a
ao:
	bO = m.Env.PyUnicode_Equal(m, d, q)
	a = m.M
	r = base.B2i32(bO != 0)
	goto k
j:
	aw = 2823
	h = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	if h == 0 {
		s = d
		t = aw
		goto m
	}
	bJ = m.G12
	if h == bJ {
		goto z
	}
	bK = m.G11
	if h == bK {
		goto z
	}
	bL = m.G5
	if h != bL {
		goto ap
	}
z:
	bM = m.G12
	P = base.B2i32(h == bM)
aq:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if P < 0 {
		s = d
		t = aw
		goto m
	}
	r = P
	goto k
aj:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G23
	if O == bG {
		goto j
	}
	bH = m.G24
	if O != bH {
		goto ar
	}
	if d != q {
		goto j
	}
	r = 1
	goto k
ar:
	bI = m.G25
	if O != bI {
		goto j
	}
	if d != q {
		goto ao
	}
	r = 1
	goto k
ap:
	bN = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	P = bN
	goto aq
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD <= 1073741823 {
		goto as
	}
	j = c
	goto g
am:
	bT = m.Env.PyObject_GetItem(m, c, aC)
	a = m.M
	Q = bT
	goto an
as:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	z = c
	T = c
	U = aE
	goto K
ae:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	aH = 2822
	if aG != 0 {
		i = aH
		goto a
	}
	aK = f
	aL = aH
	goto u
}
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a1, b, A, B, C, Q, D, R, a2, a3, S, a4, T, a5, U int32
	var E, a6, F, a7, G, a8, a9, ba, bb, k, bc, bd, be, V, l, bf int32
	var bg, bh, H, g, bi, W, X, c, bj, Y, bk, bl, Z, aa, bm, i int32
	var bn, bo, I, bp, bq, br, bs, ab, f, bt, bu, bv, bw, bx, J, ac int32
	var ad, ae, af, by, K, bz, n, ag, ah, bA, bB, bC, ai, aj, bD, L int32
	var bE, o, ak, al, N, am, bF, bG, bH, an, e, bI, ao, bJ, ap, bK int32
	var bL, aq, p, ar, bM, as, bN, at, bO, bP, au, bQ, av, bR, aw, bS int32
	var bT, ax, ay, az, aA, O, aB, d, aC, h, q, aD, aE, r, aF, aG int32
	var s, aH, aI, t, aJ, aK, u, aL, aM, aN, aO, bU, bV, bW, bX, bY int32
	var v, aP, aQ, w, aR, aS, x, aT, aU, y, aV, aW, z, aX, aY, aZ int32
	var j int32
	var a0, bZ, b0, b1 int64
	_, _, _, _ = bb, be, bh, bY
	P = 0
	a1 = m.G0
	b = a1 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	A = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	if l3 == P {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 21106
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, k+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aZ = m.G1
	Fn3157(m, aZ+75199, 83, aZ+1858)
	a = m.M
	j = 0
d:
	m.G0 = b + 160
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H != 0 {
		goto E
	}
	aN = b + 96 | 8
F:
	aO = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	bW = m.G13
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, aO+91793, b+48)
	a = m.M
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 21106
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, l+104387, b+64)
	a = m.M
	goto b
q:
	if l2 != 2 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 77019
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, G+91793, b)
	a = m.M
	goto b
r:
	a2 = m.G1
	a3 = Fn3241(m, l3, l1+l2<<2, b+96, b+128, l2, B, a2+77019)
	a = m.M
	if a3 < 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if S != 0 {
		E = S
		goto G
	}
	a4 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < T {
		goto H
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = T + 1
H:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	E = U
G:
	if 2 <= uint32(l2) {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if a6 == 0 {
		V = l2
		goto t
	}
	F = l2 + 1
	if F == 2 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+128+F<<2)))
	if a7 != 0 {
		goto k
	}
	V = F
	goto t
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	goto r
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	goto s
E:
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		aN = b + 96 | 12
		goto F
	}
	bi = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[57])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if Y == 0 {
		goto K
	}
	bk = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, W, X)
	a = m.M
	Z = bk
L:
	aa = 0
	if aa <= Z {
		goto M
	}
	d = 91
a:
	aC = m.G1
	Fn3157(m, aC+75199, d, aC+1858)
	a = m.M
	h = aa
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if r == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if t == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if u == 0 {
		j = h
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		j = h
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = h
	goto d
K:
	bl = m.Env.PyObject_SetAttr(m, c, W, X)
	a = m.M
	Z = bl
	goto L
M:
	bm = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[58])))
	bn = m.G5
	if i != bn {
		goto N
	}
	bo = m.G5
	if g != bo {
		goto e
	}
p:
	af = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[59])))
	K = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[60])))
	bz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, K, bz)
	a = m.M
	if n == 0 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag < 1073741824 {
		al = ag
		N = n
		goto v
	}
	e = n
f:
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if ap == 0 {
		goto P
	}
	bK = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, e)
	a = m.M
	aq = bK
Q:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq < 0 {
		goto R
	}
	if 1073741823 < p {
		goto w
	}
	ar = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bM = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[62])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bN)+76))
	if at == 0 {
		goto S
	}
	bO = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, H)
	a = m.M
	au = bO
T:
	if 0 <= au {
		goto U
	}
	d = 93
	goto a
V:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto x
	}
	bF = m.G17
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, am, bG)
	a = m.M
	if bH != 0 {
		goto W
	}
	d = 92
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
	e = N
	goto f
X:
	aj = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[59])))
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[63])))
	bE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bD, L, bE)
	a = m.M
	if o == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= ak {
		e = o
		goto f
	}
	al = ak
	N = o
	goto v
y:
	if ae == 0 {
		goto X
	}
	goto p
e:
	ab = 92
	f = m.Env.PyObject_RichCompare(m, g, i, int32(2))
	a = m.M
	if f == 0 {
		d = ab
		goto a
	}
	bt = m.G12
	if f == bt {
		goto z
	}
	bu = m.G11
	if f == bu {
		goto z
	}
	bv = m.G5
	if f != bv {
		goto Y
	}
z:
	bw = m.G12
	J = base.B2i32(f == bw)
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto A
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if J < 0 {
		d = ab
		goto a
	}
	ae = J
	goto y
N:
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = m.G23
	if I == bp {
		goto e
	}
	bq = m.G24
	if I != bq {
		goto aa
	}
	if g == i {
		goto p
	}
	goto e
aa:
	br = m.G25
	if I != br {
		goto e
	}
	if g == i {
		goto p
	}
	bs = m.Env.PyUnicode_Equal(m, g, i)
	a = m.M
	ae = base.B2i32(bs != 0)
	goto y
Y:
	bx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	J = bx
	goto Z
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto B
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ah, bB)
	a = m.M
	if bC != 0 {
		goto ab
	}
	d = 92
	goto a
B:
	ai = Fn3160(m, K)
	a = m.M
	if ai != 0 {
		e = ai
		goto f
	}
	d = 92
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
x:
	an = Fn3160(m, L)
	a = m.M
	if an != 0 {
		e = an
		goto f
	}
	d = 92
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
P:
	bL = m.Env.PyObject_SetAttr(m, c, ao, e)
	a = m.M
	aq = bL
	goto Q
R:
	O = 92
	if 1073741823 < p {
		d = O
		goto a
	}
	aB = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		d = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = O
	goto a
S:
	bP = m.Env.PyObject_SetAttr(m, c, as, H)
	a = m.M
	au = bP
	goto T
U:
	bQ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[64])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aw == 0 {
		goto ac
	}
	bS = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, E)
	a = m.M
	ax = bS
ad:
	if 0 <= ax {
		goto ae
	}
	d = 94
	goto a
ac:
	bT = m.Env.PyObject_SetAttr(m, c, av, E)
	a = m.M
	ax = bT
	goto ad
ae:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		h = ay
		goto u
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	h = aA
	goto u
}
func Fn3413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, bk, b, c, o, I, J, af, K, ag, L, ah, N, ai, O, aj int32
	var P, ak, Q, al, bl, bm, am, bn, an, bo, ao, g, ap, bp, aq, bq int32
	var ar, h, as, br, at, bs, au, i, bt, R, bu, S, bv, T, bw, j int32
	var p, av, aw, q, ax, ay, az, r, aA, U, V, W, X, aB, Y, aC int32
	var Z, aD, aa, aE, bx, aF, by, aG, ab, bz, aH, bA, aI, ac, bB, aJ int32
	var bC, aK, k, bD, aL, aM, bE, bF, bG, d, e, f, bH, bI, bJ, bK int32
	var ad, s, aN, aO, t, aP, aQ, u, aR, aS, v, aT, aU, w, aV, aW int32
	var x, aX, aY, y, aZ, a0, a1, a2, z, A, bL, bM, bN, B, a3, a4 int32
	var C, a5, a6, D, a7, a8, E, a9, ba, F, bb, bc, G, bd, be, H int32
	var bf, bg, bh, bi, bj, l int32
	var ae, bO, bP, bQ, bR int64
	_, _, _ = bD, bG, bN
	n = 0
	bk = m.G0
	b = bk - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == n {
		l = n
		goto b
	}
	o = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	if l3 == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	bD = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto G
	}
	aL = k + 4536
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 4 {
		goto I
	}
	aM = 7
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, k+104387, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if G == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if H == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	bj = m.G1
	Fn3304(m, bj+71808, 89, bj+2006)
	a = m.M
	l = n
b:
	m.G0 = b + 128
	return l
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, A+104387, b+32)
	a = m.M
	goto e
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = Fn3414(m, l0, bH, bI, bJ, bK, e, d, f, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if x == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if y == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a1 {
		l = ad
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		l = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = ad
	goto b
s:
	j = 0
	switch l2 + -4 {
	case 0:
		U = j
		V = j
		W = j
		goto B
	case 1:
		ay = j
		az = j
		goto C
	case 2:
		aw = j
		goto D
	case 3:
		goto K
	default:
		goto F
	}
t:
	bl = m.G1
	bm = Fn3405(m, l3, l1+l2<<2, b+64, c, b+96, l2, I, bl+72120, 1)
	a = m.M
	if bm < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		g = am
		goto L
	}
	bn = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < an {
		goto M
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = an + 1
M:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	g = ao
L:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap != 0 {
		h = ap
		goto N
	}
	bp = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aq {
		goto O
	}
	bq = m.G12
	*(*int32)(unsafe.Add(a, uint32(bq))) = aq + 1
O:
	ar = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	h = ar
N:
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as != 0 {
		i = as
		goto P
	}
	br = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < at {
		goto Q
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = at + 1
Q:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	i = au
P:
	if 3 < uint32(l2) {
		d = h
		e = g
		f = i
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bt != 0 {
		goto R
	}
	z = l2
	goto d
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto v
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto w
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto x
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto y
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	goto z
R:
	R = l2 + 1
	if R == 4 {
		d = h
		e = g
		f = i
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bu == 0 {
		z = R
		goto d
	}
	S = l2 + 2
	if S == 4 {
		d = h
		e = g
		f = i
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bv == 0 {
		z = S
		goto d
	}
	T = l2 + 3
	if T == 4 {
		d = h
		e = g
		f = i
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bw == 0 {
		z = T
		goto d
	}
	d = h
	e = g
	f = i
	goto a
B:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aE + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if V != 0 {
		ab = V
		goto ad
	}
	bx = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aF {
		goto ae
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aF + 1
ae:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	ab = aG
ad:
	if U != 0 {
		ac = U
		goto af
	}
	bz = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aH {
		goto ag
	}
	bA = m.G12
	*(*int32)(unsafe.Add(a, uint32(bA))) = aH + 1
ag:
	aI = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	ac = aI
af:
	if W != 0 {
		d = ac
		e = ab
		f = W
		goto a
	}
	bB = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aJ {
		goto ah
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aJ + 1
ah:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	d = ac
	e = ab
	f = aK
	goto a
C:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	U = az
	V = r
	W = ay
	goto B
D:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	ay = aw
	az = q
	goto C
K:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	aw = p
	goto D
G:
	aL = k + 5039
	goto H
I:
	aM = 4
	goto J
}
func Fn3468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bb, b, bc, O, P, X, Q, bd, be, t, D, bf, bg, bh, E int32
	var Y, q, Z, F, aa, bi, ab, ac, v, bj, G, bk, bl, bm, ad, ae int32
	var bn, af, ag, ah, ai, aj, ak, c, bo, al, bp, am, bq, br, h, n int32
	var bs, bt, bu, bv, an, ao, ap, aq, ar, as, bw, R, bx, w, at, au int32
	var by, bz, bA, av, o, bB, aw, bC, ax, bD, bE, d, ay, az, bF, aA int32
	var bG, aB, bH, bI, i, aC, S, bJ, bK, j, aD, T, aE, aF, aG, bL int32
	var bM, aH, aI, aJ, bN, U, H, aK, g, bO, aL, bP, bQ, aM, bR, bS int32
	var bT, bU, aN, aO, I, aP, aQ, aR, aS, x, V, bV, bW, bX, bY, aT int32
	var J, K, k, aU, bZ, b0, b1, aV, b2, b3, b4, y, aW, b5, b6, b7 int32
	var b8, l, z, A, aX, aY, B, L, aZ, a0, a1, r, p, a2, a3, a4 int32
	var a5, e, f, a6, s, u, a7, a8, N, a9, ba, C int32
	var b9 int64
	_, _, _ = bh, bj, bm
	W = 0
	bb = m.G0
	b = bb - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	bc = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == W {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 58102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 104795
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, G+104387, b)
	a = m.M
b:
	ak = m.G1
	Fn3304(m, ak+58063, 512, ak+2006)
	a = m.M
	C = 0
e:
	m.G0 = b + 64
	return C
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		C = s
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		C = s
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		C = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = s
	goto e
a:
	a6 = m.G1
	Fn3304(m, a6+58063, f, a6+2006)
	a = m.M
	s = 0
	u = e
	goto c
o:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[72])))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if am == 0 {
		goto C
	}
	bq = m.T0[am].(func(*base.Module, int32, int32) int32)(m, q, al)
	a = m.M
	h = bq
D:
	n = 513
	if h == 0 {
		e = c
		f = n
		goto a
	}
	bs = m.G12
	if h == bs {
		goto p
	}
	bt = m.G11
	if h == bt {
		goto p
	}
	bu = m.G5
	if h != bu {
		goto E
	}
p:
	bv = m.G12
	ap = base.B2i32(h == bv)
F:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if ap == 0 {
		goto G
	}
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[75])))
	R = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[77])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if w == 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		o = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	o = w
r:
	bB = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[78])))
	bC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ax == 0 {
		goto I
	}
	bD = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, o, aw)
	a = m.M
	d = bD
J:
	if d != 0 {
		goto K
	}
	B = o
	L = 0
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if L == 0 {
		e = c
		f = n
		goto a
	}
	a1 = L
L:
	r = a1
	p = 0
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if p == 0 {
		e = c
		f = n
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		e = c
		f = n
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		e = c
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = c
	f = n
	goto a
v:
	bn = *(*int32)(unsafe.Add(a, uint32(F)+152))
	af = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if af != 0 {
		c = af
		goto o
	}
	ag = 512
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		e = ah
		f = ag
		goto a
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	e = aj
	f = ag
	goto a
M:
	if t == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
g:
	Z = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[70])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[71])))
	if aa < 1 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bi != 12 {
		goto v
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[71]))) = ac
	v = *(*int32)(unsafe.Add(a, uint32(ab+816980+ac<<2)+2380))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	bj = m.Env.PyObject_Init(m, v, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
	goto o
l:
	if l2 != 1 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	q = E
	goto g
m:
	Q = 0
	bd = m.G1
	be = Fn3405(m, l3, l1+l2<<2, b+56, Q, b+52, l2, O, bd+58102, Q)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be < Q {
		goto M
	}
	if l2 != 0 {
		q = t
		goto g
	}
	if t != 0 {
		q = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 58102
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 104795
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, D+104387, b+32)
	a = m.M
	goto b
A:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto m
C:
	br = m.Env.PyObject_GetAttr(m, q, al)
	a = m.M
	h = br
	goto D
E:
	an = 0
	ao = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ao < an {
		B = h
		L = an
		goto s
	}
	ap = ao
	goto F
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	K = 515
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		e = c
		f = K
		goto a
	}
	aU = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[79])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[80])))
	b1 = m.Env.PyDict_SetItem(m, k, bZ, b0)
	a = m.M
	if b1 < 0 {
		goto h
	}
	aV = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[81])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[82])))
	b4 = m.Env.PyDict_SetItem(m, k, b2, b3)
	a = m.M
	if b4 < 0 {
		goto h
	}
	y = m.G1
	aW = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	l = Fn3299(m, y+691712, aW, b5, c, b6, b7, b8)
	a = m.M
	if l == aW {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = k
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
	if z == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= A {
		s = l
		u = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
	if A == 1073741823 {
		s = l
		u = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A != 0 {
		s = l
		u = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = l
	u = c
	goto c
G:
	x = m.G1
	V = 0
	bV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[74])))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
	aT = Fn3299(m, x+691696, V, bV, V, bW, bX, bY)
	a = m.M
	if aT == V {
		e = c
		f = n
		goto a
	}
	J = aT
	goto f
H:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto P
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		e = c
		f = n
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	av = Fn3307(m, R)
	a = m.M
	if av == 0 {
		e = c
		f = n
		goto a
	}
	o = av
	goto r
I:
	bE = m.Env.PyObject_GetAttr(m, o, aw)
	a = m.M
	d = bE
	goto J
K:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	bF = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[72])))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aB == 0 {
		goto Q
	}
	bH = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, q, aA)
	a = m.M
	i = bH
R:
	if i == 0 {
		a1 = d
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aC + 1
S:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	j = m.Env.PyObject_VectorcallMethod(m, bK, b+56, int32(-2147483647), S)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto j
	}
	T = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		aF = T
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if j == 0 {
		r = d
		p = S
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bM = m.G32
	if bL != bM {
		goto U
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH <= 1073741823 {
		goto V
	}
	g = j
k:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bO)+64))
	if aL == 0 {
		goto W
	}
	bP = m.G1
	bQ = m.Env.Py_EnterRecursiveCall(m, bP+8445)
	a = m.M
	if bQ != 0 {
		r = d
		p = g
		goto d
	}
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, d, g, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		I = aM
		goto x
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR != 0 {
		r = d
		p = g
		goto d
	}
	bS = m.G1
	bT = m.G18
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.Env.PyErr_SetString(m, bU, bS+40250)
	a = m.M
	r = d
	p = g
	goto d
Q:
	bI = m.Env.PyObject_GetAttr(m, q, aA)
	a = m.M
	i = bI
	goto R
y:
	if 1073741823 < U {
		g = H
		goto k
	}
	aK = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		g = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = H
	goto k
U:
	aJ = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if aJ == 0 {
		B = j
		L = d
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	U = bN
	H = aJ
	goto y
V:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	U = aI
	H = j
	goto y
x:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		J = I
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		J = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	J = I
	goto f
W:
	aN = 0
	aO = m.Env.PyObject_Call(m, d, g, aN)
	a = m.M
	if aO == aN {
		r = d
		p = g
		goto d
	}
	I = aO
	goto x
h:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		e = c
		f = K
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		e = c
		f = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = c
	f = K
	goto a
}
func Fn5244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bj, b, Y, K, L, Z, N, bk, bl, aa, bm, ab, bn, ac, O int32
	var ad, bo, ae, bp, af, P, bq, y, br, bs, bt, z, ag, ah, Q, ai int32
	var bu, aj, bv, bw, bx, ak, by, al, bz, R, S, am, e, bA, T, bB int32
	var r, an, A, bC, bD, bE, B, ao, ap, C, aq, ar, as, at, bF, bG int32
	var bH, au, f, bI, av, bJ, aw, bK, bL, c, ax, U, ay, az, bM, aA int32
	var bN, aB, bO, bP, g, aC, bQ, aD, bR, aE, bS, bT, h, aF, bU, aG int32
	var bV, aH, bW, bX, i, bY, bZ, V, W, aI, aJ, aK, aL, p, d, aM int32
	var aN, b0, j, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, s, q, t, u, v, a4, a5, D, E, F, G, a6, a7 int32
	var k, l, n, a8, a9, ba, bb, o, bc, w, H, bd, be, I, bf, bg int32
	var J, bh, bi, x int32
	var b1, b2 int64
	_, _ = bt, bE
	X = 0
	bj = m.G0
	b = bj - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = m.G1
	b1 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	if l3 == X {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 6241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 104795
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+104387, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	as = m.G1
	Fn5078(m, as+6173, 901, as+1639)
	a = m.M
	x = 0
c:
	m.G0 = b + 112
	return x
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		x = w
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		x = w
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = w
	goto c
a:
	bc = m.G1
	Fn5078(m, bc+6173, o, bc+1639)
	a = m.M
	w = 0
	goto r
i:
	bI = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[90])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aw == 0 {
		goto D
	}
	bK = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	c = bK
E:
	ax = 915
	if c != 0 {
		goto F
	}
	U = 0
	s = U
	q = f
	t = U
	u = ax
	v = U
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if s == 0 {
		k = t
		l = u
		n = v
		goto k
	}
	D = s
	E = t
	F = u
	G = v
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		k = E
		l = F
		n = G
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		k = E
		l = F
		n = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = E
	l = F
	n = G
k:
	if k == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if n == 0 {
		o = l
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		o = l
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto a
H:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bF = m.G17
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, at, bG)
	a = m.M
	if bH != 0 {
		goto I
	}
	o = 915
	goto a
m:
	am = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[88])))
	T = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[89])))
	bB = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bA, T, bB)
	a = m.M
	if r == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
	goto i
p:
	if l2 != 1 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bu = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aj {
		goto K
	}
	bv = m.G11
	*(*int32)(unsafe.Add(a, uint32(bv))) = aj + 1
K:
	bw = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ak {
		goto L
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ak + 1
L:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	bz = m.G11
	R = bz
	S = al
	goto m
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	N = 0
	bk = m.G1
	bl = Fn5203(m, l3, l1+l2<<2, b+80, N, b+64, l2, K, bk+6241, N)
	a = m.M
	if bl < N {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 0 {
		O = aa
		goto M
	}
	bm = m.G11
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ab {
		goto N
	}
	bn = m.G11
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab + 1
N:
	ac = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	O = ac
M:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad != 0 {
		P = ad
		goto O
	}
	bo = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ae {
		goto P
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ae + 1
P:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	P = af
O:
	if l2 != 0 {
		R = O
		S = P
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bq != 0 {
		R = O
		S = P
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 6241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+104387, b+32)
	a = m.M
	goto d
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto q
t:
	au = Fn5081(m, T)
	a = m.M
	if au != 0 {
		f = au
		goto i
	}
	o = 915
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
D:
	bL = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	c = bL
	goto E
F:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bM = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[91])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aB == 0 {
		goto R
	}
	bO = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	g = bO
S:
	if g != 0 {
		goto T
	}
	aC = 0
	D = c
	E = aC
	F = 916
	G = aC
	goto G
R:
	bP = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	g = bP
	goto S
T:
	bQ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[92])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aE == 0 {
		goto U
	}
	bS = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = bS
V:
	aF = 0
	if h != 0 {
		goto W
	}
	s = c
	q = g
	t = 0
	u = 917
	v = aF
	goto j
U:
	bT = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = bT
	goto V
W:
	bU = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[93])))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aH == 0 {
		goto X
	}
	bW = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	i = bW
Y:
	if i != 0 {
		goto Z
	}
	s = c
	q = g
	t = h
	u = 918
	v = aF
	goto j
X:
	bX = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	i = bX
	goto Y
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G22
	if bY == bZ {
		goto aa
	}
	p = c
	d = 0
	aM = b + 80 | 4
	aN = -2147483648
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	b0 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[94])))
	if j == 0 {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
ad:
	aP = m.Env.PyObject_Vectorcall(m, p, aM, aN, j)
	a = m.M
	if d == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if aP != 0 {
		w = aP
		goto r
	}
	o = 915
	goto a
aa:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
af:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	p = V
	d = W
	aM = b + 80
	aN = 1
	goto ab
ac:
	if d == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	s = p
	q = g
	t = h
	u = ax
	v = i
	goto j
}
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bj, b, Y, K, L, Z, N, bk, bl, aa, bm, ab, bn, ac, O int32
	var ad, bo, ae, bp, af, P, bq, y, br, bs, bt, z, ag, ah, Q, ai int32
	var bu, aj, bv, bw, bx, ak, by, al, bz, R, S, am, e, bA, T, bB int32
	var r, an, A, bC, bD, bE, B, ao, ap, C, aq, ar, as, at, bF, bG int32
	var bH, au, f, bI, av, bJ, aw, bK, bL, c, ax, U, ay, az, bM, aA int32
	var bN, aB, bO, bP, g, aC, bQ, aD, bR, aE, bS, bT, h, aF, bU, aG int32
	var bV, aH, bW, bX, i, bY, bZ, V, W, aI, aJ, aK, aL, p, d, aM int32
	var aN, b0, j, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, s, q, t, u, v, a4, a5, D, E, F, G, a6, a7 int32
	var k, l, n, a8, a9, ba, bb, o, bc, w, H, bd, be, I, bf, bg int32
	var J, bh, bi, x int32
	var b1, b2 int64
	_, _ = bt, bE
	X = 0
	bj = m.G0
	b = bj - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = m.G1
	b1 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	if l3 == X {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 6241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 104795
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+104387, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	as = m.G1
	Fn5078(m, as+6080, 1633, as+1639)
	a = m.M
	x = 0
c:
	m.G0 = b + 112
	return x
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		x = w
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		x = w
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = w
	goto c
a:
	bc = m.G1
	Fn5078(m, bc+6080, o, bc+1639)
	a = m.M
	w = 0
	goto r
i:
	bI = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[90])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aw == 0 {
		goto D
	}
	bK = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	c = bK
E:
	ax = 1647
	if c != 0 {
		goto F
	}
	U = 0
	s = U
	q = f
	t = U
	u = ax
	v = U
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if s == 0 {
		k = t
		l = u
		n = v
		goto k
	}
	D = s
	E = t
	F = u
	G = v
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		k = E
		l = F
		n = G
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		k = E
		l = F
		n = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = E
	l = F
	n = G
k:
	if k == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if n == 0 {
		o = l
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		o = l
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto a
H:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bF = m.G17
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, at, bG)
	a = m.M
	if bH != 0 {
		goto I
	}
	o = 1647
	goto a
m:
	am = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[88])))
	T = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[89])))
	bB = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bA, T, bB)
	a = m.M
	if r == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
	goto i
p:
	if l2 != 1 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bu = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aj {
		goto K
	}
	bv = m.G11
	*(*int32)(unsafe.Add(a, uint32(bv))) = aj + 1
K:
	bw = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ak {
		goto L
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ak + 1
L:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	bz = m.G11
	R = bz
	S = al
	goto m
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	N = 0
	bk = m.G1
	bl = Fn5203(m, l3, l1+l2<<2, b+80, N, b+64, l2, K, bk+6241, N)
	a = m.M
	if bl < N {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 0 {
		O = aa
		goto M
	}
	bm = m.G11
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ab {
		goto N
	}
	bn = m.G11
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab + 1
N:
	ac = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	O = ac
M:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad != 0 {
		P = ad
		goto O
	}
	bo = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ae {
		goto P
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ae + 1
P:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	P = af
O:
	if l2 != 0 {
		R = O
		S = P
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bq != 0 {
		R = O
		S = P
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 6241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+104387, b+32)
	a = m.M
	goto d
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto q
t:
	au = Fn5081(m, T)
	a = m.M
	if au != 0 {
		f = au
		goto i
	}
	o = 1647
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
D:
	bL = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	c = bL
	goto E
F:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bM = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[91])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aB == 0 {
		goto R
	}
	bO = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	g = bO
S:
	if g != 0 {
		goto T
	}
	aC = 0
	D = c
	E = aC
	F = 1648
	G = aC
	goto G
R:
	bP = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	g = bP
	goto S
T:
	bQ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[92])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aE == 0 {
		goto U
	}
	bS = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = bS
V:
	aF = 0
	if h != 0 {
		goto W
	}
	s = c
	q = g
	t = 0
	u = 1649
	v = aF
	goto j
U:
	bT = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = bT
	goto V
W:
	bU = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[93])))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aH == 0 {
		goto X
	}
	bW = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	i = bW
Y:
	if i != 0 {
		goto Z
	}
	s = c
	q = g
	t = h
	u = 1650
	v = aF
	goto j
X:
	bX = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	i = bX
	goto Y
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G22
	if bY == bZ {
		goto aa
	}
	p = c
	d = 0
	aM = b + 80 | 4
	aN = -2147483648
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	b0 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[94])))
	if j == 0 {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
ad:
	aP = m.Env.PyObject_Vectorcall(m, p, aM, aN, j)
	a = m.M
	if d == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if aP != 0 {
		w = aP
		goto r
	}
	o = 1647
	goto a
aa:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
af:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	p = V
	d = W
	aM = b + 80
	aN = 1
	goto ab
ac:
	if d == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	s = p
	q = g
	t = h
	u = ax
	v = i
	goto j
}
func Fn5746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, ai, bv, aj, bw, ak, bx, by, e, bz, al int32
	var bA, am, bB, bC, j, an, ao, bD, bE, v, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR, aS, f, w, aT int32
	var aU, x, aV, aW, r, y, bF, bG, bH, z, aX, aY, A, aZ, a0, a1 int32
	var s int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 60181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a1 = m.G1
	Fn5516(m, a1+60141, 1042, a1+2659)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 60181
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+104387, b+32)
	a = m.M
	goto d
E:
	r = g + 2
	goto b
F:
	r = g + 3
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[97])))
	W = m.Env.PySequence_Contains(m, p, bh)
	a = m.M
	if W < V {
		goto i
	}
	if W != 0 {
		goto G
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		goto i
	}
	q = X
H:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto I
	}
	aM = 1052
J:
	aN = m.G1
	Fn5516(m, aN+60141, aM, aN+2659)
	a = m.M
	n = 0
	o = d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if o == 0 {
		f = n
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		f = n
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = f
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		s = f
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = f
	goto f
o:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 56 + l2<<2
	R = Q
L:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		r = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto L
	}
	H = S
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 56 + H<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc == 0 {
		r = g
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bd != 0 {
		goto N
	}
	r = g + 1
	goto b
B:
	a9 = m.G1
	ba = Fn5653(m, l3, K, b+64, b+56, l2, t, a9+60181)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto o
k:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn5653(m, l3, K, b+64, b+56, l2, t, a4+60181)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
N:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bf == 0 {
		goto F
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto M
	}
	goto g
i:
	aS = m.G1
	Fn5516(m, aS+60141, 1051, aS+2659)
	a = m.M
	f = V
	goto c
p:
	n = d
	o = d
	goto m
a:
	aL = m.G1
	Fn5516(m, aL+60141, k, aL+2659)
	a = m.M
	n = 0
	o = l
	goto m
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	k = aJ
	l = aK
	goto a
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF <= 1073741823 {
		goto T
	}
	k = aB
	l = d
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aE = m.G1
	Fn5516(m, aE+60141, 1051, aE+2659)
	a = m.M
	f = 0
	goto c
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
V:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = m.G10
	bj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[97])))
	if Z == bi {
		goto W
	}
	bk = m.G38
	if Z != bk {
		goto X
	}
W:
	bl = Fn5674(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if ab == 0 {
		goto i
	}
	q = ab
	goto H
X:
	bm = m.Env.PyObject_GetItem(m, p, aa)
	a = m.M
	i = bm
	goto Y
I:
	ag = 0
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[100])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto u
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[101])))
	bu = m.Env.PyDict_SetItem(m, d, bt, q)
	a = m.M
	if bu < 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bv = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[102])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto aa
	}
	bx = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bx
ab:
	if e == 0 {
		goto v
	}
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[100])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto ac
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bB
ad:
	if j == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483644), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if v != 0 {
		goto ae
	}
	aM = 1053
	goto J
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aB = 1053
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1052
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1052
	I = 0
	if ax == I {
		aI = d
		aJ = ay
		aK = I
		goto q
	}
	k = ay
	l = I
	goto a
aa:
	by = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = by
	goto ab
ac:
	bC = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bC
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto A
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto p
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1053
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = e
	aJ = aH
	aK = d
	goto q
}
func Fn5747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, ai, bv, aj, bw, ak, bx, by, e, bz, al int32
	var bA, am, bB, bC, j, an, ao, bD, bE, v, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR, aS, f, w, aT int32
	var aU, x, aV, aW, r, y, bF, bG, bH, z, aX, aY, A, aZ, a0, a1 int32
	var s int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 67476
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a1 = m.G1
	Fn5516(m, a1+67436, 1056, a1+2659)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 67476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+104387, b+32)
	a = m.M
	goto d
E:
	r = g + 2
	goto b
F:
	r = g + 3
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[97])))
	W = m.Env.PySequence_Contains(m, p, bh)
	a = m.M
	if W < V {
		goto i
	}
	if W != 0 {
		goto G
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		goto i
	}
	q = X
H:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto I
	}
	aM = 1066
J:
	aN = m.G1
	Fn5516(m, aN+67436, aM, aN+2659)
	a = m.M
	n = 0
	o = d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if o == 0 {
		f = n
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		f = n
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = f
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		s = f
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = f
	goto f
o:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 56 + l2<<2
	R = Q
L:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		r = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto L
	}
	H = S
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 56 + H<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc == 0 {
		r = g
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bd != 0 {
		goto N
	}
	r = g + 1
	goto b
B:
	a9 = m.G1
	ba = Fn5653(m, l3, K, b+64, b+56, l2, t, a9+67476)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto o
k:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn5653(m, l3, K, b+64, b+56, l2, t, a4+67476)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
N:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bf == 0 {
		goto F
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto M
	}
	goto g
i:
	aS = m.G1
	Fn5516(m, aS+67436, 1065, aS+2659)
	a = m.M
	f = V
	goto c
p:
	n = d
	o = d
	goto m
a:
	aL = m.G1
	Fn5516(m, aL+67436, k, aL+2659)
	a = m.M
	n = 0
	o = l
	goto m
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	k = aJ
	l = aK
	goto a
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF <= 1073741823 {
		goto T
	}
	k = aB
	l = d
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aE = m.G1
	Fn5516(m, aE+67436, 1065, aE+2659)
	a = m.M
	f = 0
	goto c
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
V:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = m.G10
	bj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[97])))
	if Z == bi {
		goto W
	}
	bk = m.G38
	if Z != bk {
		goto X
	}
W:
	bl = Fn5674(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if ab == 0 {
		goto i
	}
	q = ab
	goto H
X:
	bm = m.Env.PyObject_GetItem(m, p, aa)
	a = m.M
	i = bm
	goto Y
I:
	ag = 0
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[100])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto u
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[101])))
	bu = m.Env.PyDict_SetItem(m, d, bt, q)
	a = m.M
	if bu < 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bv = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[102])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto aa
	}
	bx = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bx
ab:
	if e == 0 {
		goto v
	}
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[100])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto ac
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bB
ad:
	if j == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483644), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if v != 0 {
		goto ae
	}
	aM = 1067
	goto J
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aB = 1067
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1066
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1066
	I = 0
	if ax == I {
		aI = d
		aJ = ay
		aK = I
		goto q
	}
	k = ay
	l = I
	goto a
aa:
	by = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = by
	goto ab
ac:
	bC = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bC
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto A
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto p
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1067
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = e
	aJ = aH
	aK = d
	goto q
}
func Fn5756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, ai, bz, aj, bA, ak, bB int32
	var bC, e, bD, al, bE, am, bF, bG, j, an, ao, bH, bI, v, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR int32
	var aS, f, w, aT, aU, x, aV, aW, r, y, bJ, bK, bL, z, aX, aY int32
	var A, aZ, a0, a1, s int32
	var bM int64
	_, _ = a8, bL
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 60562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a1 = m.G1
	Fn5516(m, a1+60522, 1149, a1+2659)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 60562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, y+104387, b+32)
	a = m.M
	goto d
E:
	r = g + 2
	goto b
F:
	r = g + 3
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[97])))
	W = m.Env.PySequence_Contains(m, p, bh)
	a = m.M
	if W < V {
		goto i
	}
	if W != 0 {
		goto G
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		goto i
	}
	q = X
H:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto I
	}
	aM = 1151
J:
	aN = m.G1
	Fn5516(m, aN+60522, aM, aN+2659)
	a = m.M
	n = 0
	o = d
n:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if o == 0 {
		f = n
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		f = n
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = f
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		s = f
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = f
	goto f
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 56 + l2<<2
	R = Q
L:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		r = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto L
	}
	H = S
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 56 + H<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc == 0 {
		r = g
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bd != 0 {
		goto N
	}
	r = g + 1
	goto b
B:
	a9 = m.G1
	ba = Fn5653(m, l3, K, b+64, b+56, l2, t, a9+60562)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto p
l:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn5653(m, l3, K, b+64, b+56, l2, t, a4+60562)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto m
N:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bf == 0 {
		goto F
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto M
	}
	goto g
i:
	aS = m.G1
	Fn5516(m, aS+60522, 1150, aS+2659)
	a = m.M
	f = V
	goto c
q:
	n = d
	o = d
	goto n
a:
	aL = m.G1
	Fn5516(m, aL+60522, k, aL+2659)
	a = m.M
	n = 0
	o = l
	goto n
r:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	k = aI
	l = aK
	goto a
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF <= 1073741823 {
		goto T
	}
	k = aB
	l = d
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aE = m.G1
	Fn5516(m, aE+60522, 1150, aE+2659)
	a = m.M
	f = 0
	goto c
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
V:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = m.G10
	bj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[97])))
	if Z == bi {
		goto W
	}
	bk = m.G38
	if Z != bk {
		goto X
	}
W:
	bl = Fn5674(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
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
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if ab == 0 {
		goto i
	}
	q = ab
	goto H
X:
	bm = m.Env.PyObject_GetItem(m, p, aa)
	a = m.M
	i = bm
	goto Y
I:
	ag = 0
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[100])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto k
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[104])))
	bu = m.G12
	bv = m.Env.PyDict_SetItem(m, d, bt, bu)
	a = m.M
	if bv < 0 {
		goto k
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[101])))
	by = m.Env.PyDict_SetItem(m, d, bx, q)
	a = m.M
	if by < 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bz = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[102])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ak == 0 {
		goto aa
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bB
ab:
	if e == 0 {
		goto v
	}
	bD = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[100])))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if am == 0 {
		goto ac
	}
	bF = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bF
ad:
	if j == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483644), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if v != 0 {
		goto ae
	}
	aM = 1152
	goto J
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aB = 1152
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1151
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1151
	I = 0
	if ax == I {
		aI = ay
		aJ = d
		aK = I
		goto r
	}
	k = ay
	l = I
	goto a
aa:
	bC = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = bC
	goto ab
ac:
	bG = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bG
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto A
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto q
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1152
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = aH
	aJ = e
	aK = d
	goto r
}
func Fn5757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, ai, bv, aj, bw, ak, bx, by, e, bz, al int32
	var bA, am, bB, bC, j, an, ao, bD, bE, v, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR, aS, f, w, aT int32
	var aU, x, aV, aW, r, y, bF, bG, bH, z, aX, aY, A, aZ, a0, a1 int32
	var s int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 62848
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a1 = m.G1
	Fn5516(m, a1+62808, 1155, a1+2659)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 62848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+104387, b+32)
	a = m.M
	goto d
E:
	r = g + 2
	goto b
F:
	r = g + 3
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[97])))
	W = m.Env.PySequence_Contains(m, p, bh)
	a = m.M
	if W < V {
		goto i
	}
	if W != 0 {
		goto G
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		goto i
	}
	q = X
H:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto I
	}
	aM = 1165
J:
	aN = m.G1
	Fn5516(m, aN+62808, aM, aN+2659)
	a = m.M
	n = 0
	o = d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if o == 0 {
		f = n
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		f = n
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = f
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		s = f
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = f
	goto f
o:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 56 + l2<<2
	R = Q
L:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		r = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto L
	}
	H = S
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 56 + H<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc == 0 {
		r = g
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bd != 0 {
		goto N
	}
	r = g + 1
	goto b
B:
	a9 = m.G1
	ba = Fn5653(m, l3, K, b+64, b+56, l2, t, a9+62848)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto o
k:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn5653(m, l3, K, b+64, b+56, l2, t, a4+62848)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
N:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bf == 0 {
		goto F
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto M
	}
	goto g
i:
	aS = m.G1
	Fn5516(m, aS+62808, 1164, aS+2659)
	a = m.M
	f = V
	goto c
p:
	n = d
	o = d
	goto m
a:
	aL = m.G1
	Fn5516(m, aL+62808, k, aL+2659)
	a = m.M
	n = 0
	o = l
	goto m
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	k = aJ
	l = aK
	goto a
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF <= 1073741823 {
		goto T
	}
	k = aB
	l = d
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aE = m.G1
	Fn5516(m, aE+62808, 1164, aE+2659)
	a = m.M
	f = 0
	goto c
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
V:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = m.G10
	bj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[97])))
	if Z == bi {
		goto W
	}
	bk = m.G38
	if Z != bk {
		goto X
	}
W:
	bl = Fn5674(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if ab == 0 {
		goto i
	}
	q = ab
	goto H
X:
	bm = m.Env.PyObject_GetItem(m, p, aa)
	a = m.M
	i = bm
	goto Y
I:
	ag = 0
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[100])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto u
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[101])))
	bu = m.Env.PyDict_SetItem(m, d, bt, q)
	a = m.M
	if bu < 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bv = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[102])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto aa
	}
	bx = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bx
ab:
	if e == 0 {
		goto v
	}
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[100])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto ac
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bB
ad:
	if j == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483644), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if v != 0 {
		goto ae
	}
	aM = 1166
	goto J
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aB = 1166
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1165
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1165
	I = 0
	if ax == I {
		aI = d
		aJ = ay
		aK = I
		goto q
	}
	k = ay
	l = I
	goto a
aa:
	by = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = by
	goto ab
ac:
	bC = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bC
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto A
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto p
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1166
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = e
	aJ = aH
	aK = d
	goto q
}
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, t, U, E, V, F, W, a4, a5, G, X, H, Y int32
	var u, a6, a7, a8, a9, ba, Z, I, J, aa, bb, ab, ac, K, k, l int32
	var bc, bd, be, bf, ad, bg, ae, f, c, bh, af, bi, bj, e, L, bk int32
	var p, bl, bm, N, bn, bo, bp, g, bq, br, bs, bt, bu, O, ag, ah int32
	var ai, bv, q, aj, ak, al, am, bw, bx, d, an, ao, P, ap, aq, by int32
	var bz, bA, bB, ar, bC, Q, as, at, au, bD, bE, av, aw, ax, n, ay int32
	var az, bF, bG, aA, bH, bI, bJ, o, bK, bL, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, v, w, aK, aL, aM, aN, aO, aP, h, i, aQ, R, S int32
	var x, y, aR, aS, j, z, aT, aU, A, aV, aW, r, B, bM, bN, bO int32
	var C, aX, aY, D, aZ, a0, a1, s int32
	var bP int64
	_, _ = a8, bO
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 67844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a1 = m.G1
	Fn5516(m, a1+67804, 1259, a1+2659)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 67844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21106
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+104387, b+32)
	a = m.M
	goto c
D:
	r = k + 2
	goto b
E:
	r = k + 3
	goto b
f:
	bg = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[105])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if af == 0 {
		goto F
	}
	bi = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bi
G:
	L = 1268
	if e != 0 {
		goto H
	}
	h = 0
	i = L
a:
	aQ = m.G1
	Fn5516(m, aQ+67804, i, aQ+2659)
	a = m.M
	R = h
	S = 0
I:
	if R == 0 {
		j = S
		goto j
	}
	x = R
	y = S
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		j = y
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		j = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = j
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		s = j
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		s = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = j
	goto e
n:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto K
	}
	I = l2
	J = b + 72 + l2<<2
	aa = Z
L:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		r = I
		goto b
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto L
	}
	K = ab
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 72 + K<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc == 0 {
		r = k
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bd != 0 {
		goto N
	}
	r = k + 1
	goto b
A:
	a9 = m.G1
	ba = Fn5653(m, l3, U, b+56, b+72, l2, t, a9+67844)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn5653(m, l3, U, b+56, b+72, l2, t, a4+67844)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto m
N:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if be == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bf == 0 {
		goto E
	}
	ad = k + 4
	if ad != 2 {
		k = ad
		l = l + 16
		goto M
	}
	goto f
F:
	bj = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bj
	goto G
H:
	bk = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[106])))
	bl = m.G5
	if p != bl {
		goto S
	}
	bm = m.G5
	if e != bm {
		goto g
	}
	q = 1
h:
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
	if q != 0 {
		goto T
	}
	n = 0
U:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G10
	bG = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[107])))
	if az == bF {
		goto W
	}
	bH = m.G38
	if az != bH {
		goto X
	}
W:
	bI = Fn5674(m, f, aA)
	a = m.M
	o = bI
Y:
	if o == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if aB == 0 {
		goto aa
	}
	R = n
	S = aB
	goto I
r:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = aN
	i = aP
	goto a
s:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		h = v
		i = L
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	aM = 1268
	if aL != 0 {
		h = v
		i = aM
		goto a
	}
	aN = v
	aO = w
	aP = aM
	goto r
t:
	v = aJ
	w = e
	goto s
ab:
	bv = m.Env.PyUnicode_Equal(m, e, p)
	a = m.M
	q = base.B2i32(bv != 0)
	goto h
g:
	g = m.Env.PyObject_RichCompare(m, e, p, int32(2))
	a = m.M
	if g != 0 {
		goto ac
	}
	aJ = 0
	goto t
S:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G23
	if N == bn {
		goto g
	}
	bo = m.G24
	if N != bo {
		goto ad
	}
	if e != p {
		goto g
	}
	q = 1
	goto h
ad:
	bp = m.G25
	if N != bp {
		goto g
	}
	if e != p {
		goto ab
	}
	q = 1
	goto h
ac:
	bq = m.G12
	if g == bq {
		goto u
	}
	br = m.G11
	if g == br {
		goto u
	}
	bs = m.G5
	if g != bs {
		goto ae
	}
u:
	bt = m.G12
	O = base.B2i32(g == bt)
af:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ai = 0
	if O < ai {
		aJ = ai
		goto t
	}
	q = O
	goto h
ae:
	bu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	O = bu
	goto af
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
ag:
	am = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if d == 0 {
		h = 0
		i = L
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		aq = P
		goto ah
	}
	ap = P + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
ah:
	by = m.G12
	if d == by {
		goto x
	}
	bz = m.G11
	if d == bz {
		goto x
	}
	bA = m.G5
	if d != bA {
		goto ai
	}
x:
	bB = m.G12
	Q = aq
	as = base.B2i32(d != bB)
aj:
	if 1073741823 < Q {
		goto y
	}
	at = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if as != 0 {
		n = d
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if av == 0 {
		goto al
	}
	x = d
	y = av
	goto J
ai:
	ar = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if !(0 <= ar) {
		v = d
		w = d
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = bC
	as = base.B2i32(ar == 0)
	goto aj
al:
	h = d
	i = 1269
	goto a
X:
	bJ = m.Env.PyObject_GetItem(m, f, aA)
	a = m.M
	o = bJ
	goto Y
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG <= 1073741823 {
		goto am
	}
	h = n
	i = 1271
	goto a
aa:
	h = n
	i = 1271
	goto a
am:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	aI = 1271
	if aH != 0 {
		h = n
		i = aI
		goto a
	}
	aN = n
	aO = c
	aP = aI
	goto r
}
func Fn5766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, t, U, E, V, F, W, a4, a5, G, X, H, Y int32
	var u, a6, a7, a8, a9, ba, Z, I, J, aa, bb, ab, ac, K, k, l int32
	var bc, bd, be, bf, ad, bg, ae, f, c, bh, af, bi, bj, e, L, bk int32
	var p, bl, bm, N, bn, bo, bp, g, bq, br, bs, bt, bu, O, ag, ah int32
	var ai, bv, q, aj, ak, al, am, bw, bx, d, an, ao, P, ap, aq, by int32
	var bz, bA, bB, ar, bC, Q, as, at, au, bD, bE, av, aw, ax, n, ay int32
	var az, bF, bG, aA, bH, bI, bJ, o, bK, bL, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, v, w, aK, aL, aM, aN, aO, aP, h, i, aQ, R, S int32
	var x, y, aR, aS, j, z, aT, aU, A, aV, aW, r, B, bM, bN, bO int32
	var C, aX, aY, D, aZ, a0, a1, s int32
	var bP int64
	_, _ = a8, bO
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 63964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a1 = m.G1
	Fn5516(m, a1+63924, 1300, a1+2659)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 63964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21106
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+104387, b+32)
	a = m.M
	goto c
D:
	r = k + 2
	goto b
E:
	r = k + 3
	goto b
f:
	bg = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[105])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if af == 0 {
		goto F
	}
	bi = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bi
G:
	L = 1309
	if e != 0 {
		goto H
	}
	h = 0
	i = L
a:
	aQ = m.G1
	Fn5516(m, aQ+63924, i, aQ+2659)
	a = m.M
	R = h
	S = 0
I:
	if R == 0 {
		j = S
		goto j
	}
	x = R
	y = S
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		j = y
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		j = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = j
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		s = j
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		s = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = j
	goto e
n:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto K
	}
	I = l2
	J = b + 72 + l2<<2
	aa = Z
L:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		r = I
		goto b
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto L
	}
	K = ab
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 72 + K<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc == 0 {
		r = k
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bd != 0 {
		goto N
	}
	r = k + 1
	goto b
A:
	a9 = m.G1
	ba = Fn5653(m, l3, U, b+56, b+72, l2, t, a9+63964)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn5653(m, l3, U, b+56, b+72, l2, t, a4+63964)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto m
N:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if be == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bf == 0 {
		goto E
	}
	ad = k + 4
	if ad != 2 {
		k = ad
		l = l + 16
		goto M
	}
	goto f
F:
	bj = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bj
	goto G
H:
	bk = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[106])))
	bl = m.G5
	if p != bl {
		goto S
	}
	bm = m.G5
	if e != bm {
		goto g
	}
	q = 1
h:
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
	if q != 0 {
		goto T
	}
	n = 0
U:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G10
	bG = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[107])))
	if az == bF {
		goto W
	}
	bH = m.G38
	if az != bH {
		goto X
	}
W:
	bI = Fn5674(m, f, aA)
	a = m.M
	o = bI
Y:
	if o == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if aB == 0 {
		goto aa
	}
	R = n
	S = aB
	goto I
r:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = aN
	i = aP
	goto a
s:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		h = v
		i = L
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	aM = 1309
	if aL != 0 {
		h = v
		i = aM
		goto a
	}
	aN = v
	aO = w
	aP = aM
	goto r
t:
	v = aJ
	w = e
	goto s
ab:
	bv = m.Env.PyUnicode_Equal(m, e, p)
	a = m.M
	q = base.B2i32(bv != 0)
	goto h
g:
	g = m.Env.PyObject_RichCompare(m, e, p, int32(2))
	a = m.M
	if g != 0 {
		goto ac
	}
	aJ = 0
	goto t
S:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G23
	if N == bn {
		goto g
	}
	bo = m.G24
	if N != bo {
		goto ad
	}
	if e != p {
		goto g
	}
	q = 1
	goto h
ad:
	bp = m.G25
	if N != bp {
		goto g
	}
	if e != p {
		goto ab
	}
	q = 1
	goto h
ac:
	bq = m.G12
	if g == bq {
		goto u
	}
	br = m.G11
	if g == br {
		goto u
	}
	bs = m.G5
	if g != bs {
		goto ae
	}
u:
	bt = m.G12
	O = base.B2i32(g == bt)
af:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ai = 0
	if O < ai {
		aJ = ai
		goto t
	}
	q = O
	goto h
ae:
	bu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	O = bu
	goto af
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
ag:
	am = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if d == 0 {
		h = 0
		i = L
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		aq = P
		goto ah
	}
	ap = P + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
ah:
	by = m.G12
	if d == by {
		goto x
	}
	bz = m.G11
	if d == bz {
		goto x
	}
	bA = m.G5
	if d != bA {
		goto ai
	}
x:
	bB = m.G12
	Q = aq
	as = base.B2i32(d != bB)
aj:
	if 1073741823 < Q {
		goto y
	}
	at = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if as != 0 {
		n = d
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if av == 0 {
		goto al
	}
	x = d
	y = av
	goto J
ai:
	ar = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if !(0 <= ar) {
		v = d
		w = d
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = bC
	as = base.B2i32(ar == 0)
	goto aj
al:
	h = d
	i = 1310
	goto a
X:
	bJ = m.Env.PyObject_GetItem(m, f, aA)
	a = m.M
	o = bJ
	goto Y
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG <= 1073741823 {
		goto am
	}
	h = n
	i = 1312
	goto a
aa:
	h = n
	i = 1312
	goto a
am:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	aI = 1312
	if aH != 0 {
		h = n
		i = aI
		goto a
	}
	aN = n
	aO = c
	aP = aI
	goto r
}
func Fn5834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a4, b, T, s, U, D, V, E, W, F, X, a5, a6, G, Y int32
	var H, Z, I, aa, t, a7, a8, a9, ba, bb, ab, ac, J, K, bc, L int32
	var N, f, g, bd, be, bf, bg, ad, bh, bi, h, ae, bj, bk, i, af int32
	var ag, bl, ah, bm, O, bn, l, ai, aj, bo, bp, bq, ak, d, br, al int32
	var bs, am, bt, bu, c, u, an, ao, bv, P, bw, n, ap, aq, bx, by int32
	var bz, ar, j, bA, bB, Q, R, as, at, au, av, o, k, aw, ax, v int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var p, aO, aP, aQ, e, w, aR, aS, x, aT, aU, y, aV, aW, q, z int32
	var bC, bD, bE, A, aX, aY, B, aZ, a0, C, a1, a2, a3, r int32
	var bF, bG int64
	_, _ = a9, bE
	S = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == S {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+104387, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a3 = m.G1
	Fn5516(m, a3+43741, 2668, a3+2659)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 43781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, z+104387, b+32)
	a = m.M
	goto c
E:
	q = g + 2
	goto b
F:
	q = g + 3
	goto b
G:
	q = l2 + K
	goto b
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483645), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if i == 0 {
		goto I
	}
	bl = m.G5
	if i == bl {
		goto i
	}
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[113])))
	O = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[114])))
	bn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bm, O, bn)
	a = m.M
	if l == 0 {
		goto J
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	d = l
r:
	br = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[115])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if am == 0 {
		goto K
	}
	bt = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	c = bt
L:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto M
	}
	if 1073741823 < u {
		goto s
	}
	an = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ao = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[113])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[116])))
	bw = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bv, P, bw)
	a = m.M
	if n == 0 {
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		j = n
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	j = n
t:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G22
	if bA == bB {
		goto O
	}
	o = c
	k = 0
	aw = b + 68
	ax = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	v = Fn5509(m, o, aw, ax)
	a = m.M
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
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if v == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		p = aG
		goto w
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	p = aI
w:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		e = p
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		e = p
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = p
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		r = e
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		r = e
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = e
	goto e
x:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto Q
	}
	J = b + 80 + l2<<2
	K = 0
R:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if bc == 0 {
		goto G
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto R
	}
	N = l2 + L
Q:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + N<<2
	g = N
S:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd == 0 {
		q = g
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 0 {
		goto T
	}
	q = g + 1
	goto b
B:
	ba = m.G1
	bb = Fn5653(m, l3, U, b+64, b+80, l2, s, ba+43781)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto x
n:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	a5 = m.G1
	a6 = Fn5653(m, l3, U, b+64, b+80, l2, s, a5+43781)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto o
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto p
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bg == 0 {
		goto F
	}
	ad = g + 4
	if ad != 3 {
		f = f + 16
		g = ad
		goto S
	}
	goto f
I:
	aQ = m.G1
	Fn5516(m, aQ+43741, 2670, aQ+2659)
	a = m.M
	e = 0
	goto k
a:
	aN = m.G1
	Fn5516(m, aN+43741, 2672, aN+2659)
	a = m.M
	p = 0
	goto w
y:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto a
z:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto a
	}
	aM = c
	goto y
M:
	if 1073741823 < u {
		goto a
	}
	aJ = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ == 0 {
		aM = d
		goto y
	}
	goto a
J:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto aa
	}
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aj, bp)
	a = m.M
	if bq == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ak = Fn5519(m, O)
	a = m.M
	if ak == 0 {
		goto a
	}
	d = ak
	goto r
K:
	bu = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	c = bu
	goto L
N:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ab
	}
	bx = m.G17
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aq, by)
	a = m.M
	if bz == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ar = Fn5519(m, P)
	a = m.M
	if ar == 0 {
		goto z
	}
	j = ar
	goto t
O:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	o = Q
	k = R
	aw = b + 64
	ax = 3
	goto P
}
func Fn6569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, T, ba, t, U, E, V, F, W, bb, bc, G, X, H, Y int32
	var u, bd, be, bf, bg, bh, Z, I, J, aa, bi, ab, ac, K, g, h int32
	var bj, bk, bl, bm, ad, ae, c, af, d, ag, bn, L, bo, l, ah, ai int32
	var bp, bq, br, aj, e, ak, v, al, am, an, bs, bt, w, ao, ap, aq int32
	var ar, i, as, bu, bv, N, O, at, au, av, aw, ax, ay, j, n, o int32
	var az, aA, aB, aC, x, aD, bw, bx, by, aE, bz, f, bA, bB, P, Q int32
	var aF, aG, aH, aI, aJ, p, k, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, R, S, aW, aX, q, y, aY, aZ, z, a0, a1, A, a2 int32
	var a3, r, B, bC, bD, bE, C, a4, a5, D, a6, a7, a8, s int32
	var bF int64
	_, _, _ = bf, by, bE
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	T = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bF = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto k
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto l
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 46675
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 21106
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+104387, b+16)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if D == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	a8 = m.G1
	Fn6406(m, a8+46624, 1719, a8+1553)
	a = m.M
	s = 0
d:
	m.G0 = b + 96
	return s
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 46675
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 21106
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, B+104387, b+48)
	a = m.M
	goto b
C:
	r = g + 2
	goto a
D:
	r = g + 3
	goto a
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
E:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ag = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[119])))
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[120])))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bn, L, bo)
	a = m.M
	if l == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		e = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	e = l
m:
	ak = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak == -1 {
		goto G
	}
	if 1073741823 < v {
		goto n
	}
	al = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if ak != 0 {
		goto H
	}
	i = c
g:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
I:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G22
	if bu == bv {
		goto J
	}
	ax = -2147483647
	ay = b + 76
	j = 0
	n = d
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	o = Fn6392(m, n, ay, ax)
	a = m.M
	if j == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if o != 0 {
		goto L
	}
	R = i
	S = 1722
p:
	aW = m.G1
	Fn6406(m, aW+46624, S, aW+1553)
	a = m.M
	aX = R
M:
	q = 0
	y = aX
N:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		s = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		s = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		s = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = q
	goto d
r:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto O
	}
	I = l2
	J = b + 88 + l2<<2
	aa = Z
P:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if bi == 0 {
		r = I
		goto a
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto P
	}
	K = ab
O:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = K
	h = b + 88 + K<<2
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if bj == 0 {
		r = g
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bk != 0 {
		goto R
	}
	r = g + 1
	goto a
z:
	bg = m.G1
	bh = Fn6510(m, l3, U, b+72, b+88, l2, t, bg+46675)
	a = m.M
	if bh < 0 {
		goto b
	}
	goto r
k:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	goto e
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	bb = m.G1
	bc = Fn6510(m, l3, U, b+72, b+88, l2, t, bb+46675)
	a = m.M
	if bc < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto r
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	goto l
R:
	bl = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bl == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bm == 0 {
		goto D
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto Q
	}
	goto e
s:
	R = c
	S = 1720
	goto p
F:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto W
	}
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ai, bq)
	a = m.M
	if br == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aj = Fn6409(m, L)
	a = m.M
	if aj == 0 {
		goto s
	}
	e = aj
	goto m
G:
	if 1073741823 < v {
		goto t
	}
	aU = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aV = m.G1
	Fn6406(m, aV+46624, 1720, aV+1553)
	a = m.M
	aX = c
	goto M
H:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
X:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bt, b+72, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if w == 0 {
		R = c
		S = 1721
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		i = w
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		i = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = w
	goto g
J:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
Y:
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
Z:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ax = 2
	ay = b + 72
	j = O
	n = N
	goto K
L:
	x = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if x != 0 {
		goto aa
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 15851
	bw = m.G14
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, aD+50000, b)
	a = m.M
ab:
	aQ = m.G1
	Fn6406(m, aQ+46624, 1723, aQ+1553)
	a = m.M
	aR = 0
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	q = aR
	y = i
	goto N
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		f = x
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	f = bz
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = m.G22
	if bA == bB {
		goto ae
	}
	aJ = b + 76
	p = f
	k = 0
	aK = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aL = Fn6392(m, p, aJ, aK)
	a = m.M
	if k == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aL != 0 {
		aR = aL
		goto ac
	}
	goto ab
ae:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aJ = b + 72
	p = P
	k = Q
	aK = 2
	goto af
}
func Fn6585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, I, aV, t, J, B, K, C, L, aW, aX, D, N, E, O int32
	var u, aY, aZ, a0, a1, a2, P, F, G, Q, a3, R, S, H, k, l int32
	var a4, a5, a6, a7, T, c, e, U, V, a8, a9, v, W, X, Y, Z int32
	var aa, ba, bb, d, ab, ac, ad, ae, af, ag, ah, bc, bd, be, bf, bg int32
	var bh, bi, h, bj, ai, bk, aj, bl, bm, ak, al, am, an, ao, ap, bn int32
	var bo, bp, bq, br, bs, bt, i, bu, aq, bv, ar, bw, bx, as, at, au int32
	var av, by, bz, j, aw, ax, bA, ay, bB, az, bC, bD, aA, aB, aC, aD int32
	var aE, aF, o, p, aG, aH, f, g, aI, q, n, aJ, aK, w, aL, aM int32
	var x, aN, aO, r, y, bE, bF, bG, z, aP, aQ, A, aR, aS, aT, s int32
	var bH int64
	_, _, _, _ = a0, bg, br, bG
	aU = m.G0
	b = aU - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	I = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	bH = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto i
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto j
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+104387, b+32)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aT = m.G1
	Fn6406(m, aT+75157, 1974, aT+1553)
	a = m.M
	s = 0
e:
	m.G0 = b + 112
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y + 21106
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, y+104387, b+64)
	a = m.M
	goto c
z:
	r = k + 2
	goto b
A:
	r = k + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
B:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	v = m.Env.PyObject_VectorcallMethod(m, a9, b+88, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if v != 0 {
		goto D
	}
	f = e
	g = 1975
a:
	aI = m.G1
	Fn6406(m, aI+75157, g, aI+1553)
	a = m.M
	q = f
	n = 0
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		s = n
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		s = n
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = n
	goto e
n:
	P = (2 - l2) & 3
	if P == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 104 + l2<<2
	Q = P
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		r = F
		goto b
	}
	R = F + 1
	S = Q + -1
	if S != 0 {
		F = R
		G = G + 4
		Q = S
		goto F
	}
	H = R
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = H
	l = b + 104 + H<<2
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		r = k
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto H
	}
	r = k + 1
	goto b
w:
	a1 = m.G1
	a2 = Fn6510(m, l3, J, b+88, b+104, l2, t, a1+77019)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto f
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	aW = m.G1
	aX = Fn6510(m, l3, J, b+88, b+104, l2, t, aW+77019)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto j
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto A
	}
	T = k + 4
	if T != 2 {
		k = T
		l = l + 16
		goto G
	}
	goto f
D:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+88, int32(-2147483646), int32(0))
	a = m.M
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
	if d == 0 {
		f = e
		g = 1977
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if ag == 0 {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah != 0 {
		goto O
	}
N:
	bc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = m.G1
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, bd+52717, b)
	a = m.M
	f = d
	g = 1979
	goto a
O:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[126])))
	h = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	if h == 0 {
		f = d
		g = 1979
		goto a
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[127])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aj == 0 {
		goto P
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, h)
	a = m.M
	ak = bl
Q:
	if 0 <= ak {
		goto R
	}
	o = 1979
	p = h
r:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		f = d
		g = o
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		f = d
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = d
	g = o
	goto a
P:
	bm = m.Env.PyObject_SetAttr(m, c, ai, h)
	a = m.M
	ak = bm
	goto Q
R:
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
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	if ao == 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap != 0 {
		goto T
	}
S:
	bn = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = m.G1
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, bo+52717, b+16)
	a = m.M
U:
	f = d
	g = 1980
	goto a
T:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[128])))
	i = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	if i == 0 {
		goto U
	}
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[129])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ar == 0 {
		goto V
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, i)
	a = m.M
	as = bw
W:
	if 0 <= as {
		goto X
	}
	o = 1980
	p = i
	goto r
V:
	bx = m.Env.PyObject_SetAttr(m, c, aq, i)
	a = m.M
	as = bx
	goto W
X:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bz, b+88, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if j == 0 {
		f = d
		g = 1981
		goto a
	}
	bA = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[131])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if az == 0 {
		goto Z
	}
	bC = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, j)
	a = m.M
	aA = bC
aa:
	if 0 <= aA {
		goto ab
	}
	o = 1981
	p = j
	goto r
Z:
	bD = m.Env.PyObject_SetAttr(m, c, ay, j)
	a = m.M
	aA = bD
	goto aa
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = d
		n = aD
		goto l
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = d
	n = aF
	goto l
}
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, ba, b, V, u, W, E, X, F, Y, G, Z, bb, bc, H, aa int32
	var I, ab, J, ac, v, bd, be, bf, bg, bh, ad, ae, K, L, bi, N int32
	var O, k, l, bj, bk, bl, bm, af, ag, e, bn, bo, P, bp, p, ah int32
	var ai, bq, br, bs, aj, f, bt, ak, bu, al, bv, bw, c, am, an, ao int32
	var bx, by, Q, R, ap, aq, ar, as, at, q, n, au, g, av, aw, ax int32
	var ay, bz, bA, S, T, az, aA, aB, aC, h, aD, d, aE, aF, bB, i int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, j, o, aS, aT int32
	var w, aU, aV, aW, r, x, aX, aY, y, aZ, a0, z, a1, a2, s, A int32
	var bC, bD, bE, B, a3, a4, C, a5, a6, D, a7, a8, a9, t int32
	var bF, bG int64
	_, _ = bf, bE
	U = 0
	ba = m.G0
	b = ba - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == U {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21106
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+104387, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a9 = m.G1
	Fn6406(m, a9+89634, 3308, a9+1553)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+104387, b+32)
	a = m.M
	goto c
D:
	s = l + 2
	goto b
E:
	s = l + 3
	goto b
F:
	s = l2 + L
	goto b
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[119])))
	P = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[134])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if p == 0 {
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		f = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
	f = p
q:
	bt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[135])))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if al == 0 {
		goto H
	}
	bv = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, ak)
	a = m.M
	c = bv
I:
	if c != 0 {
		goto J
	}
	j = f
	o = 0
g:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto r
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if o == 0 {
		goto a
	}
	w = o
K:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a:
	aW = m.G1
	Fn6406(m, aW+89634, 3313, aW+1553)
	a = m.M
	r = 0
L:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		t = r
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		t = r
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = r
	goto e
s:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		O = l2
		goto M
	}
	K = b + 80 + l2<<2
	L = 0
N:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		goto F
	}
	N = L + 1
	if ae^N != 3 {
		K = K + 4
		L = N
		goto N
	}
	O = l2 + N
M:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + O<<2
	l = O
O:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		s = l
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto P
	}
	s = l + 1
	goto b
A:
	bg = m.G1
	bh = Fn6510(m, l3, W, b+64, b+80, l2, u, bg+91764)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto s
n:
	if l2 != 3 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	bb = m.G1
	bc = Fn6510(m, l3, W, b+64, b+80, l2, u, bb+91764)
	a = m.M
	if bc < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
P:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	af = l + 4
	if af != 3 {
		k = k + 16
		l = af
		goto O
	}
	goto f
G:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto W
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ai, br)
	a = m.M
	if bs == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aj = Fn6409(m, P)
	a = m.M
	if aj == 0 {
		goto a
	}
	f = aj
	goto q
H:
	bw = m.Env.PyObject_GetAttr(m, f, ak)
	a = m.M
	c = bw
	goto I
J:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
X:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G22
	if bx == by {
		goto Y
	}
	at = b + 68
	q = e
	n = 0
	au = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	g = Fn6392(m, q, at, au)
	a = m.M
	if n == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if g == 0 {
		w = c
		goto K
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G22
	if bz == bA {
		goto aa
	}
	h = c
	aD = b + 68
	d = 0
	aE = -2147483648
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	i = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[137])))
	if i == 0 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ad:
	aH = m.Env.PyObject_Vectorcall(m, h, aD, aE, i)
	a = m.M
	if d == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if aH == 0 {
		goto a
	}
	r = aH
	goto L
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
af:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	at = b + 64
	q = Q
	n = R
	au = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	h = S
	aD = b + 64
	d = T
	aE = 1
	goto ab
ac:
	if d == 0 {
		j = g
		o = h
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		j = g
		o = h
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		j = g
		o = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = g
	o = h
	goto g
}
func Fn7485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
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
		goto q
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn7346(m, al+80036, 265, al+1454)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 80114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+104387, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[140])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetAttr(m, c, i, h)
	a = m.M
	if aD == -1 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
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
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn7464(m, l3, G, b+64, z, b+80, l2, l, as+80114, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn7464(m, l3, G, b+64, v, b+80, l2, l, an+80114, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn7317(m, c)
	a = m.M
	Y = m.G1
	Fn7346(m, Y+80036, 266, Y+1454)
	a = m.M
	g = 0
	goto n
}
func Fn7514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a7, b, a8, H, I, P, J, a9, ba, l, z, bb, bc, bd, A int32
	var Q, j, R, be, K, bf, r, S, B, bg, bh, bi, T, U, V, bj int32
	var bk, bl, W, X, h, bm, Y, bn, Z, bo, bp, i, aa, ab, ac, bq int32
	var br, L, N, ad, ae, af, ag, s, p, ah, ai, aj, c, ak, al, am int32
	var an, bs, bt, bu, bv, ao, ap, n, aq, bw, bx, by, ar, as, at, bz int32
	var au, bA, av, bB, bC, o, e, aw, ax, ay, az, k, bD, bE, bF, aA int32
	var aB, q, aC, aD, t, aE, aF, bG, bH, g, aG, aH, aI, aJ, aK, aL int32
	var aM, bI, bJ, aN, bK, bL, bM, bN, C, D, aO, aP, u, E, aQ, aR int32
	var aS, aT, aU, aV, v, F, w, x, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var f, a4, d, G, a5, a6, y int32
	var bO int64
	_, _, _ = bd, bi, bN
	O = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	a8 = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	if l3 == O {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 11477
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 104795
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, B+104387, b+16)
	a = m.M
c:
	X = m.G1
	Fn7346(m, X+11453, 468, X+1454)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		y = d
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		y = d
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		y = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = d
	goto d
a:
	a4 = m.G1
	Fn7346(m, a4+11453, f, a4+1454)
	a = m.M
	d = 0
	goto b
e:
	bm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[144])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if Z == 0 {
		goto F
	}
	bo = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	i = bo
G:
	if i != 0 {
		goto H
	}
	aa = 0
	v = aa
	F = h
	w = aa
	x = 491
I:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if v == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	if w == 0 {
		f = x
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		f = x
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		f = x
		goto a
	}
	a2 = w
	a3 = x
J:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	f = a3
	goto a
K:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto l
	}
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, V, bk)
	a = m.M
	if bl != 0 {
		goto L
	}
	f = 491
	goto a
M:
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
g:
	R = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[142])))
	K = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[143])))
	bf = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, be, K, bf)
	a = m.M
	if r == 0 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		h = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
	h = r
	goto e
i:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	j = A
	goto g
j:
	J = 0
	a9 = m.G1
	ba = Fn7464(m, l3, l1+l2<<2, b+72, J, b+68, l2, H, a9+11477, J)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba < J {
		goto M
	}
	if l2 != 0 {
		j = l
		goto g
	}
	if l != 0 {
		j = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 11477
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 104795
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, z+104387, b+48)
	a = m.M
	goto c
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto j
l:
	W = Fn7352(m, K)
	a = m.M
	if W != 0 {
		h = W
		goto e
	}
	f = 491
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
F:
	bp = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	i = bp
	goto G
H:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = m.G22
	if bq == br {
		goto P
	}
	s = i
	p = 0
	ah = b + 76
	ai = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	aj = 0
	c = Fn7343(m, s, ah, ai, aj)
	a = m.M
	if p == aj {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if c != 0 {
		goto R
	}
	f = 491
	goto a
P:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	s = L
	p = N
	ah = b + 72
	ai = 2
	goto Q
R:
	bs = m.G12
	if c == bs {
		goto p
	}
	bt = m.G11
	if c == bt {
		goto p
	}
	bu = m.G5
	if c != bu {
		goto U
	}
p:
	bv = m.G12
	ap = base.B2i32(c == bv)
V:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == 0 {
		goto W
	}
	if 1073741823 < n {
		goto q
	}
	aq = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[145])))
	by = m.Env.PyObject_HasAttrWithError(m, j, bx)
	a = m.M
	switch by + 1 {
	case 0:
		f = 492
		goto a
	case 1:
		goto X
	default:
	}
	ar = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		d = ar
		goto b
	}
	at = m.G11
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	d = at
	goto b
r:
	v = e
	F = e
	w = aU
	x = aV
	goto I
s:
	aU = 0
	aV = aT
	goto r
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	aS = 493
	if e == 0 {
		f = aS
		goto a
	}
	aT = aS
	goto s
v:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	if u == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		d = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
	goto b
w:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		f = D
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP == 0 {
		a2 = C
		a3 = D
		goto J
	}
	f = D
	goto a
U:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto V
	}
	C = c
	D = 491
	goto w
X:
	bz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[146])))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if av == 0 {
		goto Y
	}
	bB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	o = bB
Z:
	if o != 0 {
		goto aa
	}
	f = 493
	goto a
W:
	if 1073741823 < n {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
Y:
	bC = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	o = bC
	goto Z
aa:
	e = m.Env.PySet_New(m, o)
	a = m.M
	if e == 0 {
		E = o
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
ab:
	az = 493
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		aT = az
		goto s
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[147])))
	bF = m.Env.PyObject_GetOptionalAttr(m, j, bE, b+72)
	a = m.M
	if bF != 0 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
ad:
	q = k
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	t = m.Env.PySet_New(m, q)
	a = m.M
	if t == 0 {
		aU = q
		aV = az
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bH, b+72, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if g != 0 {
		goto af
	}
	f = 493
	goto a
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		E = k
		goto t
	}
	q = aB
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = m.G46
	if aM == bI {
		goto v
	}
	bJ = m.G5
	if g == bJ {
		goto v
	}
	aN = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 40170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, aN+21069, b)
	a = m.M
	C = g
	D = 493
	goto w
}
func Fn7766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, U, bb, t, V, F, W, G, X, H, bc, bd, I, Y, J int32
	var Z, u, be, bf, bg, K, bh, bi, aa, L, N, ab, bj, ac, ad, O int32
	var k, l, bk, bl, bm, bn, ae, bo, P, af, ag, ah, bp, ai, aj, Q int32
	var ak, al, R, am, an, ao, ap, bq, i, aq, br, ar, bs, n, as, at int32
	var bt, bu, bv, bw, bx, au, av, v, S, by, bz, bA, aw, ax, bB, bC int32
	var j, ay, az, w, bD, bE, g, x, aA, bF, bG, bH, f, aB, bI, bJ int32
	var bK, e, aC, aD, bL, bM, aE, bN, bO, aF, aG, aH, aI, aJ, o, y int32
	var aK, aL, aM, aN, bP, bQ, p, aO, aP, z, aQ, aR, aS, aT, T, aU int32
	var aV, c, d, aW, aX, aY, q, aZ, a0, h, A, a1, a2, B, a3, a4 int32
	var r, C, bR, bS, bT, D, a5, a6, E, a7, a8, a9, s int32
	var bU int64
	_, _, _, _ = bg, bs, bx, bT
	ba = m.G0
	b = ba - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bU = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	V = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 16574
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 21106
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+104387, b+16)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a9 = m.G1
	Fn7649(m, a9+16502, 252, a9+1729)
	a = m.M
	s = 0
f:
	m.G0 = b + 112
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 16574
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 21106
	bR = m.G13
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, C+104387, b+48)
	a = m.M
	goto d
y:
	r = k + 2
	goto c
z:
	r = k + 3
	goto c
g:
	bo = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo != P {
		goto A
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		s = h
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		s = h
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		s = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = h
	goto f
m:
	aa = (2 - l2) & 3
	if aa == 0 {
		O = l2
		goto B
	}
	L = l2
	N = b + 80 + l2<<2
	ab = aa
C:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if bj == 0 {
		r = L
		goto c
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		L = ac
		N = N + 4
		ab = ad
		goto C
	}
	O = ac
B:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = O
	l = b + 80 + O<<2
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk == 0 {
		r = k
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bl != 0 {
		goto E
	}
	r = k + 1
	goto c
v:
	K = 0
	bh = m.G1
	bi = Fn7715(m, l3, V, b+96, K, b+80, l2, t, bh+16574, K)
	a = m.M
	if bi < K {
		goto d
	}
	goto m
k:
	if l2 != 2 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	bc = m.G1
	bd = Fn7715(m, l3, V, b+96, H, b+80, l2, t, bc+16574, H)
	a = m.M
	if bd < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto l
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bm == 0 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bn == 0 {
		goto z
	}
	ae = k + 4
	if ae != 2 {
		k = ae
		l = l + 16
		goto D
	}
	goto g
A:
	bp = m.Env.PyObject_Size(m, P)
	a = m.M
	switch bp + 1 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	al = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[151])))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		i = R
		goto n
	}
	an = am
	ao = al + 864584
	ap = R
L:
	*(*int32)(unsafe.Add(a, uint32(ap))) = an + 1
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	i = bq
n:
	aq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[152])))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[153])))
	bs = m.Env.PyObject_GetOptionalAttr(m, br, ar, b+96)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n != 0 {
		goto M
	}
	as = 0
	at = 258
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		c = as
		d = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	bu = m.G1
	bv = m.G14
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+56908, b)
	a = m.M
	c = as
	d = at
a:
	aW = m.G1
	Fn7649(m, aW+16502, d, aW+1729)
	a = m.M
	if i == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	q = 0
	if c == q {
		h = q
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		h = q
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		h = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = q
	goto b
K:
	aj = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[154])))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= ak {
		i = Q
		goto n
	}
	an = ak
	ao = aj + 863884
	ap = Q
	goto L
J:
	ai = m.G1
	Fn7649(m, ai+16502, 257, ai+1729)
	a = m.M
	h = 0
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	au = b + 100
	av = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[155])))
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[156])))
	if S != by {
		goto N
	}
	aw = 24
O:
	ax = *(*int32)(unsafe.Add(a, uint32(v+aw)))
	if ax == 0 {
		goto o
	}
	bB = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, au, -2147483646, 0)
	a = m.M
	j = bB
P:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	w = 258
	if j != 0 {
		goto Q
	}
	c = 0
	d = w
	goto a
o:
	bC = m.Env.PyObject_VectorcallDict(m, v, au, int32(-2147483646), int32(0))
	a = m.M
	j = bC
	goto P
N:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if bz&8 == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	aw = bA
	goto O
Q:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[157])))
	g = m.Env.PyUnicode_Join(m, bE, j)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		goto R
	}
	if 1073741823 < x {
		goto q
	}
	aA = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bF = m.G5
	if i != bF {
		f = i
		goto S
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[158])))
	f = bH
S:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
T:
	bI = m.G5
	if g != bI {
		e = g
		goto U
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[158])))
	e = bK
U:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
V:
	aD = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = 25
	aH = 31
	aI = 2
	aJ = 7
	o = Fn7729(m, b+96, 4, bN+bO+30, aF<<(uint(aG)%32)>>(uint(aH)%32)+int32(uint32(aF)>>(uint(aI)%32))&aJ|(aE<<(uint(aG)%32)>>(uint(aH)%32)+int32(uint32(aE)>>(uint(aI)%32))&aJ))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto W
	}
	if 1073741823 < y {
		goto r
	}
	aK = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	p = Fn7646(m, bQ, b+92, -2147483647, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	z = 259
	if p == 0 {
		c = g
		d = z
		goto a
	}
	Fn7730(m, p, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		c = g
		d = z
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		c = g
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = g
	d = z
	goto a
W:
	if 1073741823 < y {
		goto u
	}
	aT = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	T = 259
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		c = g
		d = T
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		c = g
		d = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = g
	d = T
	goto a
R:
	if !(x <= 1073741823) {
		c = 0
		d = w
		goto a
	}
	aS = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		c = 0
		d = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = 0
	d = w
	goto a
}
func Fn9094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, j, a9, E, k, ba, bb, e, bc, W, bd, X, F, Y, be int32
	var l, Z, G, aa, bf, n, ab, H, ac, bg, ad, bh, ae, I, af, bi int32
	var ag, bj, ah, J, ai, bk, aj, bl, ak, bm, al, bn, bo, bp, o, am int32
	var bq, p, an, br, q, bs, ao, bt, bu, bv, ap, bw, aq, K, r, bx int32
	var by, bz, ar, as, s, at, au, t, av, aw, u, ax, ay, v, az, aA int32
	var w, aB, aC, aD, L, N, O, P, Q, R, c, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, aE, aF, aG int32
	var aH, bS, S, bT, h, aI, aJ, bU, bV, bW, aK, f, g, aL, bX, aM int32
	var bY, bZ, T, b0, b1, aN, b2, aO, b3, b4, b5, b6, U, aP, aQ, aR int32
	var aS, aT, x, aU, aV, d, y, aW, aX, z, aY, aZ, A, a0, a1, B int32
	var a2, a3, C, a4, a5, D, a6, a7, i int32
	var V, b7, b8, b9 int64
	_ = bz
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	j = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	b7 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	if l3 == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E <= -1 {
		goto a
	}
	if E == 0 {
		goto q
	}
	if l2 != 0 {
		goto r
	}
	k = 0
	ba = m.G1
	bb = Fn9038(m, l3, l1+l2<<2, b+32, k, b+64, k, E, ba+39880, k)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb < k {
		goto x
	}
	if e != 0 {
		F = e
		goto y
	}
	bc = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < W {
		goto z
	}
	bd = m.G12
	*(*int32)(unsafe.Add(a, uint32(bd))) = W + 1
z:
	X = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	F = X
y:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		G = Y
		goto A
	}
	be = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[165])))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	G = l
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa != 0 {
		H = aa
		goto C
	}
	bf = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[166])))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	H = n
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		I = ac
		goto E
	}
	bg = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto F
	}
	bh = m.G12
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
F:
	ae = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	I = ae
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af != 0 {
		J = af
		goto G
	}
	bi = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto H
	}
	bj = m.G12
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
H:
	ah = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	J = ah
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai != 0 {
		L = F
		N = H
		O = G
		P = I
		Q = J
		R = ai
		goto s
	}
	bk = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < aj {
		goto I
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = aj + 1
I:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	L = F
	N = H
	O = G
	P = I
	Q = J
	R = ak
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[167])))
	bC = m.Env.PyDict_SetItem(m, c, bB, L)
	a = m.M
	if bC < 0 {
		goto c
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[168])))
	bF = m.Env.PyDict_SetItem(m, c, bE, O)
	a = m.M
	if bF < 0 {
		goto c
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[169])))
	bI = m.Env.PyDict_SetItem(m, c, bH, N)
	a = m.M
	if bI < 0 {
		goto c
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[170])))
	bL = m.Env.PyDict_SetItem(m, c, bK, P)
	a = m.M
	if bL < 0 {
		goto c
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[171])))
	bO = m.Env.PyDict_SetItem(m, c, bN, Q)
	a = m.M
	if bO < 0 {
		goto c
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[172])))
	bR = m.Env.PyDict_SetItem(m, c, bQ, R)
	a = m.M
	if 0 <= bR {
		goto J
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	aG = m.G1
	Fn8910(m, aG+39859, 565, aG+1306)
	a = m.M
	d = 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		i = d
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		i = d
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = d
d:
	m.G0 = b + 96
	return i
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	aD = m.G1
	Fn8910(m, aD+39859, 554, aD+1306)
	a = m.M
	i = 0
	goto d
x:
	if e == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 39880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, r+104387, b)
	a = m.M
	goto a
q:
	if l2 != 0 {
		goto r
	}
	bm = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < al {
		goto K
	}
	bn = m.G12
	*(*int32)(unsafe.Add(a, uint32(bn))) = al + 1
K:
	bo = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[165])))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bq = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[166])))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	br = m.G12
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	if q < 1073741824 {
		goto N
	}
	bs = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
t:
	bu = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ap {
		goto O
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ap + 1
O:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	K = m.G12
	L = K
	N = p
	O = o
	P = K
	Q = K
	R = aq
	goto s
N:
	ao = m.G12
	*(*int32)(unsafe.Add(a, uint32(ao))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	if q == 1073741823 {
		goto t
	}
	bt = m.G12
	*(*int32)(unsafe.Add(a, uint32(bt))) = q + 2
	goto t
J:
	aH = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[173])))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[174])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if h == 0 {
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		f = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	f = h
u:
	g = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if g == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	aL = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX
	aM = b + 32 | 4
	bY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[176])))
	bZ = m.G8
	T = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if bY != T {
		goto R
	}
	aN = 24
S:
	b2 = m.G8
	aO = *(*int32)(unsafe.Add(a, uint32(b2+aN)))
	if aO == 0 {
		goto v
	}
	b3 = m.G8
	b4 = m.T0[aO].(func(*base.Module, int32, int32, int32, int32) int32)(m, b3, aM, -2147483645, 0)
	a = m.M
	U = b4
T:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if U == 0 {
		goto b
	}
	x = U
U:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		d = x
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		d = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	goto f
b:
	aT = m.G1
	Fn8910(m, aT+39859, 572, aT+1306)
	a = m.M
	x = 0
	goto U
P:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto V
	}
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aJ, bV)
	a = m.M
	if bW == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aK = Fn8913(m, S)
	a = m.M
	if aK == 0 {
		goto b
	}
	f = aK
	goto u
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
v:
	b5 = m.G8
	b6 = m.Env.PyObject_VectorcallDict(m, b5, aM, int32(-2147483645), int32(0))
	a = m.M
	U = b6
	goto T
R:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+85)))
	if b0&8 == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(T)+28))
	aN = b1
	goto S
}
