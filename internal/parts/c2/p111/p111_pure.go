//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p110"
	"unsafe"
)

func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, bg, b, Y, F, G, Z, H, aa, I, ab, bh, bi, ac, bj, ad int32
	var bk, ae, t, bl, J, bm, u, af, K, L, ag, N, ah, bn, ai, bo int32
	var aj, i, bp, ak, al, bq, br, bs, j, am, bt, bu, bv, O, bw, k int32
	var an, bx, ao, ap, by, bz, bA, P, bB, Q, l, aq, bC, bD, ar, bE int32
	var R, bF, n, as, at, bG, bH, bI, au, e, bJ, bK, S, T, av, aw int32
	var ax, ay, g, o, az, aA, aB, v, aC, aD, aE, aF, aG, aH, aI, bL int32
	var U, bM, p, aJ, aK, bN, bO, bP, aL, d, bQ, aM, bR, aN, bS, bT int32
	var f, w, aO, bU, bV, V, W, aP, aQ, aR, aS, q, aT, h, aU, aV int32
	var aW, aX, aY, aZ, X, a0, c, a1, r, x, a2, a3, y, a4, a5, z int32
	var a6, a7, a8, A, bW, bX, bY, B, a9, ba, C, bb, bc, D, bd, be int32
	var bf, s int32
	var bZ, b0 int64
	_, _, _ = bp, bs, bY
	E = 0
	bg = m.G0
	b = bg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	if l3 == E {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto f
	}
	if F == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 62126
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bp = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	ak = i + 6745
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto J
	}
	al = 3
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, i+124861, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	bf = m.G1
	Fn435(m, bf+62087, 396, bf+2336)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 62126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, A+124861, b+32)
	a = m.M
	goto f
b:
	am = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if k == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if an < 1073741824 {
		goto M
	}
	bx = m.G5
	if k == bx {
		goto i
	}
c:
	aI = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	bM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bL, U, bM)
	a = m.M
	if p == 0 {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		d = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
	d = p
s:
	bQ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aN == 0 {
		goto O
	}
	bS = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, d, aM)
	a = m.M
	f = bS
P:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto Q
	}
	if 1073741823 < w {
		goto t
	}
	aO = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G12
	if bU == bV {
		goto R
	}
	q = f
	aT = b + 80 | 4
	h = 0
	aU = -2147483645
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aV = Fn445(m, q, aT, aU)
	a = m.M
	if h == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aV != 0 {
		r = aV
		goto T
	}
	c = 410
a:
	a1 = m.G1
	Fn435(m, a1+62087, c, a1+2336)
	a = m.M
	r = 0
T:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		s = r
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		s = r
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		s = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = r
	goto e
n:
	switch l2 + -2 {
	case 0:
		K = E
		goto v
	case 1:
		goto U
	default:
		goto G
	}
o:
	bh = m.G1
	bi = Fn540(m, l3, l1+l2<<2, b+80, b+64, l2, F, bh+62126)
	a = m.M
	if bi < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		t = ac
		goto V
	}
	bj = m.G18
	ad = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ad {
		goto W
	}
	bk = m.G18
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad + 1
W:
	ae = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	t = ae
V:
	if 1 < uint32(l2) {
		j = t
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bl == 0 {
		a8 = l2
		goto r
	}
	J = l2 + 1
	if J == 2 {
		j = t
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+64+J<<2)))
	if bm == 0 {
		a8 = J
		goto r
	}
	j = t
	goto b
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto p
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto q
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	if K != 0 {
		j = K
		goto b
	}
	bn = m.G18
	ai = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ai {
		goto ac
	}
	bo = m.G18
	*(*int32)(unsafe.Add(a, uint32(bo))) = ai + 1
ac:
	aj = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	j = aj
	goto b
U:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	K = u
	goto v
H:
	ak = i + 7219
	goto I
J:
	al = 2
	goto K
i:
	ar = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bE, R, bF)
	a = m.M
	if n == 0 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		e = n
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
	e = n
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = m.G12
	if bJ == bK {
		goto af
	}
	g = 0
	o = e
	az = b + 84
	aA = -2147483648
ag:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	v = Fn445(m, o, az, aA)
	a = m.M
	if g == aB {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if v != 0 {
		goto ah
	}
	c = 409
	goto a
y:
	if 1073741823 < Q {
		goto z
	}
	aq = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bC = m.G5
	if l == bC {
		goto i
	}
	goto c
L:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto A
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ap, bz)
	a = m.M
	if bA != 0 {
		goto ai
	}
	c = 408
	goto a
M:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	Q = ao
	l = k
	goto y
A:
	P = Fn452(m, O)
	a = m.M
	if P != 0 {
		goto aj
	}
	c = 408
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bB
	l = P
	goto y
z:
	bD = m.G5
	if l != bD {
		goto c
	}
	goto i
ae:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto B
	}
	bG = m.G22
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, at, bH)
	a = m.M
	if bI != 0 {
		goto ak
	}
	c = 409
	goto a
B:
	au = Fn452(m, R)
	a = m.M
	if au != 0 {
		e = au
		goto w
	}
	c = 409
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
al:
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
am:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto C
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	g = T
	o = S
	az = b + 80
	aA = 1
	goto ag
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
N:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto D
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aK, bO)
	a = m.M
	if bP != 0 {
		goto an
	}
	c = 410
	goto a
D:
	aL = Fn452(m, U)
	a = m.M
	if aL != 0 {
		d = aL
		goto s
	}
	c = 410
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
O:
	bT = m.Env.PyObject_GetAttr(m, d, aM)
	a = m.M
	f = bT
	goto P
Q:
	X = 410
	if 1073741823 < w {
		c = X
		goto a
	}
	a0 = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = X
	goto a
R:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ + 1
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	q = V
	aT = b + 80
	h = W
	aU = 4
	goto S
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, F, l, n, p, G, H, d, h, I, J, K, i, q int32
	var c, L, N, r, j, O, P, Q, s, t, u, e, R, v, w, x int32
	var y, z, f, k, A, B, C, g int32
	var S int64
	var D float64
	_, _ = K, Q
	o = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	F = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == o {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94705
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125320
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+124861, b)
	a = m.M
a:
	C = m.G1
	Fn609(m, C+94638, 413, C+1887)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		g = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		g = f
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = f
	goto b
h:
	Fn594(m, y)
	a = m.M
	z = m.G1
	Fn609(m, z+94638, 415, z+1887)
	a = m.M
	f = 0
	goto g
i:
	y = 0
	goto h
c:
	D = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(D, float64(-1)) != 0 {
		goto m
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		y = e
		goto h
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	x = m.Env.PyFloat_FromDouble(m, D)
	a = m.M
	if x != 0 {
		f = x
		goto g
	}
	goto i
n:
	u = m.Env.PyNumber_Long(m, c)
	a = m.M
	if u == 0 {
		goto i
	}
	e = u
	goto c
o:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = m.G26
	if L != N {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	e = c
	goto c
e:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto d
f:
	G = m.G1
	H = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, l, G+94705)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 94705
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125320
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+124861, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
}
func Fn1205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, bg, b, T, D, E, U, F, V, G, W, bh, bi, X, bj, Y int32
	var bk, Z, r, bl, H, bm, s, aa, I, J, ab, K, ac, bn, ad, bo int32
	var ae, j, bp, af, ag, bq, br, bs, f, bt, bu, ah, bv, ai, bw, L int32
	var bx, k, aj, ak, by, bz, bA, bB, bC, al, d, bD, bE, N, O, am int32
	var an, ao, ap, g, l, aq, ar, as, t, at, au, av, aw, bF, bG, ax int32
	var bH, ay, bI, c, az, aA, bJ, bK, h, aB, aC, bL, aD, bM, P, bN int32
	var n, aE, aF, bO, bP, bQ, aG, e, bR, bS, Q, R, aH, aI, aJ, aK int32
	var aL, o, i, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, S, aX int32
	var aY, aZ, u, p, a0, a1, v, a2, a3, w, a4, a5, x, a6, a7, a8 int32
	var y, bT, bU, bV, z, a9, ba, A, bb, bc, B, bd, be, bf, q int32
	var bW, bX int64
	_, _, _ = bp, bs, bV
	C = 0
	bg = m.G0
	b = bg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	if l3 == C {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 58724
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	bp = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	af = j + 6745
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 2 {
		goto G
	}
	ag = 3
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, j+124861, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	bf = m.G1
	Fn1153(m, bf+58702, 74, bf+3864)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 58724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+124861, b+32)
	a = m.M
	goto d
a:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
I:
	bv = m.G5
	if f != bv {
		c = f
		goto g
	}
	ai = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10])))
	L = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	bx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bw, L, bx)
	a = m.M
	if k == 0 {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		d = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	d = k
r:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G12
	if bD == bE {
		goto K
	}
	g = 0
	l = d
	aq = b + 68
	ar = -2147483648
L:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	t = Fn1150(m, l, aq, ar)
	a = m.M
	if g == as {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bF = m.G5
	if t == 0 {
		S = bF
		goto i
	}
	bG = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ax {
		c = t
		goto g
	}
	bH = m.G5
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ay
	if ay != 0 {
		c = t
		goto g
	}
	bI = m.G5
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	c = t
g:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
M:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bK, b+64, int32(-2147483647), aA)
	a = m.M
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
	if h != 0 {
		goto N
	}
	aX = c
	aY = 90
O:
	aZ = m.G1
	Fn1153(m, aZ+58702, aY, aZ+3864)
	a = m.M
	u = aX
	p = 0
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = p
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		q = p
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = p
	goto c
m:
	switch l2 + -2 {
	case 0:
		I = C
		goto v
	case 1:
		goto Q
	default:
		goto D
	}
n:
	bh = m.G1
	bi = Fn1199(m, l3, l1+l2<<2, b+64, b+80, l2, D, bh+58724)
	a = m.M
	if bi < 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X != 0 {
		r = X
		goto R
	}
	bj = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Y {
		goto S
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y + 1
S:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	r = Z
R:
	if 1 < uint32(l2) {
		f = r
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bl == 0 {
		a8 = l2
		goto q
	}
	H = l2 + 1
	if H == 2 {
		f = r
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+80+H<<2)))
	if bm == 0 {
		a8 = H
		goto q
	}
	f = r
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if I != 0 {
		f = I
		goto a
	}
	bn = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ad {
		goto Y
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = ae
	goto a
Q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	I = s
	goto v
E:
	af = j + 7219
	goto F
G:
	ag = 2
	goto H
i:
	aX = S
	aY = 89
	goto O
J:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto aa
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.G5
	bB = m.Env.PyErr_GivenExceptionMatches(m, ak, bz)
	a = m.M
	if bB == 0 {
		S = bA
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	bC = m.G5
	al = Fn1155(m, L)
	a = m.M
	if al == 0 {
		S = bC
		goto i
	}
	d = al
	goto r
K:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
ab:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	g = O
	l = N
	aq = b + 64
	ar = 1
	goto L
N:
	bL = m.Env.PyObject_SetItem(m, h, bu, bt)
	a = m.M
	if 0 <= bL {
		goto ad
	}
	aS = 91
ae:
	aT = m.G1
	Fn1153(m, aT+58702, aS, aT+3864)
	a = m.M
	aU = 0
af:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	u = c
	p = aU
	goto P
ad:
	aD = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[10])))
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[11])))
	bN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bM, P, bN)
	a = m.M
	if n == 0 {
		goto ag
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		e = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
	e = n
y:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = m.G12
	if bR == bS {
		goto ah
	}
	aL = b + 68
	o = e
	i = 0
	aM = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aN = Fn1150(m, o, aL, aM)
	a = m.M
	if i == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aN != 0 {
		aU = aN
		goto af
	}
A:
	aS = 92
	goto ae
ag:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto aj
	}
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aF, bP)
	a = m.M
	if bQ == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aG = Fn1155(m, P)
	a = m.M
	if aG == 0 {
		goto A
	}
	e = aG
	goto y
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + 1
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aL = b + 64
	o = Q
	i = R
	aM = 2
	goto ai
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aM, b, c, j, o, N, p, O, aN, aO, q, P, r, s, t int32
	var Q, R, u, v, S, aP, T, U, aQ, aR, w, V, x, W, aS, X int32
	var aT, aU, aV, aW, Y, aX, aY, aZ, a0, Z, a1, a2, a3, a4, aa, a5 int32
	var a6, a7, a8, ab, a9, ba, bb, bc, ac, bd, be, bf, bg, ad, bh, bi int32
	var bj, bk, ae, bl, bm, bn, bo, af, bp, bq, br, bs, ag, bt, bu, bv int32
	var bw, ah, bx, by, ai, aj, y, z, bz, ak, al, A, d, e, bA, bB int32
	var bC, bD, am, B, an, ao, C, ap, bE, aq, bF, bG, bH, f, bI, ar int32
	var as, bJ, at, bK, bL, au, D, bM, bN, av, g, bO, aw, ax, ay, bP int32
	var bQ, bR, bS, bT, E, bU, bV, az, bW, bX, F, bY, bZ, aA, b0, b1 int32
	var G, b2, b3, aB, b4, b5, H, b6, b7, aC, b8, b9, I, ca, cb, cc int32
	var cd, aD, ce, J, k, aE, aF, cf, aG, h, l, cg, ch, ci, K, n int32
	var aH, aI, aJ, aK, aL int32
	var i, cj, ck, cl, cm, cn, co int64
	_, _, _ = bO, bR, ci
	L = 0
	aM = m.G0
	b = aM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	c = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == L {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10657
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	aw = g + 6745
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto q
	}
	ax = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto s
	}
	ay = g + 27635
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, g+124861, b)
	a = m.M
b:
	K = 0
u:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if n == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aJ = K + 4
	if aJ != 44 {
		K = aJ
		goto u
	}
	aK = m.G1
	Fn1387(m, aK+10621, 182, aK+4222)
	a = m.M
	aL = 0
v:
	m.G0 = b + 160
	return aL
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10657
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125320
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, l+124861, b+32)
	a = m.M
	goto b
w:
	h = d + 2
	goto a
x:
	h = d + 3
	goto a
c:
	cd = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aD {
		goto y
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aD + 1
y:
	J = 0
z:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if k == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	cf = m.G5
	aG = J + 4
	if aG != 44 {
		J = aG
		goto z
	}
	aL = cf
	goto v
i:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	if 1073741823 < E {
		goto A
	}
	bV = m.G5
	az = E + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = az
	F = az
B:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	if 1073741823 < F {
		goto C
	}
	bZ = m.G5
	aA = F + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aA
	G = aA
D:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
	if 1073741823 < G {
		goto E
	}
	b3 = m.G5
	aB = G + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = aB
	H = aB
F:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	if 1073741823 < H {
		goto G
	}
	b7 = m.G5
	aC = H + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aC
	I = aC
H:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	if 1073741823 < I {
		goto I
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = I + 1
I:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	goto c
j:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	E = bT
	goto i
f:
	switch l2 + -1 {
	case 0:
		ao = 1
		goto k
	case 1:
		goto J
	default:
		goto n
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if aO&4 == 0 {
		goto K
	}
	q = l2 << 2
	P = l1 + q
	r = b + 64 + q
	s = 0
L:
	t = s << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R == 0 {
		goto M
	}
	u = b + 112 + q
	v = r + 4
	S = R
N:
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if aP == Q {
		goto O
	}
	T = 4
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		u = u + T
		v = v + T
		S = U
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aQ = m.G1
	aR = Fn1434(m, Q, b+64, r, b+156, aQ+10657)
	a = m.M
	switch aR + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto P
	}
l:
	X = s + 1
	if X != j {
		s = X
		goto L
	}
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		goto R
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
S:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ != 0 {
		goto T
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto U
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
U:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 != 0 {
		goto V
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto W
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
W:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a7 != 0 {
		goto X
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
Y:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
X:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bb != 0 {
		goto Z
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto aa
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
aa:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bf != 0 {
		goto ab
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ac
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ac:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj != 0 {
		goto ad
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ae
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ae:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bn != 0 {
		goto af
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto ag
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
ag:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
af:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br != 0 {
		goto ah
	}
	bs = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ag {
		goto ai
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ag + 1
ai:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bv != 0 {
		goto aj
	}
	bw = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ah {
		goto ak
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ah + 1
ak:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
aj:
	if 0 < l2 {
		goto c
	}
	ai = (1 - l2) & 3
	if ai == 0 {
		A = l2
		goto al
	}
	aj = ai
	y = l2
	z = b + 112 + l2<<2
am:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if bz == 0 {
		h = y
		goto a
	}
	ak = y + 1
	al = aj + -1
	if al != 0 {
		aj = al
		y = ak
		z = z + 4
		goto am
	}
	A = ak
al:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = A
	e = b + 112 + A<<2
an:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA == 0 {
		h = d
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bB != 0 {
		goto ao
	}
	h = d + 1
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	goto h
K:
	aT = m.G1
	aU = Fn1435(m, l3, b+64, b+112, l2, j, aT+10657, 1)
	a = m.M
	if aU < 0 {
		goto b
	}
	goto Q
P:
	x = *(*int32)(unsafe.Add(a, uint32(P+t)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aS<<2))) = x
	goto l
O:
	w = *(*int32)(unsafe.Add(a, uint32(P+t)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
as:
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	goto l
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bC == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bD == 0 {
		goto x
	}
	am = d + 4
	if am != 1 {
		d = am
		e = e + 16
		goto an
	}
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	if ao == 0 {
		goto au
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto av
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
av:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
au:
	bH = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	if f < 1073741824 {
		goto aw
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
ax:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	D = bJ
ay:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	if 1073741823 < D {
		goto j
	}
	bN = m.G5
	av = D + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	E = av
	goto i
J:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	ao = 0
	goto k
aA:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	if f < 1073741822 {
		goto aB
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	goto j
aw:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	if f != 1073741823 {
		goto aA
	}
	goto ax
aB:
	bL = m.G5
	au = f + 3
	*(*int32)(unsafe.Add(a, uint32(bL))) = au
	D = au
	goto ay
o:
	aw = g + 7219
	goto p
q:
	ax = 1
	goto r
s:
	ay = g + 125320
	goto t
A:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	F = bX
	goto B
C:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	G = b1
	goto D
E:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	H = b5
	goto F
G:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	I = b9
	goto H
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aM, b, c, j, o, N, p, O, aN, aO, q, P, r, s, t int32
	var Q, R, u, v, S, aP, T, U, aQ, aR, w, V, x, W, aS, X int32
	var aT, aU, aV, aW, Y, aX, aY, aZ, a0, Z, a1, a2, a3, a4, aa, a5 int32
	var a6, a7, a8, ab, a9, ba, bb, bc, ac, bd, be, bf, bg, ad, bh, bi int32
	var bj, bk, ae, bl, bm, bn, bo, af, bp, bq, br, bs, ag, bt, bu, bv int32
	var bw, ah, bx, by, ai, aj, y, z, bz, ak, al, A, d, e, bA, bB int32
	var bC, bD, am, B, an, ao, C, ap, bE, aq, bF, bG, bH, f, bI, ar int32
	var as, bJ, at, bK, bL, au, D, bM, bN, av, g, bO, aw, ax, ay, bP int32
	var bQ, bR, bS, bT, E, bU, bV, az, bW, bX, F, bY, bZ, aA, b0, b1 int32
	var G, b2, b3, aB, b4, b5, H, b6, b7, aC, b8, b9, I, ca, cb, cc int32
	var cd, aD, ce, J, k, aE, aF, cf, aG, h, l, cg, ch, ci, K, n int32
	var aH, aI, aJ, aK, aL int32
	var i, cj, ck, cl, cm, cn, co int64
	_, _, _ = bO, bR, ci
	L = 0
	aM = m.G0
	b = aM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	c = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == L {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10657
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	aw = g + 6745
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto q
	}
	ax = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto s
	}
	ay = g + 27635
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, g+124861, b)
	a = m.M
b:
	K = 0
u:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if n == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aJ = K + 4
	if aJ != 44 {
		K = aJ
		goto u
	}
	aK = m.G1
	Fn1387(m, aK+10576, 248, aK+4222)
	a = m.M
	aL = 0
v:
	m.G0 = b + 160
	return aL
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10657
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125320
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, l+124861, b+32)
	a = m.M
	goto b
w:
	h = d + 2
	goto a
x:
	h = d + 3
	goto a
c:
	cd = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aD {
		goto y
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aD + 1
y:
	J = 0
z:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if k == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	cf = m.G5
	aG = J + 4
	if aG != 44 {
		J = aG
		goto z
	}
	aL = cf
	goto v
i:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	if 1073741823 < E {
		goto A
	}
	bV = m.G5
	az = E + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = az
	F = az
B:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	if 1073741823 < F {
		goto C
	}
	bZ = m.G5
	aA = F + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aA
	G = aA
D:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
	if 1073741823 < G {
		goto E
	}
	b3 = m.G5
	aB = G + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = aB
	H = aB
F:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	if 1073741823 < H {
		goto G
	}
	b7 = m.G5
	aC = H + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aC
	I = aC
H:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	if 1073741823 < I {
		goto I
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = I + 1
I:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	goto c
j:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	E = bT
	goto i
f:
	switch l2 + -1 {
	case 0:
		ao = 1
		goto k
	case 1:
		goto J
	default:
		goto n
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if aO&4 == 0 {
		goto K
	}
	q = l2 << 2
	P = l1 + q
	r = b + 64 + q
	s = 0
L:
	t = s << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R == 0 {
		goto M
	}
	u = b + 112 + q
	v = r + 4
	S = R
N:
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if aP == Q {
		goto O
	}
	T = 4
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		u = u + T
		v = v + T
		S = U
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aQ = m.G1
	aR = Fn1434(m, Q, b+64, r, b+156, aQ+10657)
	a = m.M
	switch aR + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto P
	}
l:
	X = s + 1
	if X != j {
		s = X
		goto L
	}
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		goto R
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
S:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ != 0 {
		goto T
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto U
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
U:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 != 0 {
		goto V
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto W
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
W:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a7 != 0 {
		goto X
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
Y:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
X:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bb != 0 {
		goto Z
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto aa
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
aa:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bf != 0 {
		goto ab
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ac
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ac:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj != 0 {
		goto ad
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ae
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ae:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bn != 0 {
		goto af
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto ag
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
ag:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
af:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br != 0 {
		goto ah
	}
	bs = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ag {
		goto ai
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ag + 1
ai:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bv != 0 {
		goto aj
	}
	bw = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ah {
		goto ak
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ah + 1
ak:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
aj:
	if 0 < l2 {
		goto c
	}
	ai = (1 - l2) & 3
	if ai == 0 {
		A = l2
		goto al
	}
	aj = ai
	y = l2
	z = b + 112 + l2<<2
am:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if bz == 0 {
		h = y
		goto a
	}
	ak = y + 1
	al = aj + -1
	if al != 0 {
		aj = al
		y = ak
		z = z + 4
		goto am
	}
	A = ak
al:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = A
	e = b + 112 + A<<2
an:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA == 0 {
		h = d
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bB != 0 {
		goto ao
	}
	h = d + 1
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	goto h
K:
	aT = m.G1
	aU = Fn1435(m, l3, b+64, b+112, l2, j, aT+10657, 1)
	a = m.M
	if aU < 0 {
		goto b
	}
	goto Q
P:
	x = *(*int32)(unsafe.Add(a, uint32(P+t)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aS<<2))) = x
	goto l
O:
	w = *(*int32)(unsafe.Add(a, uint32(P+t)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
as:
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	goto l
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bC == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bD == 0 {
		goto x
	}
	am = d + 4
	if am != 1 {
		d = am
		e = e + 16
		goto an
	}
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	if ao == 0 {
		goto au
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto av
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
av:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
au:
	bH = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	if f < 1073741824 {
		goto aw
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
ax:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	D = bJ
ay:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	if 1073741823 < D {
		goto j
	}
	bN = m.G5
	av = D + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	E = av
	goto i
J:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	ao = 0
	goto k
aA:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	if f < 1073741822 {
		goto aB
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	goto j
aw:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	if f != 1073741823 {
		goto aA
	}
	goto ax
aB:
	bL = m.G5
	au = f + 3
	*(*int32)(unsafe.Add(a, uint32(bL))) = au
	D = au
	goto ay
o:
	aw = g + 7219
	goto p
q:
	ax = 1
	goto r
s:
	ay = g + 125320
	goto t
A:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	F = bX
	goto B
C:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	G = b1
	goto D
E:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	H = b5
	goto F
G:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	I = b9
	goto H
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, j, bj, k, A, ab, B, ac, C, ad, D, ae, E, af, bk int32
	var bl, F, ag, G, H, I, ah, ai, J, K, aj, bm, ak, al, bn, bo int32
	var L, am, N, an, bp, ao, bq, br, ap, bs, aq, bt, ar, l, bu, bv int32
	var O, as, bw, bx, P, at, by, bz, au, bA, bB, av, Q, aw, R, bC int32
	var ax, ay, S, c, d, bD, bE, bF, bG, az, f, T, aA, aB, U, aC int32
	var aD, aE, n, aF, aG, V, aH, W, aI, X, aJ, bH, aK, bI, aL, aM int32
	var bJ, Y, aN, bK, Z, aO, bL, aP, bM, bN, e, bO, aQ, bP, o, aR int32
	var aS, p, aT, aU, aV, aW, q, aX, aY, r, aZ, a0, bQ, s, a1, bR int32
	var a2, bS, bT, g, bU, a3, a4, bV, bW, bX, h, t, bY, bZ, b0, u int32
	var a5, a6, v, a7, a8, w, a9, ba, x, bb, bc, y, bd, be, z, bf int32
	var bg, bh, i int32
	var aa, b1, b2, b3 int64
	_, _, _ = bU, bX, b0
	bi = m.G0
	b = bi - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	j = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 40362
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	bU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	a3 = g + 6745
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 2 {
		goto D
	}
	a4 = 5
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, g+124861, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bh = m.G1
	Fn1491(m, bh+40324, 540, bh+4270)
	a = m.M
	i = 0
d:
	m.G0 = b + 128
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, t+124861, b+32)
	a = m.M
	goto b
F:
	h = c + 2
	goto a
G:
	h = c + 3
	goto a
e:
	bO = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aQ {
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aQ + 1
H:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bQ = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		i = bQ
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = m.G5
	if 1073741823 < a1 {
		i = bR
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	bS = m.G5
	if a2 != 0 {
		i = bS
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bT = m.G5
	i = bT
	goto d
o:
	f = 1
	switch l2 + -2 {
	case 0:
		aG = f
		V = 0
		aH = f
		goto v
	case 1:
		aD = f
		aE = f
		goto w
	case 2:
		aB = f
		goto x
	case 3:
		goto I
	default:
		goto A
	}
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl&4 == 0 {
		goto J
	}
	F = l2 << 2
	ag = l1 + F
	G = b + 64 + F
	H = 0
K:
	I = H << 2
	ah = *(*int32)(unsafe.Add(a, uint32(l3+16+I)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 0 {
		goto L
	}
	J = G + 4
	K = b + 96 + F
	aj = ai
M:
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bm == ah {
		goto N
	}
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al != 0 {
		J = J + ak
		K = K + ak
		aj = al
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bn = m.G1
	bo = Fn1538(m, ah, b+64, G, b+124, bn+40362)
	a = m.M
	switch bo + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto O
	}
y:
	ao = H + 1
	if ao != k {
		H = ao
		goto K
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		l = ap
		goto Q
	}
	bs = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aq {
		goto R
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aq + 1
R:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	l = ar
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bu != 0 {
		goto S
	}
	bv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[23])))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw != 0 {
		goto U
	}
	bx = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[23])))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
U:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		goto W
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto X
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
X:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
W:
	if 1 < l2 {
		e = l
		goto e
	}
	av = (2 - l2) & 3
	if av == 0 {
		S = l2
		goto Y
	}
	Q = l2
	aw = av
	R = b + 96 + l2<<2
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if bC == 0 {
		h = Q
		goto a
	}
	ax = Q + 1
	ay = aw + -1
	if ay != 0 {
		Q = ax
		aw = ay
		R = R + 4
		goto Z
	}
	S = ax
Y:
	if uint32(l2+1) < 3 {
		e = l
		goto e
	}
	c = S
	d = b + 96 + S<<2
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD == 0 {
		h = c
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bE != 0 {
		goto ab
	}
	h = c + 1
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto q
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto r
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto s
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto t
J:
	bq = m.G1
	br = Fn1539(m, l3, b+64, b+96, l2, k, bq+40362, 1)
	a = m.M
	if br < 0 {
		goto b
	}
	goto P
O:
	N = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bp<<2))) = N
	goto y
N:
	L = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	goto y
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF == 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bG == 0 {
		goto G
	}
	az = c + 4
	if az != 2 {
		c = az
		d = d + 16
		goto aa
	}
	e = l
	goto e
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		aM = V
		goto al
	}
	bH = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aK {
		goto am
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aK + 1
am:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = aL
al:
	if aG == 0 {
		goto an
	}
	bJ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[23])))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
an:
	if aH == 0 {
		goto ap
	}
	bK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[23])))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
ap:
	bL = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aP {
		goto ar
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aP + 1
ar:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	e = aM
	goto e
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aG = aD
	V = n
	aH = aE
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	aD = 0
	aE = aB
	goto w
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	aB = 0
	goto x
B:
	a3 = g + 7219
	goto C
D:
	a4 = 2
	goto E
}
func Fn3606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, bk, Y, Z, k, t, F, aa, ab, G, bl, bm, ac, ad, ae int32
	var H, I, J, af, ag, K, ah, L, bn, ai, aj, bo, bp, N, ak, O int32
	var al, am, bq, br, n, an, ao, ap, aq, ar, as, at, au, u, av, c int32
	var aw, ax, bs, P, bt, o, ay, v, bu, bv, bw, az, aA, bx, by, bz int32
	var Q, bA, p, R, aB, aC, bB, S, bC, q, aD, aE, bD, bE, bF, aF int32
	var e, bG, aG, bH, aH, bI, bJ, d, w, aI, bK, r, bL, bM, T, bN int32
	var bO, bP, bQ, f, bR, bS, bT, bU, bV, U, aJ, aK, s, aL, aM, bW int32
	var aN, bX, V, bY, x, aO, aP, bZ, b0, b1, aQ, b2, W, b3, y, aR int32
	var aS, b4, b5, b6, aT, aU, aV, aW, aX, aY, aZ, X, a0, j, a1, a2 int32
	var g, b7, l, a3, b8, b9, a4, a5, a6, h, i, a7, z, A, a8, a9 int32
	var B, ba, bb, bc, bd, C, ca, cb, cc, D, be, bf, bg, bh, bi, E int32
	var cd int64
	_, _ = bw, cc
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bk = m.G1
	Y = 1
	if Y < l2 {
		goto C
	}
	Z = Y
D:
	k = m.Env.PyTuple_FromArray(m, l1+4, Z+-1)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto m
	}
	if l2 == 0 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
E:
	ab = 1
	if l2 < ab {
		goto G
	}
	G = ab
H:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if bm&4 == 0 {
		goto I
	}
	ac = 2
	ad = l1 + l2<<(uint(ac)%32)
	ae = G << (uint(ac) % 32)
	H = b + 72 + ae
	I = 0
J:
	J = I << 2
	af = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag == 0 {
		goto K
	}
	K = H + 4
	ah = ag
	L = b + 64 + ae
L:
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bn == af {
		goto M
	}
	ai = 4
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if aj != 0 {
		K = K + ai
		ah = aj
		L = L + ai
		goto L
	}
K:
	bo = m.G1
	bp = Fn3585(m, af, b+72, H, b+68, bo+87172)
	a = m.M
	switch bp + 1 {
	case 0:
		goto e
	default:
	case 2:
		goto N
	}
n:
	am = I + 1
	if am != t {
		I = am
		goto J
	}
O:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < l2 {
		c = n
		goto i
	}
	an = (1 - l2) & 7
	if an == 0 {
		as = l2
		goto P
	}
	ao = l2
	ap = an
Q:
	if n == 0 {
		goto o
	}
	aq = ao + 1
	ar = ap + -1
	if ar != 0 {
		ao = aq
		ap = ar
		goto Q
	}
	as = aq
P:
	if uint32(l2+6) < 7 {
		c = n
		goto i
	}
	at = as + -1
R:
	if n == 0 {
		goto o
	}
	au = at + 8
	if au != 0 {
		at = au
		goto R
	}
	c = n
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
S:
	ax = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[25])))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[26])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if o == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay < 1073741824 {
		goto U
	}
	if c == o {
		goto j
	}
	g = c
c:
	b7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	a4 = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if a4 == 0 {
		goto W
	}
	z = g
	A = a4
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		E = A
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		E = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	E = A
l:
	m.G0 = b + 80
	return E
C:
	Z = l2
	goto D
d:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bi = m.G1
	Fn3457(m, bi+87092, 128, bi+4472)
	a = m.M
	E = 0
	goto l
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125320
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, C+124861, b+32)
	a = m.M
	goto e
a:
	a7 = m.G1
	Fn3457(m, a7+87092, i, a7+4472)
	a = m.M
	z = h
	A = 0
	goto X
j:
	aC = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[25])))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[29])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if q == 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		e = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	e = q
s:
	bG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[30])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aH == 0 {
		goto Z
	}
	bI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	d = bI
aa:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto ab
	}
	if 1073741823 < w {
		goto t
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bK = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[31])))
	bL = m.G5
	if r != bL {
		goto ac
	}
	bM = m.G5
	if d != bM {
		goto f
	}
	s = 1
g:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bW = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[25])))
	if s == 0 {
		goto ad
	}
	bX = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[32])))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aN, V, bY)
	a = m.M
	if x == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= aO {
		j = x
		goto h
	}
	X = x
	a0 = aO
af:
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
	j = X
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		g = j
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = j
	goto c
v:
	if 1073741823 < R {
		goto w
	}
	aB = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if c == p {
		goto j
	}
	g = c
	goto c
T:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aA, by)
	a = m.M
	if bz != 0 {
		goto ag
	}
	h = c
	i = 134
	goto a
U:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	p = o
	R = az
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 125320
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, v+124861, b)
	a = m.M
	goto d
m:
	if l2 < 1 {
		goto ah
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c = u
	goto i
G:
	G = l2
	goto H
I:
	bq = m.G1
	br = Fn3587(m, l3, b+72, b+64, G, t, bq+87172, 1)
	a = m.M
	if br < 0 {
		goto e
	}
	goto O
N:
	O = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto n
M:
	N = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto n
x:
	Q = Fn3476(m, P)
	a = m.M
	if Q != 0 {
		goto al
	}
	h = c
	i = 134
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
al:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	p = Q
	R = bA
	goto v
w:
	if c == p {
		goto j
	}
	g = c
	goto c
b:
	h = c
	i = 135
	goto a
Y:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto am
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aE, bE)
	a = m.M
	if bF == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aF = Fn3476(m, S)
	a = m.M
	if aF == 0 {
		goto b
	}
	e = aF
	goto s
Z:
	bJ = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	d = bJ
	goto aa
y:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto b
z:
	aW = 135
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		h = c
		i = aW
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		h = c
		i = aW
		goto a
	}
	aZ = d
	goto y
ab:
	aU = 135
	if 1073741823 < w {
		h = c
		i = aU
		goto a
	}
	aV = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV == 0 {
		aZ = e
		goto y
	}
	h = c
	i = aU
	goto a
f:
	f = m.Env.PyObject_RichCompare(m, d, r, int32(2))
	a = m.M
	if f == 0 {
		goto z
	}
	bR = m.G18
	if f == bR {
		goto A
	}
	bS = m.G17
	if f == bS {
		goto A
	}
	bT = m.G5
	if f != bT {
		goto an
	}
A:
	bU = m.G18
	U = base.B2i32(f == bU)
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if U < 0 {
		goto z
	}
	s = U
	goto g
ac:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G10
	if T == bN {
		goto f
	}
	bO = m.G26
	if T != bO {
		goto ap
	}
	if d != r {
		goto f
	}
	s = 1
	goto g
ap:
	bP = m.G27
	if T != bP {
		goto f
	}
	if d == r {
		s = 1
		goto g
	}
	bQ = m.Env.PyUnicode_Equal(m, d, r)
	a = m.M
	s = base.B2i32(bQ != 0)
	goto g
an:
	bV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	U = bV
	goto ao
ad:
	b2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[33])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aN, W, b3)
	a = m.M
	if y == 0 {
		goto aq
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if aR < 1073741824 {
		X = y
		a0 = aR
		goto af
	}
	j = y
	goto h
ae:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ar
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aP, b0)
	a = m.M
	if b1 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aQ = Fn3476(m, V)
	a = m.M
	if aQ != 0 {
		j = aQ
		goto h
	}
	goto b
aq:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto as
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aS, b5)
	a = m.M
	if b6 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aT = Fn3476(m, W)
	a = m.M
	if aT == 0 {
		goto b
	}
	j = aT
	goto h
W:
	h = g
	i = 136
	goto a
}
func Fn3707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, bk, Y, Z, k, t, F, aa, ab, G, bl, bm, ac, ad, ae int32
	var H, I, J, af, ag, K, ah, L, bn, ai, aj, bo, bp, N, ak, O int32
	var al, am, bq, br, n, an, ao, ap, aq, ar, as, at, au, u, av, c int32
	var aw, ax, bs, P, bt, o, ay, v, bu, bv, bw, az, aA, bx, by, bz int32
	var Q, bA, p, R, aB, aC, bB, S, bC, q, aD, aE, bD, bE, bF, aF int32
	var e, bG, aG, bH, aH, bI, bJ, d, w, aI, bK, r, bL, bM, T, bN int32
	var bO, bP, bQ, f, bR, bS, bT, bU, bV, U, aJ, aK, s, aL, aM, bW int32
	var aN, bX, V, bY, x, aO, aP, bZ, b0, b1, aQ, b2, W, b3, y, aR int32
	var aS, b4, b5, b6, aT, aU, aV, aW, aX, aY, aZ, X, a0, j, a1, a2 int32
	var g, b7, l, a3, b8, b9, a4, a5, a6, h, i, a7, z, A, a8, a9 int32
	var B, ba, bb, bc, bd, C, ca, cb, cc, D, be, bf, bg, bh, bi, E int32
	var cd int64
	_, _ = bw, cc
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bk = m.G1
	Y = 1
	if Y < l2 {
		goto C
	}
	Z = Y
D:
	k = m.Env.PyTuple_FromArray(m, l1+4, Z+-1)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto m
	}
	if l2 == 0 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
E:
	ab = 1
	if l2 < ab {
		goto G
	}
	G = ab
H:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if bm&4 == 0 {
		goto I
	}
	ac = 2
	ad = l1 + l2<<(uint(ac)%32)
	ae = G << (uint(ac) % 32)
	H = b + 72 + ae
	I = 0
J:
	J = I << 2
	af = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag == 0 {
		goto K
	}
	K = H + 4
	ah = ag
	L = b + 64 + ae
L:
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bn == af {
		goto M
	}
	ai = 4
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if aj != 0 {
		K = K + ai
		ah = aj
		L = L + ai
		goto L
	}
K:
	bo = m.G1
	bp = Fn3585(m, af, b+72, H, b+68, bo+87172)
	a = m.M
	switch bp + 1 {
	case 0:
		goto e
	default:
	case 2:
		goto N
	}
n:
	am = I + 1
	if am != t {
		I = am
		goto J
	}
O:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < l2 {
		c = n
		goto i
	}
	an = (1 - l2) & 7
	if an == 0 {
		as = l2
		goto P
	}
	ao = l2
	ap = an
Q:
	if n == 0 {
		goto o
	}
	aq = ao + 1
	ar = ap + -1
	if ar != 0 {
		ao = aq
		ap = ar
		goto Q
	}
	as = aq
P:
	if uint32(l2+6) < 7 {
		c = n
		goto i
	}
	at = as + -1
R:
	if n == 0 {
		goto o
	}
	au = at + 8
	if au != 0 {
		at = au
		goto R
	}
	c = n
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
S:
	ax = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[25])))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[34])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if o == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay < 1073741824 {
		goto U
	}
	if c == o {
		goto j
	}
	g = c
c:
	b7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	a4 = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if a4 == 0 {
		goto W
	}
	z = g
	A = a4
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		E = A
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		E = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	E = A
l:
	m.G0 = b + 80
	return E
C:
	Z = l2
	goto D
d:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bi = m.G1
	Fn3457(m, bi+87117, 831, bi+4472)
	a = m.M
	E = 0
	goto l
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125320
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, C+124861, b+32)
	a = m.M
	goto e
a:
	a7 = m.G1
	Fn3457(m, a7+87117, i, a7+4472)
	a = m.M
	z = h
	A = 0
	goto X
j:
	aC = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[25])))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[29])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if q == 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		e = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	e = q
s:
	bG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[30])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aH == 0 {
		goto Z
	}
	bI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	d = bI
aa:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto ab
	}
	if 1073741823 < w {
		goto t
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bK = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[31])))
	bL = m.G5
	if r != bL {
		goto ac
	}
	bM = m.G5
	if d != bM {
		goto f
	}
	s = 1
g:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bW = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[25])))
	if s == 0 {
		goto ad
	}
	bX = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[35])))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aN, V, bY)
	a = m.M
	if x == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= aO {
		j = x
		goto h
	}
	X = x
	a0 = aO
af:
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
	j = X
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		g = j
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = j
	goto c
v:
	if 1073741823 < R {
		goto w
	}
	aB = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if c == p {
		goto j
	}
	g = c
	goto c
T:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aA, by)
	a = m.M
	if bz != 0 {
		goto ag
	}
	h = c
	i = 832
	goto a
U:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	p = o
	R = az
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 125320
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, v+124861, b)
	a = m.M
	goto d
m:
	if l2 < 1 {
		goto ah
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c = u
	goto i
G:
	G = l2
	goto H
I:
	bq = m.G1
	br = Fn3587(m, l3, b+72, b+64, G, t, bq+87172, 1)
	a = m.M
	if br < 0 {
		goto e
	}
	goto O
N:
	O = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto n
M:
	N = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto n
x:
	Q = Fn3476(m, P)
	a = m.M
	if Q != 0 {
		goto al
	}
	h = c
	i = 832
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
al:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	p = Q
	R = bA
	goto v
w:
	if c == p {
		goto j
	}
	g = c
	goto c
b:
	h = c
	i = 833
	goto a
Y:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto am
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aE, bE)
	a = m.M
	if bF == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aF = Fn3476(m, S)
	a = m.M
	if aF == 0 {
		goto b
	}
	e = aF
	goto s
Z:
	bJ = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	d = bJ
	goto aa
y:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto b
z:
	aW = 833
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		h = c
		i = aW
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		h = c
		i = aW
		goto a
	}
	aZ = d
	goto y
ab:
	aU = 833
	if 1073741823 < w {
		h = c
		i = aU
		goto a
	}
	aV = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV == 0 {
		aZ = e
		goto y
	}
	h = c
	i = aU
	goto a
f:
	f = m.Env.PyObject_RichCompare(m, d, r, int32(2))
	a = m.M
	if f == 0 {
		goto z
	}
	bR = m.G18
	if f == bR {
		goto A
	}
	bS = m.G17
	if f == bS {
		goto A
	}
	bT = m.G5
	if f != bT {
		goto an
	}
A:
	bU = m.G18
	U = base.B2i32(f == bU)
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if U < 0 {
		goto z
	}
	s = U
	goto g
ac:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G10
	if T == bN {
		goto f
	}
	bO = m.G26
	if T != bO {
		goto ap
	}
	if d != r {
		goto f
	}
	s = 1
	goto g
ap:
	bP = m.G27
	if T != bP {
		goto f
	}
	if d == r {
		s = 1
		goto g
	}
	bQ = m.Env.PyUnicode_Equal(m, d, r)
	a = m.M
	s = base.B2i32(bQ != 0)
	goto g
an:
	bV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	U = bV
	goto ao
ad:
	b2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[36])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aN, W, b3)
	a = m.M
	if y == 0 {
		goto aq
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if aR < 1073741824 {
		X = y
		a0 = aR
		goto af
	}
	j = y
	goto h
ae:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ar
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aP, b0)
	a = m.M
	if b1 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aQ = Fn3476(m, V)
	a = m.M
	if aQ != 0 {
		j = aQ
		goto h
	}
	goto b
aq:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto as
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aS, b5)
	a = m.M
	if b6 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aT = Fn3476(m, W)
	a = m.M
	if aT == 0 {
		goto b
	}
	j = aT
	goto h
W:
	h = g
	i = 834
	goto a
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a6, b, a7, A, B, L, C, a8, a9, j, q, ba, bb, bc, r int32
	var N, c, O, P, bd, be, e, Q, R, S, bf, bg, bh, bi, s, bj int32
	var bk, bl, T, U, V, W, X, Y, Z, D, aa, bm, bn, f, ab, ac int32
	var bo, bp, bq, br, ad, ae, af, ag, ah, E, F, ai, bs, bt, t, aj int32
	var ak, al, am, an, bu, bv, g, ao, ap, bw, bx, by, bz, aq, ar, as int32
	var at, au, bA, G, bB, n, av, aw, bC, bD, bE, ax, ay, az, bF, bG int32
	var u, aA, aB, aC, aD, h, bH, aE, bI, aF, bJ, bK, i, v, aG, bL int32
	var bM, H, I, aH, aI, aJ, aK, o, aL, k, aM, aN, w, aO, aP, aQ int32
	var aR, aS, aT, J, aU, aV, aW, aX, aY, x, y, aZ, a0, a1, a2, d int32
	var a3, l, z, a4, a5, p int32
	var bN int64
	_, _ = bc, bl
	K = 0
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	a7 = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == K {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 59910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 125320
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, s+124861, b)
	a = m.M
c:
	W = m.G1
	Fn3457(m, W+59897, 1256, W+4472)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		p = l
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		p = l
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = l
	goto d
a:
	a3 = m.G1
	Fn3457(m, a3+59897, d, a3+4472)
	a = m.M
	l = 0
	goto e
k:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	d = a1
	goto a
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		d = x
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		d = x
		goto a
	}
	a1 = x
	a2 = y
	goto k
I:
	if v <= 1073741823 {
		goto J
	}
	d = 1263
	goto a
b:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		l = aU
		goto e
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	l = aW
	goto e
f:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
K:
	if 1073741823 < E {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
L:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483647), an)
	a = m.M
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
	if g != 0 {
		goto M
	}
	d = 1262
	goto a
n:
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
N:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bt, b+56, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if t != 0 {
		goto O
	}
	d = 1261
	goto a
p:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if af == 0 {
		goto K
	}
	F = E
	goto n
r:
	x = 1260
	y = ae
	goto l
s:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if X != 0 {
		F = D
		goto n
	}
	if 1073741823 < D {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
P:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if f == 0 {
		d = S
		goto a
	}
	bo = m.G18
	if f == bo {
		goto v
	}
	bp = m.G17
	if f == bp {
		goto v
	}
	bq = m.G5
	if f != bq {
		goto Q
	}
v:
	br = m.G18
	af = base.B2i32(f == br)
	goto p
R:
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= V {
		X = V
		goto s
	}
	ae = e
	goto r
S:
	if j == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
g:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
T:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	S = 1260
	if e == 0 {
		d = S
		goto a
	}
	bf = m.G18
	if e == bf {
		goto x
	}
	bg = m.G17
	if e == bg {
		goto x
	}
	bh = m.G5
	if e != bh {
		goto R
	}
x:
	bi = m.G18
	X = base.B2i32(e == bi)
	goto s
i:
	if l2 != 1 {
		goto H
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto g
j:
	C = 0
	a8 = m.G1
	a9 = Fn3584(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, a8+59910, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 < C {
		goto S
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125320
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, q+124861, b+32)
	a = m.M
	goto c
G:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
Q:
	ad = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ad {
		af = ad
		goto p
	}
	ae = f
	goto r
O:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am == 0 {
		J = t
		goto f
	}
	goto b
M:
	bw = m.G18
	if g == bw {
		goto y
	}
	bx = m.G17
	if g == bx {
		goto y
	}
	by = m.G5
	if g != by {
		goto W
	}
y:
	bz = m.G18
	ar = base.B2i32(g == bz)
X:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if ar == 0 {
		goto Y
	}
	au = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	G = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[42])))
	bB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bA, G, bB)
	a = m.M
	if n == 0 {
		goto Z
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		h = n
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
	h = n
A:
	bH = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aF == 0 {
		goto aa
	}
	bJ = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	i = bJ
ab:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto I
	}
	if 1073741823 < v {
		goto B
	}
	aG = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bM = m.G12
	if bL == bM {
		goto ac
	}
	o = i
	aL = b + 60
	k = 0
	aM = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aN = 0
	w = Fn3468(m, o, aL, aM, aN)
	a = m.M
	if k == aN {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if w != 0 {
		goto ae
	}
	d = 1263
	goto a
W:
	aq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aq {
		ar = aq
		goto X
	}
	x = 1262
	y = g
	goto l
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
af:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto D
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if u != 0 {
		goto ag
	}
	d = 1265
	goto a
Z:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto E
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aw, bD)
	a = m.M
	if bE != 0 {
		goto ah
	}
	d = 1263
	goto a
E:
	ax = Fn3476(m, G)
	a = m.M
	if ax != 0 {
		h = ax
		goto A
	}
	d = 1263
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto b
	}
	J = u
	goto f
aa:
	bK = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	i = bK
	goto ab
ac:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto F
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	o = H
	aL = b + 56
	k = I
	aM = 2
	goto ad
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto b
	}
	J = w
	goto f
J:
	aX = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	aY = 1263
	if aX != 0 {
		d = aY
		goto a
	}
	a1 = aY
	a2 = h
	goto k
}
func Fn3898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bg, b, bh, P, Q, ae, bi, bj, k, z, bk, bl, bm, A, af int32
	var s, R, S, ag, bn, d, t, bo, T, l, bp, ah, U, B, bq, br int32
	var bs, ai, aj, ak, V, al, bt, W, f, g, bu, am, bv, an, bw, bx int32
	var c, X, by, bz, bA, ao, bB, bC, o, p, ap, aq, Y, Z, ar, as int32
	var n, h, C, D, q, at, au, av, aw, ax, ay, E, az, aA, aB, aC int32
	var aD, u, aE, aF, aa, aG, bD, aH, bE, bF, e, ab, bG, aI, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, F, v, bS, bT, w, ac, aJ int32
	var aK, aL, bU, bV, x, aM, aN, aO, bW, aP, aQ, r, G, H, aR, I int32
	var aS, aT, aU, aV, aW, aX, J, aY, aZ, K, a0, a1, L, a2, a3, N int32
	var a4, a5, a6, i, j, a7, a8, a9, ba, bb, bc, O, bd, be, bf, y int32
	var bX int64
	_, _ = bm, bs
	ad = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bh = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	if l3 == ad {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto a
	}
	if P == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 44551
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125320
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, B+124861, b)
	a = m.M
a:
	bf = m.G1
	Fn3790(m, bf+44539, 168, bf+1905)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
v:
	bu = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[45])))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if an == 0 {
		goto D
	}
	bw = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, am)
	a = m.M
	c = bw
E:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	if c != 0 {
		goto F
	}
	by = m.G4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn3789(m, t, bz)
	a = m.M
	if bA != 0 {
		goto G
	}
	G = X
	H = 171
e:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = W
	if I == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	if f == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	a6 = m.G1
	Fn3790(m, a6+44539, H, a6+1905)
	a = m.M
	i = G
	j = 0
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		y = j
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		y = j
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		y = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	y = j
	goto c
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
J:
	bt = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	W = l
	f = V
	g = bt
	goto v
K:
	if k == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		d = S
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bn
L:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(t)+92))
	T = bo
M:
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	if l == 0 {
		goto N
	}
	bp = m.G5
	if l != bp {
		goto H
	}
N:
	ah = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ah != 0 {
		T = ah
		goto M
	}
	U = 0
	W = U
	f = U
	g = U
	goto v
t:
	if l2 != 1 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	s = A
	goto o
u:
	bi = m.G1
	bj = Fn3872(m, l3, l1+l2<<2, b+56, b+52, l2, P, bi+44551)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj < 0 {
		goto K
	}
	if l2 != 0 {
		s = k
		goto o
	}
	if k != 0 {
		s = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 44551
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+124861, b+32)
	a = m.M
	goto a
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto u
D:
	bx = m.Env.PyObject_GetAttr(m, d, am)
	a = m.M
	c = bx
	goto E
G:
	aa = m.G1
	Fn3790(m, aa+44539, 171, aa+1905)
	a = m.M
	Fn3791(m, t, b+76, b+68, b+72)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[46])))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aH == 0 {
		goto Q
	}
	bE = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	e = bE
R:
	if e != 0 {
		goto S
	}
	G = X
	H = 173
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G12
	if bB == bC {
		goto U
	}
	n = c
	h = 0
	C = b + 60
	D = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	q = Fn3820(m, n, C, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if h == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if q != 0 {
		goto V
	}
	G = av
	H = 176
	goto e
U:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	Y = 2
	Z = b + 56
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		n = p
		h = o
		C = Z
		D = Y
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		n = p
		h = o
		C = Z
		D = Y
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = p
	h = o
	C = Z
	D = Y
	goto p
V:
	ay = *(*int32)(unsafe.Add(a, uint32(t)+92))
	E = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = W
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if E == az {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	u = 0
	if g == u {
		i = u
		j = q
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		i = u
		j = q
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		i = u
		j = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = u
	j = q
	goto d
Q:
	bF = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	e = bF
	goto R
S:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G27
	if ab != bG {
		goto Y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
aa:
	v = 174
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[47])))
	w = Fn3899(m, b+64, bT)
	a = m.M
	if w == 0 {
		r = v
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	x = Fn3820(m, bV, b+60, -2147483647)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if x == 0 {
		r = v
		goto b
	}
	aO = 0
	bW = m.G5
	Fn3828(m, x, aO, aO, bW)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		r = v
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		r = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = v
b:
	G = e
	H = r
	goto e
Y:
	bH = m.G26
	if ab != bH {
		goto ab
	}
	bI = m.G26
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+44))
	bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = bK
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	if F != 0 {
		goto aa
	}
	r = 174
	goto b
ab:
	bL = m.G10
	if ab == bL {
		bM = m.G10
		bN = *(*int32)(unsafe.Add(a, uint32(bM)+44))
		bO = m.T0[bN].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = bO
		goto A
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[48])))
	bR = m.Env.PyObject_Format(m, e, bQ)
	a = m.M
	F = bR
	goto A
}
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bf, b, bg, R, S, ad, bh, bi, o, D, bj, bk, bl, E, ae int32
	var v, af, T, ag, bm, f, w, bn, U, p, bo, ah, V, F, bp, bq int32
	var br, ai, aj, ak, W, al, bs, X, g, h, bt, am, bu, an, bv, bw int32
	var c, G, bx, by, bz, ao, bA, bB, s, t, ap, aq, Y, Z, ar, as int32
	var q, k, H, I, u, at, au, av, aw, ax, ay, J, az, aA, aB, aC int32
	var aD, x, aE, aF, aa, aG, bC, aH, bD, bE, d, ab, bF, aI, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, K, r, y, bR, bS, z, aJ int32
	var aK, aL, bT, bU, A, aM, aN, B, bV, aO, aP, i, e, j, aQ, L int32
	var aR, aS, aT, aU, aV, aW, N, aX, aY, O, aZ, a0, P, a1, a2, a3 int32
	var a4, a5, l, n, a6, a7, a8, a9, ba, bb, Q, bc, bd, be, C int32
	var bW int64
	_, _ = bl, br
	ac = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bg = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == ac {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 53281
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 125320
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, F+124861, b)
	a = m.M
b:
	be = m.G1
	Fn3790(m, be+53269, 250, be+1905)
	a = m.M
	C = 0
c:
	m.G0 = b + 80
	return C
u:
	bt = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[49])))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if an == 0 {
		goto D
	}
	bv = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	c = bv
E:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	if c != 0 {
		goto F
	}
	bx = m.G4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn3789(m, w, by)
	a = m.M
	if bz != 0 {
		goto G
	}
	i = 0
	e = G
	j = 256
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = X
	if L == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if h == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	if e == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a5 = m.G1
	Fn3790(m, a5+53269, j, a5+1905)
	a = m.M
	l = i
	n = 0
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if c == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		C = n
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bc {
		C = n
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bd
	if bd != 0 {
		C = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = n
	goto c
H:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
J:
	bs = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	X = p
	g = W
	h = bs
	goto u
K:
	if o == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
n:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		f = T
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
	bm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = bm
L:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(w)+92))
	U = bn
M:
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	if p == 0 {
		goto N
	}
	bo = m.G5
	if p != bo {
		goto H
	}
N:
	ah = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ah != 0 {
		U = ah
		goto M
	}
	V = 0
	X = V
	g = V
	h = V
	goto u
s:
	if l2 != 1 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	v = E
	goto n
t:
	bh = m.G1
	bi = Fn3872(m, l3, l1+l2<<2, b+56, b+52, l2, R, bh+53281)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi < 0 {
		goto K
	}
	if l2 != 0 {
		v = o
		goto n
	}
	if o != 0 {
		v = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 53281
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 125320
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+124861, b+32)
	a = m.M
	goto b
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto t
D:
	bw = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	c = bw
	goto E
G:
	aa = m.G1
	Fn3790(m, aa+53269, 256, aa+1905)
	a = m.M
	Fn3791(m, w, b+76, b+68, b+72)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[46])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aH == 0 {
		goto Q
	}
	bD = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, aG)
	a = m.M
	d = bD
R:
	if d != 0 {
		goto S
	}
	i = 0
	e = G
	j = 258
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G12
	if bA == bB {
		goto U
	}
	q = c
	k = 0
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	u = Fn3820(m, q, H, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	if k == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if u != 0 {
		goto V
	}
	i = 0
	e = av
	j = 261
	goto a
U:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	Y = 2
	Z = b + 56
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		q = t
		k = s
		H = Z
		I = Y
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		q = t
		k = s
		H = Z
		I = Y
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = t
	k = s
	H = Z
	I = Y
	goto o
V:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+92))
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = X
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if J == az {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	x = 0
	if h == x {
		l = x
		n = u
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		l = x
		n = u
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		l = x
		n = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = x
	n = u
	goto d
Q:
	bE = m.Env.PyObject_GetAttr(m, f, aG)
	a = m.M
	d = bE
	goto R
S:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G27
	if ab != bF {
		goto Y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		r = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
	r = d
x:
	y = 259
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[50])))
	z = m.Env.PyUnicode_Concat(m, bS, r)
	a = m.M
	if z != 0 {
		goto Z
	}
	i = d
	e = r
	j = y
	goto a
Y:
	bG = m.G26
	if ab != bG {
		goto aa
	}
	bH = m.G26
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	K = bJ
y:
	if K != 0 {
		r = K
		goto x
	}
	i = d
	e = G
	j = 259
	goto a
aa:
	bK = m.G10
	if ab == bK {
		bL = m.G10
		bM = *(*int32)(unsafe.Add(a, uint32(bL)+44))
		bN = m.T0[bM].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		K = bN
		goto y
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[48])))
	bQ = m.Env.PyObject_Format(m, d, bP)
	a = m.M
	K = bQ
	goto y
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	A = Fn3820(m, bU, b+60, -2147483647)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if A == 0 {
		i = d
		e = aL
		j = y
		goto a
	}
	B = 0
	bV = m.G5
	Fn3828(m, A, B, B, bV)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		i = d
		e = B
		j = y
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		i = d
		e = B
		j = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = d
	e = B
	j = y
	goto a
}
func Fn4303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, T, bc, o, U, D, V, E, W, bd, be, F, X, G, Y int32
	var p, bf, bg, bh, bi, bj, Z, H, I, aa, bk, ab, ac, J, i, j int32
	var bl, bm, bn, bo, ad, bp, ae, d, c, bq, af, br, bs, f, ag, bt int32
	var bu, ah, q, ai, r, bv, bw, bx, by, aj, ak, bz, al, bA, K, bB int32
	var s, am, an, bC, bD, bE, ao, bF, L, bG, t, ap, aq, bH, bI, bJ int32
	var ar, bK, bL, bM, bN, as, at, bO, au, bP, N, bQ, u, av, aw, bR int32
	var bS, bT, ax, bU, O, bV, v, ay, az, bW, bX, bY, aA, aB, aC, aD int32
	var aE, aF, P, aG, g, bZ, b0, w, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, Q, R, S, aQ, h, b1, b2, x, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, e, a1, k, y, a2, a3, z, a4, a5, l, A, b3, b4 int32
	var b5, B, a6, a7, C, a8, a9, ba, n int32
	var b6 int64
	_, _ = bh, b5
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	b6 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto g
	}
	if o == 0 {
		goto o
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 51374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, p+124861, b)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	ba = m.G1
	Fn4121(m, ba+51358, 815, ba+3506)
	a = m.M
	n = 0
i:
	m.G0 = b + 80
	return n
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 51374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, A+124861, b+32)
	a = m.M
	goto g
E:
	l = i + 2
	goto b
F:
	l = i + 3
	goto b
j:
	bp = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[53])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if af == 0 {
		goto G
	}
	br = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = br
H:
	ag = 816
	if f == 0 {
		e = ag
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[54])))
	ah = Fn4293(m, f, bu)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah < 0 {
		goto I
	}
	if 1073741823 < q {
		goto q
	}
	ai = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah == 0 {
		goto J
	}
	if 1073741823 < r {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
K:
	bv = m.G18
	if d == bv {
		goto r
	}
	bw = m.G17
	if d == bw {
		goto r
	}
	bx = m.G5
	if d != bx {
		goto L
	}
r:
	by = m.G18
	ak = base.B2i32(d == by)
M:
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[55])))
	if ak == 0 {
		goto N
	}
	bA = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, al, K, bB)
	a = m.M
	if s == 0 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= am {
		h = s
		goto k
	}
	S = s
	aQ = am
P:
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
	h = S
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if x != 0 {
		goto Q
	}
	e = 817
a:
	a1 = m.G1
	Fn4121(m, a1+51358, e, a1+3506)
	a = m.M
	k = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		n = k
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		n = k
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		n = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = k
	goto i
v:
	Z = (2 - l2) & 3
	if Z == 0 {
		J = l2
		goto R
	}
	H = l2
	I = b + 72 + l2<<2
	aa = Z
S:
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if bk == 0 {
		l = H
		goto b
	}
	ab = H + 1
	ac = aa + -1
	if ac != 0 {
		H = ab
		I = I + 4
		aa = ac
		goto S
	}
	J = ab
R:
	if uint32(l2+1) < 3 {
		goto j
	}
	i = J
	j = b + 72 + J<<2
T:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if bl == 0 {
		l = i
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bm != 0 {
		goto U
	}
	l = i + 1
	goto b
B:
	bi = m.G1
	bj = Fn4214(m, l3, U, b+56, b+72, l2, o, bi+51374)
	a = m.M
	if bj < 0 {
		goto g
	}
	goto v
o:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto j
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bd = m.G1
	be = Fn4214(m, l3, U, b+56, b+72, l2, o, bd+51374)
	a = m.M
	if be < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto v
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto p
U:
	bn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bn == 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bo == 0 {
		goto F
	}
	ad = i + 4
	if ad != 2 {
		i = ad
		j = j + 16
		goto T
	}
	goto j
G:
	bs = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = bs
	goto H
c:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		k = aY
		goto u
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	k = a0
	goto u
w:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto c
n:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = R
	goto a
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN <= 1073741823 {
		goto Z
	}
	e = 817
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	w = m.Env.PyObject_VectorcallMethod(m, b0, b+56, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if w != 0 {
		goto aa
	}
	e = 819
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
	g = P
	goto e
f:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD <= 1073741823 {
		goto ab
	}
	e = 819
	goto a
I:
	if 1073741823 < q {
		e = ag
		goto a
	}
	aB = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = 816
	if aB == 0 {
		Q = f
		R = aC
		goto n
	}
	e = aC
	goto a
J:
	if 1073741823 < r {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
ac:
	bK = m.G18
	if d == bK {
		goto A
	}
	bL = m.G17
	if d == bL {
		goto A
	}
	bM = m.G5
	if d != bM {
		goto ad
	}
A:
	bN = m.G18
	at = base.B2i32(d == bN)
ae:
	bO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[55])))
	if at == 0 {
		goto af
	}
	bP = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[58])))
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, au, N, bQ)
	a = m.M
	if u == 0 {
		goto ag
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= av {
		g = u
		goto e
	}
	P = u
	aG = av
	goto z
L:
	aj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aj < 0 {
		goto d
	}
	ak = aj
	goto M
N:
	bF = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[59])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, al, L, bG)
	a = m.M
	if t == 0 {
		goto ah
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap < 1073741824 {
		S = t
		aQ = ap
		goto P
	}
	h = t
	goto k
O:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto ai
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, an, bD)
	a = m.M
	if bE == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ao = Fn4134(m, K)
	a = m.M
	if ao != 0 {
		h = ao
		goto k
	}
	goto d
ah:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto aj
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, aq, bI)
	a = m.M
	if bJ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ar = Fn4134(m, L)
	a = m.M
	if ar == 0 {
		goto d
	}
	h = ar
	goto k
ad:
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < 0 {
		goto f
	}
	at = as
	goto ae
af:
	bU = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[60])))
	bV = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, au, O, bV)
	a = m.M
	if v == 0 {
		goto ak
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if ay < 1073741824 {
		P = v
		aG = ay
		goto z
	}
	g = v
	goto e
ag:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto al
	}
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aw, bS)
	a = m.M
	if bT == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	ax = Fn4134(m, N)
	a = m.M
	if ax != 0 {
		g = ax
		goto e
	}
	goto f
ak:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto am
	}
	bW = m.G22
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, az, bX)
	a = m.M
	if bY == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aA = Fn4134(m, O)
	a = m.M
	if aA == 0 {
		goto f
	}
	g = aA
	goto e
ab:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = 819
	if aE != 0 {
		e = aF
		goto a
	}
	Q = c
	R = aF
	goto n
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto c
	}
	aX = w
	goto w
Z:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	aP = 817
	if aO != 0 {
		e = aP
		goto a
	}
	Q = c
	R = aP
	goto n
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto c
	}
	aX = x
	goto w
}
func Fn4396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bg, b, bh, G, H, S, bi, bj, h, w, bk, bl, bm, x, T int32
	var c, U, V, bn, bo, i, W, X, Y, Z, aa, bp, bq, br, bs, bt int32
	var ab, y, bu, bv, bw, ac, ad, bx, by, d, ae, af, ag, ah, ai, bz int32
	var bA, n, aj, I, ak, al, am, an, J, bB, bC, f, ao, ap, aq, ar int32
	var as, at, bD, bE, bF, bG, bH, bI, bJ, e, au, av, aw, ax, bK, bL int32
	var ay, o, az, K, aA, aB, aC, aD, aE, bM, bN, aF, t, aG, aH, z int32
	var aI, bO, bP, u, aJ, aK, bQ, bR, A, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, B, C, D, aW, aX, aY, aZ, L, a0, a1, a2, a3 int32
	var N, E, O, P, a4, a5, a6, a7, Q, p, q, r, s, a8, a9, j int32
	var k, l, ba, bb, bc, bd, g, F, be, bf, v int32
	var bS int64
	_, _, _, _ = bm, bt, bw, bH
	R = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	bh = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	if l3 == R {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 6982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, y+124861, b+32)
	a = m.M
a:
	a0 = m.G1
	Fn4121(m, a0+6964, 1635, a0+3506)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		v = g
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		v = g
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		v = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = g
	goto c
d:
	if j == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if l == 0 {
		g = k
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		g = k
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = k
	goto b
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		j = p
		k = q
		l = s
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		j = p
		k = q
		l = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = p
	k = q
	l = s
	goto d
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	a7 = m.G1
	Fn4121(m, a7+6964, a4, a7+3506)
	a = m.M
	Q = 0
	if O == Q {
		j = N
		k = Q
		l = P
		goto d
	}
	p = N
	q = Q
	r = O
	s = P
	goto e
o:
	N = a1
	E = i
	O = a2
	P = 0
	a4 = a3
	goto m
p:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aZ = m.G1
	Fn4121(m, aZ+6964, 1637, aZ+3506)
	a = m.M
	L = 0
	p = L
	q = L
	r = n
	s = L
	goto e
f:
	aW = m.G1
	Fn4121(m, aW+6964, D, aW+3506)
	a = m.M
	p = B
	q = 0
	r = n
	s = C
	goto e
r:
	p = o
	q = aV
	r = n
	s = t
	goto e
s:
	aU = m.G1
	Fn4121(m, aU+6964, 1636, aU+3506)
	a = m.M
	g = 0
	goto b
F:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[63])))
	d = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, i, by)
	a = m.M
	if d != 0 {
		goto G
	}
	ae = 0
	a1 = ae
	a2 = ae
	a3 = 1636
	goto o
H:
	if h == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
I:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bo, b+96, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if i == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	if Z == 0 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa != 0 {
		goto F
	}
J:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	bq = m.G1
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+65850, b)
	a = m.M
	ab = 0
	a1 = ab
	a2 = ab
	a3 = 1636
	goto o
k:
	if l2 != 1 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	c = x
	goto h
l:
	bi = m.G1
	bj = Fn4214(m, l3, l1+l2<<2, b+96, b+92, l2, G, bi+6982)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bj < 0 {
		goto H
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 6982
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w + 125320
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, w+124861, b+64)
	a = m.M
	goto a
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	goto l
G:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + 1
M:
	ai = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	n = m.Env.PyObject_VectorcallMethod(m, bA, b+96, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	I = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		al = I
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
N:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if n == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
O:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bC, b+96, int32(-2147483647), J)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aq = 1637
	if f == 0 {
		B = J
		C = 0
		D = aq
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	if as == 0 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at != 0 {
		goto Q
	}
P:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = m.G1
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, bE+65850, b+16)
	a = m.M
	goto p
Q:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[63])))
	e = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, bJ)
	a = m.M
	if e == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
R:
	ax = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	ay = 0
	o = m.Env.PyObject_VectorcallMethod(m, bL, b+96, int32(-2147483646), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto j
	}
	K = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		aB = K
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA
S:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aD = 0
	if o == aD {
		B = ay
		C = aD
		D = aq
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aF = 0
	t = m.Env.PyObject_VectorcallMethod(m, bN, b+96, int32(-2147483645), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if t == 0 {
		B = o
		C = aF
		D = 1638
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	if z == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 2
y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bP, b+96, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if u == 0 {
		N = o
		E = c
		O = n
		P = t
		a4 = 1639
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	A = m.Env.PyObject_VectorcallMethod(m, bR, b+96, int32(-2147483645), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if A == 0 {
		B = o
		C = t
		D = 1639
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aV = aR
		goto r
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aV = aT
	goto r
}
func Fn5163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, ae, bo, z, af, P, ag, Q, ah, bp, bq, R, ai, S, aj int32
	var A, br, bs, bt, bu, bv, ak, T, U, al, bw, am, an, V, l, n int32
	var bx, by, bz, bA, ao, bB, W, X, bC, ap, bD, aq, bE, bF, c, ar int32
	var bG, as, bH, bI, bJ, at, bK, bL, au, bM, av, aw, ax, ay, h, az int32
	var aA, bN, bO, Y, Z, aB, aC, bP, B, C, r, aa, ab, e, aD, aE int32
	var aF, aG, D, f, g, bQ, ac, aH, aI, aJ, s, aK, aL, aM, bR, aN int32
	var bS, aO, bT, bU, d, aP, bV, bW, t, aQ, ad, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, E, F, G, a1, a2, a3, a4, i, j, k, H int32
	var a5, a6, u, v, w, I, a7, a8, a9, o, p, q, ba, bb, bc, bd int32
	var J, be, bf, K, bg, bh, x, L, bX, bY, bZ, N, bi, bj, O, bk int32
	var bl, bm, y int32
	var b0 int64
	_, _, _ = bt, bJ, bZ
	bn = m.G0
	b = bn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	b0 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	if l3 == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto q
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto r
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 56387
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+124861, b+16)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bm = m.G1
	Fn5020(m, bm+56293, 522, bm+1555)
	a = m.M
	y = 0
d:
	m.G0 = b + 112
	return y
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 56387
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 27635
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, L+124861, b+48)
	a = m.M
	goto b
F:
	x = l + 2
	goto a
G:
	x = l + 3
	goto a
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	bC = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[71])))
	bD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aq == X {
		goto H
	}
	bE = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, W, ap)
	a = m.M
	c = bE
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if c != 0 {
		goto J
	}
	ar = 0
	u = ar
	v = 524
	w = ar
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	a9 = m.G1
	Fn5020(m, a9+56293, v, a9+1555)
	a = m.M
	o = u
	p = w
	q = 0
s:
	if o == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		y = q
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		y = q
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		y = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = q
	goto d
t:
	ak = (2 - l2) & 3
	if ak == 0 {
		V = l2
		goto K
	}
	T = l2
	U = b + 80 + l2<<2
	al = ak
L:
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if bw == 0 {
		x = T
		goto a
	}
	am = T + 1
	an = al + -1
	if an != 0 {
		T = am
		U = U + 4
		al = an
		goto L
	}
	V = am
K:
	if uint32(l2+1) < 3 {
		goto e
	}
	l = V
	n = b + 80 + V<<2
M:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if bx == 0 {
		x = l
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if by != 0 {
		goto N
	}
	x = l + 1
	goto a
C:
	bu = m.G1
	bv = Fn5123(m, l3, af, b+88, b+80, l2, z, bu+56387)
	a = m.M
	if bv < 0 {
		goto b
	}
	goto t
q:
	if l2 != 2 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	goto e
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bp = m.G1
	bq = Fn5123(m, l3, af, b+88, b+80, l2, z, bp+56387)
	a = m.M
	if bq < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto r
N:
	bz = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bz == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bA == 0 {
		goto G
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto M
	}
	goto e
H:
	bF = m.Env.PyObject_GetAttr(m, W, ap)
	a = m.M
	c = bF
	goto I
J:
	bG = m.G5
	if c != bG {
		goto S
	}
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 20102
	bH = m.G4
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, as+125025, b)
	a = m.M
T:
	a3 = 0
	a4 = 524
U:
	i = a3
	j = a4
	k = 0
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		u = i
		v = j
		w = k
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		u = i
		v = j
		w = k
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		u = i
		v = j
		w = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	u = i
	v = j
	w = k
	goto f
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
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	f = D
	g = D
V:
	bQ = Fn5154(m, e, aE, b+108, b+100, b+104, aD)
	a = m.M
	switch bQ + 1 {
	case 0:
		E = f
		F = 524
		G = g
		goto w
	case 1:
		goto W
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g == aJ {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	bR = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[72])))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aO == aM {
		goto X
	}
	bT = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, s, aN)
	a = m.M
	d = bT
Y:
	if d == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bW, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ < 1073741824 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
p:
	if t == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	f = ac
	g = s
	goto V
z:
	e = h
	aD = ay
	aE = 0
	goto u
S:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G16
	bL = m.G1
	if at == bK {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[74])))
	bM = m.G35
	if at != bM {
		goto ac
	}
ab:
	av = m.Env.PyDict_Size(m, c)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw <= 1073741823 {
		goto ad
	}
	r = c
	aa = 1
	ab = av
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r != 0 {
		e = r
		aD = aa
		aE = ab
		goto u
	}
	goto T
ac:
	if au == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	ay = 0
	h = m.Env.PyObject_VectorcallMethod(m, au, b+88, int32(-2147483647), ay)
	a = m.M
	if h != 0 {
		goto af
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	a3 = az
	a4 = 524
	goto U
ad:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + ax
	r = c
	aa = ax
	ab = av
	goto A
g:
	r = B
	aa = 0
	ab = C
	goto A
ae:
	bP = m.Env.PyObject_GetIter(m, c)
	a = m.M
	B = bP
	C = 0
	goto g
af:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bN = m.G13
	if aA == bN {
		goto z
	}
	bO = m.G14
	if aA == bO {
		goto z
	}
	Y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	Z = 0
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		B = Y
		C = Z
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		B = Y
		C = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = Y
	C = Z
	goto g
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		i = E
		j = F
		k = G
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		i = E
		j = F
		k = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = E
	j = F
	k = G
	goto m
x:
	E = ac
	F = 525
	G = s
	goto w
W:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		o = f
		p = g
		q = aY
		goto s
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	o = f
	p = g
	q = a0
	goto s
X:
	bU = m.Env.PyObject_GetAttr(m, s, aN)
	a = m.M
	d = bU
	goto Y
aa:
	ad = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aS = ad
ah:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto p
ag:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR
	goto ah
}
func Fn5549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bM, t, Z, F, aa, bN, ab, ac, u, bO, bP, ad, ae, af, ag, ah int32
	var b, ai, bQ, R, bR, w, aj, ak, bS, bT, bU, al, j, bV, bW, S int32
	var T, am, an, ao, ap, x, v, aq, ar, as, at, au, av, aw, ax, ay int32
	var bX, U, bY, y, az, aA, bZ, b0, b1, aB, c, aC, G, aD, b2, aE int32
	var aF, p, b3, b4, aG, aH, aI, aJ, l, aK, aL, b5, z, b6, b7, b8 int32
	var b9, ca, d, aM, aN, aO, aP, cb, cc, aQ, A, aR, aS, aT, aU, aV int32
	var cd, V, H, aW, i, aX, ce, W, cf, B, aY, aZ, cg, ch, ci, a0 int32
	var e, a1, I, a2, cj, a3, a4, q, ck, cl, a5, a6, a7, a8, a9, ba int32
	var X, n, bb, bc, cm, C, cn, co, cp, cq, cr, f, bd, be, bf, bg int32
	var cs, ct, bh, D, bi, bj, bk, bl, bm, bn, bo, bp, cu, Y, J, bq int32
	var E, K, br, bs, bt, bu, bv, bw, bx, by, bz, bA, r, s, o, k int32
	var bB, bC, bD, bE, L, N, bF, bG, g, h, bH, O, bI, bJ, bK int32
	var bL, P, Q int64
	_, _, _ = bO, b3, ck
	bM = m.G0
	t = bM - 16
	m.G0 = t
	Z = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[75])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[76])))
	if aa < 1 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bN != 20 {
		goto i
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[76]))) = ac
	u = *(*int32)(unsafe.Add(a, uint32(ab+997524+ac<<2)+1964))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(u))) = bL
	bO = m.Env.PyObject_Init(m, u, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	b = u
D:
	ai = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[77])))
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[78])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if w == 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		j = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
	j = w
j:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = m.G12
	if bV == bW {
		goto F
	}
	x = j
	v = 0
	aq = t + 12
	ar = -2147483648
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	at = Fn5407(m, x, aq, ar)
	a = m.M
	if v == as {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if at != 0 {
		goto H
	}
	g = b
	h = 263
a:
	bH = m.G1
	Fn5410(m, bH+27097, h, bH+2478)
	a = m.M
	O = g
	bI = 0
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	m.G0 = t + 16
	return bI
i:
	bP = *(*int32)(unsafe.Add(a, uint32(F)+152))
	ad = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if ad != 0 {
		b = ad
		goto D
	}
	ae = 255
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		g = af
		h = ae
		goto a
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	g = ah
	h = ae
	goto a
E:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto m
	}
	bS = m.G22
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ak, bT)
	a = m.M
	if bU != 0 {
		goto J
	}
	g = b
	h = 263
	goto a
m:
	al = Fn5413(m, R)
	a = m.M
	if al != 0 {
		j = al
		goto j
	}
	g = b
	h = 263
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
F:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
K:
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	x = S
	v = T
	aq = t + 8
	ar = 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	ay = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[77])))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[79])))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bX, U, bY)
	a = m.M
	if y == 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		c = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
	c = y
o:
	aC = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[80])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[81])))
	if aD < 1 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if b2 != 32 {
		goto p
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[81]))) = aF
	p = *(*int32)(unsafe.Add(a, uint32(aE+997524+aF<<2)+2000))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(p))) = P
	b3 = m.Env.PyObject_Init(m, p, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	l = p
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 1
O:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
P:
	b5 = m.G2
	z = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83])))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	d = Fn5551(m, b6, b5+2862, b7, l, b8, b9, ca)
	a = m.M
	if d == 0 {
		A = l
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G48
	if cb != cc {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ <= 1073741823 {
		goto R
	}
	i = d
e:
	aX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[77])))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[87])))
	cf = *(*int32)(unsafe.Add(a, uint32(W)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ce, W, cf)
	a = m.M
	if B == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		e = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aY + 1
	e = B
s:
	a1 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[88])))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[89])))
	if a2 < 1 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cj != 32 {
		goto t
	}
	a3 = m.G1
	a4 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[89]))) = a4
	q = *(*int32)(unsafe.Add(a, uint32(a3+997524+a4<<2)+2036))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(q))) = Q
	ck = m.Env.PyObject_Init(m, q, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	n = q
T:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bb {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 1
U:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bc + 1
V:
	cm = m.G2
	C = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	co = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90])))
	cp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	cq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[85])))
	cr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[86])))
	f = Fn5551(m, cn, cm+2863, co, n, cp, cq, cr)
	a = m.M
	if f == 0 {
		D = n
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = m.G48
	if cs != ct {
		goto W
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto X
	}
	E = f
g:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto Y
	}
	bv = E
	bw = 265
	bx = i
Z:
	r = bv
	s = bw
	o = bx
	k = 0
b:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto w
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if k == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if r == 0 {
		g = b
		h = s
		goto a
	}
	L = r
	N = s
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		g = b
		h = N
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		g = b
		h = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	g = b
	h = N
	goto a
M:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aA, b0)
	a = m.M
	if b1 != 0 {
		goto ab
	}
	g = b
	h = 266
	goto a
x:
	aB = Fn5413(m, U)
	a = m.M
	if aB != 0 {
		c = aB
		goto o
	}
	g = b
	h = 266
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
y:
	bA = 0
	r = bA
	s = by
	o = bz
	k = bA
	goto b
z:
	by = 270
	bz = i
	goto y
A:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	bv = bs
	bw = bt
	bx = bu
	goto Z
B:
	if 1073741823 < Y {
		E = J
		goto g
	}
	bq = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		E = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = J
	goto g
W:
	bp = m.Env.PyFrozenSet_New(m, f)
	a = m.M
	if bp != 0 {
		goto ac
	}
	r = 0
	s = 268
	o = i
	k = f
	goto b
X:
	bo = bh + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	Y = bo
	J = f
	goto B
f:
	bi = 269
	bj = m.G1
	Fn5410(m, bj+33509, bi, bj+2478)
	a = m.M
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		r = e
		s = bi
		o = i
		k = bk
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	bn = 269
	if bm == 0 {
		br = D
		bs = e
		bt = bn
		bu = i
		goto A
	}
	r = e
	s = bn
	o = i
	k = bk
	goto b
ad:
	a9 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	ba = 266
	X = 0
	if a9 != 0 {
		r = X
		s = ba
		o = c
		k = X
		goto b
	}
	br = A
	bs = X
	bt = ba
	bu = c
	goto A
C:
	if 1073741823 < V {
		i = H
		goto e
	}
	aW = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		i = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = H
	goto e
Q:
	aV = m.Env.PyFrozenSet_New(m, d)
	a = m.M
	if aV != 0 {
		goto ae
	}
	L = d
	N = 265
	goto aa
R:
	aU = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	V = aU
	H = d
	goto C
d:
	aR = 266
	aS = m.G1
	Fn5410(m, aS+33509, aR, aS+2478)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if aT <= 1073741823 {
		goto ad
	}
	by = aR
	bz = c
	goto y
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aG = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aG != 0 {
		l = aG
		goto N
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		A = aH
		goto d
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	A = aJ
	goto d
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	V = cd
	H = aV
	goto C
S:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto af
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aZ, ch)
	a = m.M
	if ci == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	a0 = Fn5413(m, W)
	a = m.M
	if a0 == 0 {
		goto z
	}
	e = a0
	goto s
t:
	cl = *(*int32)(unsafe.Add(a, uint32(I)+152))
	a5 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if a5 != 0 {
		n = a5
		goto T
	}
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		D = a6
		goto f
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	D = a8
	goto f
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = cu
	J = bp
	goto B
Y:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = i
	O = b
	bI = K
	goto I
}
func Fn5997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, V, bh, w, W, G, X, H, Y, bi, bj, I, Z, J, aa int32
	var x, bk, bl, bm, bn, bo, ab, K, L, ac, bp, ad, ae, N, i, j int32
	var bq, br, bs, bt, af, ag, bu, k, bv, O, bw, o, ah, ai, bx, by int32
	var bz, aj, d, bA, ak, bB, al, bC, bD, c, am, an, ao, bE, bF, ap int32
	var e, aq, ar, as, bG, P, bH, p, at, au, bI, bJ, bK, av, f, bL int32
	var aw, bM, ax, bN, bO, g, ay, az, bP, bQ, Q, R, aA, aB, aC, aD int32
	var l, q, aE, aF, aG, r, aH, aI, aJ, aK, bR, bS, S, T, aL, aM int32
	var aN, aO, aP, s, n, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, y int32
	var U, z, a0, a1, A, a2, a3, h, a4, a5, a6, t, B, a7, a8, C int32
	var a9, ba, u, D, bT, bU, bV, E, bb, bc, F, bd, be, bf, v int32
	var bW int64
	_, _ = bm, bV
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	bW = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto m
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto n
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 78201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, x+124861, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bf = m.G1
	Fn5700(m, bf+78150, 560, bf+3818)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 78201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+124861, b+32)
	a = m.M
	goto c
G:
	u = i + 2
	goto b
H:
	u = i + 3
	goto b
f:
	ag = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[93])))
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[94])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if o == 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	d = o
o:
	bA = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[95])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if al == 0 {
		goto J
	}
	bC = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	c = bC
K:
	if c == 0 {
		y = d
		goto g
	}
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
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ap = 0
	e = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483646), ap)
	a = m.M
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
	if e == 0 {
		A = ap
		goto r
	}
	as = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[93])))
	P = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94])))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bG, P, bH)
	a = m.M
	if p == 0 {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		f = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
	f = p
s:
	bL = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[97])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ax == 0 {
		goto N
	}
	bN = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, aw)
	a = m.M
	g = bN
O:
	if g == 0 {
		U = f
		z = e
		goto t
	}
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
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = m.G12
	if bP == bQ {
		goto P
	}
	l = 0
	q = g
	aE = b + 68
	aF = -2147483648
Q:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	r = Fn5687(m, q, aE, aF)
	a = m.M
	if l == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if r == 0 {
		y = e
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G12
	if bR == bS {
		goto R
	}
	aP = b + 68
	s = c
	n = 0
	aQ = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aR = Fn5687(m, s, aP, aQ)
	a = m.M
	if n == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aR != 0 {
		t = aR
		goto T
	}
a:
	a6 = m.G1
	Fn5700(m, a6+78150, 561, a6+3818)
	a = m.M
	t = 0
T:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		v = t
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		v = t
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = t
	goto e
z:
	ab = (2 - l2) & 3
	if ab == 0 {
		N = l2
		goto U
	}
	K = l2
	L = b + 56 + l2<<2
	ac = ab
V:
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if bp == 0 {
		u = K
		goto b
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		K = ad
		L = L + 4
		ac = ae
		goto V
	}
	N = ad
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = N
	j = b + 56 + N<<2
W:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq == 0 {
		u = i
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if br != 0 {
		goto X
	}
	u = i + 1
	goto b
D:
	bn = m.G1
	bo = Fn5903(m, l3, W, b+64, b+56, l2, w, bn+78201)
	a = m.M
	if bo < 0 {
		goto c
	}
	goto z
m:
	if l2 != 2 {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bi = m.G1
	bj = Fn5903(m, l3, W, b+64, b+56, l2, w, bi+78201)
	a = m.M
	if bj < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
E:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto n
X:
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bs == 0 {
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bt == 0 {
		goto H
	}
	af = i + 4
	if af != 2 {
		i = af
		j = j + 16
		goto W
	}
	goto f
I:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto ac
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ai, by)
	a = m.M
	if bz == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aj = Fn5703(m, O)
	a = m.M
	if aj == 0 {
		goto a
	}
	d = aj
	goto o
J:
	bD = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	c = bD
	goto K
h:
	if h == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		h = A
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		h = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
	goto h
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if c == 0 {
		h = U
		goto h
	}
	A = U
	goto r
g:
	U = 0
	z = y
	goto t
M:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	bI = m.G22
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, au, bJ)
	a = m.M
	if bK == 0 {
		y = e
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn5703(m, P)
	a = m.M
	if av == 0 {
		y = e
		goto g
	}
	f = av
	goto s
N:
	bO = m.Env.PyObject_GetAttr(m, f, aw)
	a = m.M
	g = bO
	goto O
P:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + 1
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
af:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	l = R
	q = Q
	aE = b + 64
	aF = 1
	goto Q
R:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aP = b + 64
	s = S
	n = T
	aQ = 3
	goto S
}
func Fn6149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, bb, b, e, bc, bd, Q, be, bf, bg, bh, R, C, bi, S, bj int32
	var bk, l, q, bl, T, U, V, bm, W, D, bn, X, bo, bp, n, bq int32
	var Y, Z, aa, ab, br, E, bs, r, ac, ad, bt, bu, bv, ae, bw, af int32
	var F, bx, ag, by, bz, f, ah, ai, bA, bB, bC, t, aj, G, ak, al int32
	var am, an, ao, bD, ap, bE, u, aq, ar, bF, o, as, bG, at, H, bH int32
	var au, av, bI, aw, I, bJ, ax, bK, bL, g, ay, az, bM, bN, bO, v int32
	var aA, J, aB, aC, aD, aE, aF, aG, aH, aI, aJ, w, aK, aL, h, aM int32
	var bP, bQ, bR, x, aN, K, aO, aP, aQ, aR, aS, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, i, b4, aT, b5, aU, b6, b7, j, y int32
	var aV, b8, b9, L, N, aW, aX, aY, aZ, s, a0, p, a1, ca, a2, a3 int32
	var a4, a5, a6, z, a7, a8, O, a9, c, d, P, cb, ba, A, B int32
	k = 0
	bb = m.G0
	b = bb - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bc {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		B = k
	}
d:
	m.G0 = b + 32
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5713(m, l0)
	a = m.M
	B = A
	goto d
a:
	P = 0
	cb = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if cb == P {
		A = P
		goto b
	}
	ba = m.G1
	Fn6048(m)
	a = m.M
	Fn5700(m, ba+81851, d, ba+3818)
	a = m.M
	A = P
	goto b
e:
	b4 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[99])))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aU == 0 {
		goto z
	}
	b6 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, i, aT)
	a = m.M
	j = b6
A:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto B
	}
	if 1073741823 < y {
		goto m
	}
	aV = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b9 = m.G12
	if b8 == b9 {
		goto C
	}
	s = j
	a0 = b + 4
	p = 0
	a1 = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	a2 = Fn5687(m, s, a0, a1)
	a = m.M
	if p == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if a2 != 0 {
		goto E
	}
	c = l1
	d = 2893
	goto a
g:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn6015(m, o, bY, bZ, b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5650(m, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5650(m, b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5650(m, b3)
	a = m.M
	c = o
	d = 2899
	goto a
o:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
F:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	x = m.Env.PyObject_VectorcallMethod(m, bR, b, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto h
	}
	K = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		aP = K
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO
G:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if x == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn6015(m, o, bS, bT, bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5725(m, o, bV, bW, bX)
	a = m.M
	c = o
	d = 2897
	goto a
q:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		c = l1
		d = q
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		c = l1
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = l1
	d = q
	goto a
H:
	aJ = m.Env.PyObject_GetAttr(m, H, at)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto o
	}
	goto g
c:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		A = aG
		goto b
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	A = aI
	goto b
y:
	if l2 != 0 {
		goto I
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	Fn6014(m, o, b+16, b+12, b+8)
	a = m.M
	Fn6011(m, o, b+28, b+24, b+20)
	a = m.M
	bG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[98])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if au == as {
		goto H
	}
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, H, at)
	a = m.M
	if av == 0 {
		goto g
	}
	h = av
	goto o
J:
	bw = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[98])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ag == 0 {
		goto K
	}
	by = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, F, af)
	a = m.M
	f = by
L:
	ah = 2895
	if f == 0 {
		c = l1
		d = ah
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
M:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	t = m.Env.PyObject_VectorcallMethod(m, bC, b, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	G = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		al = G
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
N:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if t == 0 {
		c = l1
		d = ah
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bD = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ap {
		goto O
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ap + 1
O:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bF = m.G5
	B = bF
	goto d
x:
	if l2 != 0 {
		goto c
	}
	c = l1
	d = 2893
	goto a
w:
	bd = m.G5
	if l2 == bd {
		goto P
	}
	Q = 2874
	if l2 == 0 {
		c = l1
		d = Q
		goto a
	}
	be = m.G1
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+36591)
	a = m.M
	c = l1
	d = Q
	goto a
P:
	bh = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[98])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if S == 0 {
		goto Q
	}
	bj = m.T0[S].(func(*base.Module, int32, int32) int32)(m, C, R)
	a = m.M
	l = bj
R:
	q = 2892
	if l == 0 {
		c = l1
		d = q
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = m.Env.PySequence_Contains(m, l, bl)
	a = m.M
	if T < 0 {
		w = l
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if T == 1 {
		goto S
	}
	bm = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[102])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if X == 0 {
		goto T
	}
	bo = m.T0[X].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	n = bo
U:
	if n == 0 {
		c = l1
		d = q
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = m.Env.PySequence_Contains(m, n, bq)
	a = m.M
	if Y < 0 {
		w = n
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if Y != 1 {
		goto J
	}
S:
	ab = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[93])))
	E = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[94])))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, br, E, bs)
	a = m.M
	if r == 0 {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		i = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	i = r
	goto e
Q:
	bk = m.Env.PyObject_GetAttr(m, C, R)
	a = m.M
	l = bk
	goto R
T:
	bp = m.Env.PyObject_GetAttr(m, D, W)
	a = m.M
	n = bp
	goto U
V:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto u
	}
	bt = m.G22
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ad, bu)
	a = m.M
	if bv != 0 {
		goto W
	}
	c = l1
	d = 2893
	goto a
u:
	ae = Fn5703(m, E)
	a = m.M
	if ae != 0 {
		i = ae
		goto e
	}
	c = l1
	d = 2893
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
K:
	bz = m.Env.PyObject_GetAttr(m, F, af)
	a = m.M
	f = bz
	goto L
I:
	bI = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[98])))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ax == 0 {
		goto X
	}
	bK = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, I, aw)
	a = m.M
	g = bK
Y:
	ay = 2899
	if g == 0 {
		c = l1
		d = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
Z:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	v = m.Env.PyObject_VectorcallMethod(m, bO, b, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto k
	}
	J = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		aC = J
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB
aa:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if v == 0 {
		c = l1
		d = ay
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
X:
	bL = m.Env.PyObject_GetAttr(m, I, aw)
	a = m.M
	g = bL
	goto Y
z:
	b7 = m.Env.PyObject_GetAttr(m, i, aT)
	a = m.M
	j = b7
	goto A
B:
	O = 2893
	if 1073741823 < y {
		c = l1
		d = O
		goto a
	}
	a9 = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		c = l1
		d = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = l1
	d = O
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	s = L
	a0 = b
	p = N
	a1 = 2
	goto D
E:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = a2
	goto d
}
func Fn6492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bf, b, bg, F, G, S, bh, bi, l, z, bj, bk, bl, A, T int32
	var c, bm, U, bn, V, bo, B, bp, bq, br, W, X, bs, q, Y, Z int32
	var bt, bu, C, bv, aa, bw, bx, H, by, ab, bz, bA, f, ac, bB, bC int32
	var bD, bE, ad, ae, af, ag, ah, ai, I, bF, bG, j, aj, ak, al, bH int32
	var am, bI, an, bJ, bK, ao, ap, aq, ar, as, J, h, at, bL, K, bM int32
	var s, au, av, bN, bO, bP, aw, g, bQ, ax, bR, ay, bS, bT, i, L int32
	var bU, az, bV, aA, bW, bX, k, bY, bZ, D, n, aB, aC, aD, aE, b0 int32
	var aF, N, b1, aG, aH, o, t, u, aI, aJ, v, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, p, r, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, O, P, Q, d, e, a8, w, a9, ba, bb, x int32
	var E, bc, bd, be, y int32
	var b2 int64
	_, _ = bl, br
	R = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bg = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == R {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 9961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125320
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, B+124861, b)
	a = m.M
b:
	be = m.G1
	Fn6399(m, be+9913, 54, be+2793)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
l:
	if q != 0 {
		goto C
	}
	d = 0
	e = 55
a:
	a8 = m.G1
	Fn6399(m, a8+9913, e, a8+2793)
	a = m.M
	w = d
	a9 = 0
D:
	if w == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = a9
E:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		y = x
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		y = x
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		y = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = x
	goto c
F:
	bs = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	q = bs
	goto l
G:
	if l == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
f:
	bm = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[104])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if V == 0 {
		goto F
	}
	bo = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	q = bo
	goto l
j:
	if l2 != 1 {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	c = A
	goto f
k:
	bh = m.G1
	bi = Fn6483(m, l3, l1+l2<<2, b+64, b+60, l2, F, bh+9961)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto G
	}
	if l2 != 0 {
		c = l
		goto f
	}
	if l != 0 {
		c = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 9961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, z+124861, b+32)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto k
C:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if q == bt {
		goto J
	}
	bv = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[104])))
	if C == 0 {
		goto K
	}
	bw = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	H = bw
L:
	if H != 0 {
		x = H
		goto E
	}
	d = 0
	e = 56
	goto a
J:
	by = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[105])))
	if C == 0 {
		goto M
	}
	bz = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = bz
N:
	ac = 58
	if f != 0 {
		goto O
	}
	d = 0
	e = ac
	goto a
K:
	bx = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	H = bx
	goto L
M:
	bA = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = bA
	goto N
O:
	bB = m.G18
	if f == bB {
		goto n
	}
	bC = m.G17
	if f == bC {
		goto n
	}
	bD = m.G5
	if f != bD {
		goto P
	}
n:
	bE = m.G18
	af = base.B2i32(f == bE)
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if af != 0 {
		goto R
	}
	h = 0
S:
	at = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[106])))
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[107])))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bL, K, bM)
	a = m.M
	if s == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		g = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	g = s
p:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[108])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto U
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	i = bS
V:
	L = 0
	if i == L {
		p = L
		r = g
		goto d
	}
	bU = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[109])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aA == 0 {
		goto W
	}
	bW = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	k = bW
X:
	if k == 0 {
		p = L
		r = g
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G12
	if bY != bZ {
		goto Y
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	b0 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[110])))
	if aF == 0 {
		goto ab
	}
	aH = b + 64
	o = aF
	t = D
	u = n
	aI = 2
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
ad:
	v = m.Env.PyObject_Vectorcall(m, t, aH, aI, o)
	a = m.M
	if u == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aU = 63
	if v == 0 {
		d = h
		e = aU
		goto a
	}
	Fn6493(m, v)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		d = h
		e = aU
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	aX = 63
	if aW == 0 {
		O = h
		P = v
		Q = aX
		goto h
	}
	d = h
	e = aX
	goto a
h:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = O
	e = Q
	goto a
v:
	w = j
	a9 = j
	goto D
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		d = ad
		e = ac
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	as = 58
	J = 0
	if ar == J {
		O = J
		P = f
		Q = as
		goto h
	}
	d = J
	e = as
	goto a
P:
	ad = 0
	ae = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ae < ad {
		goto ae
	}
	af = ae
	goto Q
R:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
af:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), I)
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
	if j == 0 {
		d = I
		e = 59
		goto a
	}
	al = m.G5
	if j == al {
		h = al
		goto S
	}
	bH = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[104])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if an == 0 {
		goto ag
	}
	bJ = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, j)
	a = m.M
	ao = bJ
ah:
	if 0 <= ao {
		goto ai
	}
	d = j
	e = 61
	goto a
ag:
	bK = m.Env.PyObject_SetAttr(m, c, am, j)
	a = m.M
	ao = bK
	goto ah
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
	goto v
T:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto x
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, av, bO)
	a = m.M
	if bP != 0 {
		goto aj
	}
	d = h
	e = 63
	goto a
x:
	aw = Fn6402(m, K)
	a = m.M
	if aw != 0 {
		g = aw
		goto p
	}
	d = h
	e = 63
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	bT = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	i = bT
	goto V
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if i == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	a4 = 63
	if p == 0 {
		d = h
		e = a4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		d = h
		e = a4
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	a7 = 63
	if a6 != 0 {
		d = h
		e = a7
		goto a
	}
	O = h
	P = p
	Q = a7
	goto h
W:
	bX = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	k = bX
	goto X
ak:
	p = k
	r = g
	goto d
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	p = k
	r = D
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	b1 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[110])))
	if aG == N {
		goto ak
	}
	aH = b + 68
	o = aG
	t = g
	u = N
	aI = -2147483647
	goto ac
}
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, ad, br, N, O, ae, bs, bt, af, bu, z, ag, P, bv, A int32
	var bw, bx, by, B, ah, ai, Q, aj, bz, C, ak, R, bA, al, c, bB int32
	var am, bC, D, bD, bE, bF, E, an, ao, ap, bG, d, bH, bI, bJ, bK int32
	var aq, ar, as, at, au, bL, h, av, bM, bN, i, aw, ax, ay, az, aA int32
	var F, bO, aB, aC, bP, bQ, e, bR, aD, bS, aE, bT, bU, g, aF, aG int32
	var bV, aH, bW, aI, bX, aJ, bY, bZ, j, b0, b1, b2, S, T, aK, aL int32
	var aM, aN, aO, G, aP, p, b3, k, aQ, q, aR, aS, aT, aU, aV, aW int32
	var aX, aY, H, aZ, a0, a1, a2, b4, U, V, W, X, Y, Z, r, s int32
	var t, u, v, w, a3, a4, l, x, n, o, I, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, b5, aa, b6, bf, bg, bh, bi, bj, bk, ab, J int32
	var ac, bl, f, K, bm, bn, L, bo, bp, y int32
	var b7 int64
	_, _ = by, bF
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	b7 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 69694
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125320
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, D+124861, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	ap = m.G1
	Fn6399(m, ap+69594, 111, ap+2793)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
p:
	if d == 0 {
		goto d
	}
	bH = m.G18
	if d == bH {
		goto q
	}
	bI = m.G17
	if d == bI {
		goto q
	}
	bJ = m.G5
	if d != bJ {
		goto E
	}
q:
	bK = m.G18
	ar = base.B2i32(d == bK)
F:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if ar == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bL = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[114])))
	if h == 0 {
		aA = c
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
J:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[105])))
	i = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483647), h)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if i != 0 {
		goto K
	}
	aA = 0
I:
	F = 0
	U = F
	V = aA
	W = F
	X = F
	Y = F
	Z = 113
L:
	if V == 0 {
		l = U
		x = W
		n = X
		o = Y
		I = Z
		goto h
	}
	r = U
	s = V
	t = W
	u = X
	v = Y
	w = Z
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		l = r
		x = t
		n = u
		o = v
		I = w
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		l = r
		x = t
		n = u
		o = v
		I = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = r
	x = t
	n = u
	o = v
	I = w
h:
	if o == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	bb = m.G1
	Fn6399(m, bb+69594, I, bb+2793)
	a = m.M
	if x != 0 {
		aa = x
		goto v
	}
M:
	f = 0
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		y = f
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		y = f
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		y = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = f
	goto c
N:
	bG = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bG
	goto p
m:
	bA = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[105])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if am == 0 {
		goto N
	}
	bC = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bC
	goto p
n:
	if l2 != 1 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bz = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[113])))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	R = C
	goto m
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
o:
	bs = m.G1
	bt = Fn6483(m, l3, l1+l2<<2, b+64, b+56, l2, N, bs+69694)
	a = m.M
	if bt < 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 0 {
		P = af
		goto Q
	}
	bu = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[113])))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	P = z
Q:
	if l2 != 0 {
		R = P
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bv != 0 {
		R = P
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 69694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, A+124861, b+32)
	a = m.M
	goto f
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	goto o
w:
	if 1073741823 < ab {
		f = J
		goto a
	}
	bl = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bl
	if bl != 0 {
		f = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	f = J
	goto a
d:
	bk = m.G1
	Fn6399(m, bk+69594, 112, bk+2793)
	a = m.M
	goto M
T:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
E:
	aq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aq < 0 {
		goto T
	}
	ar = aq
	goto F
G:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		f = bf
		goto a
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	f = bh
	goto a
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = b6
	J = 0
	ac = aa
	goto w
e:
	be = m.G1
	Fn6399(m, be+69594, 117, be+2793)
	a = m.M
	b5 = m.G5
	aa = b5
	goto v
U:
	Fn6493(m, q)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
K:
	bO = m.G5
	if i == bO {
		goto V
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB <= 1073741823 {
		goto W
	}
	f = i
	goto a
V:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[107])))
	e = Fn6390(m, bQ)
	a = m.M
	if e == 0 {
		goto e
	}
	bR = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[108])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aE == 0 {
		goto X
	}
	bT = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	g = bT
Y:
	aF = 0
	aG = 117
	bV = m.G5
	if g != 0 {
		goto Z
	}
	aH = 0
	r = aH
	s = e
	t = bV
	u = aH
	v = aF
	w = aG
	goto u
W:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	ab = aC
	J = i
	ac = i
	goto w
X:
	bU = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	g = bU
	goto Y
Z:
	bW = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[109])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aJ == 0 {
		goto aa
	}
	bY = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	j = bY
ab:
	b0 = m.G5
	if j != 0 {
		goto ac
	}
	r = g
	s = e
	t = b0
	u = 0
	v = aF
	w = aG
	goto u
aa:
	bZ = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	j = bZ
	goto ab
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G12
	if b1 == b2 {
		goto ad
	}
	aO = b + 68
	G = 0
	aP = -2147483647
	p = e
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	b3 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[110])))
	if k != 0 {
		goto af
	}
	aZ = g
	a0 = p
	a1 = j
	a2 = G
ag:
	b4 = m.G5
	U = aZ
	V = a0
	W = b4
	X = a1
	Y = a2
	Z = 117
	goto L
ad:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aO = b + 64
	G = T
	aP = 2
	p = S
	goto ae
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
aj:
	q = m.Env.PyObject_Vectorcall(m, p, aO, aP, k)
	a = m.M
	Fn6376(m, G)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if q != 0 {
		goto U
	}
	H = 0
	aZ = H
	a0 = H
	a1 = H
	a2 = H
	goto ag
}
func Fn8987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, Y, bc, y, Z, J, aa, K, ab, bd, be, L, ac, N, ad int32
	var z, bf, bg, bh, bi, bj, ae, O, P, af, bk, ag, ah, Q, n, o int32
	var bl, bm, bn, bo, ai, bp, aj, c, bq, ak, br, bs, e, al, am, bt int32
	var an, bu, ao, bv, bw, j, A, ap, R, bx, by, aq, ar, as, bz, B int32
	var bA, C, bB, bC, f, bD, at, bE, au, bF, bG, p, av, aw, bH, bI int32
	var g, bJ, ax, bK, ay, bL, bM, d, az, aA, bN, q, bO, bP, S, bQ int32
	var bR, bS, bT, h, bU, bV, bW, bX, bY, T, aB, aC, r, aD, aE, aF int32
	var U, aG, aH, V, aI, aJ, aK, aL, bZ, i, aM, aN, b0, b1, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, s, t, aX, aY, W, X, D, k, l int32
	var aZ, u, v, a0, a1, E, a2, a3, F, a4, a5, w, G, b2, b3, b4 int32
	var H, a6, a7, I, a8, a9, ba, x int32
	var b5 int64
	_, _ = bh, b4
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Y = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	b5 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto n
	}
	Z = l1 + l2<<2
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 85375
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27635
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, z+124861, b)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn8765(m, ba+85335, 882, ba+3787)
	a = m.M
	x = 0
f:
	m.G0 = b + 80
	return x
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 85375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, G+124861, b+32)
	a = m.M
	goto d
E:
	w = n + 2
	goto c
F:
	w = n + 3
	goto c
g:
	bp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[117])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ak == 0 {
		goto G
	}
	br = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = br
H:
	al = 891
	am = 0
	if e == am {
		D = al
		goto k
	}
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[118])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ao == 0 {
		goto I
	}
	bv = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	j = bv
J:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto K
	}
	if 1073741823 < A {
		goto p
	}
	ap = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	R = 0
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[119])))
	aq = m.Env.PySequence_Contains(m, j, by)
	a = m.M
	if R <= aq {
		goto L
	}
	s = j
	t = 891
q:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		k = R
		l = t
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		k = R
		l = t
		goto a
	}
	W = s
	X = t
r:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	D = X
k:
	k = 0
	l = D
a:
	aZ = m.G1
	Fn8765(m, aZ+85335, l, aZ+3787)
	a = m.M
	u = k
	v = am
M:
	if u == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		x = v
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		x = v
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		x = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = v
	goto f
s:
	ae = (2 - l2) & 3
	if ae == 0 {
		Q = l2
		goto N
	}
	O = l2
	P = b + 56 + l2<<2
	af = ae
O:
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if bk == 0 {
		w = O
		goto c
	}
	ag = O + 1
	ah = af + -1
	if ah != 0 {
		O = ag
		P = P + 4
		af = ah
		goto O
	}
	Q = ag
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = Q
	o = b + 56 + Q<<2
P:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if bl == 0 {
		w = n
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bm != 0 {
		goto Q
	}
	w = n + 1
	goto c
B:
	bi = m.G1
	bj = Fn8903(m, l3, Z, b+64, b+56, l2, y, bi+85375)
	a = m.M
	if bj < 0 {
		goto d
	}
	goto s
n:
	if l2 != 2 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto g
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bd = m.G1
	be = Fn8903(m, l3, Z, b+64, b+56, l2, y, bd+85375)
	a = m.M
	if be < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto o
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bn == 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bo == 0 {
		goto F
	}
	ai = n + 4
	if ai != 2 {
		n = ai
		o = o + 16
		goto P
	}
	goto g
G:
	bs = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = bs
	goto H
I:
	bw = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	j = bw
	goto J
t:
	D = 896
	goto k
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	aW = 896
	if aV != 0 {
		k = 0
		l = aW
		goto a
	}
	W = d
	X = aW
	goto r
K:
	if 1073741823 < A {
		k = 0
		l = al
		goto a
	}
	aR = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	aS = 891
	aT = 0
	if aR == aT {
		W = e
		X = aS
		goto r
	}
	k = aT
	l = aS
	goto a
L:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bz = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[117])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aq != 1 {
		goto V
	}
	if C == 0 {
		goto W
	}
	bB = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	f = bB
X:
	if f != 0 {
		goto Y
	}
	D = 892
	goto k
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	aN = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483645), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if aO == 0 {
		goto aa
	}
	u = i
	v = aO
	goto M
V:
	if C == 0 {
		goto ab
	}
	bH = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	g = bH
ac:
	if g == 0 {
		goto t
	}
	bJ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[122])))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ay == 0 {
		goto ad
	}
	bL = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	d = bL
ae:
	if d != 0 {
		goto af
	}
	s = g
	t = 896
	goto q
W:
	bC = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	f = bC
	goto X
Y:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[119])))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto ag
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, f, at)
	a = m.M
	p = bF
ah:
	if p != 0 {
		goto ai
	}
	s = f
	t = 892
	goto q
ag:
	bG = m.Env.PyObject_GetAttr(m, f, at)
	a = m.M
	p = bG
	goto ah
ai:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		i = p
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = p
	goto b
ab:
	bI = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	g = bI
	goto ac
ad:
	bM = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	d = bM
	goto ae
af:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bN = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[123])))
	bO = m.G5
	if q != bO {
		goto aj
	}
	bP = m.G5
	if d != bP {
		goto h
	}
	r = 1
i:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if r == 0 {
		goto ak
	}
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[124])))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741824 <= aG {
		i = U
		goto b
	}
	aJ = aF + 1037796
	aK = aG
	aL = U
al:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = bZ
	goto b
h:
	h = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	if h == 0 {
		goto u
	}
	bU = m.G18
	if h == bU {
		goto z
	}
	bV = m.G17
	if h == bV {
		goto z
	}
	bW = m.G5
	if h != bW {
		goto am
	}
z:
	bX = m.G18
	T = base.B2i32(h == bX)
an:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if T < 0 {
		goto u
	}
	r = T
	goto i
aj:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = m.G10
	if S == bQ {
		goto h
	}
	bR = m.G26
	if S != bR {
		goto ao
	}
	if d != q {
		goto h
	}
	r = 1
	goto i
ao:
	bS = m.G27
	if S != bS {
		goto h
	}
	if d == q {
		r = 1
		goto i
	}
	bT = m.Env.PyUnicode_Equal(m, d, q)
	a = m.M
	r = base.B2i32(bT != 0)
	goto i
am:
	bY = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	T = bY
	goto an
ak:
	aH = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[125])))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aI {
		i = V
		goto b
	}
	aJ = aH + 1037040
	aK = aI
	aL = V
	goto al
aa:
	k = i
	l = 897
	goto a
}
func Fn9121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, bh, b, V, G, H, W, I, X, J, Y, bi, bj, Z, bk, aa int32
	var bl, ab, v, bm, K, bn, w, ac, L, N, ad, O, ae, bo, af, bp int32
	var ag, p, bq, ah, ai, br, bs, bt, k, l, P, bu, bv, aj, bw, Q int32
	var bx, q, ak, al, by, bz, bA, am, f, bB, an, bC, ao, bD, bE, c int32
	var ap, aq, ar, bF, R, bG, r, as, at, bH, bI, bJ, au, d, bK, bL int32
	var S, T, av, aw, ax, ay, g, e, az, aA, U, bM, bN, i, aB, x int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bO, aM, bP, aN, bQ, bR int32
	var aO, bS, aP, bT, aQ, bU, bV, aR, aS, aT, aU, aV, aW, j, n, aX int32
	var aY, aZ, s, t, a0, a1, h, a2, o, y, a3, a4, z, a5, a6, A int32
	var a7, a8, a9, B, bW, bX, bY, C, ba, bb, D, bc, bd, E, be, bf int32
	var bg, u int32
	var bZ, b0 int64
	_, _, _ = bq, bt, bY
	F = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	V = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	if l3 == F {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto g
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
		goto p
	case 3:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	bq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	ah = p + 6745
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto I
	}
	ai = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, p+124861, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bg = m.G1
	Fn8765(m, bg+88686, 3090, bg+3787)
	a = m.M
	u = 0
d:
	m.G0 = b + 96
	return u
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27635
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, B+124861, b+32)
	a = m.M
	goto g
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+87)))
	if bv&32 == 0 {
		goto e
	}
	aj = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[130])))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[131])))
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bw, Q, bx)
	a = m.M
	if q == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		f = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	f = q
r:
	bB = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[132])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ao == 0 {
		goto L
	}
	bD = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	c = bD
M:
	if c != 0 {
		goto N
	}
	j = f
	n = 0
f:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aZ = 3094
	if n == 0 {
		h = aZ
		goto a
	}
	s = aZ
	t = n
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		h = s
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = s
a:
	a2 = m.G1
	Fn8765(m, a2+88686, h, a2+3787)
	a = m.M
	o = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		u = o
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		u = o
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		u = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = o
	goto d
m:
	switch l2 + -2 {
	case 0:
		L = F
		goto v
	case 1:
		goto O
	default:
		goto F
	}
n:
	bi = m.G1
	bj = Fn8903(m, l3, l1+l2<<2, b+80, b+64, l2, G, bi+94045)
	a = m.M
	if bj < 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		v = Z
		goto P
	}
	bk = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < aa {
		goto Q
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = aa + 1
Q:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	v = ab
P:
	if 1 < uint32(l2) {
		k = v
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bm == 0 {
		a9 = l2
		goto q
	}
	K = l2 + 1
	if K == 2 {
		k = v
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bn == 0 {
		a9 = K
		goto q
	}
	k = v
	goto b
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto o
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto p
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	if L != 0 {
		k = L
		goto b
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto W
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
W:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	k = ag
	goto b
O:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	L = w
	goto v
G:
	ah = p + 7219
	goto H
I:
	ai = 2
	goto J
Y:
	if e == 0 {
		j = d
		n = g
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		j = d
		n = g
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		j = d
		n = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = d
	n = g
	goto f
e:
	bO = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[128])))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if aN == 0 {
		goto Z
	}
	bQ = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, l, aM, P)
	a = m.M
	aO = bQ
aa:
	if 0 <= aO {
		goto ab
	}
	h = 3099
	goto a
K:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto w
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, al, bz)
	a = m.M
	if bA != 0 {
		goto ac
	}
	h = 3094
	goto a
w:
	am = Fn8768(m, Q)
	a = m.M
	if am != 0 {
		f = am
		goto r
	}
	h = 3094
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
L:
	bE = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	c = bE
	goto M
N:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ar = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[130])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[133])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, R, bG)
	a = m.M
	if r == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		d = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	d = r
y:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G12
	if bK == bL {
		goto ae
	}
	g = c
	e = 0
	az = b + 80 | 4
	aA = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	U = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	i = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
	if i == 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
ag:
	x = m.Env.PyObject_Vectorcall(m, g, az, aA, i)
	a = m.M
	if e == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if x != 0 {
		goto ah
	}
	h = 3094
	goto a
ad:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto C
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, at, bI)
	a = m.M
	if bJ != 0 {
		goto ai
	}
	s = 3096
	t = c
	goto t
C:
	au = Fn8768(m, R)
	a = m.M
	if au != 0 {
		d = au
		goto y
	}
	s = 3096
	t = c
	goto t
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ae:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	g = S
	e = T
	az = b + 80
	aA = 3
	goto af
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
Z:
	bR = m.Env.PyObject_SetAttr(m, l, aM, P)
	a = m.M
	aO = bR
	goto aa
ab:
	bS = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[129])))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aQ == 0 {
		goto al
	}
	bU = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l, aP, k)
	a = m.M
	aR = bU
am:
	if 0 <= aR {
		goto an
	}
	h = 3100
	goto a
al:
	bV = m.Env.PyObject_SetAttr(m, l, aP, k)
	a = m.M
	aR = bV
	goto am
an:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		o = aS
		goto u
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	o = aU
	goto u
}
func Fn9322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, ba, b, bb, N, O, ae, bc, bd, r, w, be, bf, bg, x, af int32
	var c, bh, ag, bi, ah, bj, y, bk, bl, bm, ai, aj, bn, s, ak, P int32
	var al, bo, bp, am, an, ao, bq, z, br, A, bs, bt, d, t, B, Q int32
	var bu, ap, aq, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, C, ar int32
	var bG, R, D, as, h, bH, at, bI, au, bJ, bK, e, S, bL, av, aw int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, E, bX, F, T, ax int32
	var j, U, bY, bZ, b0, ay, az, b1, b2, aA, aB, aC, aD, aE, G, aF int32
	var aG, aH, aI, b3, b4, f, u, V, aJ, aK, W, b5, aL, aM, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, H, aN, ch, I, X, aO, i int32
	var ci, aP, cj, aQ, ck, cl, g, Y, cm, aR, aS, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, J, cy, K, Z, aT, k, aU, cz, cA, aV int32
	var cB, cC, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, aa, ab, ac, l int32
	var n, o, p, a6, q, L, a7, a8, a9, v int32
	var cD int64
	_, _ = bg, bm
	ad = 0
	ba = m.G0
	b = ba - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bb = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ad {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 125320
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, y+124861, b)
	a = m.M
b:
	a9 = m.G1
	Fn9155(m, a9+97962, 1178, a9+2093)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
m:
	ak = 1179
	if s != 0 {
		goto C
	}
	P = 0
	l = P
	n = P
	o = P
	p = ak
a:
	Fn9133(m, l)
	a = m.M
	Fn9133(m, o)
	a = m.M
	Fn9133(m, n)
	a = m.M
	a6 = m.G1
	Fn9155(m, a6+97962, p, a6+2093)
	a = m.M
	q = 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		v = q
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		v = q
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		v = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	v = q
	goto c
D:
	bn = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	s = bn
	goto m
E:
	if r == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
e:
	bh = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[138])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ah == 0 {
		goto D
	}
	bj = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	s = bj
	goto m
k:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto e
l:
	bc = m.G1
	bd = Fn9212(m, l3, l1+l2<<2, b+64, b+60, l2, N, bc+98090)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd < 0 {
		goto E
	}
	if l2 != 0 {
		c = r
		goto e
	}
	if r != 0 {
		c = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125320
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, w+124861, b+32)
	a = m.M
	goto b
A:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto l
C:
	al = 0
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[139])))
	am = m.Env.PySequence_Contains(m, s, bp)
	a = m.M
	if am < al {
		aa = s
		ab = al
		ac = ak
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bq = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[138])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if am != 1 {
		goto H
	}
	if A == 0 {
		goto I
	}
	bs = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	d = bs
J:
	t = 1180
	B = 0
	if d == B {
		aJ = B
		aK = t
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G27
	if Q != bu {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto L
	}
	h = d
g:
	bH = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[141])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if au == 0 {
		goto M
	}
	bJ = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	e = bJ
N:
	if e != 0 {
		goto O
	}
	l = B
	n = 0
	o = h
	p = t
	goto a
f:
	l = aa
	n = ab
	o = 0
	p = ac
	goto a
P:
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G27
	if W != b5 {
		goto Q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL <= 1073741823 {
		goto R
	}
	i = f
h:
	ci = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[141])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aQ == 0 {
		goto S
	}
	ck = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	g = ck
T:
	if g == 0 {
		aa = V
		ab = i
		ac = u
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cm = m.G27
	if Y != cm {
		goto U
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if aR <= 1073741823 {
		goto V
	}
	k = g
i:
	aU = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	cB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aX = 25
	aY = 31
	aZ = 2
	a0 = 7
	a1 = Fn9223(m, b+64, 4, cB+cC+3, aW<<(uint(aX)%32)>>(uint(aY)%32)+int32(uint32(aW)>>(uint(aZ)%32))&a0|(aV<<(uint(aX)%32)>>(uint(aY)%32)+int32(uint32(aV)>>(uint(aZ)%32))&a0))
	a = m.M
	if a1 == 0 {
		l = V
		n = i
		o = k
		p = u
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	q = a1
	goto d
o:
	aa = aJ
	ab = 0
	ac = aK
	goto f
H:
	if A == 0 {
		goto W
	}
	b3 = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	f = b3
X:
	u = 1182
	V = 0
	if f != 0 {
		goto P
	}
	aJ = V
	aK = u
	goto o
I:
	bt = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	d = bt
	goto J
r:
	if 1073741823 < R {
		h = D
		goto g
	}
	as = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		h = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = D
	goto g
K:
	bv = m.G26
	if Q != bv {
		goto Y
	}
	bw = m.G26
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = by
s:
	if C != 0 {
		goto Z
	}
	ar = 0
	l = d
	n = ar
	o = ar
	p = t
	goto a
L:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	R = aq
	D = d
	goto r
Y:
	bz = m.G10
	if Q == bz {
		bA = m.G10
		bB = *(*int32)(unsafe.Add(a, uint32(bA)+44))
		bC = m.T0[bB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = bC
		goto s
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[140])))
	bF = m.Env.PyObject_Format(m, d, bE)
	a = m.M
	C = bF
	goto s
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	R = bG
	D = C
	goto r
M:
	bK = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	e = bK
	goto N
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = m.G27
	if S != bL {
		goto aa
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av <= 1073741823 {
		goto ab
	}
	j = e
j:
	U = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	az = 5
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = 25
	aC = 31
	aD = 2
	aE = 7
	G = Fn9223(m, b+64, az, b1+b2+az, aA<<(uint(aB)%32)>>(uint(aC)%32)+int32(uint32(aA)>>(uint(aD)%32))&aE|(ay<<(uint(aB)%32)>>(uint(aC)%32)+int32(uint32(ay)>>(uint(aD)%32))&aE))
	a = m.M
	if G == 0 {
		l = B
		n = j
		o = h
		p = t
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH <= 1073741823 {
		goto ac
	}
	q = G
	goto d
u:
	if 1073741823 < T {
		j = F
		goto j
	}
	ax = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		j = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = F
	goto j
aa:
	bM = m.G26
	if S != bM {
		goto ad
	}
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = bP
v:
	if E != 0 {
		goto ae
	}
	l = e
	n = 0
	o = h
	p = t
	goto a
ab:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	F = e
	T = aw
	goto u
ad:
	bQ = m.G10
	if S == bQ {
		bR = m.G10
		bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
		bT = m.T0[bS].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		E = bT
		goto v
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[140])))
	bW = m.Env.PyObject_Format(m, e, bV)
	a = m.M
	E = bW
	goto v
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	F = E
	T = bX
	goto u
ac:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		q = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = G
	goto d
W:
	b4 = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	f = b4
	goto X
w:
	if 1073741823 < X {
		i = I
		goto h
	}
	aO = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		i = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = I
	goto h
Q:
	b6 = m.G26
	if W != b6 {
		goto af
	}
	b7 = m.G26
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	H = b9
x:
	if H != 0 {
		goto ag
	}
	aN = 0
	l = f
	n = aN
	o = aN
	p = u
	goto a
R:
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	I = f
	X = aM
	goto w
af:
	ca = m.G10
	if W == ca {
		cb = m.G10
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		H = cd
		goto x
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[140])))
	cg = m.Env.PyObject_Format(m, f, cf)
	a = m.M
	H = cg
	goto x
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	I = H
	X = ch
	goto w
S:
	cl = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	g = cl
	goto T
y:
	if 1073741823 < Z {
		k = K
		goto i
	}
	aT = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		k = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = K
	goto i
U:
	cn = m.G26
	if Y != cn {
		goto ah
	}
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	J = cq
z:
	if J != 0 {
		goto ai
	}
	l = g
	n = i
	o = 0
	p = u
	goto a
V:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	K = g
	Z = aS
	goto y
ah:
	cr = m.G10
	if Y == cr {
		cs = m.G10
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
		cu = m.T0[ct].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		J = cu
		goto z
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[140])))
	cx = m.Env.PyObject_Format(m, g, cw)
	a = m.M
	J = cx
	goto z
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	K = J
	Z = cy
	goto y
}
func Fn9776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bp, b, Y, H, I, Z, bq, br, aa, bs, ab, bt, ac, J, ad int32
	var bu, ae, bv, af, K, bw, y, bx, by, bz, z, ag, ah, L, ai, bA int32
	var A, bB, aj, bC, N, d, O, ak, P, bD, Q, bE, r, al, B, bF int32
	var bG, bH, C, am, an, D, ao, ap, aq, ar, bI, bJ, bK, as, c, bL int32
	var at, au, av, aw, bM, bN, bO, bP, bQ, bR, bS, f, R, ax, ay, bT int32
	var S, bU, s, az, aA, bV, bW, bX, aB, h, bY, aC, bZ, aD, b0, b1 int32
	var e, aE, aF, b2, b3, b4, b5, aG, aH, aI, aJ, T, aK, o, b6, b7 int32
	var U, V, aL, aM, aN, aO, p, t, aP, aQ, W, aR, aS, aT, aU, aV int32
	var aW, aX, aY, g, aZ, a0, a1, a2, b8, b9, ca, cb, q, a3, a4, a5 int32
	var a6, a7, u, v, w, i, j, k, l, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, n, E, bj, bk, F, bl, bm, G, bn, bo, x int32
	var cc, cd int64
	_, _ = bz, bH
	X = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == X {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 10898
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125320
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, B+124861, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aq = m.G1
	Fn9657(m, aq+10883, 852, aq+2429)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		x = n
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		x = n
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		x = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = n
	goto c
a:
	bi = m.G1
	Fn9657(m, bi+10883, 865, bi+2429)
	a = m.M
	n = 0
	goto d
k:
	bL = m.G55
	at = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto t
	}
	bM = m.G55
	bN = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, bM, P)
	a = m.M
	f = bN
u:
	R = 0
	if f != 0 {
		goto K
	}
	ax = 0
	u = ax
	v = R
	w = ax
e:
	i = 0
	j = u
	k = v
	l = w
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if l == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
L:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto M
	}
	bI = m.G22
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ar, bJ)
	a = m.M
	if bK == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	as = Fn9660(m, Q)
	a = m.M
	if as == 0 {
		goto a
	}
	c = as
	goto k
p:
	ak = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[148])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[149])))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bD, Q, bE)
	a = m.M
	if r == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		c = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	c = r
	goto k
r:
	if l2 != 1 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bA = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(bA)))
	if A < 1073741824 {
		goto O
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	d = N
	O = N
	goto p
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
s:
	bq = m.G1
	br = Fn9762(m, l3, l1+l2<<2, b+64, b+80, l2, H, bq+10898)
	a = m.M
	if br < 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa != 0 {
		J = aa
		goto P
	}
	bs = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ab {
		goto Q
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ab + 1
Q:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	J = ac
P:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad != 0 {
		K = ad
		goto R
	}
	bu = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ae {
		goto S
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae + 1
S:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	K = af
R:
	if l2 != 0 {
		d = J
		O = K
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bw != 0 {
		d = J
		O = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 10898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+124861, b+32)
	a = m.M
	goto f
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	goto s
O:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	if A == 1073741823 {
		goto w
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = A + 2
	goto w
t:
	if au == 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bO != 0 {
		bP = m.G55
		bQ = Fn9665(m, bP, P)
		a = m.M
		f = bQ
		goto u
	}
U:
	bR = m.G55
	bS = Fn9666(m, bR, P)
	a = m.M
	f = bS
	goto u
K:
	ay = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[148])))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[150])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bT, S, bU)
	a = m.M
	if s == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		h = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	h = s
x:
	bY = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[151])))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aD == 0 {
		goto W
	}
	b0 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	e = b0
X:
	if e != 0 {
		goto Y
	}
	i = h
	j = 0
	k = R
	l = f
	goto l
y:
	u = 0
	v = R
	w = f
	goto e
V:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto Z
	}
	bV = m.G22
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aA, bW)
	a = m.M
	if bX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aB = Fn9660(m, S)
	a = m.M
	if aB == 0 {
		goto y
	}
	h = aB
	goto x
W:
	b1 = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	e = b1
	goto X
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	b2 = m.G18
	if d == b2 {
		goto A
	}
	b3 = m.G17
	if d == b3 {
		goto A
	}
	b4 = m.G5
	if d != b4 {
		goto aa
	}
A:
	b5 = m.G18
	aI = base.B2i32(d == b5)
ab:
	if aI == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		o = d
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
	o = d
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G12
	if b6 == b7 {
		goto ad
	}
	p = 0
	t = e
	aP = b + 68
	aQ = -2147483646
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	W = Fn9643(m, t, aP, aQ)
	a = m.M
	if p == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	aX = 0
	if W != 0 {
		goto af
	}
	aY = 0
	i = aX
	j = aY
	k = aY
	l = f
	goto l
aa:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aH < aG {
		u = e
		v = aG
		w = f
		goto e
	}
	aI = aH
	goto ab
ac:
	T = 0
	aK = m.Env.PyLong_FromLong(m, T)
	a = m.M
	if aK == T {
		u = e
		v = T
		w = f
		goto e
	}
	o = aK
	goto B
ad:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aL + 1
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	p = V
	t = U
	aP = b + 64
	aQ = 3
	goto ae
af:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		i = aX
		j = 0
		k = W
		l = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto F
	}
	b8 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	q = b8
G:
	if q != 0 {
		goto ai
	}
	a3 = 0
	u = g
	v = a3
	w = a3
	goto e
F:
	if a0 == 0 {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if b9 != 0 {
		ca = Fn9665(m, c, g)
		a = m.M
		q = ca
		goto G
	}
aj:
	cb = Fn9666(m, c, g)
	a = m.M
	q = cb
	goto G
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		n = q
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		n = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = q
	goto d
}
func Fn9777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bp, b, Y, H, I, Z, bq, br, aa, bs, ab, bt, ac, J, ad int32
	var bu, ae, bv, af, K, bw, y, bx, by, bz, z, ag, ah, L, ai, bA int32
	var A, bB, aj, bC, N, d, O, ak, P, bD, Q, bE, r, al, B, bF int32
	var bG, bH, C, am, an, D, ao, ap, aq, ar, bI, bJ, bK, as, c, bL int32
	var at, au, av, aw, bM, bN, bO, bP, bQ, bR, bS, f, R, ax, ay, bT int32
	var S, bU, s, az, aA, bV, bW, bX, aB, h, bY, aC, bZ, aD, b0, b1 int32
	var e, aE, aF, b2, b3, b4, b5, aG, aH, aI, aJ, T, aK, o, b6, b7 int32
	var U, V, aL, aM, aN, aO, p, t, aP, aQ, W, aR, aS, aT, aU, aV int32
	var aW, aX, aY, g, aZ, a0, a1, a2, b8, b9, ca, cb, q, a3, a4, a5 int32
	var a6, a7, u, v, w, i, j, k, l, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, n, E, bj, bk, F, bl, bm, G, bn, bo, x int32
	var cc, cd int64
	_, _ = bz, bH
	X = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == X {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125320
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, B+124861, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aq = m.G1
	Fn9657(m, aq+10905, 868, aq+2429)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		x = n
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		x = n
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		x = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = n
	goto c
a:
	bi = m.G1
	Fn9657(m, bi+10905, 881, bi+2429)
	a = m.M
	n = 0
	goto d
k:
	bL = m.G48
	at = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto t
	}
	bM = m.G48
	bN = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, bM, P)
	a = m.M
	f = bN
u:
	R = 0
	if f != 0 {
		goto K
	}
	ax = 0
	u = ax
	v = R
	w = ax
e:
	i = 0
	j = u
	k = v
	l = w
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if l == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
L:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto M
	}
	bI = m.G22
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ar, bJ)
	a = m.M
	if bK == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	as = Fn9660(m, Q)
	a = m.M
	if as == 0 {
		goto a
	}
	c = as
	goto k
p:
	ak = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[148])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[149])))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bD, Q, bE)
	a = m.M
	if r == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		c = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	c = r
	goto k
r:
	if l2 != 1 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bA = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(bA)))
	if A < 1073741824 {
		goto O
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	d = N
	O = N
	goto p
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
s:
	bq = m.G1
	br = Fn9762(m, l3, l1+l2<<2, b+64, b+80, l2, H, bq+10920)
	a = m.M
	if br < 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa != 0 {
		J = aa
		goto P
	}
	bs = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ab {
		goto Q
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ab + 1
Q:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	J = ac
P:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad != 0 {
		K = ad
		goto R
	}
	bu = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ae {
		goto S
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae + 1
S:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	K = af
R:
	if l2 != 0 {
		d = J
		O = K
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bw != 0 {
		d = J
		O = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+124861, b+32)
	a = m.M
	goto f
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	goto s
O:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	if A == 1073741823 {
		goto w
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = A + 2
	goto w
t:
	if au == 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bO != 0 {
		bP = m.G48
		bQ = Fn9665(m, bP, P)
		a = m.M
		f = bQ
		goto u
	}
U:
	bR = m.G48
	bS = Fn9666(m, bR, P)
	a = m.M
	f = bS
	goto u
K:
	ay = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[148])))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[150])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bT, S, bU)
	a = m.M
	if s == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		h = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	h = s
x:
	bY = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[151])))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aD == 0 {
		goto W
	}
	b0 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	e = b0
X:
	if e != 0 {
		goto Y
	}
	i = h
	j = 0
	k = R
	l = f
	goto l
y:
	u = 0
	v = R
	w = f
	goto e
V:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto Z
	}
	bV = m.G22
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aA, bW)
	a = m.M
	if bX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aB = Fn9660(m, S)
	a = m.M
	if aB == 0 {
		goto y
	}
	h = aB
	goto x
W:
	b1 = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	e = b1
	goto X
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	b2 = m.G18
	if d == b2 {
		goto A
	}
	b3 = m.G17
	if d == b3 {
		goto A
	}
	b4 = m.G5
	if d != b4 {
		goto aa
	}
A:
	b5 = m.G18
	aI = base.B2i32(d == b5)
ab:
	if aI == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		o = d
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
	o = d
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G12
	if b6 == b7 {
		goto ad
	}
	p = 0
	t = e
	aP = b + 68
	aQ = -2147483646
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	W = Fn9643(m, t, aP, aQ)
	a = m.M
	if p == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	aX = 0
	if W != 0 {
		goto af
	}
	aY = 0
	i = aX
	j = aY
	k = aY
	l = f
	goto l
aa:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aH < aG {
		u = e
		v = aG
		w = f
		goto e
	}
	aI = aH
	goto ab
ac:
	T = 0
	aK = m.Env.PyLong_FromLong(m, T)
	a = m.M
	if aK == T {
		u = e
		v = T
		w = f
		goto e
	}
	o = aK
	goto B
ad:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aL + 1
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	p = V
	t = U
	aP = b + 64
	aQ = 3
	goto ae
af:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		i = aX
		j = 0
		k = W
		l = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto F
	}
	b8 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	q = b8
G:
	if q != 0 {
		goto ai
	}
	a3 = 0
	u = g
	v = a3
	w = a3
	goto e
F:
	if a0 == 0 {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if b9 != 0 {
		ca = Fn9665(m, c, g)
		a = m.M
		q = ca
		goto G
	}
aj:
	cb = Fn9666(m, c, g)
	a = m.M
	q = cb
	goto G
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		n = q
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		n = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = q
	goto d
}
func Fn10220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, aj, bA, E, ak, W, al, X, am, bB, bC, Y, an, Z, ao int32
	var F, bD, bE, bF, bG, bH, ap, aa, ab, aq, bI, ar, as, ac, q, r int32
	var bJ, bK, bL, bM, at, d, e, G, bN, au, bO, bP, bQ, av, aw, bR int32
	var bS, ax, bT, ay, az, aA, aB, k, aC, aD, bU, bV, ad, ae, aE, aF int32
	var bW, H, I, x, af, ag, aG, aH, aI, f, aJ, aK, J, g, h, bX int32
	var c, aL, aM, aN, ah, aO, aP, aQ, aR, aS, s, aT, bY, aU, aV, aW int32
	var aX, aY, aZ, a0, bZ, b0, b1, b2, i, ai, t, a1, a2, a3, b3, a4 int32
	var a5, a6, a7, a8, a9, ba, y, bb, bc, K, L, N, O, bd, be, l int32
	var n, o, p, P, bf, bg, z, A, B, j, Q, bh, bi, bj, bk, bl int32
	var u, v, w, bm, bn, bo, bp, R, bq, br, S, bs, bt, C, T, b4 int32
	var b5, b6, U, bu, bv, V, bw, bx, by, D int32
	var b7 int64
	_, _, _ = bF, bQ, b6
	bz = m.G0
	b = bz - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	b7 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	if l3 == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto s
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto t
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 17178
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 27635
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, F+124861, b+16)
	a = m.M
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	by = m.G1
	Fn10060(m, by+17149, 234, by+1596)
	a = m.M
	D = 0
d:
	m.G0 = b + 112
	return D
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 17178
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T + 27635
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, T+124861, b+48)
	a = m.M
	goto b
I:
	C = q + 2
	goto a
J:
	C = q + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	bN = m.G5
	if e != bN {
		goto K
	}
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 20102
	bO = m.G4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, au+125025, b)
	a = m.M
	av = 0
	l = G
	n = av
	o = 235
	p = av
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		z = l
		A = n
		B = o
		j = p
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		z = l
		A = n
		B = o
		j = p
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		z = l
		A = n
		B = o
		j = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = l
	A = n
	B = o
	j = p
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bl = m.G1
	Fn10060(m, bl+17149, B, bl+1596)
	a = m.M
	u = z
	v = 0
	w = A
u:
	if u == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		D = v
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		D = v
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		D = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = v
	goto d
v:
	ap = (2 - l2) & 3
	if ap == 0 {
		ac = l2
		goto L
	}
	aa = l2
	ab = b + 88 + l2<<2
	aq = ap
M:
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bI == 0 {
		C = aa
		goto a
	}
	ar = aa + 1
	as = aq + -1
	if as != 0 {
		aa = ar
		ab = ab + 4
		aq = as
		goto M
	}
	ac = ar
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	q = ac
	r = b + 88 + ac<<2
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if bJ == 0 {
		C = q
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bK != 0 {
		goto O
	}
	C = q + 1
	goto a
F:
	bG = m.G1
	bH = Fn10181(m, l3, ak, b+72, b+88, l2, E, bG+17178)
	a = m.M
	if bH < 0 {
		goto b
	}
	goto v
s:
	if l2 != 2 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	goto e
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	bB = m.G1
	bC = Fn10181(m, l3, ak, b+72, b+88, l2, E, bB+17178)
	a = m.M
	if bC < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
G:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	goto t
O:
	bL = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bL == 0 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bM == 0 {
		goto J
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto N
	}
	goto e
K:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G16
	bS = m.G1
	if aw == bR {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[154])))
	bT = m.G35
	if aw != bT {
		goto U
	}
T:
	ay = m.Env.PyDict_Size(m, e)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		x = e
		af = 1
		ag = ay
		goto w
	}
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az + aA
	x = e
	af = aA
	ag = ay
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x != 0 {
		f = x
		aJ = af
		aK = ag
		goto x
	}
	aG = 235
	aH = 0
V:
	aI = 0
	z = aI
	A = aI
	B = aG
	j = aH
	goto f
x:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	g = J
	h = J
W:
	bX = Fn10213(m, f, aK, b+108, b+104, b+100, aJ)
	a = m.M
	switch bX + 1 {
	case 0:
		K = g
		L = h
		N = 235
		O = J
		goto X
	case 1:
		goto Y
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if h == aN {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = m.Env.PySequence_Contains(m, d, c)
	a = m.M
	if aQ <= aR {
		goto Z
	}
	y = 236
g:
	bb = y
	bc = 0
aa:
	K = c
	L = ah
	N = bb
	O = bc
X:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		l = K
		n = L
		o = N
		p = O
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		l = K
		n = L
		o = N
		p = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = K
	n = L
	o = N
	p = O
	goto j
y:
	f = k
	aJ = aB
	aK = 0
	goto x
U:
	if ax == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aB = 0
	k = m.Env.PyObject_VectorcallMethod(m, ax, b+72, int32(-2147483647), aB)
	a = m.M
	if k != 0 {
		goto ac
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aG = 235
	aH = aC
	goto V
h:
	x = H
	af = 0
	ag = I
	goto w
ab:
	bW = m.Env.PyObject_GetIter(m, e)
	a = m.M
	H = bW
	I = 0
	goto h
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bU = m.G13
	if aD == bU {
		goto y
	}
	bV = m.G14
	if aD == bV {
		goto y
	}
	ad = m.Env.PyObject_GetIter(m, k)
	a = m.M
	ae = 0
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		H = ad
		I = ae
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		H = ad
		I = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	H = ad
	I = ae
	goto h
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		u = g
		v = d
		w = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
	u = g
	v = d
	w = h
	goto u
Z:
	if aR != 0 {
		goto r
	}
	aS = 0
	s = m.Env.PyList_New(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	aT = 237
	if s == aS {
		y = aT
		goto g
	}
	bY = m.Env.PyObject_SetItem(m, d, c, s)
	a = m.M
	if bY < 0 {
		y = aT
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto r
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto A
	}
	bZ = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = bZ
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	ai = 238
	if i == 0 {
		y = ai
		goto g
	}
	t = Fn10201(m, i, ah, 1)
	a = m.M
	if t == 0 {
		y = ai
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	b3 = m.Env.PyObject_SetItem(m, d, c, t)
	a = m.M
	if a3 <= b3 {
		goto ae
	}
	bb = ai
	bc = t
	goto aa
A:
	if aY == 0 {
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if b0 != 0 {
		b1 = Fn10068(m, d, c)
		a = m.M
		i = b1
		goto B
	}
af:
	b2 = Fn10069(m, d, c)
	a = m.M
	i = b2
	goto B
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = c
	h = ah
	goto W
}
func Fn11512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, D, a6, q, P, E, Q, F, a7, a8, G, a9, ba, bb, bc int32
	var r, bd, be, bf, H, bg, bh, bi, s, bj, bk, bl, R, S, T, g int32
	var I, U, V, W, t, J, bm, bn, bo, X, Y, bp, bq, c, Z, aa int32
	var ab, ac, ad, br, ae, bs, o, K, af, bt, bu, bv, bw, bx, ag, ah int32
	var u, L, by, bz, bA, ai, aj, bB, bC, h, ak, al, am, bD, bE, k int32
	var an, ao, bF, i, ap, bG, bH, v, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, d, e, f, aD, N, aE, aF, aG, aH, aI, aJ int32
	var aK, bI, bJ, bK, j, aL, bL, l, n, aM, aN, w, aO, aP, x, aQ int32
	var aR, y, aS, aT, O, aU, bM, bN, bO, bP, bQ, z, aV, aW, A, aX int32
	var aY, B, aZ, a0, C, a1, a2, a3, p int32
	var a4, bR, bS int64
	_, _, _, _, _, _ = bc, bf, bl, bs, bx, bQ
	a5 = m.G0
	b = a5 - 160
	m.G0 = b
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	D = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	bR = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	if l3 == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 125320
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, r+124861, b+16)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if A == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+156))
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
	Fn11392(m, a3+89039, 641, a3+1743)
	a = m.M
	p = 0
d:
	m.G0 = b + 160
	return p
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if R != 0 {
		goto E
	}
	O = b + 112 | 4
p:
	aU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aU+109862, b+48)
	a = m.M
	goto a
B:
	H = 0
	bg = m.G1
	bh = Fn11476(m, l3, P, b+112, H, b+144, l2, q, bg+94045, H)
	a = m.M
	if bh < H {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 125320
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, s+124861, b+80)
	a = m.M
	goto a
n:
	if l2 != 1 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 94045
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, G+109862, b)
	a = m.M
	goto a
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	F = 0
	a7 = m.G1
	a8 = Fn11476(m, l3, P, b+112, F, b+144, l2, q, a7+94045, F)
	a = m.M
	if a8 < F {
		goto a
	}
	goto o
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if S == 0 {
		O = b + 112 | 8
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if T == 0 {
		O = b + 112 | 12
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	V = b + 116
	W = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[159])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[160])))
	if J != bm {
		goto I
	}
	X = 24
J:
	Y = *(*int32)(unsafe.Add(a, uint32(t+X)))
	if Y == 0 {
		goto q
	}
	bp = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, V, -2147483646, 0)
	a = m.M
	c = bp
K:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ab = 642
	if c == 0 {
		j = ab
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	ad = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[161])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[162])))
	bs = m.Env.PyObject_GetOptionalAttr(m, br, ae, b+112)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o != 0 {
		goto M
	}
	K = 0
	af = 645
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == K {
		goto N
	}
	d = K
	e = af
	f = 0
e:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto i
	}
	N = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aF = N
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE
O:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if d == 0 {
		j = e
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		j = e
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = e
b:
	aL = m.G1
	Fn11392(m, aL+89039, j, aL+1743)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	l = 0
	n = bL
s:
	if n == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if w == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if y == 0 {
		p = l
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		p = l
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = l
	goto d
G:
	bI = m.G1
	bJ = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+51400)
	a = m.M
	j = 642
	goto b
q:
	bq = m.Env.PyObject_VectorcallDict(m, t, V, int32(-2147483646), int32(0))
	a = m.M
	c = bq
	goto K
I:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bn&8 == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)+28))
	X = bo
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ag = b + 116
	ah = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[163])))
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[160])))
	if L != by {
		goto P
	}
	ai = 24
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(u+ai)))
	if aj == 0 {
		goto t
	}
	bB = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, ag, -2147483646, 0)
	a = m.M
	h = bB
R:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	am = 0
	if h != 0 {
		goto S
	}
	d = 0
	e = 645
	f = am
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	bu = m.G1
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+71504, b+64)
	a = m.M
	d = K
	e = af
	f = 0
	goto e
t:
	bC = m.Env.PyObject_VectorcallDict(m, u, ag, int32(-2147483646), int32(0))
	a = m.M
	h = bC
	goto R
P:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bz&8 == 0 {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ai = bA
	goto Q
S:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[164])))
	k = m.Env.PyUnicode_Join(m, bE, h)
	a = m.M
	if k == 0 {
		d = 0
		e = 645
		f = h
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bF = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[165])))
	if i == 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
U:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[166])))
	v = m.Env.PyObject_VectorcallMethod(m, bH, b+112, int32(-2147483647), i)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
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
	if v == 0 {
		j = ab
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		l = aA
		n = I
		goto s
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	l = aC
	n = I
	goto s
T:
	d = k
	e = 642
	f = am
	goto e
}
