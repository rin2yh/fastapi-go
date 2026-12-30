//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p113"
	"unsafe"
)

func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a7, b, U, I, J, V, K, W, a8, a9, X, ba, Y, bb, Z int32
	var v, bc, L, bd, N, aa, O, ab, be, ac, bf, ad, w, bg, bh, bi int32
	var x, f, ae, g, y, bj, bk, c, af, bl, bm, h, ag, ah, ai, aj int32
	var bn, ak, bo, al, bp, bq, d, am, an, br, bs, j, ao, P, ap, aq int32
	var ar, Q, k, as, at, au, av, aw, bt, ax, bu, ay, bv, bw, e, az int32
	var bx, aA, by, aB, bz, bA, l, aC, aD, bB, bC, aE, aF, aG, aH, aI int32
	var aJ, n, t, o, p, aK, aL, aM, aN, q, r, R, S, aO, z, A int32
	var aP, aQ, i, s, aR, aS, B, aT, aU, C, aV, aW, D, aX, aY, aZ int32
	var E, bD, bE, bF, F, a0, a1, G, a2, a3, H, a4, a5, a6, u int32
	var bG, bH int64
	_, _ = bi, bF
	T = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	U = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	if l3 == T {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 61963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27635
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+124861, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	a6 = m.G1
	Fn435(m, a6+61943, 176, a6+2336)
	a = m.M
	u = 0
c:
	m.G0 = b + 96
	return u
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 61963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, E+124861, b+32)
	a = m.M
	goto e
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	y = 0
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[2])))
	c = Fn431(m, bk, y, y)
	a = m.M
	if c == y {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bm, b+80, int32(-2147483646), int32(0))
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
	if h != 0 {
		goto F
	}
	R = f
	S = 184
r:
	aO = m.G1
	Fn435(m, aO+61943, S, aO+2336)
	a = m.M
	z = 0
	A = R
G:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		i = z
		s = A
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		i = z
		s = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = z
	s = A
h:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		u = i
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		u = i
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		u = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = i
	goto c
m:
	if l2 != 2 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	be = m.G18
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto J
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
J:
	ad = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	x = ad
	goto d
n:
	a8 = m.G1
	a9 = Fn540(m, l3, l1+l2<<2, b+80, b+64, l2, I, a8+61963)
	a = m.M
	if a9 < 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		v = X
		goto K
	}
	ba = m.G18
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto L
	}
	bb = m.G18
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
L:
	Z = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	v = Z
K:
	if 1 < uint32(l2) {
		x = v
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bc == 0 {
		aZ = l2
		goto p
	}
	L = l2 + 1
	if L == 2 {
		x = v
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+64+L<<2)))
	if bd == 0 {
		aZ = L
		goto p
	}
	x = v
	goto d
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	goto n
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	goto o
a:
	R = q
	S = r
	goto r
k:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if p == 0 {
		q = n
		r = o
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		q = n
		r = o
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		q = n
		r = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = n
	r = o
	goto a
D:
	aJ = m.G1
	Fn435(m, aJ+61943, 182, aJ+2336)
	a = m.M
	i = y
	s = f
	goto h
F:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[4])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if al == 0 {
		goto O
	}
	bp = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	d = bp
P:
	am = 185
	if d == 0 {
		q = h
		r = am
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, bs, b+80, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto l
	}
	P = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aq = P
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap
R:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if j == 0 {
		q = h
		r = am
		goto a
	}
	Q = 0
	k = Fn556(m, j, 1, Q)
	a = m.M
	if k != 0 {
		goto S
	}
	n = h
	t = j
	o = 185
	p = Q
	goto k
O:
	bq = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	d = bq
	goto P
S:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
T:
	bt = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ay == 0 {
		goto U
	}
	bv = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	e = bv
V:
	az = 186
	if e != 0 {
		goto W
	}
	n = k
	t = g
	o = az
	p = Q
	goto k
U:
	bw = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	e = bw
	goto V
W:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aB == 0 {
		goto X
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	l = bz
Y:
	if l != 0 {
		goto Z
	}
	n = k
	t = g
	o = az
	p = e
	goto k
X:
	bA = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	l = bA
	goto Y
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aE = m.Env.PyObject_VectorcallMethod(m, bC, b+80, int32(-2147483644), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if aE != 0 {
		z = aE
		A = k
		goto G
	}
	R = k
	S = 186
	goto r
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, S, a5, B, C, T, D, U, a6, a7, V, a8, W, a9, X int32
	var E, ba, s, bb, bc, bd, t, Y, Z, u, aa, F, G, ab, be, ac int32
	var bf, ad, v, ae, bg, bh, H, bi, j, af, bj, g, bk, ag, ah, ai int32
	var bl, bm, bn, w, aj, ak, al, am, an, bo, bp, bq, I, br, k, J int32
	var ao, bs, bt, ap, bu, K, bv, l, aq, ar, bw, bx, by, as, e, bz int32
	var bA, L, N, at, au, av, aw, ax, n, h, ay, az, x, aA, aB, aC int32
	var aD, aE, aF, aG, bB, O, bC, o, aH, aI, bD, bE, bF, aJ, d, bG int32
	var aK, bH, aL, bI, bJ, f, y, aM, bK, bL, P, Q, aN, aO, aP, aQ int32
	var i, aR, p, aS, aT, aU, aV, aW, aX, R, aY, c, aZ, q, z, a0 int32
	var a1, A, a2, a3, r int32
	var bM int64
	_, _, _ = bd, bk, bn
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 61594
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ag = g + 6745
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto G
	}
	ah = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto I
	}
	ai = g + 27635
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, g+124861, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	al = m.G1
	Fn435(m, al+61553, 330, al+2336)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = q
	goto d
a:
	aZ = m.G1
	Fn435(m, aZ+61553, c, aZ+2336)
	a = m.M
	q = 0
	goto o
b:
	aG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[11])))
	bC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bB, O, bC)
	a = m.M
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	d = o
p:
	bG = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[12])))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aL == 0 {
		goto L
	}
	bI = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	f = bI
M:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < y {
		goto q
	}
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G12
	if bK == bL {
		goto O
	}
	i = 0
	aR = b + 68
	p = f
	aS = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aT = Fn445(m, p, aR, aS)
	a = m.M
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aT != 0 {
		q = aT
		goto o
	}
	c = 350
	goto a
j:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	e = l
s:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G12
	if bz == bA {
		goto R
	}
	ax = b + 68
	n = e
	h = 0
	ay = -2147483648
S:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn445(m, n, ax, ay)
	a = m.M
	if h == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if x != 0 {
		goto T
	}
	c = 349
	goto a
u:
	if 1073741823 < J {
		goto v
	}
	ao = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = m.G5
	if k == bs {
		goto j
	}
	goto b
U:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq != 0 {
		goto V
	}
	c = 348
	goto a
W:
	am = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	k = j
	J = am
	goto u
e:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if j == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af < 1073741824 {
		goto W
	}
	bj = m.G5
	if j == bj {
		goto j
	}
	goto b
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto x
	case 1:
		goto X
	default:
		goto D
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	a6 = m.G1
	a7 = Fn540(m, l3, l1+l2<<2, b+64, b+56, l2, B, a6+61594)
	a = m.M
	if a7 < 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		E = V
		goto Y
	}
	a8 = m.G18
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto Z
	}
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
Z:
	X = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	E = X
Y:
	if l2 != 0 {
		v = E
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba != 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 61594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125320
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+124861, b+32)
	a = m.M
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if F != 0 {
		v = F
		goto e
	}
	be = m.G18
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto ad
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
ad:
	ad = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	v = ad
	goto e
X:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	F = u
	goto x
E:
	ag = g + 7219
	goto F
G:
	ah = 1
	goto H
I:
	ai = g + 125320
	goto J
w:
	I = Fn452(m, H)
	a = m.M
	if I != 0 {
		goto af
	}
	c = 348
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	k = I
	J = br
	goto u
v:
	bt = m.G5
	if k != bt {
		goto b
	}
	goto j
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ar, bx)
	a = m.M
	if by != 0 {
		goto ag
	}
	c = 349
	goto a
y:
	as = Fn452(m, K)
	a = m.M
	if as != 0 {
		e = as
		goto s
	}
	c = 349
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ax = b + 64
	n = L
	h = N
	ay = 1
	goto S
T:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
K:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto A
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aI, bE)
	a = m.M
	if bF != 0 {
		goto aj
	}
	c = 350
	goto a
A:
	aJ = Fn452(m, O)
	a = m.M
	if aJ != 0 {
		d = aJ
		goto p
	}
	c = 350
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
L:
	bJ = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	f = bJ
	goto M
N:
	R = 350
	if 1073741823 < y {
		c = R
		goto a
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = R
	goto a
O:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
al:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	i = Q
	aR = b + 64
	p = P
	aS = 3
	goto P
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, S, a5, B, C, T, D, U, a6, a7, V, a8, W, a9, X int32
	var E, ba, s, bb, bc, bd, t, Y, Z, u, aa, F, G, ab, be, ac int32
	var bf, ad, v, ae, bg, bh, H, bi, j, af, bj, g, bk, ag, ah, ai int32
	var bl, bm, bn, w, aj, ak, al, am, an, bo, bp, bq, I, br, k, J int32
	var ao, bs, bt, ap, bu, K, bv, l, aq, ar, bw, bx, by, as, e, bz int32
	var bA, L, N, at, au, av, aw, ax, n, h, ay, az, x, aA, aB, aC int32
	var aD, aE, aF, aG, bB, O, bC, o, aH, aI, bD, bE, bF, aJ, d, bG int32
	var aK, bH, aL, bI, bJ, f, y, aM, bK, bL, P, Q, aN, aO, aP, aQ int32
	var i, aR, p, aS, aT, aU, aV, aW, aX, R, aY, c, aZ, q, z, a0 int32
	var a1, A, a2, a3, r int32
	var bM int64
	_, _, _ = bd, bk, bn
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 19660
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ag = g + 6745
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto G
	}
	ah = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto I
	}
	ai = g + 27635
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, g+124861, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	al = m.G1
	Fn435(m, al+19609, 363, al+2336)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = q
	goto d
a:
	aZ = m.G1
	Fn435(m, aZ+19609, c, aZ+2336)
	a = m.M
	q = 0
	goto o
b:
	aG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[11])))
	bC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bB, O, bC)
	a = m.M
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	d = o
p:
	bG = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[16])))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aL == 0 {
		goto L
	}
	bI = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	f = bI
M:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < y {
		goto q
	}
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G12
	if bK == bL {
		goto O
	}
	i = 0
	aR = b + 68
	p = f
	aS = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aT = Fn445(m, p, aR, aS)
	a = m.M
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aT != 0 {
		q = aT
		goto o
	}
	c = 378
	goto a
j:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	e = l
s:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G12
	if bz == bA {
		goto R
	}
	ax = b + 68
	n = e
	h = 0
	ay = -2147483648
S:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn445(m, n, ax, ay)
	a = m.M
	if h == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if x != 0 {
		goto T
	}
	c = 377
	goto a
u:
	if 1073741823 < J {
		goto v
	}
	ao = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = m.G5
	if k == bs {
		goto j
	}
	goto b
U:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq != 0 {
		goto V
	}
	c = 376
	goto a
W:
	am = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	k = j
	J = am
	goto u
e:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if j == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af < 1073741824 {
		goto W
	}
	bj = m.G5
	if j == bj {
		goto j
	}
	goto b
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto x
	case 1:
		goto X
	default:
		goto D
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	a6 = m.G1
	a7 = Fn540(m, l3, l1+l2<<2, b+64, b+56, l2, B, a6+19660)
	a = m.M
	if a7 < 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		E = V
		goto Y
	}
	a8 = m.G18
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto Z
	}
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
Z:
	X = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	E = X
Y:
	if l2 != 0 {
		v = E
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba != 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 19660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125320
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+124861, b+32)
	a = m.M
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if F != 0 {
		v = F
		goto e
	}
	be = m.G18
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto ad
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
ad:
	ad = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	v = ad
	goto e
X:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	F = u
	goto x
E:
	ag = g + 7219
	goto F
G:
	ah = 1
	goto H
I:
	ai = g + 125320
	goto J
w:
	I = Fn452(m, H)
	a = m.M
	if I != 0 {
		goto af
	}
	c = 376
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	k = I
	J = br
	goto u
v:
	bt = m.G5
	if k != bt {
		goto b
	}
	goto j
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ar, bx)
	a = m.M
	if by != 0 {
		goto ag
	}
	c = 377
	goto a
y:
	as = Fn452(m, K)
	a = m.M
	if as != 0 {
		e = as
		goto s
	}
	c = 377
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ax = b + 64
	n = L
	h = N
	ay = 1
	goto S
T:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
K:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto A
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aI, bE)
	a = m.M
	if bF != 0 {
		goto aj
	}
	c = 378
	goto a
A:
	aJ = Fn452(m, O)
	a = m.M
	if aJ != 0 {
		d = aJ
		goto p
	}
	c = 378
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
L:
	bJ = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	f = bJ
	goto M
N:
	R = 378
	if 1073741823 < y {
		c = R
		goto a
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = R
	goto a
O:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
al:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	i = Q
	aR = b + 64
	p = P
	aS = 3
	goto P
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, S, a5, B, C, T, D, U, a6, a7, V, a8, W, a9, X int32
	var E, ba, s, bb, bc, bd, t, Y, Z, u, aa, F, G, ab, be, ac int32
	var bf, ad, v, ae, bg, bh, H, bi, j, af, bj, g, bk, ag, ah, ai int32
	var bl, bm, bn, w, aj, ak, al, am, an, bo, bp, bq, I, br, k, J int32
	var ao, bs, bt, ap, bu, K, bv, l, aq, ar, bw, bx, by, as, e, bz int32
	var bA, L, N, at, au, av, aw, ax, n, h, ay, az, x, aA, aB, aC int32
	var aD, aE, aF, aG, bB, O, bC, o, aH, aI, bD, bE, bF, aJ, d, bG int32
	var aK, bH, aL, bI, bJ, f, y, aM, bK, bL, P, Q, aN, aO, aP, aQ int32
	var i, aR, p, aS, aT, aU, aV, aW, aX, R, aY, c, aZ, q, z, a0 int32
	var a1, A, a2, a3, r int32
	var bM int64
	_, _, _ = bd, bk, bn
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 49132
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ag = g + 6745
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto G
	}
	ah = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto I
	}
	ai = g + 27635
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, g+124861, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	al = m.G1
	Fn435(m, al+49086, 380, al+2336)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = q
	goto d
a:
	aZ = m.G1
	Fn435(m, aZ+49086, c, aZ+2336)
	a = m.M
	q = 0
	goto o
b:
	aG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[11])))
	bC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bB, O, bC)
	a = m.M
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	d = o
p:
	bG = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[17])))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aL == 0 {
		goto L
	}
	bI = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	f = bI
M:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < y {
		goto q
	}
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G12
	if bK == bL {
		goto O
	}
	i = 0
	aR = b + 68
	p = f
	aS = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aT = Fn445(m, p, aR, aS)
	a = m.M
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aT != 0 {
		q = aT
		goto o
	}
	c = 394
	goto a
j:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	e = l
s:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G12
	if bz == bA {
		goto R
	}
	ax = b + 68
	n = e
	h = 0
	ay = -2147483648
S:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn445(m, n, ax, ay)
	a = m.M
	if h == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if x != 0 {
		goto T
	}
	c = 393
	goto a
u:
	if 1073741823 < J {
		goto v
	}
	ao = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = m.G5
	if k == bs {
		goto j
	}
	goto b
U:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq != 0 {
		goto V
	}
	c = 392
	goto a
W:
	am = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	k = j
	J = am
	goto u
e:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if j == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af < 1073741824 {
		goto W
	}
	bj = m.G5
	if j == bj {
		goto j
	}
	goto b
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto x
	case 1:
		goto X
	default:
		goto D
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	a6 = m.G1
	a7 = Fn540(m, l3, l1+l2<<2, b+64, b+56, l2, B, a6+49132)
	a = m.M
	if a7 < 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		E = V
		goto Y
	}
	a8 = m.G18
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto Z
	}
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
Z:
	X = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	E = X
Y:
	if l2 != 0 {
		v = E
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba != 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 49132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125320
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+124861, b+32)
	a = m.M
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if F != 0 {
		v = F
		goto e
	}
	be = m.G18
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto ad
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
ad:
	ad = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	v = ad
	goto e
X:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	F = u
	goto x
E:
	ag = g + 7219
	goto F
G:
	ah = 1
	goto H
I:
	ai = g + 125320
	goto J
w:
	I = Fn452(m, H)
	a = m.M
	if I != 0 {
		goto af
	}
	c = 392
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	k = I
	J = br
	goto u
v:
	bt = m.G5
	if k != bt {
		goto b
	}
	goto j
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ar, bx)
	a = m.M
	if by != 0 {
		goto ag
	}
	c = 393
	goto a
y:
	as = Fn452(m, K)
	a = m.M
	if as != 0 {
		e = as
		goto s
	}
	c = 393
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ax = b + 64
	n = L
	h = N
	ay = 1
	goto S
T:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
K:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto A
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aI, bE)
	a = m.M
	if bF != 0 {
		goto aj
	}
	c = 394
	goto a
A:
	aJ = Fn452(m, O)
	a = m.M
	if aJ != 0 {
		d = aJ
		goto p
	}
	c = 394
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
L:
	bJ = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	f = bJ
	goto M
N:
	R = 394
	if 1073741823 < y {
		c = R
		goto a
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = R
	goto a
O:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
al:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	i = Q
	aR = b + 64
	p = P
	aS = 3
	goto P
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, g, a3, v, w, L, x, N, y, O, z, P, A, Q, B int32
	var R, a4, a5, S, a6, T, a7, U, C, a8, a9, V, ba, bb, bc, bd int32
	var W, be, bf, bg, bh, X, bi, bj, bk, bl, Y, bm, bn, bo, h, bp int32
	var bq, br, i, Z, aa, c, D, ab, ac, E, ad, ae, af, F, ag, ah int32
	var ai, aj, G, ak, al, am, an, ao, j, ap, aq, H, ar, as, at, I int32
	var au, bs, av, bt, aw, J, bu, ax, bv, bw, bx, ay, by, bz, bA, az int32
	var bB, bC, bD, aA, bE, bF, d, bG, aB, bH, k, aC, aD, aE, aF, l int32
	var aG, aH, n, aI, aJ, o, aK, aL, bI, p, aM, bJ, aN, bK, bL, e int32
	var bM, aO, aP, aQ, bN, bO, bP, q, aR, aS, r, aT, aU, s, aV, aW int32
	var t, aX, aY, u, aZ, a0, a1, f int32
	var K, bQ, bR, bS int64
	_, _, _ = br, bM, bP
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	g = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	bQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto t
	case 6:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 94045
	bM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	aO = e + 6745
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto E
	}
	aP = 6
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto G
	}
	aQ = e + 27635
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, e+124861, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	a1 = m.G1
	Fn764(m, a1+88605, 125, a1+3943)
	a = m.M
	f = 0
b:
	m.G0 = b + 128
	return f
c:
	bG = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aB {
		goto I
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aB + 1
I:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	bI = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		f = bI
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = m.G5
	if 1073741823 < aM {
		f = bJ
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	bK = m.G5
	if aN != 0 {
		f = bK
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bL = m.G5
	f = bL
	goto b
n:
	c = 1
	switch l2 + -1 {
	case 0:
		aq = c
		H = 0
		ar = c
		as = c
		at = c
		goto v
	case 1:
		al = c
		am = c
		an = c
		ao = c
		goto w
	case 2:
		ah = c
		ai = c
		aj = c
		goto x
	case 3:
		ae = c
		af = c
		goto y
	case 4:
		ac = c
		goto z
	case 5:
		goto J
	default:
		goto B
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
o:
	a4 = m.G1
	a5 = Fn852(m, l3, l1+l2<<2, b+64, b+96, l2, v, a4+94045)
	a = m.M
	if a5 < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S != 0 {
		C = S
		goto K
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto L
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
L:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	C = U
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a8 != 0 {
		goto M
	}
	a9 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < V {
		goto N
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = V + 1
N:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		goto O
	}
	bd = m.G18
	W = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < W {
		goto P
	}
	be = m.G18
	*(*int32)(unsafe.Add(a, uint32(be))) = W + 1
P:
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
O:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bg != 0 {
		goto Q
	}
	bh = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < X {
		goto R
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = X + 1
R:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk != 0 {
		goto S
	}
	bl = m.G17
	Y = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Y {
		goto T
	}
	bm = m.G17
	*(*int32)(unsafe.Add(a, uint32(bm))) = Y + 1
T:
	bn = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
S:
	if l2 != 0 {
		d = C
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bo != 0 {
		d = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125320
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, h+124861, b+32)
	a = m.M
	goto d
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto o
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto q
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto r
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	goto s
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	goto t
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if H != 0 {
		J = H
		goto ab
	}
	bs = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto ac
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
ac:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	J = aw
ab:
	if as == 0 {
		goto ad
	}
	bu = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ax {
		goto ae
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ax + 1
ae:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
ad:
	if ar == 0 {
		goto af
	}
	bx = m.G18
	ay = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ay {
		goto ag
	}
	by = m.G18
	*(*int32)(unsafe.Add(a, uint32(by))) = ay + 1
ag:
	bz = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
af:
	if aq == 0 {
		goto ah
	}
	bA = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < az {
		goto ai
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = az + 1
ai:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
ah:
	if at == 0 {
		d = J
		goto c
	}
	bD = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aA {
		goto aj
	}
	bE = m.G17
	*(*int32)(unsafe.Add(a, uint32(bE))) = aA + 1
aj:
	bF = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	d = J
	goto c
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	aq = am
	H = j
	ar = an
	as = ao
	at = al
	goto v
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	al = ah
	am = ai
	an = aj
	ao = 0
	goto w
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	ah = ae
	ai = af
	aj = 0
	goto x
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	ae = ac
	af = 0
	goto y
J:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	ac = 0
	goto z
C:
	aO = e + 7219
	goto D
E:
	aP = 1
	goto F
G:
	aQ = e + 125320
	goto H
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto r
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 43091
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 6745
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+124861, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn1387(m, a5+43007, 379, a5+4222)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 43091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+124861, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn1434(m, ac, b+64, F, b+124, bb+43091)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn1435(m, l3, b+64, b+96, l2, j, be+43091, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 7219
	goto A
B:
	aU = 2
	goto C
}
func Fn1537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto r
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 41166
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 6745
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+124861, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn1491(m, a5+41078, 101, a5+4270)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 41166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+124861, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn1538(m, ac, b+64, F, b+124, bb+41166)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn1539(m, l3, b+64, b+96, l2, j, be+41166, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 7219
	goto A
B:
	aU = 2
	goto C
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto r
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44825
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 6745
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+124861, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn2093(m, a5+44759, 182, a5+4405)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 44825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+124861, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn2197(m, ac, b+64, F, b+124, bb+44825)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn2199(m, l3, b+64, b+96, l2, j, be+44825, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 7219
	goto A
B:
	aU = 2
	goto C
}
func Fn3612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, X, a8, s, Y, B, Z, C, aa, D, a9, ba, E, ab, F int32
	var ac, t, bb, bc, bd, G, be, bf, ad, H, I, ae, bg, af, ag, J int32
	var k, l, bh, bi, bj, bk, ah, p, f, ai, n, bl, K, h, bm, aj int32
	var L, ak, N, al, bn, u, c, d, am, bo, bp, i, an, ao, bq, ap int32
	var v, aq, ar, as, at, au, av, O, P, aw, br, j, g, bs, ax, bt int32
	var bu, bv, bw, bx, Q, ay, az, R, by, aA, S, aB, bz, bA, T, aC int32
	var o, aD, U, aE, aF, V, aG, aH, W, aI, aJ, aK, w, aL, aM, aN int32
	var aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, aX, bB, e, aY, aZ, a0 int32
	var a1, q, y, bC, bD, bE, z, a2, a3, A, a4, a5, a6, r int32
	var bF int64
	_, _ = bd, bE
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	bF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto r
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 87418
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a6 = m.G1
	Fn3457(m, a6+87361, 175, a6+4472)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 87418
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+124861, b+32)
	a = m.M
	goto c
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)+92))
	K = bl
F:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto G
	}
	bm = m.G5
	if h != bm {
		goto H
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aj != 0 {
		K = aj
		goto F
	}
	L = 0
	u = L
	c = L
	d = L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[33])))
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483645), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bq = m.G1
	if i == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if v == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		e = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		e = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
a:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p == 0 {
		r = e
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		r = e
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = e
	goto e
v:
	ad = (2 - l2) & 3
	if ad == 0 {
		J = l2
		goto L
	}
	H = l2
	I = b + 64 + l2<<2
	ae = ad
M:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		q = H
		goto b
	}
	af = H + 1
	ag = ae + -1
	if ag != 0 {
		H = af
		I = I + 4
		ae = ag
		goto M
	}
	J = af
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = J
	l = b + 64 + J<<2
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh == 0 {
		q = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bi != 0 {
		goto O
	}
	q = k + 1
	goto b
A:
	G = 0
	be = m.G1
	bf = Fn3584(m, l3, Y, b+72, G, b+64, l2, s, be+87418, G)
	a = m.M
	if bf < G {
		goto c
	}
	goto v
r:
	if l2 != 2 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto f
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = 0
	a9 = m.G1
	ba = Fn3584(m, l3, Y, b+72, D, b+64, l2, s, a9+87418, D)
	a = m.M
	if ba < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto s
O:
	bj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bj == 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bk == 0 {
		goto E
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto N
	}
	goto f
H:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
T:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
U:
	bn = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	u = h
	c = N
	d = bn
	goto I
K:
	if i != 0 {
		goto V
	}
	O = 177
W:
	if i != 0 {
		goto X
	}
	P = bq + 4472
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+88))
	br = m.G15
	if aw == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	if j == g {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	if ax&67108864 == 0 {
		goto Z
	}
	bt = Fn3474(m, j, g)
	a = m.M
	T = bt
w:
	if T == 0 {
		goto g
	}
l:
	aC = m.G1
	Fn3457(m, aC+87361, O, P)
	a = m.M
	Fn3458(m, n, b+92, b+88, b+84)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[34])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
aa:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = u
	if w == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if c == 0 {
		goto n
	}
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
	if d == 0 {
		e = o
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = o
	goto a
V:
	O = 0
	goto W
X:
	P = 0
	goto Y
g:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	if x == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bB = m.G1
	Fn3457(m, bB+87361, O, P)
	a = m.M
	e = 0
	goto a
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if -1 < bv {
		goto h
	}
	if -1 < ax {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bw&1073741824 == 0 {
		goto h
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bx&64 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Q == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ay < 1 {
		goto g
	}
	az = ay
	R = Q + 16
ac:
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if by == g {
		goto l
	}
	aA = az + -1
	if aA == 0 {
		goto g
	}
	az = aA
	R = R + 4
	goto ac
h:
	bA = m.Env.PyErr_GivenExceptionMatches(m, j, g)
	a = m.M
	T = bA
	goto w
ab:
	S = j
ad:
	if S == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aB != g {
		S = aB
		goto ad
	}
	goto l
ae:
	bz = m.G24
	T = base.B2i32(g == bz)
	goto w
}
func Fn3613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, X, a8, s, Y, B, Z, C, aa, D, a9, ba, E, ab, F int32
	var ac, t, bb, bc, bd, G, be, bf, ad, H, I, ae, bg, af, ag, J int32
	var k, l, bh, bi, bj, bk, ah, p, f, ai, n, bl, K, h, bm, aj int32
	var L, ak, N, al, bn, u, c, d, am, bo, bp, i, an, ao, bq, ap int32
	var v, aq, ar, as, at, au, av, O, P, aw, br, j, g, bs, ax, bt int32
	var bu, bv, bw, bx, Q, ay, az, R, by, aA, S, aB, bz, bA, T, aC int32
	var o, aD, U, aE, aF, V, aG, aH, W, aI, aJ, aK, w, aL, aM, aN int32
	var aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, aX, bB, e, aY, aZ, a0 int32
	var a1, q, y, bC, bD, bE, z, a2, a3, A, a4, a5, a6, r int32
	var bF int64
	_, _ = bd, bE
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	bF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto r
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 87320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a6 = m.G1
	Fn3457(m, a6+87262, 181, a6+4472)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 87320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+124861, b+32)
	a = m.M
	goto c
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)+92))
	K = bl
F:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto G
	}
	bm = m.G5
	if h != bm {
		goto H
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aj != 0 {
		K = aj
		goto F
	}
	L = 0
	u = L
	c = L
	d = L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[33])))
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483645), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bq = m.G1
	if i == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if v == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		e = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		e = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
a:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p == 0 {
		r = e
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		r = e
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = e
	goto e
v:
	ad = (2 - l2) & 3
	if ad == 0 {
		J = l2
		goto L
	}
	H = l2
	I = b + 64 + l2<<2
	ae = ad
M:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		q = H
		goto b
	}
	af = H + 1
	ag = ae + -1
	if ag != 0 {
		H = af
		I = I + 4
		ae = ag
		goto M
	}
	J = af
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = J
	l = b + 64 + J<<2
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh == 0 {
		q = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bi != 0 {
		goto O
	}
	q = k + 1
	goto b
A:
	G = 0
	be = m.G1
	bf = Fn3584(m, l3, Y, b+72, G, b+64, l2, s, be+87320, G)
	a = m.M
	if bf < G {
		goto c
	}
	goto v
r:
	if l2 != 2 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto f
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = 0
	a9 = m.G1
	ba = Fn3584(m, l3, Y, b+72, D, b+64, l2, s, a9+87320, D)
	a = m.M
	if ba < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto s
O:
	bj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bj == 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bk == 0 {
		goto E
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto N
	}
	goto f
H:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
T:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
U:
	bn = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	u = h
	c = N
	d = bn
	goto I
K:
	if i != 0 {
		goto V
	}
	O = 183
W:
	if i != 0 {
		goto X
	}
	P = bq + 4472
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+88))
	br = m.G15
	if aw == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	if j == g {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	if ax&67108864 == 0 {
		goto Z
	}
	bt = Fn3474(m, j, g)
	a = m.M
	T = bt
w:
	if T == 0 {
		goto g
	}
l:
	aC = m.G1
	Fn3457(m, aC+87262, O, P)
	a = m.M
	Fn3458(m, n, b+92, b+88, b+84)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[34])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
aa:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = u
	if w == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if c == 0 {
		goto n
	}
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
	if d == 0 {
		e = o
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = o
	goto a
V:
	O = 0
	goto W
X:
	P = 0
	goto Y
g:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	if x == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bB = m.G1
	Fn3457(m, bB+87262, O, P)
	a = m.M
	e = 0
	goto a
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if -1 < bv {
		goto h
	}
	if -1 < ax {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bw&1073741824 == 0 {
		goto h
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bx&64 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Q == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ay < 1 {
		goto g
	}
	az = ay
	R = Q + 16
ac:
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if by == g {
		goto l
	}
	aA = az + -1
	if aA == 0 {
		goto g
	}
	az = aA
	R = R + 4
	goto ac
h:
	bA = m.Env.PyErr_GivenExceptionMatches(m, j, g)
	a = m.M
	T = bA
	goto w
ab:
	S = j
ad:
	if S == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aB != g {
		S = aB
		goto ad
	}
	goto l
ae:
	bz = m.G24
	T = base.B2i32(g == bz)
	goto w
}
func Fn3717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 67813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+124861, b)
	a = m.M
d:
	br = m.G1
	Fn3457(m, br+67800, 914, br+4472)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[36])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[37])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[39])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G12
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn3468(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn3584(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+67813, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+124861, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G9
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G17
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G17
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G17
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G17
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn3476(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn3457(m, bo+67800, 919, bo+4472)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G24
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G24
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G24
	g = base.B2i32(j == b0)
	goto a
}
func Fn3718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 67785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+124861, b)
	a = m.M
d:
	br = m.G1
	Fn3457(m, br+67772, 923, br+4472)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[36])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[40])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[39])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G12
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn3468(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn3584(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+67785, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+124861, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G9
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G17
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G17
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G17
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G17
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn3476(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn3457(m, bo+67772, 928, bo+4472)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G24
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G24
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G24
	g = base.B2i32(j == b0)
	goto a
}
func Fn3719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 46968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+124861, b)
	a = m.M
d:
	br = m.G1
	Fn3457(m, br+46955, 932, br+4472)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[36])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[39])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G12
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn3468(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn3584(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+46968, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 46968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+124861, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G9
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G17
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G17
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G17
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G17
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn3476(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn3457(m, bo+46955, 937, bo+4472)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G24
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G24
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G24
	g = base.B2i32(j == b0)
	goto a
}
func Fn3720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 11506
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+124861, b)
	a = m.M
d:
	br = m.G1
	Fn3457(m, br+11493, 941, br+4472)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[36])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[42])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[39])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G12
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn3468(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn3584(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+11506, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 11506
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+124861, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G9
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G17
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G17
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G17
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G17
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn3476(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn3457(m, bo+11493, 946, bo+4472)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G24
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G24
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G24
	g = base.B2i32(j == b0)
	goto a
}
func Fn3768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, T, a9, r, U, B, V, C, W, D, ba, bb, E, X, F int32
	var Y, s, bc, bd, be, G, bf, bg, Z, H, I, aa, bh, ab, ac, J int32
	var i, j, bi, bj, bk, bl, ad, bm, ae, bn, af, K, bo, ag, bp, bq int32
	var c, ah, ai, L, br, aj, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, t, ak, al, bD, bE, g, N, am, an, ao, ap, bF, O, bG, k int32
	var aq, ar, bH, bI, bJ, as, f, P, bK, bL, l, bM, bN, Q, R, at int32
	var au, av, aw, n, ax, ay, bO, az, o, u, aA, aB, aC, aD, aE, aF int32
	var p, aG, aH, aI, aJ, aK, aL, aM, S, aN, aO, aP, aQ, aR, d, e int32
	var h, v, aS, aT, aU, aV, aW, aX, aY, w, aZ, a0, x, a1, a2, q int32
	var y, bP, bQ, bR, z, a3, a4, A, a5, a6, a7 int32
	var bS int64
	_, _ = be, bR
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bS = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 45956
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27635
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, s+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a7 = m.G1
	Fn3457(m, a7+45943, 1433, a7+4472)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 45956
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, y+124861, b+32)
	a = m.M
	goto c
C:
	q = i + 2
	goto b
D:
	q = i + 3
	goto b
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	bn = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[45])))
	K = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ag == ae {
		goto E
	}
	bp = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, K, af)
	a = m.M
	c = bp
F:
	ah = 1439
	ai = 0
	if c != 0 {
		goto G
	}
	d = ai
	e = 0
	h = ah
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aW = m.G1
	Fn3457(m, aW+45943, h, aW+4472)
	a = m.M
	if e == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		J = l2
		goto H
	}
	H = l2
	I = b + 80 + l2<<2
	aa = Z
I:
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if bh == 0 {
		q = H
		goto b
	}
	ab = H + 1
	ac = aa + -1
	if ac != 0 {
		H = ab
		I = I + 4
		aa = ac
		goto I
	}
	J = ab
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 80 + J<<2
J:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if bi == 0 {
		q = i
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bj != 0 {
		goto K
	}
	q = i + 1
	goto b
z:
	G = 0
	bf = m.G1
	bg = Fn3584(m, l3, U, b+64, G, b+80, l2, r, bf+45956, G)
	a = m.M
	if bg < G {
		goto c
	}
	goto o
m:
	if l2 != 2 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	ba = m.G1
	bb = Fn3584(m, l3, U, b+64, D, b+80, l2, r, ba+45956, D)
	a = m.M
	if bb < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
K:
	bk = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bk == 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bl == 0 {
		goto D
	}
	ad = i + 4
	if ad != 2 {
		i = ad
		j = j + 16
		goto J
	}
	goto f
E:
	bq = m.Env.PyObject_GetAttr(m, K, af)
	a = m.M
	c = bq
	goto F
G:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G27
	if L != br {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
R:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[46])))
	g = Fn3668(m, b+92, bE)
	a = m.M
	if g != 0 {
		goto S
	}
	d = ai
	e = 0
	h = ah
	goto a
q:
	d = 0
	e = g
	h = 1440
	goto a
r:
	d = 0
	e = aQ
	h = aR
	goto a
s:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aQ = aO
	aR = aP
	goto r
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ < 1073741824 {
		goto U
	}
	aK = m.G1
	Fn3457(m, aK+45943, 1439, aK+4472)
	a = m.M
	goto g
P:
	bs = m.G26
	if L != bs {
		goto V
	}
	bt = m.G26
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = bv
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t == 0 {
		goto T
	}
	goto R
V:
	bw = m.G10
	if L == bw {
		bx = m.G10
		by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
		bz = m.T0[by].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = bz
		goto t
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[47])))
	bC = m.Env.PyObject_Format(m, c, bB)
	a = m.M
	t = bC
	goto t
S:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[36])))
	O = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[48])))
	bG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bF, O, bG)
	a = m.M
	if k == ao {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		f = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
	f = k
v:
	P = 1440
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[49])))
	l = m.Env.PyUnicode_Concat(m, g, bL)
	a = m.M
	if l == 0 {
		d = f
		e = g
		h = P
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = m.G12
	if bM == bN {
		goto X
	}
	n = f
	ax = b + 68
	ay = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	az = 0
	o = Fn3468(m, n, ax, ay, az)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u == az {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if o == 0 {
		aQ = g
		aR = P
		goto r
	}
	p = 0
	Fn3505(m, o, p, p, p)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		d = p
		e = g
		h = P
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	aI = 1440
	if aH == 0 {
		aN = o
		aO = g
		aP = aI
		goto s
	}
	d = p
	e = g
	h = aI
	goto a
W:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto Z
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ar, bI)
	a = m.M
	if bJ == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	as = Fn3476(m, O)
	a = m.M
	if as == 0 {
		goto q
	}
	f = as
	goto v
X:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ab:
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
	n = R
	ax = b + 64
	ay = 2
	goto Y
U:
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 1439
	S = 0
	if aL != 0 {
		d = S
		e = S
		h = aM
		goto a
	}
	aN = c
	aO = S
	aP = aM
	goto s
}
func Fn4095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a5, b, d, R, a6, t, S, E, T, F, U, a7, a8, G, V int32
	var H, W, u, a9, ba, bb, bc, bd, X, I, J, Y, be, Z, aa, K int32
	var h, i, bf, bg, bh, bi, ab, ac, e, ad, bj, L, bk, l, ae, af int32
	var bl, bm, bn, ag, f, bo, bp, N, O, ah, ai, aj, ak, al, n, j int32
	var am, an, v, ao, ap, aq, ar, as, at, bq, au, br, av, bs, bt, c int32
	var o, p, bu, bv, P, Q, aw, ax, ay, az, q, k, aA, aB, w, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bw, bx, aM, aN, aO, aP, aQ int32
	var g, aR, x, y, aS, aT, z, aU, aV, aW, aX, r, A, by, bz, bA int32
	var B, aY, aZ, C, a0, a1, a2, a3, a4, s int32
	var bB int64
	_, _ = bb, bA
	D = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == D {
		s = D
		goto c
	}
	R = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bB = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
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
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+124861, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a4 = m.G1
	Fn3936(m, a4+1230, 381, a4+2454)
	a = m.M
	s = D
c:
	m.G0 = b + 80
	return s
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 1276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, A+124861, b+32)
	a = m.M
	goto d
C:
	r = h + 2
	goto b
D:
	r = h + 3
	goto b
f:
	ac = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[52])))
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[53])))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bj, L, bk)
	a = m.M
	if l == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		f = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	f = l
o:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = m.G12
	if bo == bp {
		goto F
	}
	al = b + 68
	n = f
	j = 0
	am = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	an = 0
	v = Fn3935(m, n, al, am, an)
	a = m.M
	if j == an {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if v != 0 {
		goto H
	}
	g = 385
a:
	aR = m.G1
	Fn3936(m, aR+1230, g, aR+2454)
	a = m.M
	x = 0
I:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aW {
		s = x
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		s = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = x
	goto c
q:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto J
	}
	I = l2
	J = b + 56 + l2<<2
	Y = X
K:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if be == 0 {
		r = I
		goto b
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto K
	}
	K = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = K
	i = b + 56 + K<<2
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf == 0 {
		r = h
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bg != 0 {
		goto M
	}
	r = h + 1
	goto b
z:
	bc = m.G1
	bd = Fn4020(m, l3, S, b+64, d, b+56, l2, t, bc+1276, 1)
	a = m.M
	if bd < 0 {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a7 = m.G1
	a8 = Fn4020(m, l3, S, b+64, d, b+56, l2, t, a7+1276, 1)
	a = m.M
	if a8 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto m
M:
	bh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bi == 0 {
		goto D
	}
	ab = h + 4
	if ab != 2 {
		h = ab
		i = i + 16
		goto L
	}
	goto f
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto r
	}
	bl = m.G22
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, af, bm)
	a = m.M
	if bn != 0 {
		goto R
	}
	g = 385
	goto a
r:
	ag = Fn3943(m, L)
	a = m.M
	if ag != 0 {
		f = ag
		goto o
	}
	g = 385
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
F:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
S:
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
T:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	al = b + 64
	n = N
	j = O
	am = 3
	goto G
H:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[54])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if av == 0 {
		goto U
	}
	bs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	c = bs
V:
	o = 386
	if c == 0 {
		g = o
		goto a
	}
	p = m.Env.PyDict_Copy(m, d)
	a = m.M
	if p == 0 {
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G12
	if bu == bv {
		goto X
	}
	q = c
	k = 0
	aA = b + 68
	aB = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	w = m.Env.PyObject_VectorcallDict(m, q, aA, aB, p)
	a = m.M
	if k == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if w == 0 {
		g = o
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
Z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aM = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), aL)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if aM != 0 {
		x = aM
		goto I
	}
	g = 387
	goto a
U:
	bt = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	c = bt
	goto V
W:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		g = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = o
	goto a
X:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	q = P
	k = Q
	aA = b + 64
	aB = 2
	goto Y
}
func Fn4356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a7, b, a8, K, L, Z, a9, ba, k, w, bb, bc, bd, x, aa int32
	var d, ab, ac, be, bf, l, ad, ae, af, y, bg, bh, bi, ag, ah, ai int32
	var aj, ak, bj, bk, bl, bm, bn, bo, bp, c, al, am, an, bq, br, bs int32
	var bt, ao, ap, e, bu, aq, bv, bw, bx, by, bz, g, bA, bB, ar, bC int32
	var bD, bE, z, N, as, at, au, av, aw, p, ax, O, P, Q, bF, bG int32
	var R, ay, bH, bI, S, bJ, bK, T, n, az, aA, aB, aC, aD, aE, aF int32
	var bL, bM, bN, bO, bP, bQ, bR, A, aG, aH, f, bS, bT, aI, aJ, h int32
	var bU, bV, aK, B, aL, bW, aM, bX, bY, bZ, U, C, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, V, W, aW, D, q, E, F, aX, aY, G, H int32
	var I, aZ, a0, o, r, a1, X, s, t, a2, a3, j, i, J, a4, a5 int32
	var a6, u, v int32
	var b0 int64
	_, _, _, _ = bd, bi, bn, bP
	Y = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	a8 = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	if l3 == Y {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 54890
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, y+124861, b+32)
	a = m.M
a:
	a6 = m.G1
	Fn4121(m, a6+54872, 1425, a6+3506)
	a = m.M
	u = 0
	v = b
d:
	m.G0 = v + 96
	return u
c:
	J = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if J == 0 {
		u = j
		v = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		u = j
		v = i
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		u = j
		v = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = j
	v = i
	goto d
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if aj == 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak != 0 {
		goto G
	}
F:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = m.G1
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, bk+65850, b)
	a = m.M
H:
	al = 0
	D = al
	q = l
	E = 1426
	F = al
m:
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
	if F == 0 {
		o = D
		r = E
		goto e
	}
	G = D
	H = E
	I = F
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		o = G
		r = H
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0
	if a0 != 0 {
		o = G
		r = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	o = G
	r = H
e:
	a1 = m.G1
	Fn4121(m, a1+54872, r, a1+3506)
	a = m.M
	X = 0
	if o == X {
		j = X
		i = b
		goto c
	}
	s = o
	t = X
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		j = t
		i = b
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		j = t
		i = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = t
	i = b
	goto c
J:
	if k == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
K:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+88, int32(-2147483647), ac)
	a = m.M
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
	if l != 0 {
		goto E
	}
	af = m.G1
	Fn4121(m, af+54872, 1426, af+3506)
	a = m.M
	j = 0
	i = b
	goto c
k:
	if l2 != 1 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	d = x
	goto h
l:
	a9 = m.G1
	ba = Fn4214(m, l3, l1+l2<<2, b+88, b+84, l2, K, a9+54890)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ba < 0 {
		goto J
	}
	if l2 != 0 {
		d = k
		goto h
	}
	if k != 0 {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 54890
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w + 125320
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, w+124861, b+64)
	a = m.M
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto l
N:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bq = m.G18
	if c == bq {
		goto r
	}
	br = m.G17
	if c == br {
		goto r
	}
	bs = m.G5
	if c != bs {
		goto O
	}
r:
	bt = m.G18
	ap = base.B2i32(c == bt)
P:
	if ap != 0 {
		goto Q
	}
	f = c
f:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = m.G26
	if bS != bT {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		h = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aI + 1
	h = f
s:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G14
	if bU != bV {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= B {
		goto t
	}
	if B <= aK>>1 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aL + 1
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B + 1
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bW+B<<2))) = h
g:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aU = aR
		goto U
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aU = aT
U:
	s = f
	t = aU
	goto o
G:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[58])))
	c = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l, bp)
	a = m.M
	if c != 0 {
		goto N
	}
	goto H
O:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto P
	}
	o = c
	r = 1427
	goto e
v:
	G = c
	H = 1427
	I = e
	goto I
i:
	aW = m.G1
	Fn4121(m, aW+54872, W, aW+3506)
	a = m.M
	s = V
	t = 0
	goto o
w:
	V = c
	W = 1428
	goto i
Q:
	e = Fn4131(m, c, -1, 1)
	a = m.M
	if e == 0 {
		V = c
		W = 1427
		goto i
	}
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[59])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bv == 0 {
		bw = m.G1
		bx = m.G21
		by = *(*int32)(unsafe.Add(a, uint32(bx)))
		m.Env.PyErr_SetString(m, by, bw+66626)
		a = m.M
		goto v
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	g = m.Env.PyLong_FromLong(m, bz)
	a = m.M
	if g == 0 {
		goto v
	}
	bA = m.G5
	if g != bA {
		goto V
	}
	bB = m.G5
	if e != bB {
		goto x
	}
	n = 1
b:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if n != 0 {
		goto W
	}
	f = c
	goto f
j:
	n = base.B2i32(T == 0)
	goto b
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = bJ - bK
	goto j
A:
	if 0 <= S {
		n = S
		goto b
	}
	D = c
	q = g
	E = 1427
	F = e
	goto m
x:
	bH = m.Env.PyObject_RichCompare(m, e, g, int32(2))
	a = m.M
	bI = Fn4224(m, bH)
	a = m.M
	S = bI
	goto A
V:
	if e == g {
		n = 1
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = m.G10
	if ar == bC {
		bD = Fn4275(m, e, g)
		a = m.M
		S = bD
		goto A
	}
	bE = m.G26
	if ar != bE {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z != N {
		goto Y
	}
	p = int32(uint32(z) >> 3)
Z:
	if p == 0 {
		n = 1
		goto b
	}
	if p == 1 {
		goto X
	}
	ax = p<<2 + 8
	O = p
	P = e + ax
	Q = g + ax
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bF - bG
	if uint32(O) < 2 {
		T = R
		goto j
	}
	ay = -4
	if R == 0 {
		O = O + -1
		P = P + ay
		Q = Q + ay
		goto aa
	}
	T = R
	goto j
Y:
	as = 3
	at = z & as
	if at != N&as {
		n = 0
		goto b
	}
	au = 0
	av = 3
	aw = int32(uint32(z) >> (uint(av) % 32))
	if base.B2i32(aw-int32(uint32(N)>>(uint(av)%32)) != au)&base.B2i32(at != 1) != 0 {
		n = au
		goto b
	}
	p = aw
	goto Z
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if aE == 0 {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF != 0 {
		goto ac
	}
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = m.G1
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, bM+65850, b+16)
	a = m.M
	goto w
ac:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[58])))
	A = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	if A == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		f = A
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		f = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = A
	goto f
R:
	aJ = m.Env.PyNumber_Long(m, f)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto s
	}
	V = f
	W = 1429
	goto i
B:
	D = f
	q = h
	E = 1429
	F = aV
	goto m
S:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	U = 0
	C = m.Env.PyObject_VectorcallMethod(m, bZ, b+88, int32(-2147483646), U)
	a = m.M
	if C == U {
		aV = U
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto g
t:
	aM = 0
	bX = m.Env.PyList_Append(m, d, h)
	a = m.M
	if aM <= bX {
		goto g
	}
	aV = aM
	goto B
}
func Fn4403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aZ, b, a0, z, A, J, a1, a2, i, t, a3, a4, a5, u, K int32
	var d, L, a6, B, a7, k, N, v, a8, a9, ba, O, P, Q, bb, bc int32
	var bd, R, f, S, T, be, bf, U, l, V, W, bg, bh, C, D, X int32
	var Y, Z, aa, n, ab, j, ac, bi, bj, c, ad, ae, af, ag, ah, ai int32
	var aj, bk, bl, ak, bm, E, al, am, F, bn, bo, bp, bq, an, br, bs int32
	var bt, G, ao, ap, H, o, aq, ar, e, as, at, bu, au, p, bv, bw int32
	var av, aw, ax, ay, az, aA, bx, aB, by, bz, bA, aC, w, q, aD, aE int32
	var aF, aG, aH, h, aI, bB, bC, x, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var r, aR, aS, aT, aU, aV, g, y, aW, aX, aY, s int32
	var bD int64
	_, _, _, _, _ = a5, ba, bq, bt, bA
	I = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	if l3 == I {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 115173
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 125320
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+124861, b+48)
	a = m.M
a:
	aY = m.G1
	Fn4121(m, aY+115155, 1684, aY+3506)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		s = g
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		s = g
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = g
	goto e
f:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aV = m.G1
	Fn4121(m, aV+115155, 1685, aV+3506)
	a = m.M
	g = 0
	goto b
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bC, b+112, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if x == 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		r = aN
		goto p
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	r = aP
p:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		g = r
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if q == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aH = m.G1
	Fn4121(m, aH+115155, 1685, aH+3506)
	a = m.M
	g = 0
	goto b
d:
	aC = m.G1
	Fn4121(m, aC+115155, 1685, aC+3506)
	a = m.M
	g = 0
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	U = 0
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+112, int32(-2147483646), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		w = f
		q = U
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G12
	if bg == bh {
		goto H
	}
	n = f
	ab = b + 116
	j = 0
	ac = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	c = Fn4130(m, n, ab, ac)
	a = m.M
	if j == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if c == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G13
	if aj == bk {
		goto J
	}
	bl = m.G14
	if aj != bl {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 1 {
		F = ak
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al <= 1073741823 {
		ap = al
		H = E
		goto w
	}
	o = E
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		h = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		ax = o
		ay = c
		goto y
	}
	h = o
	goto c
L:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto M
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Q, bc)
	a = m.M
	if bd == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	R = Fn4134(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto h
N:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	L = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[61])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[62])))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a6, B, a7)
	a = m.M
	if k == 0 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto h
k:
	if l2 != 1 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	d = u
	goto j
l:
	a1 = m.G1
	a2 = Fn4214(m, l3, l1+l2<<2, b+112, b+108, l2, z, a1+115173)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 < 0 {
		goto N
	}
	if l2 != 0 {
		d = i
		goto j
	}
	if i != 0 {
		d = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t + 115173
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t + 125320
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+124861, b+80)
	a = m.M
	goto a
C:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto l
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto z
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	n = C
	ab = b + 112
	j = D
	ac = 3
	goto I
S:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bx = Fn4263(m)
	a = m.M
	if bx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 27635
	by = m.G9
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aB+53039, b+32)
	a = m.M
	goto d
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = ax
	goto c
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	p = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if p == 0 {
		goto S
	}
	bv = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bw = Fn4268(m, bv, 1)
	a = m.M
	if bw < 0 {
		w = p
		q = e
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		h = p
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		h = p
		goto c
	}
	ax = p
	ay = e
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	o = H
	goto x
T:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ao {
		o = G
		goto x
	}
	ap = ao
	H = G
	goto w
v:
	if F < 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	bn = m.G1
	bo = m.G9
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, bn+124945, b)
	a = m.M
	goto f
J:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 1 {
		goto T
	}
	F = am
	goto v
U:
	if F < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 27635
	br = m.G9
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, an+53039, b+16)
	a = m.M
	goto f
F:
	aQ = m.G1
	Fn4121(m, aQ+115155, 1686, aQ+3506)
	a = m.M
	r = 0
	goto p
}
func Fn4404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aZ, b, a0, z, A, J, a1, a2, i, t, a3, a4, a5, u, K int32
	var d, L, a6, B, a7, k, N, v, a8, a9, ba, O, P, Q, bb, bc int32
	var bd, R, f, S, T, be, bf, U, l, V, W, bg, bh, C, D, X int32
	var Y, Z, aa, n, ab, j, ac, bi, bj, c, ad, ae, af, ag, ah, ai int32
	var aj, bk, bl, ak, bm, E, al, am, F, bn, bo, bp, bq, an, br, bs int32
	var bt, G, ao, ap, H, o, aq, ar, e, as, at, bu, au, p, bv, bw int32
	var av, aw, ax, ay, az, aA, bx, aB, by, bz, bA, aC, w, q, aD, aE int32
	var aF, aG, aH, h, aI, bB, bC, x, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var r, aR, aS, aT, aU, aV, g, y, aW, aX, aY, s int32
	var bD int64
	_, _, _, _, _ = a5, ba, bq, bt, bA
	I = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	if l3 == I {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 113381
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 125320
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+124861, b+48)
	a = m.M
a:
	aY = m.G1
	Fn4121(m, aY+113363, 1689, aY+3506)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		s = g
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		s = g
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = g
	goto e
f:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aV = m.G1
	Fn4121(m, aV+113363, 1690, aV+3506)
	a = m.M
	g = 0
	goto b
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bC, b+112, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if x == 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		r = aN
		goto p
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	r = aP
p:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		g = r
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if q == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aH = m.G1
	Fn4121(m, aH+113363, 1690, aH+3506)
	a = m.M
	g = 0
	goto b
d:
	aC = m.G1
	Fn4121(m, aC+113363, 1690, aC+3506)
	a = m.M
	g = 0
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	U = 0
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+112, int32(-2147483646), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		w = f
		q = U
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G12
	if bg == bh {
		goto H
	}
	n = f
	ab = b + 116
	j = 0
	ac = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	c = Fn4130(m, n, ab, ac)
	a = m.M
	if j == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if c == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G13
	if aj == bk {
		goto J
	}
	bl = m.G14
	if aj != bl {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 1 {
		F = ak
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al <= 1073741823 {
		ap = al
		H = E
		goto w
	}
	o = E
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		h = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		ax = o
		ay = c
		goto y
	}
	h = o
	goto c
L:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto M
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Q, bc)
	a = m.M
	if bd == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	R = Fn4134(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto h
N:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	L = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[61])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[62])))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a6, B, a7)
	a = m.M
	if k == 0 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto h
k:
	if l2 != 1 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	d = u
	goto j
l:
	a1 = m.G1
	a2 = Fn4214(m, l3, l1+l2<<2, b+112, b+108, l2, z, a1+113381)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 < 0 {
		goto N
	}
	if l2 != 0 {
		d = i
		goto j
	}
	if i != 0 {
		d = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t + 113381
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t + 125320
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+124861, b+80)
	a = m.M
	goto a
C:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto l
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto z
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	n = C
	ab = b + 112
	j = D
	ac = 3
	goto I
S:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bx = Fn4263(m)
	a = m.M
	if bx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 27635
	by = m.G9
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aB+53039, b+32)
	a = m.M
	goto d
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = ax
	goto c
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	p = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if p == 0 {
		goto S
	}
	bv = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bw = Fn4268(m, bv, 1)
	a = m.M
	if bw < 0 {
		w = p
		q = e
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		h = p
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		h = p
		goto c
	}
	ax = p
	ay = e
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	o = H
	goto x
T:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ao {
		o = G
		goto x
	}
	ap = ao
	H = G
	goto w
v:
	if F < 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	bn = m.G1
	bo = m.G9
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, bn+124945, b)
	a = m.M
	goto f
J:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 1 {
		goto T
	}
	F = am
	goto v
U:
	if F < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 27635
	br = m.G9
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, an+53039, b+16)
	a = m.M
	goto f
F:
	aQ = m.G1
	Fn4121(m, aQ+113363, 1691, aQ+3506)
	a = m.M
	r = 0
	goto p
}
func Fn6029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aS, b, L, r, N, A, O, B, P, C, Q, aT, aU, D, R int32
	var E, S, F, T, s, aV, aW, aX, aY, aZ, U, V, G, H, a0, I int32
	var J, j, k, a1, a2, a3, a4, W, d, X, f, l, Y, a5, a6, c int32
	var Z, aa, ab, ac, ad, ae, n, af, a7, a8, e, ag, ah, ai, aj, ak int32
	var a9, ba, al, t, am, bb, bc, bd, be, u, an, ao, bf, bg, bh, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, o, aA, h, i, aB, aC int32
	var aD, aE, g, v, aF, aG, aH, aI, aJ, aK, p, w, bi, bj, bk, x int32
	var aL, aM, y, aN, aO, z, aP, aQ, aR, q int32
	var bl, bm int64
	_, _ = aX, bk
	K = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == K {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto m
	}
	N = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 48074
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+124861, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aR = m.G1
	Fn5700(m, aR+48023, 823, aR+3818)
	a = m.M
	q = 0
f:
	m.G0 = b + 96
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 48074
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, w+124861, b+32)
	a = m.M
	goto d
C:
	p = k + 2
	goto a
D:
	p = k + 3
	goto a
E:
	p = l2 + H
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
F:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	Y = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if c == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
I:
	ae = 0
	n = m.Env.PyList_New(m, ae)
	a = m.M
	if n == ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	af = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if e != 0 {
		goto K
	}
	o = 825
h:
	aA = m.G1
	Fn5700(m, aA+48023, o, aA+3818)
	a = m.M
	h = e
	i = 0
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h == 0 {
		g = i
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		g = i
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = i
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f == 0 {
		q = g
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		q = g
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		q = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = g
	goto f
v:
	U = 3
	V = l2 & U
	if V == U {
		J = l2
		goto L
	}
	G = b + 80 + l2<<2
	H = 0
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 == 0 {
		goto E
	}
	I = H + 1
	if V^I != 3 {
		G = G + 4
		H = I
		goto M
	}
	J = l2 + I
L:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + J<<2
	k = J
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		p = k
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto O
	}
	p = k + 1
	goto a
z:
	aY = m.G1
	aZ = Fn5903(m, l3, N, b+64, b+80, l2, r, aY+48074)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto v
m:
	if l2 != 3 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto g
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aT = m.G1
	aU = Fn5903(m, l3, N, b+64, b+80, l2, r, aT+48074)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto D
	}
	W = k + 4
	if W != 3 {
		j = j + 16
		k = W
		goto N
	}
	goto g
H:
	az = m.G1
	Fn5700(m, az+48023, 824, az+3818)
	a = m.M
	g = 0
	goto b
J:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = m.G1
	Fn5700(m, ax+48023, 825, ax+3818)
	a = m.M
	ay = 0
	h = ay
	i = ay
	goto k
G:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	au = m.G1
	Fn5700(m, au+48023, 824, au+3818)
	a = m.M
	g = 0
	goto b
K:
	ak = m.Env.PySequence_Contains(m, e, f)
	a = m.M
	if !(0 <= ak) {
		o = 830
		goto h
	}
	if ak != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = m.G14
	if a9 != ba {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al <= t {
		goto y
	}
	if t <= al>>1 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t + 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bb+t<<2))) = f
c:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[71])))
	bh = m.Env.PyObject_SetItem(m, d, bg, c)
	a = m.M
	if 0 <= bh {
		goto X
	}
	o = 832
	goto h
V:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	u = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto Y
	}
	o = 831
	goto h
y:
	bc = m.Env.PyList_Append(m, e, f)
	a = m.M
	if 0 <= bc {
		goto c
	}
	o = 831
	goto h
Y:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
X:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		h = e
		i = ap
		goto k
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	h = e
	i = ar
	goto k
}
func Fn6728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bp, b, bq, Y, Z, ao, aa, br, bs, o, F, bt, bu, bv, G int32
	var ap, d, ab, bw, aq, ar, as, H, bx, by, bz, at, au, e, av, bA int32
	var bB, aw, bC, ax, ay, az, aA, p, aB, aC, bD, bE, ac, ad, aD, aE int32
	var bF, I, J, z, ae, af, aF, i, aG, aH, ag, f, g, bG, u, aI int32
	var aJ, aK, c, aL, aM, aN, bH, ah, bI, A, aO, aP, bJ, bK, bL, ai int32
	var aQ, aR, aS, aT, B, aU, aV, aW, aX, aY, bM, bN, v, C, aZ, a0 int32
	var aj, ak, a1, a2, q, j, K, L, al, w, a3, a4, a5, a6, a7, a8 int32
	var a9, bO, bP, N, O, P, Q, R, ba, bb, r, s, t, S, bc, bd int32
	var x, y, D, T, be, bf, bg, bQ, U, V, W, am, bh, k, l, n int32
	var bi, bj, bk, bl, h, X, bm, bn, bo, E int32
	var bR int64
	_, _ = bv, bz
	an = 0
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	bq = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == an {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto a
	}
	if Y == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 12062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 125320
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, H+124861, b)
	a = m.M
a:
	bo = m.G1
	Fn6546(m, bo+12023, 800, bo+2985)
	a = m.M
	E = 0
c:
	m.G0 = b + 80
	return E
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		E = h
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		E = h
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	if bn != 0 {
		E = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	E = h
	goto c
E:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto F
	}
	r = 0
	s = ab
	t = 805
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		x = r
		y = s
		D = t
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bc {
		x = r
		y = s
		D = t
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bd
	if bd != 0 {
		x = r
		y = s
		D = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = r
	y = s
	D = t
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	bg = m.G1
	Fn6546(m, bg+12023, D, bg+2985)
	a = m.M
	if e != 0 {
		goto G
	}
	k = x
	l = y
	n = 0
e:
	if l == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if k == 0 {
		h = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		h = n
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = n
	goto b
H:
	if o == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
j:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bw = m.G5
	if d != bw {
		goto E
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		h = aq
		goto b
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	h = as
	goto b
r:
	if l2 != 1 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	d = G
	goto j
s:
	aa = 0
	br = m.G1
	bs = Fn6648(m, l3, l1+l2<<2, b+56, aa, b+52, l2, Y, br+12062, aa)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs < aa {
		goto H
	}
	if l2 != 0 {
		d = o
		goto j
	}
	if o != 0 {
		d = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 12062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 125320
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, F+124861, b+32)
	a = m.M
	goto a
C:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto s
t:
	if 1073741823 < am {
		k = U
		l = V
		n = W
		goto e
	}
	bh = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		k = U
		l = V
		n = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = U
	l = V
	n = W
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G16
	bB = m.G1
	if av == bA {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[77])))
	bC = m.G35
	if av != bC {
		goto L
	}
K:
	ax = m.Env.PyDict_Size(m, d)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		z = d
		ae = 1
		af = ax
		goto u
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + az
	z = d
	ae = az
	af = ax
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if z != 0 {
		i = z
		aG = ae
		aH = af
		goto v
	}
	aF = 0
M:
	x = aF
	y = 0
	D = 806
	goto d
v:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	f = ag
	g = ag
k:
	bG = Fn6665(m, i, aH, b+76, b+72, b+68, aG)
	a = m.M
	switch bG + 1 {
	case 0:
		P = f
		Q = g
		R = 806
		goto N
	case 1:
		goto O
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f == aK {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aN = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[78])))
	ah = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[79])))
	bI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bH, ah, bI)
	a = m.M
	if A == 0 {
		goto P
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = A
R:
	aU = m.Env.PyObject_IsInstance(m, c, B)
	a = m.M
	if aU == -1 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if aU == aX {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
T:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G12
	if bM == bN {
		goto U
	}
	q = c
	j = 0
	K = -2147483648
	L = b + 60
o:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	w = Fn6537(m, q, L, K, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if j == al {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if w != 0 {
		goto V
	}
	N = c
	O = 808
q:
	P = N
	Q = u
	R = O
N:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		r = P
		s = Q
		t = R
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		r = P
		s = Q
		t = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = P
	s = Q
	t = R
	goto g
y:
	i = p
	aG = aA
	aH = 0
	goto v
L:
	if aw == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aA = 0
	p = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483647), aA)
	a = m.M
	if p != 0 {
		goto X
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	aF = aB
	goto M
f:
	z = I
	ae = 0
	af = J
	goto u
W:
	bF = m.Env.PyObject_GetIter(m, d)
	a = m.M
	I = bF
	J = 0
	goto f
X:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = m.G13
	if aC == bD {
		goto y
	}
	bE = m.G14
	if aC == bE {
		goto y
	}
	ac = m.Env.PyObject_GetIter(m, p)
	a = m.M
	ad = 0
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		I = ac
		J = ad
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		I = ac
		J = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = ac
	J = ad
	goto f
Y:
	N = c
	O = 812
	goto q
S:
	bP = m.Env.PyDict_SetItem(m, e, u, c)
	a = m.M
	if 0 <= bP {
		f = c
		g = u
		goto k
	}
	goto Y
U:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
aa:
	aj = 1
	ak = b + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		q = C
		j = v
		K = aj
		L = ak
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		q = C
		j = v
		K = aj
		L = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = C
	j = v
	K = aj
	L = ak
	goto o
n:
	N = c
	O = 807
	goto q
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS <= 1073741823 {
		goto ab
	}
	k = f
	l = g
	n = e
	goto e
P:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto A
	}
	bJ = m.G22
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aP, bK)
	a = m.M
	if bL != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto n
A:
	ai = Fn6549(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	if ai != 0 {
		B = ai
		goto R
	}
	goto n
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ab:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	U = f
	V = g
	W = e
	am = aT
	goto t
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	a9 = m.G5
	if w == a9 {
		f = a9
		g = u
		goto k
	}
	bO = m.Env.PyDict_SetItem(m, e, u, w)
	a = m.M
	if 0 <= bO {
		f = w
		g = u
		goto k
	}
	N = w
	O = 810
	goto q
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	U = x
	V = y
	W = 0
	am = bQ
	goto t
}
func Fn6832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a5, b, a6, H, I, Y, a7, a8, o, y, a9, ba, bb, z, Z int32
	var J, K, bc, bd, be, bf, aa, bg, ab, bh, A, bi, bj, bk, ac, ad int32
	var f, ae, L, bl, bm, af, B, c, ag, p, bn, N, q, bo, ah, O int32
	var ai, P, aj, bp, u, j, k, ak, bq, Q, br, v, al, am, bs, bt int32
	var bu, an, R, S, l, bv, ao, bw, ap, bx, by, e, aq, ar, as, at int32
	var au, av, aw, bz, bA, bB, bC, d, ax, ay, bD, az, bE, aA, bF, bG int32
	var r, aB, aC, aD, C, T, aE, aF, aG, aH, aI, aJ, w, aK, bH, bI int32
	var bJ, bK, aL, aM, s, aN, aO, U, aP, aQ, V, aR, aS, D, aT, aU int32
	var g, n, E, aV, aW, F, aX, aY, aZ, W, h, i, a0, a1, t, G int32
	var a2, a3, a4, x int32
	var bL int64
	_, _ = bb, bk
	X = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	a6 = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == X {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 57023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 125320
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, A+124861, b)
	a = m.M
c:
	a4 = m.G1
	Fn6750(m, a4+56987, 50, a4+2011)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		x = t
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		x = t
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		x = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = t
	goto e
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		t = i
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		t = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = i
	goto f
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aZ = m.G1
	Fn6750(m, aZ+56987, n, aZ+2011)
	a = m.M
	W = 0
	if g == W {
		t = W
		goto f
	}
	h = g
	i = W
	goto b
d:
	Fn6732(m, w)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6732(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bI = m.G36
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = Fn6834(m, p, bJ)
	a = m.M
	if bK != 0 {
		goto B
	}
	Fn6835(m, p, j, u, k)
	a = m.M
	g = c
	n = 59
	goto a
o:
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[81])))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto C
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	e = bx
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e == 0 {
		w = l
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == as {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto q
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	d = bz
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto E
	}
	w = 0
	goto d
F:
	g = f
	n = 57
	goto a
s:
	if ag == 0 {
		goto G
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(p)+92))
	N = bn
H:
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	if q == 0 {
		goto I
	}
	bo = m.G5
	if q != bo {
		goto J
	}
I:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto H
	}
	O = 0
	u = O
	j = O
	k = O
K:
	ak = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[82])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[83])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if v == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	l = v
	goto o
N:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	if f != 0 {
		goto O
	}
	g = K
	n = 56
	goto a
P:
	if o == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
i:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[84])))
	be = m.Env.PyObject_GetOptionalAttr(m, J, bd, b+56)
	a = m.M
	if be != 0 {
		goto N
	}
	bf = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < aa {
		goto Q
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa + 1
Q:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	bh = m.G5
	c = bh
	ag = ab
	goto s
m:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	J = z
	goto i
n:
	a7 = m.G1
	a8 = Fn6833(m, l3, l1+l2<<2, b+56, b+64, l2, H, a7+57023)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 < 0 {
		goto P
	}
	if l2 != 0 {
		J = o
		goto i
	}
	if o != 0 {
		J = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 57023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124861, b+32)
	a = m.M
	goto c
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ae = m.G18
	L = base.B2i32(f == ae)
	if f == ae {
		B = L
		goto j
	}
	bl = m.G17
	if f == bl {
		B = L
		goto j
	}
	bm = m.G5
	if f == bm {
		B = L
		goto j
	}
	af = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if af < 0 {
		goto F
	}
	B = af
j:
	c = f
	ag = B
	goto s
G:
	S = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	if S != 0 {
		goto T
	}
	g = c
	n = 63
	goto a
J:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
U:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
V:
	bp = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	j = P
	k = bp
	goto K
L:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto t
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, am, bt)
	a = m.M
	if bu != 0 {
		goto W
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	w = an
	goto d
t:
	R = Fn6752(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	if R != 0 {
		l = R
		goto o
	}
	w = 0
	goto d
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h = c
	i = S
	goto b
C:
	by = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	e = by
	goto D
q:
	if au == 0 {
		goto X
	}
	bA = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bA != 0 {
		bB = Fn6753(m, e, c)
		a = m.M
		d = bB
		goto r
	}
X:
	bC = Fn6754(m, e, c)
	a = m.M
	d = bC
	goto r
E:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bD = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[85])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aA == 0 {
		goto Y
	}
	bF = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	r = bF
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r == 0 {
		w = d
		goto d
	}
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
	aD = *(*int32)(unsafe.Add(a, uint32(p)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = u
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	if C == T {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if k == 0 {
		h = c
		i = r
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		h = c
		i = r
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		h = c
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	i = r
	goto b
Y:
	bG = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	r = bG
	goto Z
B:
	aL = m.G1
	Fn6750(m, aL+56987, 59, aL+2011)
	a = m.M
	Fn6836(m, p, b+72, b+76, b+68)
	a = m.M
	aM = m.Env.PyDict_New(m)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM == 0 {
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn6835(m, p, j, u, k)
	a = m.M
	h = c
	i = aM
	goto b
aa:
	Fn6835(m, p, j, u, k)
	a = m.M
	D = 62
	if s == 0 {
		g = c
		n = D
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		g = c
		n = D
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		g = c
		n = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = c
	n = D
	goto a
}
func Fn7608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[86])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[87])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 232
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn7487(m, bm+38567, u, bm+1676)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 232
	goto d
q:
	Q = Fn7494(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 232
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[86])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[87])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G12
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn7484(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G9
	H = 236
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn7585(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn7487(m, I+38567, 236, I+1676)
	a = m.M
	Fn7586(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[89])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 238
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12782)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn7494(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G24
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 238
	goto a
w:
	aY = Fn7494(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 238
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn7520(m, B, t, t, t)
	a = m.M
	ae = 238
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 238
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+51519)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn7609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[86])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[90])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 242
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn7487(m, bm+38510, u, bm+1676)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 242
	goto d
q:
	Q = Fn7494(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 242
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[86])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[90])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G12
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn7484(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G9
	H = 246
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn7585(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn7487(m, I+38510, 246, I+1676)
	a = m.M
	Fn7586(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[91])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 248
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12782)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn7494(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G24
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 248
	goto a
w:
	aY = Fn7494(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 248
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn7520(m, B, t, t, t)
	a = m.M
	ae = 248
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 248
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+51519)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn8522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a3, b, a4, E, F, Q, G, a5, a6, j, v, a7, a8, a9, w int32
	var R, c, ba, S, bb, T, bc, x, bd, be, bf, U, V, bg, g, y int32
	var W, bh, H, bi, q, X, Y, bj, bk, bl, Z, l, aa, ab, ac, ad int32
	var bm, ae, bn, af, bo, bp, I, bq, ag, br, bs, ah, bt, ai, bu, bv int32
	var n, bw, aj, ak, al, am, bx, J, by, r, an, ao, bz, bA, bB, bC int32
	var bD, ap, f, bE, aq, bF, ar, bG, bH, d, z, as, bI, at, bJ, au int32
	var bK, bL, o, bM, bN, K, L, av, aw, ax, ay, s, az, p, aA, aB int32
	var A, aC, aD, aE, aF, aG, aH, bO, bP, aI, bQ, aJ, bR, e, bS, aK int32
	var bT, aL, bU, bV, aM, aN, aO, aP, aQ, t, aR, bW, aS, aT, bX, aU int32
	var bY, aV, aW, bZ, aX, b0, B, k, i, aY, b1, C, N, O, aZ, h int32
	var D, a0, a1, a2, u int32
	var b2 int64
	_, _ = a9, bf
	P = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	a4 = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	if l3 == P {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 75204
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125320
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, x+124861, b)
	a = m.M
b:
	a2 = m.G1
	Fn8325(m, a2+75108, 1609, a2+2515)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
l:
	y = 1615
	if g == 0 {
		t = y
		goto e
	}
	W = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[94])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if q == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		l = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	l = q
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if g == l {
		goto B
	}
	bm = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[93])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if af == 0 {
		goto C
	}
	bo = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	I = bo
D:
	if I != 0 {
		h = I
		goto c
	}
	t = 1616
e:
	aR = m.G1
	Fn8325(m, aR+75108, t, aR+2515)
	a = m.M
	h = 0
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		u = h
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		u = h
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		u = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = h
	goto d
E:
	bg = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	g = bg
	goto l
F:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	ba = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[93])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if T == 0 {
		goto E
	}
	bc = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	g = bc
	goto l
j:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto g
k:
	G = 0
	a5 = m.G1
	a6 = Fn8451(m, l3, l1+l2<<2, b+56, G, b+52, l2, E, a5+75204, G)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < G {
		goto F
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 75204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125320
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+124861, b+32)
	a = m.M
	goto b
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto k
p:
	if 1073741823 < N {
		h = C
		goto c
	}
	aZ = N + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		h = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = C
	goto c
a:
	aY = m.G1
	Fn8325(m, aY+75108, k, aY+2515)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	C = 0
	N = b1
	O = i
	goto p
f:
	k = 1620
	i = B
	goto a
q:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	b0 = m.G5
	B = b0
	goto f
I:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = m.G5
	aV = 1620
	if 1073741823 < aU {
		k = aV
		i = bY
		goto a
	}
	aW = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	bZ = m.G5
	if aW != 0 {
		k = aV
		i = bZ
		goto a
	}
	aX = d
	goto q
J:
	bW = m.G5
	aS = 1620
	if 1073741823 < z {
		k = aS
		i = bW
		goto a
	}
	aT = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	bX = m.G5
	if aT == 0 {
		aX = f
		goto q
	}
	k = aS
	i = bX
	goto a
r:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		t = y
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		t = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = y
	goto e
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto K
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, Y, bk)
	a = m.M
	if bl == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	Z = Fn8328(m, H)
	a = m.M
	if Z == 0 {
		goto r
	}
	l = Z
	goto m
B:
	bq = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ag {
		goto L
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ag + 1
L:
	bs = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[96])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ai == 0 {
		goto M
	}
	bu = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	n = bu
N:
	bw = m.G5
	if n != 0 {
		goto O
	}
	k = 1619
	i = bw
	goto a
C:
	bp = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	I = bp
	goto D
M:
	bv = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	n = bv
	goto N
O:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	al = m.G5
	if n == al {
		e = al
		goto h
	}
	am = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[94])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[97])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bx, J, by)
	a = m.M
	if r == 0 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
t:
	bE = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[98])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ar == 0 {
		goto Q
	}
	bG = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	d = bG
R:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto J
	}
	if 1073741823 < z {
		goto u
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bI = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[96])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if au == 0 {
		goto S
	}
	bK = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	o = bK
T:
	if o == 0 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G12
	if bM == bN {
		goto U
	}
	s = d
	az = b + 60
	p = 0
	aA = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aB = 0
	A = Fn8310(m, s, az, aA, aB)
	a = m.M
	if p == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bO = m.G5
	if A == 0 {
		B = bO
		goto f
	}
	bP = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aI {
		e = A
		goto h
	}
	bQ = m.G5
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aJ
	if aJ != 0 {
		e = A
		goto h
	}
	bR = m.G5
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = A
h:
	bS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[93])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aL == 0 {
		goto W
	}
	bU = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, e)
	a = m.M
	aM = bU
X:
	if 0 <= aM {
		goto Y
	}
	k = 1622
	i = e
	goto a
P:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto Z
	}
	bz = m.G22
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.G5
	bC = m.Env.PyErr_GivenExceptionMatches(m, ao, bA)
	a = m.M
	if bC == 0 {
		B = bB
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	bD = m.G5
	ap = Fn8328(m, J)
	a = m.M
	if ap == 0 {
		B = bD
		goto f
	}
	f = ap
	goto t
Q:
	bH = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	d = bH
	goto R
S:
	bL = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	o = bL
	goto T
U:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aw + 1
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	s = K
	az = b + 56
	p = L
	aA = 2
	goto V
W:
	bV = m.Env.PyObject_SetAttr(m, c, aK, e)
	a = m.M
	aM = bV
	goto X
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		h = e
		goto c
	}
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	C = e
	N = aO
	O = e
	goto p
}
func Fn9244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, j, y, q, z, r, A, af, ag, s, B, t, C int32
	var k, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, c, I, ar, J, as, K, at, au, f, av, aw int32
	var L, N, O, P, Q, R, S, T, g, U, V, l, W, X, h, n int32
	var ax, ay, az, o, Y, Z, p, aa, ab, ac, i int32
	var aA int64
	_, _ = aj, az
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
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
	y = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn9155(m, ac+86397, 269, ac+2093)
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
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 86470
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+124861, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	ar = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[101])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if K == 0 {
		goto t
	}
	at = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	f = at
u:
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if L == 0 {
		goto f
	}
	g = L
w:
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = g
	goto d
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto x
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
y:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto y
	}
	w = F
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
z:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto A
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn9212(m, l3, y, b+56, b+72, l2, j, ak+86470)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn9212(m, l3, y, b+56, b+72, l2, j, af+86470)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
A:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto z
	}
	goto e
t:
	au = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	f = au
	goto u
f:
	T = m.G1
	Fn9155(m, T+86397, 270, T+2093)
	a = m.M
	g = 0
	goto w
v:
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
func Fn9834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, N, a5, t, O, C, P, D, Q, a6, a7, E, R, F, S int32
	var u, a8, a9, ba, bb, bc, T, G, H, U, bd, V, W, I, j, k int32
	var be, bf, bg, bh, X, bi, Y, h, e, bj, Z, bk, bl, g, aa, ab int32
	var v, ac, ad, ae, af, ag, bm, J, bn, o, ah, ai, bo, bp, bq, aj int32
	var ak, al, f, br, am, bs, an, bt, bu, c, ao, ap, aq, ar, bv, bw int32
	var l, as, at, au, av, bx, by, p, aw, ax, bz, bA, K, L, ay, az int32
	var aA, aB, n, q, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, w int32
	var aN, aO, aP, aQ, aR, aS, aT, d, aU, i, x, aV, aW, y, aX, aY int32
	var r, z, bB, bC, bD, A, aZ, a0, B, a1, a2, a3, s int32
	var bE int64
	_, _ = ba, bD
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bE = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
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
	O = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+124861, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a3 = m.G1
	Fn9657(m, a3+100508, 1936, a3+2429)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+124861, b+32)
	a = m.M
	goto c
E:
	r = j + 2
	goto b
F:
	r = j + 3
	goto b
f:
	bi = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[105])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Z == 0 {
		goto G
	}
	bk = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	g = bk
H:
	aa = 1937
	if g == 0 {
		d = aa
		goto a
	}
	ab = m.Env.PyObject_IsInstance(m, h, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab == -1 {
		goto I
	}
	if 1073741823 < v {
		goto n
	}
	ac = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ab != 0 {
		goto J
	}
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto h
	}
	af = m.G17
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		s = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		s = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = i
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto K
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
L:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd == 0 {
		r = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto L
	}
	I = V
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = I
	k = b + 56 + I<<2
M:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		r = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto N
	}
	r = j + 1
	goto b
B:
	bb = m.G1
	bc = Fn9762(m, l3, O, b+64, b+56, l2, t, bb+100969)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a6 = m.G1
	a7 = Fn9762(m, l3, O, b+64, b+56, l2, t, a6+100969)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
N:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto F
	}
	X = j + 4
	if X != 2 {
		j = X
		k = k + 16
		goto M
	}
	goto f
G:
	bl = m.Env.PyObject_GetAttr(m, e, Y)
	a = m.M
	g = bl
	goto H
a:
	aU = m.G1
	Fn9657(m, aU+100508, d, aU+2429)
	a = m.M
	i = 0
	goto h
p:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	d = aT
	goto a
j:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[106])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto S
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	c = bt
T:
	if c == 0 {
		w = f
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
U:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	l = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
V:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	p = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if p == 0 {
		w = l
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G12
	if bz == bA {
		goto W
	}
	n = 0
	q = c
	aC = b + 68
	aD = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aE = Fn9643(m, q, aC, aD)
	a = m.M
	if n == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if aE != 0 {
		i = aE
		goto h
	}
	d = 1940
	goto a
I:
	if 1073741823 < v {
		d = aa
		goto a
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = 1937
	if ak == 0 {
		aS = g
		aT = al
		goto p
	}
	d = al
	goto a
J:
	ag = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[108])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	bn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bm, J, bn)
	a = m.M
	if o == 0 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
	goto j
Y:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto y
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ai, bp)
	a = m.M
	if bq != 0 {
		goto Z
	}
	d = 1940
	goto a
y:
	aj = Fn9660(m, J)
	a = m.M
	if aj != 0 {
		f = aj
		goto j
	}
	d = 1940
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
S:
	bu = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	c = bu
	goto T
t:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto aa
	}
	d = 1940
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if c != 0 {
		goto t
	}
	d = 1940
	goto a
W:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
ab:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	n = L
	q = K
	aC = b + 64
	aD = 3
	goto X
aa:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = 1940
	if aQ != 0 {
		d = aR
		goto a
	}
	aS = c
	aT = aR
	goto p
}
func Fn10728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aT, b, g, H, l, aU, aV, d, aW, L, aX, N, I, aY, aZ int32
	var O, a0, a1, a2, a3, P, a4, a5, a6, a7, Q, a8, a9, ba, bb, R int32
	var bc, bd, be, bf, S, bg, bh, bi, n, bj, bk, T, U, bl, h, bm int32
	var bn, V, W, bo, i, bp, bq, X, Y, br, bs, e, bt, Z, bu, aa int32
	var bv, bw, bx, f, by, ab, bz, ac, bA, bB, ad, bC, c, bD, ae, af int32
	var bE, ag, bF, ah, J, bG, bH, o, bI, bJ, bK, ai, aj, p, ak, al int32
	var q, am, an, r, ao, ap, s, aq, ar, t, as, at, u, au, av, v int32
	var aw, ax, w, ay, az, aA, j, x, bL, aB, aC, y, aD, aE, z, aF int32
	var aG, A, aH, aI, B, aJ, aK, C, aL, aM, D, aN, aO, E, aP, aQ int32
	var bM, F, aR, bN, aS, bO, bP, k int32
	var G, bQ, bR, bS, bT, bU int64
	_ = bK
	K = 0
	aT = m.G0
	b = aT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	g = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	if l3 == K {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H <= -1 {
		goto a
	}
	if H == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	l = 0
	aU = m.G1
	aV = Fn10720(m, l3, l1+l2<<2, b+32, l, b+80, l, H, aU+16631, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV < l {
		goto y
	}
	if d != 0 {
		I = d
		goto z
	}
	aW = m.G18
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < L {
		goto A
	}
	aX = m.G18
	*(*int32)(unsafe.Add(a, uint32(aX))) = L + 1
A:
	N = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	I = N
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aY != 0 {
		goto B
	}
	aZ = m.G18
	O = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < O {
		goto C
	}
	a0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a0))) = O + 1
C:
	a1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a2 != 0 {
		goto D
	}
	a3 = m.G18
	P = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < P {
		goto E
	}
	a4 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a4))) = P + 1
E:
	a5 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 != 0 {
		goto F
	}
	a7 = m.G17
	Q = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Q {
		goto G
	}
	a8 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a8))) = Q + 1
G:
	a9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
F:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba != 0 {
		goto H
	}
	bb = m.G17
	R = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < R {
		goto I
	}
	bc = m.G17
	*(*int32)(unsafe.Add(a, uint32(bc))) = R + 1
I:
	bd = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if be != 0 {
		goto J
	}
	bf = m.G17
	S = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < S {
		goto K
	}
	bg = m.G17
	*(*int32)(unsafe.Add(a, uint32(bg))) = S + 1
K:
	bh = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
J:
	bi = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj != 0 {
		h = n
		goto L
	}
	if 1073741823 < n {
		U = n
		goto M
	}
	bk = m.G5
	T = n + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = T
	U = T
M:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	h = U
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bm != 0 {
		i = h
		goto N
	}
	if 1073741823 < h {
		W = h
		goto O
	}
	bn = m.G5
	V = h + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = V
	W = V
O:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	i = W
N:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp != 0 {
		j = I
		x = i
		goto t
	}
	if 1073741823 < i {
		Y = i
		goto P
	}
	bq = m.G5
	X = i + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = X
	Y = X
P:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	j = I
	x = Y
t:
	if 1073741823 < x {
		goto Q
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = x + 1
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bM = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		k = bM
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	bN = m.G5
	if 1073741823 < aR {
		k = bN
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	bO = m.G5
	if aS != 0 {
		k = bO
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bP = m.G5
	k = bP
b:
	m.G0 = b + 128
	return k
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto p
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	aA = m.G1
	Fn10601(m, aA+16607, 141, aA+2275)
	a = m.M
	k = 0
	goto b
y:
	if d == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 16631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, o+124861, b)
	a = m.M
	goto a
r:
	if l2 != 0 {
		goto s
	}
	bs = m.G18
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	if e < 1073741824 {
		goto R
	}
	bt = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
S:
	bu = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
v:
	bw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = m.G17
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	if f < 1073741824 {
		goto T
	}
	by = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
U:
	bz = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
w:
	bB = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	ad = 1073741824
	bC = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bC)))
	if c < ad {
		goto V
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	af = c
W:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	J = af
x:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	bH = m.G18
	j = bH
	x = J
	goto t
X:
	aa = m.G18
	*(*int32)(unsafe.Add(a, uint32(aa))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	if 1073741821 < e {
		goto v
	}
	bv = m.G18
	*(*int32)(unsafe.Add(a, uint32(bv))) = e + 3
	goto v
R:
	Z = m.G18
	*(*int32)(unsafe.Add(a, uint32(Z))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if e != 1073741823 {
		goto X
	}
	goto S
Y:
	ac = m.G17
	*(*int32)(unsafe.Add(a, uint32(ac))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if 1073741821 < f {
		goto w
	}
	bA = m.G17
	*(*int32)(unsafe.Add(a, uint32(bA))) = f + 3
	goto w
T:
	ab = m.G17
	*(*int32)(unsafe.Add(a, uint32(ab))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	if f != 1073741823 {
		goto Y
	}
	goto U
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	if 1073741821 < c {
		J = 1073741824
		goto x
	}
	bF = m.G5
	ah = c + 3
	*(*int32)(unsafe.Add(a, uint32(bF))) = ah
	J = ah
	goto x
V:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	if c != 1073741823 {
		goto Z
	}
	af = ad
	goto W
}
