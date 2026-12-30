//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p109"
	"unsafe"
)

func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bl, b, E, p, Y, F, Z, G, aa, H, ab, I, ac, J, ad int32
	var bm, ae, bn, K, af, L, ag, N, ah, O, ai, P, aj, q, bo, bp int32
	var bq, br, ak, bs, al, Q, am, R, bt, an, ao, S, f, g, bu, bv int32
	var bw, bx, ap, aq, T, by, bz, bA, bB, bC, U, bD, k, ar, as, bE int32
	var bF, bG, at, d, bH, au, bI, av, bJ, bK, c, r, aw, bL, ax, bM int32
	var ay, bN, bO, h, bP, bQ, V, W, az, aA, aB, aC, aD, i, l, aE int32
	var bR, bS, aF, s, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, e, aY, j, t, aZ, a0, u, a1, a2, v int32
	var a3, a4, w, a5, a6, x, a7, a8, n, y, bT, bU, bV, z, a9, ba int32
	var A, bb, bc, B, bd, be, C, bf, bg, D, bh, bi, bj, o int32
	var bk, bW, bX, bY int64
	_, _ = bq, bV
	X = 0
	bl = m.G0
	b = bl - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	E = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	if l3 == X {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto p
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, q+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bj = m.G1
	Fn1491(m, bj+11914, 274, bj+4270)
	a = m.M
	o = 0
e:
	m.G0 = b + 128
	return o
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 11952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+124861, b+32)
	a = m.M
	goto c
H:
	n = g + 2
	goto b
I:
	n = g + 3
	goto b
f:
	aq = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
	U = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	bD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bC, U, bD)
	a = m.M
	if k == 0 {
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		d = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
	d = k
u:
	bH = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[5])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto K
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	c = bJ
L:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto M
	}
	if 1073741823 < r {
		goto v
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bL = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[6])))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ay == 0 {
		goto N
	}
	bN = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, T, ax)
	a = m.M
	h = bN
O:
	if h == 0 {
		goto P
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G12
	if bP == bQ {
		goto Q
	}
	aD = b + 96 | 4
	i = 0
	l = c
	aE = -2147483642
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	aF = 0
	s = Fn1483(m, l, aD, aE, aF)
	a = m.M
	if i == aF {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if s != 0 {
		goto S
	}
	e = 282
a:
	aY = m.G1
	Fn1491(m, aY+11914, e, aY+4270)
	a = m.M
	j = 0
y:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		o = j
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		o = j
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = j
	goto e
z:
	al = (1 - l2) & 3
	if al == 0 {
		S = l2
		goto T
	}
	Q = b + 64 + l2<<2
	am = al
	R = l2
U:
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bt == 0 {
		n = R
		goto b
	}
	an = R + 1
	ao = am + -1
	if ao != 0 {
		Q = Q + 4
		am = ao
		R = an
		goto U
	}
	S = an
T:
	if uint32(l2+-2) < 3 {
		goto f
	}
	f = b + 64 + S<<2
	g = S
V:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if bu == 0 {
		n = g
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bv != 0 {
		goto W
	}
	n = g + 1
	goto b
E:
	br = m.G1
	ak = 0
	bs = Fn1540(m, l3, Y, b+96, b+64, l2, p, br+11952, ak)
	a = m.M
	if bs < ak {
		goto c
	}
	goto z
p:
	if l2 != 5 {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bm = m.G1
	ae = 0
	bn = Fn1540(m, l3, Y, b+96, b+64, l2, p, bm+11952, ae)
	a = m.M
	if bn < ae {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto z
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto q
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto r
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto s
F:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	goto t
W:
	bw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bw == 0 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bx == 0 {
		goto I
	}
	ap = g + 4
	if ap != 5 {
		f = f + 16
		g = ap
		goto V
	}
	goto f
J:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto A
	}
	bE = m.G22
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, as, bF)
	a = m.M
	if bG != 0 {
		goto ah
	}
	e = 282
	goto a
A:
	at = Fn1493(m, U)
	a = m.M
	if at != 0 {
		d = at
		goto u
	}
	e = 282
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
K:
	bK = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	c = bK
	goto L
B:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = aX
	goto a
P:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT <= 1073741823 {
		goto ai
	}
	e = 290
	goto a
M:
	if r <= 1073741823 {
		goto aj
	}
	e = 282
	goto a
N:
	bO = m.Env.PyObject_GetAttr(m, T, ax)
	a = m.M
	h = bO
	goto O
Q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
al:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto C
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aD = b + 96
	i = W
	l = V
	aE = 7
	goto R
S:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		j = aO
		goto y
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	j = aQ
	goto y
aj:
	aR = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	aS = 282
	if aR == 0 {
		aW = d
		aX = aS
		goto B
	}
	e = aS
	goto a
ai:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	aV = 290
	if aU != 0 {
		e = aV
		goto a
	}
	aW = c
	aX = aV
	goto B
}
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 40741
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
	Fn1491(m, bh+40703, 331, bh+4270)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40741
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
	bo = Fn1538(m, ah, b+64, G, b+124, bn+40741)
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
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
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
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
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
	br = Fn1539(m, l3, b+64, b+96, l2, k, bq+40741, 1)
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
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[12])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[12])))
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
func Fn1568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 66530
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
	Fn1491(m, bh+66492, 517, bh+4270)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 66530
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
	bo = Fn1538(m, ah, b+64, G, b+124, bn+66530)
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
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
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
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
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
	br = Fn1539(m, l3, b+64, b+96, l2, k, bq+66530, 1)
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
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[12])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[12])))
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
func Fn1724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 6745
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+124861, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn1615(m, bn+88256, 214, bn+1428)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+124861, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+51400)
	a = m.M
a:
	a1 = m.G1
	Fn1615(m, a1+88256, 222, a1+1428)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+94045)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[16])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[16])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[16])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7219
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[19])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[20])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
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
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 6745
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+124861, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn1615(m, bn+90843, 356, bn+1428)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+124861, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+51400)
	a = m.M
a:
	a1 = m.G1
	Fn1615(m, a1+90843, 363, a1+1428)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+94045)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[16])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[16])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[16])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7219
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[19])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[20])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483645), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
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
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 6745
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+124861, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn1615(m, bn+90763, 392, bn+1428)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+124861, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+51400)
	a = m.M
a:
	a1 = m.G1
	Fn1615(m, a1+90763, 399, a1+1428)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+94045)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[16])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[16])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[16])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7219
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[19])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[20])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483645), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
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
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, p, ak, q, al, bt, r, am, s, an, bu, ao, bv, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, x, ay, Y, bz, y, az, Z, bA, aA, bB int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 6745
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+124861, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn1615(m, bn+92369, 463, bn+1428)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+124861, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+51400)
	a = m.M
a:
	a1 = m.G1
	Fn1615(m, a1+92369, 470, a1+1428)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+94045)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		q = aj
		goto M
	}
	bs = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[16])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	q = p
M:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		s = al
		goto O
	}
	bt = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[16])))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	s = r
O:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an != 0 {
		t = an
		goto Q
	}
	bu = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ao {
		goto R
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ao + 1
R:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	t = ap
Q:
	if 1 < uint32(l2) {
		j = s
		k = t
		d = q
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = s
		k = t
		d = q
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = s
	k = t
	d = q
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[16])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	Y = x
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bz = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[16])))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	Z = y
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bA = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aA {
		goto ad
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aA + 1
ad:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	j = Z
	k = aB
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7219
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[24])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[20])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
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
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 6745
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+124861, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn1615(m, bn+93267, 530, bn+1428)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+124861, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+51400)
	a = m.M
a:
	a1 = m.G1
	Fn1615(m, a1+93267, 537, a1+1428)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+94045)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[16])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[16])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[16])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7219
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[19])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[20])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483645), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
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
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, ad, bk, E, ae, P, af, Q, ag, bl, bm, R, ah, S, ai int32
	var F, bn, bo, bp, bq, br, aj, T, U, ak, bs, al, am, V, y, z int32
	var bt, bu, bv, bw, an, ao, h, c, bx, W, by, A, ap, aq, bz, bA int32
	var bB, ar, s, as, at, au, av, aw, ax, X, bC, ay, bD, az, bE, bF int32
	var i, G, H, bG, aA, bH, aB, bI, bJ, t, d, aC, aD, aE, aF, bK int32
	var bL, bM, bN, aG, aH, aI, u, aJ, bO, aK, bP, aL, bQ, bR, j, I int32
	var bS, aM, bT, aN, bU, bV, v, aO, e, aP, aQ, aR, aS, bW, bX, bY int32
	var bZ, aT, aU, aV, w, aW, b0, aX, b1, aY, b2, b3, k, Y, b4, aZ int32
	var b5, a0, b6, b7, x, l, a1, a2, a3, a4, B, J, Z, aa, ab, a5 int32
	var a6, a7, n, o, p, q, a8, ac, a9, f, g, ba, bb, r, K, bc int32
	var bd, C, L, b8, b9, ca, N, be, bf, O, bg, bh, bi, D int32
	var cb int64
	_, _ = bp, ca
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	cb = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto m
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 27635
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, F+124861, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bi = m.G1
	Fn1767(m, bi+100743, 42, bi+3080)
	a = m.M
	D = 0
f:
	m.G0 = b + 80
	return D
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27635
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, L+124861, b+32)
	a = m.M
	goto d
F:
	C = y + 2
	goto c
G:
	C = y + 3
	goto c
g:
	ao = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[27])))
	W = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[28])))
	by = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bx, W, by)
	a = m.M
	if A == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		s = A
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
	s = A
o:
	as = m.Env.PyObject_IsInstance(m, h, s)
	a = m.M
	if as != -1 {
		goto I
	}
	a5 = s
	a6 = 44
J:
	a7 = 0
	n = a5
	o = a7
	p = a6
	q = a7
b:
	Fn1755(m, n)
	a = m.M
	Fn1755(m, o)
	a = m.M
	Fn1755(m, q)
	a = m.M
	a8 = m.G1
	Fn1767(m, a8+100743, p, a8+3080)
	a = m.M
	ac = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 == ac {
		r = ac
		goto h
	}
	f = ac
	g = a9
a:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		r = f
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		r = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = f
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		D = r
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		D = r
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		D = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = r
	goto f
p:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto K
	}
	T = l2
	U = b + 72 + l2<<2
	ak = aj
L:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if bs == 0 {
		C = T
		goto c
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto L
	}
	V = al
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = V
	z = b + 72 + V<<2
M:
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if bt == 0 {
		C = y
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bu != 0 {
		goto N
	}
	C = y + 1
	goto c
C:
	bq = m.G1
	br = Fn1807(m, l3, ae, b+56, b+72, l2, E, bq+100969)
	a = m.M
	if br < 0 {
		goto d
	}
	goto p
m:
	if l2 != 2 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto g
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	bl = m.G1
	bm = Fn1807(m, l3, ae, b+56, b+72, l2, E, bl+100969)
	a = m.M
	if bm < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto n
N:
	bv = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if bv == 0 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if bw == 0 {
		goto G
	}
	an = y + 4
	if an != 2 {
		y = an
		z = z + 16
		goto M
	}
	goto g
q:
	a5 = 0
	a6 = 44
	goto J
H:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto S
	}
	bz = m.G22
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aq, bA)
	a = m.M
	if bB == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ar = Fn1775(m, W)
	a = m.M
	if ar == 0 {
		goto q
	}
	s = ar
	goto o
I:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if as != 0 {
		goto T
	}
	av = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		X = av
		goto U
	}
	ax = m.G17
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	X = ax
U:
	if c != 0 {
		f = X
		g = c
		goto a
	}
	r = X
	goto h
T:
	bC = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[29])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if az == 0 {
		goto V
	}
	bE = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	i = bE
W:
	G = 45
	H = 0
	if i == H {
		Z = G
		goto j
	}
	bG = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[29])))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aB == 0 {
		goto X
	}
	bI = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, h, aA)
	a = m.M
	t = bI
Y:
	if t == 0 {
		aa = i
		ab = G
		goto k
	}
	d = Fn1816(m, i, t)
	a = m.M
	if d == 0 {
		n = i
		o = t
		p = G
		q = H
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bK = m.G18
	if d == bK {
		goto u
	}
	bL = m.G17
	if d == bL {
		goto u
	}
	bM = m.G5
	if d != bM {
		goto Z
	}
u:
	bN = m.G18
	aI = base.B2i32(d == bN)
aa:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI == 0 {
		goto ab
	}
	if 1073741823 < u {
		goto v
	}
	aJ = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bO = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[30])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aL == 0 {
		goto ac
	}
	bQ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	j = bQ
ad:
	I = 46
	if j == 0 {
		Z = I
		goto j
	}
	bS = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[30])))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aN == 0 {
		goto ae
	}
	bU = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	v = bU
af:
	if v != 0 {
		goto ag
	}
	aO = 0
	n = aO
	o = aO
	p = I
	q = j
	goto b
V:
	bF = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	i = bF
	goto W
k:
	n = aa
	o = 0
	p = ab
	q = H
	goto b
j:
	aa = 0
	ab = Z
	goto k
X:
	bJ = m.Env.PyObject_GetAttr(m, h, aA)
	a = m.M
	t = bJ
	goto Y
Z:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aG <= aH {
		aI = aH
		goto aa
	}
	n = aG
	o = 0
	p = G
	q = d
	goto b
l:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = J
	g = c
	goto a
ae:
	bV = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	v = bV
	goto af
ab:
	if 1073741823 < u {
		f = d
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	if u == 1073741823 {
		f = d
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		J = d
		goto l
	}
	f = d
	g = c
	goto a
ac:
	bR = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	j = bR
	goto ad
ag:
	e = Fn1816(m, j, v)
	a = m.M
	if e == 0 {
		n = 0
		o = v
		p = I
		q = j
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	bW = m.G18
	if e == bW {
		goto y
	}
	bX = m.G17
	if e == bX {
		goto y
	}
	bY = m.G5
	if e != bY {
		goto ah
	}
y:
	bZ = m.G18
	aV = base.B2i32(e == bZ)
ai:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV == 0 {
		goto aj
	}
	if 1073741823 < w {
		goto z
	}
	aW = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	b0 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[31])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aY == 0 {
		goto ak
	}
	b2 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	k = b2
al:
	Y = 47
	if k == 0 {
		Z = Y
		goto j
	}
	b4 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[31])))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if a0 == 0 {
		goto am
	}
	b6 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, h, aZ)
	a = m.M
	x = b6
an:
	if x == 0 {
		aa = k
		ab = Y
		goto k
	}
	l = Fn1816(m, k, x)
	a = m.M
	if l == 0 {
		n = k
		o = x
		p = Y
		q = H
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		f = l
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	if B == 1073741823 {
		f = l
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		f = l
		g = c
		goto a
	}
	J = l
	goto l
ah:
	aT = 0
	aU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aT <= aU {
		aV = aU
		goto ai
	}
	n = e
	o = aT
	p = I
	q = 0
	goto b
am:
	b7 = m.Env.PyObject_GetAttr(m, h, aZ)
	a = m.M
	x = b7
	goto an
aj:
	if 1073741823 < w {
		f = e
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		f = e
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w == 0 {
		J = e
		goto l
	}
	f = e
	g = c
	goto a
ak:
	b3 = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	k = b3
	goto al
}
func Fn2536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, T, bj, w, U, F, V, G, W, bk, bl, H, X, I, Y int32
	var x, bm, bn, bo, bp, bq, Z, J, K, aa, br, ab, ac, L, i, j int32
	var bs, bt, bu, bv, ad, ae, bw, bx, af, ag, ah, ai, aj, by, N, bz int32
	var n, ak, al, bA, bB, bC, am, e, bD, an, bE, ao, bF, bG, g, y int32
	var ap, bH, bI, O, P, aq, ar, as, at, o, au, k, av, p, aw, ax int32
	var ay, az, aA, aB, bJ, aC, aD, aE, bK, bL, aF, aG, aH, aI, bM, Q int32
	var bN, q, aJ, aK, bO, bP, bQ, aL, aM, aN, f, bR, aO, bS, aP, bT int32
	var bU, h, z, aQ, bV, bW, R, S, aR, aS, aT, aU, r, aV, l, aW int32
	var s, aX, aY, aZ, a0, a1, a2, bX, bY, bZ, t, a3, a4, a5, a6, a7 int32
	var d, a8, c, A, a9, ba, B, bb, bc, u, C, b0, b1, b2, D, bd int32
	var be, E, bf, bg, bh, v int32
	var b3 int64
	_, _ = bo, b2
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	b3 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 39682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, x+124861, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	bh = m.G1
	Fn2451(m, bh+39620, 51, bh+3214)
	a = m.M
	v = 0
f:
	m.G0 = b + 80
	return v
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 39682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, C+124861, b+32)
	a = m.M
	goto d
E:
	u = i + 2
	goto c
F:
	u = i + 3
	goto c
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+87)))
	if bx&16 != 0 {
		goto G
	}
	af = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		c = af
		goto b
	}
	ah = m.G17
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	c = ah
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		v = c
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		v = c
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		v = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = c
	goto f
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 72 + l2<<2
	aa = Z
I:
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if br == 0 {
		u = J
		goto c
	}
	ab = J + 1
	ac = aa + -1
	if ac != 0 {
		J = ab
		K = K + 4
		aa = ac
		goto I
	}
	L = ab
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = L
	j = b + 72 + L<<2
J:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs == 0 {
		u = i
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bt != 0 {
		goto K
	}
	u = i + 1
	goto c
B:
	bp = m.G1
	bq = Fn2537(m, l3, U, b+56, b+72, l2, w, bp+39682)
	a = m.M
	if bq < 0 {
		goto d
	}
	goto o
m:
	if l2 != 2 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bk = m.G1
	bl = Fn2537(m, l3, U, b+56, b+72, l2, w, bk+39682)
	a = m.M
	if bl < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto n
K:
	bu = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bu == 0 {
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bv == 0 {
		goto F
	}
	ad = i + 4
	if ad != 2 {
		i = ad
		j = j + 16
		goto J
	}
	goto g
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[35])))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, N, bz)
	a = m.M
	if n == 0 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		e = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	e = n
p:
	bD = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[36])))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ao == 0 {
		goto Q
	}
	bF = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	g = bF
R:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto S
	}
	if 1073741823 < y {
		goto q
	}
	ap = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = m.G12
	if bH == bI {
		goto T
	}
	o = g
	au = b + 60
	k = 0
	av = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	p = Fn2440(m, o, au, av)
	a = m.M
	if k == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if p != 0 {
		goto V
	}
	d = 54
a:
	a8 = m.G1
	Fn2451(m, a8+39620, d, a8+3214)
	a = m.M
	c = 0
	goto b
P:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto s
	}
	bA = m.G22
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, al, bB)
	a = m.M
	if bC != 0 {
		goto W
	}
	d = 54
	goto a
s:
	am = Fn2454(m, N)
	a = m.M
	if am != 0 {
		e = am
		goto p
	}
	d = 54
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
Q:
	bG = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	g = bG
	goto R
t:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	d = a6
	goto a
k:
	bR = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aP == 0 {
		goto X
	}
	bT = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	h = bT
Y:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto Z
	}
	if 1073741823 < z {
		goto u
	}
	aQ = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bW = m.G12
	if bV == bW {
		goto aa
	}
	r = h
	aV = -2147483647
	l = 0
	aW = b + 60
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	s = Fn2440(m, r, aW, aV)
	a = m.M
	if l == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if s != 0 {
		goto ac
	}
	d = 56
	goto a
S:
	if y <= 1073741823 {
		goto ad
	}
	d = 54
	goto a
T:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
af:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	o = O
	au = b + 56
	k = P
	av = 2
	goto U
V:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	bJ = m.G5
	if p != bJ {
		goto ag
	}
	aC = m.G17
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		c = aC
		goto b
	}
	aE = m.G17
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	c = aE
	goto b
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+87)))
	if bL&16 != 0 {
		goto ah
	}
	aF = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		c = aF
		goto b
	}
	aH = m.G17
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	c = aH
	goto b
ah:
	aI = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[34])))
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[37])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bM, Q, bN)
	a = m.M
	if q == 0 {
		goto ai
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		f = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ + 1
	f = q
	goto k
ai:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto y
	}
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aK, bP)
	a = m.M
	if bQ != 0 {
		goto aj
	}
	d = 56
	goto a
y:
	aL = Fn2454(m, Q)
	a = m.M
	if aL != 0 {
		f = aL
		goto k
	}
	d = 56
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ad:
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	aN = 54
	if aM != 0 {
		d = aN
		goto a
	}
	a6 = aN
	a7 = e
	goto t
X:
	bU = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	h = bU
	goto Y
Z:
	if z <= 1073741823 {
		goto ak
	}
	d = 56
	goto a
aa:
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aR + 1
al:
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aS {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aS + 1
am:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	r = R
	aV = 2
	l = S
	aW = b + 56
	goto ab
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	bX = m.G5
	bY = m.G18
	bZ = m.G17
	if s == bX {
		goto an
	}
	t = bY
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		c = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	c = t
	goto b
an:
	t = bZ
	goto ao
ak:
	a4 = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	a5 = 56
	if a4 != 0 {
		d = a5
		goto a
	}
	a6 = a5
	a7 = f
	goto t
}
func Fn3617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, bo, J, K, ae, L, bp, bq, p, z, br, bs, bt, A int32
	var af, c, ag, q, bu, N, r, bv, ah, O, B, bw, bx, by, ai, aj int32
	var ak, P, al, bz, u, j, k, bA, am, bB, an, bC, bD, t, ao, bE int32
	var bF, bG, ap, C, aq, ar, as, at, au, av, Q, aw, bH, ax, bI, bJ int32
	var s, v, ay, bK, bL, w, az, aA, aB, aC, aD, bM, aE, bN, bO, aF int32
	var bP, R, l, bQ, aG, aH, bR, bS, aI, aJ, aK, aL, bT, aM, aN, S int32
	var bU, T, D, h, E, bV, bW, d, aO, U, aP, aQ, aR, V, aS, bX int32
	var bY, aT, bZ, b0, b1, b2, b3, aU, b4, aV, b5, b6, aW, aX, aY, aZ int32
	var a0, b7, a1, b8, a2, b9, ca, W, X, a3, a4, Y, a5, a6, Z, a7 int32
	var a8, aa, ab, ac, e, f, g, F, a9, ba, n, o, x, G, bb, bc int32
	var H, bd, be, bf, bg, bh, bi, bj, i, I, bk, bl, bm, y int32
	var cb int64
	_, _, _ = bt, by, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bo = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	if l3 == ad {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 61117
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+124861, b+16)
	a = m.M
a:
	bm = m.G1
	Fn3457(m, bm+61100, 198, bm+4472)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
q:
	bA = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[39])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if an == 0 {
		goto C
	}
	bC = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	t = bC
D:
	if t != 0 {
		goto E
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	bE = m.G4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = Fn3456(m, q, bF)
	a = m.M
	if bG != 0 {
		goto F
	}
	Fn3459(m, q, j, u, k)
	a = m.M
	n = ao
	o = 0
	x = 202
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if n == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	bj = m.G1
	Fn3457(m, bj+61100, x, bj+4472)
	a = m.M
	i = 0
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		y = i
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		y = i
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = i
	goto e
G:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
H:
	P = *(*int32)(unsafe.Add(a, uint32(r)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
I:
	bz = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	u = r
	j = P
	k = bz
	goto q
J:
	if p == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
k:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(q)+92))
	N = bu
K:
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if r == 0 {
		goto L
	}
	bv = m.G5
	if r != bv {
		goto G
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto K
	}
	O = 0
	u = O
	j = O
	k = O
	goto q
o:
	if l2 != 1 {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	c = A
	goto k
p:
	L = 0
	bp = m.G1
	bq = Fn3584(m, l3, l1+l2<<2, b+72, L, b+68, l2, J, bp+61117, L)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bq < L {
		goto J
	}
	if l2 != 0 {
		c = p
		goto k
	}
	if p != 0 {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 61117
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 125320
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, z+124861, b+48)
	a = m.M
	goto a
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto p
C:
	bD = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	t = bD
	goto D
F:
	Q = m.G1
	Fn3457(m, Q+61100, 202, Q+4472)
	a = m.M
	Fn3458(m, q, b+92, b+88, b+84)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[40])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ax == 0 {
		goto O
	}
	bI = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	s = bI
P:
	v = 0
	ay = 204
	if s != 0 {
		goto Q
	}
	e = 0
	f = v
	g = ay
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3459(m, q, j, u, k)
	a = m.M
	if F == 0 {
		n = e
		o = f
		x = g
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		n = e
		o = f
		x = g
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		n = e
		o = f
		x = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	n = e
	o = f
	x = g
	goto f
E:
	ap = *(*int32)(unsafe.Add(a, uint32(q)+92))
	C = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if C == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if j == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if k == 0 {
		i = t
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		i = t
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		i = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = t
	goto c
O:
	bJ = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	s = bJ
	goto P
Q:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[41])))
	w = Fn3465(m, bL)
	a = m.M
	if w == 0 {
		e = s
		f = v
		g = ay
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != w {
		goto R
	}
	bM = m.G27
	if aD != bM {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = m.G27
	if 1073741823 < aE {
		R = bN
		l = c
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
	bO = m.G27
	R = bO
	l = c
t:
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[39])))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+76))
	if aH == 0 {
		goto T
	}
	bR = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, l)
	a = m.M
	aI = bR
U:
	aJ = 0
	if aJ <= aI {
		goto V
	}
	aa = aJ
	ab = 205
	ac = l
u:
	e = aa
	f = ac
	g = ab
	goto b
d:
	b7 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[39])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if a2 == 0 {
		goto W
	}
	b9 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	W = b9
X:
	if W != 0 {
		goto Y
	}
	e = 0
	f = v
	g = 208
	goto b
v:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto d
R:
	bT = m.G27
	if aD != bT {
		goto Z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		h = c
		goto w
	}
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	T = aN
	D = c
aa:
	if 1073741823 < T {
		h = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
	h = D
w:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	d = m.Env.PyObject_VectorcallMethod(m, bW, b+72, int32(-2147483647), E)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto n
	}
	U = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		aQ = U
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP
ab:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	V = 207
	if d != 0 {
		goto ac
	}
	e = E
	f = 0
	g = V
	goto b
S:
	aF = m.Env.PyObject_Str(m, c)
	a = m.M
	if aF == 0 {
		e = 0
		f = v
		g = 205
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = bP
	l = aF
	goto t
T:
	bS = m.Env.PyObject_SetAttr(m, c, aG, l)
	a = m.M
	aI = bS
	goto U
V:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL == 0 {
		a0 = l
		goto v
	}
	goto d
Z:
	S = m.Env.PyObject_Str(m, c)
	a = m.M
	if S == 0 {
		e = 0
		f = v
		g = 207
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	T = bU
	D = S
	goto aa
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G27
	if aS == bX {
		goto ad
	}
	bY = m.G5
	if d != bY {
		aT = m.G1
		bZ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = aT + 28075
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
		b0 = m.G15
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
		b2 = m.Env.PyErr_Format(m, b1, aT+27530, b)
		a = m.M
		aa = E
		ab = V
		ac = d
		goto u
	}
ad:
	b3 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[39])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aV == 0 {
		goto ae
	}
	b5 = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, d)
	a = m.M
	aW = b5
af:
	aX = 0
	if aW < aX {
		aa = aX
		ab = V
		ac = d
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto d
	}
	a0 = d
	goto v
ae:
	b6 = m.Env.PyObject_SetAttr(m, c, aU, d)
	a = m.M
	aW = b6
	goto af
W:
	ca = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	W = ca
	goto X
Y:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	Fn3459(m, q, j, u, k)
	a = m.M
	i = W
	goto c
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, bh, b, g, V, bi, w, W, I, X, J, Y, bj, bk, K, Z int32
	var L, aa, x, bl, bm, bn, bo, bp, ab, N, O, ac, bq, ad, ae, P int32
	var k, l, br, bs, bt, bu, af, h, ag, j, bv, bw, bx, ah, by, bz int32
	var ai, aj, ak, al, am, c, an, bA, Q, bB, p, ao, ap, bC, bD, bE int32
	var aq, i, bF, bG, R, S, ar, as, at, au, n, av, q, aw, ax, y int32
	var ay, az, aA, aB, aC, aD, bH, aE, bI, aF, bJ, bK, d, r, s, bL int32
	var bM, T, U, aG, aH, aI, aJ, o, t, aK, aL, z, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, bN, bO, aW, aX, aY, aZ, a0, e, f, a1 int32
	var A, B, a2, a3, C, a4, a5, D, a6, a7, a8, a9, u, E, bP, bQ int32
	var bR, F, ba, bb, G, bc, bd, be, bf, bg, v int32
	var bS int64
	_, _ = bn, bR
	H = 0
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == H {
		v = H
		goto c
	}
	V = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bS = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto l
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto m
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+124861, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bg = m.G1
	Fn3457(m, bg+1263, 1297, bg+4472)
	a = m.M
	v = H
c:
	m.G0 = b + 80
	return v
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 1276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, E+124861, b+32)
	a = m.M
	goto d
F:
	u = k + 2
	goto b
G:
	u = k + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
H:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[45])))
	bx = m.Env.PyObject_HasAttrWithError(m, h, bw)
	a = m.M
	switch bx + 1 {
	case 0:
		e = 1301
		f = h
		goto a
	case 1:
		goto I
	default:
		c = h
	}
J:
	an = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[46])))
	Q = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[47])))
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Q, bB)
	a = m.M
	if p == 0 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		i = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	i = p
o:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bG = m.G12
	if bF == bG {
		goto L
	}
	n = 0
	av = b + 68
	q = i
	aw = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ax = 0
	y = Fn3468(m, q, av, aw, ax)
	a = m.M
	if n == ax {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if y != 0 {
		goto N
	}
	e = 1303
	f = c
a:
	a1 = m.G1
	Fn3457(m, a1+1263, e, a1+4472)
	a = m.M
	A = f
	B = 0
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= a8 {
		v = B
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		v = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = B
	goto c
r:
	ab = (2 - l2) & 3
	if ab == 0 {
		P = l2
		goto P
	}
	N = l2
	O = b + 56 + l2<<2
	ac = ab
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if bq == 0 {
		u = N
		goto b
	}
	ad = N + 1
	ae = ac + -1
	if ae != 0 {
		N = ad
		O = O + 4
		ac = ae
		goto Q
	}
	P = ad
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = P
	l = b + 56 + P<<2
R:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if br == 0 {
		u = k
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bs != 0 {
		goto S
	}
	u = k + 1
	goto b
C:
	bo = m.G1
	bp = Fn3584(m, l3, W, b+64, g, b+56, l2, w, bo+1276, 1)
	a = m.M
	if bp < 0 {
		goto d
	}
	goto r
l:
	if l2 != 2 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto f
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	bj = m.G1
	bk = Fn3584(m, l3, W, b+64, g, b+56, l2, w, bj+1276, 1)
	a = m.M
	if bk < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto m
S:
	bt = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bt == 0 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bu == 0 {
		goto G
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto R
	}
	goto f
I:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ai = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if ai == 0 {
		e = 1302
		f = h
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	c = ai
	goto J
K:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto u
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, ap, bD)
	a = m.M
	if bE != 0 {
		goto Y
	}
	e = 1303
	f = c
	goto a
u:
	aq = Fn3476(m, Q)
	a = m.M
	if aq != 0 {
		i = aq
		goto o
	}
	e = 1303
	f = c
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
L:
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
Z:
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
aa:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	n = S
	av = b + 64
	q = R
	aw = 3
	goto M
N:
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	bH = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[48])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aF == 0 {
		goto ab
	}
	bJ = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	d = bJ
ac:
	r = 1304
	if d == 0 {
		e = r
		f = c
		goto a
	}
	s = m.Env.PyDict_Copy(m, g)
	a = m.M
	if s == 0 {
		goto ad
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G12
	if bL == bM {
		goto ae
	}
	o = 0
	t = d
	aK = b + 68
	aL = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	z = m.Env.PyObject_VectorcallDict(m, t, aK, aL, s)
	a = m.M
	if o == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if z == 0 {
		e = r
		f = c
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
ag:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483647), aV)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if aW != 0 {
		A = c
		B = aW
		goto O
	}
	e = 1305
	f = c
	goto a
ab:
	bK = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	d = bK
	goto ac
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		e = r
		f = c
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		e = r
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	f = c
	goto a
ae:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	o = U
	t = T
	aK = b + 64
	aL = 2
	goto af
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, bo, b, h, ab, bp, w, ac, J, ad, K, ae, bq, br, L, af int32
	var N, ag, x, bs, bt, bu, bv, bw, ah, O, P, ai, bx, aj, ak, Q int32
	var k, l, by, bz, bA, bB, al, R, d, am, bC, an, bD, ao, bE, bF int32
	var e, y, bG, bH, bI, bJ, ap, aq, bK, z, ar, bL, bM, bN, as, bO int32
	var bP, bQ, at, au, bR, bS, av, aw, ax, ay, i, bT, az, bU, aA, bV int32
	var bW, g, aB, S, bX, bY, T, U, aC, aD, aE, aF, p, n, aG, aH int32
	var aI, aJ, aK, V, aL, aM, aN, aO, aP, W, X, aQ, aR, aS, Y, bZ int32
	var b0, q, Z, aT, aU, A, b1, b2, r, aV, aW, B, aX, aY, aZ, a0 int32
	var a1, a2, a3, c, f, C, a4, a5, a6, aa, s, t, a7, a8, o, j int32
	var a9, ba, D, bb, bc, E, bd, be, bf, bg, u, F, b3, b4, b5, G int32
	var bh, bi, H, bj, bk, bl, bm, bn, v int32
	var b6 int64
	_, _ = bu, b5
	I = 0
	bo = m.G0
	b = bo - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == I {
		v = I
		goto c
	}
	ab = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	b6 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 45847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+124861, b)
	a = m.M
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bn = m.G1
	Fn3457(m, bn+45834, 1307, bn+4472)
	a = m.M
	v = I
c:
	m.G0 = b + 80
	return v
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 45847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27635
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, F+124861, b+32)
	a = m.M
	goto d
G:
	u = k + 2
	goto b
H:
	u = k + 3
	goto b
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	bC = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[52])))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ao == am {
		goto I
	}
	bE = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	e = bE
J:
	y = 0
	if e != 0 {
		goto K
	}
	c = y
	f = 1311
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	a6 = m.G1
	Fn3457(m, a6+45834, f, a6+4472)
	a = m.M
	aa = 0
	if e == aa {
		o = aa
		j = c
		goto i
	}
	s = aa
	t = c
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		o = s
		j = t
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		o = s
		j = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = s
	j = t
i:
	if j == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bf {
		v = o
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		v = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = o
	goto c
r:
	ah = (2 - l2) & 3
	if ah == 0 {
		Q = l2
		goto L
	}
	O = l2
	P = b + 56 + l2<<2
	ai = ah
M:
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if bx == 0 {
		u = O
		goto b
	}
	aj = O + 1
	ak = ai + -1
	if ak != 0 {
		O = aj
		P = P + 4
		ai = ak
		goto M
	}
	Q = aj
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = Q
	l = b + 56 + Q<<2
N:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if by == 0 {
		u = k
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bz != 0 {
		goto O
	}
	u = k + 1
	goto b
D:
	bv = m.G1
	bw = Fn3584(m, l3, ac, b+64, h, b+56, l2, w, bv+45847, 1)
	a = m.M
	if bw < 0 {
		goto d
	}
	goto r
n:
	if l2 != 2 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto f
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bq = m.G1
	br = Fn3584(m, l3, ac, b+64, h, b+56, l2, w, bq+45847, 1)
	a = m.M
	if br < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto o
O:
	bA = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bA == 0 {
		goto G
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bB == 0 {
		goto H
	}
	al = k + 4
	if al != 2 {
		k = al
		l = l + 16
		goto N
	}
	goto f
I:
	bF = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	e = bF
	goto J
K:
	bG = m.G18
	if e == bG {
		goto s
	}
	bH = m.G17
	if e == bH {
		goto s
	}
	bI = m.G5
	if e != bI {
		goto T
	}
s:
	bJ = m.G18
	aq = base.B2i32(e == bJ)
U:
	if aq != 0 {
		goto V
	}
	bK = m.G1
	z = m.Env.PyObject_Repr(m, d)
	a = m.M
	if z != 0 {
		goto W
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	W = 1313
	X = ar
t:
	aQ = m.G1
	Fn3457(m, aQ+45834, W, aQ+4472)
	a = m.M
	s = 0
	t = X
	goto q
T:
	ap = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ap {
		aq = ap
		goto U
	}
	c = 0
	f = 1312
	goto a
u:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	c = a2
	f = a3
	goto a
v:
	Y = 1313
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[53])))
	q = Fn3668(m, b+76, b0)
	a = m.M
	if q == 0 {
		c = y
		f = Y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	b1 = m.G9
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	r = Fn3468(m, b2, b+68, -2147483647, A)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		c = A
		f = Y
		goto a
	}
	B = 0
	Fn3505(m, r, B, B, B)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		c = B
		f = Y
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	aZ = 1313
	a0 = 0
	if aY != 0 {
		c = a0
		f = aZ
		goto a
	}
	a1 = r
	a2 = a0
	a3 = aZ
	goto u
X:
	aR = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	aS = 1318
	if aR != 0 {
		c = i
		f = aS
		goto a
	}
	a1 = g
	a2 = i
	a3 = aS
	goto u
V:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[45])))
	bQ = m.Env.PyObject_HasAttrWithError(m, R, bP)
	a = m.M
	switch bQ + 1 {
	case 0:
		c = y
		f = 1314
		goto a
	case 1:
		goto Y
	default:
	}
	at = m.Env.PyNumber_TrueDivide(m, R, e)
	a = m.M
	if at != 0 {
		i = at
		goto y
	}
	c = y
	f = 1315
	goto a
W:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[54])))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bN = m.G27
	if bM == bN {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
		goto v
	}
	as = Fn3608(m, z, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	if as != 0 {
		goto v
	}
	W = 1313
	X = 0
	goto t
y:
	bT = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[55])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aA == 0 {
		goto Z
	}
	bV = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	g = bV
aa:
	aB = 1318
	if g == 0 {
		c = i
		f = aB
		goto a
	}
	S = m.Env.PyDict_Copy(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	if S == 0 {
		goto ab
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G12
	if bX == bY {
		goto ac
	}
	p = g
	n = 0
	aG = b + 68
	aH = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aI = m.Env.PyObject_VectorcallDict(m, p, aG, aH, S)
	a = m.M
	if n == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if aI == 0 {
		c = i
		f = aB
		goto a
	}
	s = aI
	t = i
	goto q
Y:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	av = 0
	aw = m.Env.PyObject_VectorcallMethod(m, bS, b+64, int32(-2147483645), av)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto B
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if aw != 0 {
		i = aw
		goto y
	}
	c = av
	f = 1317
	goto a
Z:
	bW = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	g = bW
	goto aa
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if aP <= 1073741823 {
		goto X
	}
	W = 1318
	X = i
	goto t
ac:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	p = T
	n = U
	aG = b + 64
	aH = 2
	goto ad
}
func Fn4428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bm, b, H, I, J, W, K, X, L, Y, bn, bo, Z, bp, aa int32
	var bq, ab, n, ac, br, ad, bs, ae, o, af, bt, ag, bu, ah, p, bv int32
	var N, bw, q, ai, O, P, aj, Q, ak, bx, al, by, am, an, bz, ao int32
	var bA, bB, bC, ap, bD, aq, bE, j, bF, ar, as, bG, bH, bI, r, s int32
	var t, at, bJ, bK, bL, R, bM, k, au, av, bN, bO, bP, aw, e, bQ int32
	var bR, S, T, ax, ay, az, aA, c, aB, f, aC, bS, g, aD, d, aE int32
	var aF, aG, aH, aI, aJ, aK, bT, bU, u, aL, U, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, V, aW, aX, h, aY, i, v, aZ, a0, w, a1 int32
	var a2, x, a3, a4, y, a5, a6, z, a7, a8, a9, A, bV, bW, bX, B int32
	var ba, bb, C, bc, bd, D, be, bf, E, bg, bh, F, bi, bj, bk, l int32
	var bl, bY, bZ, b0 int64
	_, _, _ = bF, bI, bX
	G = 0
	bm = m.G0
	b = bm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	H = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == G {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 45222
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	bF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ar = j + 6745
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	if l2 < 2 {
		goto H
	}
	as = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, j+124861, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bk = m.G1
	Fn4121(m, bk+45215, 1892, bk+3506)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 45222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, A+124861, b+32)
	a = m.M
	goto e
d:
	at = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[59])))
	R = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[60])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bL, R, bM)
	a = m.M
	if k == 0 {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		e = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
	e = k
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G12
	if bQ == bR {
		goto K
	}
	c = 0
	aB = b + 64 | 4
	f = e
	aC = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bS = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[61])))
	if g == 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
N:
	d = m.Env.PyObject_Vectorcall(m, f, aB, aC, g)
	a = m.M
	if c == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if d != 0 {
		goto O
	}
	h = 1893
a:
	aY = m.G1
	Fn4121(m, aY+45215, h, aY+3506)
	a = m.M
	i = 0
y:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		l = i
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		l = i
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = i
	goto c
q:
	switch l2 + -2 {
	case 0:
		O = G
		goto z
	case 1:
		goto P
	default:
		goto E
	}
r:
	bn = m.G1
	bo = Fn4214(m, l3, l1+l2<<2, b+64, b+96, l2, I, bn+45222)
	a = m.M
	if bo < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		n = Z
		goto Q
	}
	bp = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aa {
		goto R
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa + 1
R:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	n = ab
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		o = ac
		goto S
	}
	br = m.G18
	ad = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ad {
		goto T
	}
	bs = m.G18
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad + 1
T:
	ae = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	o = ae
S:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != 0 {
		p = af
		goto U
	}
	bt = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ag {
		goto V
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ag + 1
V:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	p = ah
U:
	if 1 < uint32(l2) {
		r = o
		s = n
		t = p
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bv == 0 {
		a9 = l2
		goto u
	}
	N = l2 + 1
	if N == 2 {
		r = o
		s = n
		t = p
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bw == 0 {
		a9 = N
		goto u
	}
	r = o
	s = n
	t = p
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto r
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto s
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto t
z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	if O != 0 {
		an = O
		goto ab
	}
	bx = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < al {
		goto ac
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	an = am
ab:
	bz = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ao {
		goto ad
	}
	bA = m.G18
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao + 1
ad:
	bB = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	bC = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ap {
		goto ae
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap + 1
ae:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	bE = m.G18
	r = bE
	s = an
	t = aq
	goto d
P:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	O = q
	goto z
F:
	ar = j + 7219
	goto G
H:
	as = 2
	goto I
J:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto A
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, av, bO)
	a = m.M
	if bP != 0 {
		goto ag
	}
	h = 1893
	goto a
A:
	aw = Fn4134(m, R)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	h = 1893
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
K:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	c = T
	aB = b + 64
	f = S
	aC = 3
	goto L
M:
	if c == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	V = 1893
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		h = V
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		h = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = V
	goto a
O:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto p
	}
	U = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		aN = U
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM
ak:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if u == 0 {
		h = 1894
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		i = aR
		goto y
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	i = aT
	goto y
}
func Fn4636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, bh, b, i, bi, bj, V, bk, bl, bm, bn, bo, bp, W, bq, C int32
	var X, Y, br, Z, aa, ab, ac, bs, J, bt, y, ad, ae, bu, bv, bw int32
	var af, l, ag, bx, ah, K, by, ai, L, bz, aj, N, bA, ak, bB, bC int32
	var f, bD, bE, al, bF, am, bG, bH, bI, bJ, u, an, ao, ap, aq, ar int32
	var as, at, O, g, bK, bL, au, bM, av, bN, bO, bP, aw, bQ, z, ax int32
	var ay, az, aA, bR, bS, bT, bU, bV, bW, D, bX, bY, bZ, b0, o, b1 int32
	var b2, aB, p, b3, aC, aD, aE, aF, b4, P, b5, A, aG, aH, b6, b7 int32
	var b8, aI, j, b9, ca, Q, R, aJ, aK, aL, aM, k, aN, h, aO, cb int32
	var cc, cd, q, aP, aQ, aR, aS, aT, aU, aV, aW, S, aX, aY, ce, aZ int32
	var T, cf, a0, cg, ch, e, ci, cj, B, a1, E, a2, ck, cl, cm, cn int32
	var F, a3, a4, a5, a6, co, a7, cp, G, a8, a9, cq, H, ba, bb, r int32
	var s, t, bc, bd, v, w, be, bf, c, d, U, cr, bg, x, I int32
	n = 0
	bh = m.G0
	b = bh - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bi {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		I = n
	}
g:
	m.G0 = b + 48
	return I
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4529(m, l0)
	a = m.M
	I = x
	goto g
a:
	U = 0
	cr = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if cr == U {
		x = U
		goto b
	}
	bg = m.G1
	Fn4632(m)
	a = m.M
	Fn4518(m, bg+54161, d, bg+3249)
	a = m.M
	x = U
	goto b
d:
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		c = l1
		d = w
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		c = l1
		d = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = l1
	d = w
	goto a
c:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		c = r
		d = t
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		c = r
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = r
	d = t
	goto a
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = m.Env.PyObject_IsInstance(m, b3, p)
	a = m.M
	if aC != -1 {
		goto D
	}
	v = p
	w = 251
	goto d
C:
	if l2 != 0 {
		goto E
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	Fn4637(m, l, b+32, b+28, b+24)
	a = m.M
	Fn4613(m, l, b+44, b+40, b+36)
	a = m.M
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[65])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ai == ag {
		goto F
	}
	L = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, K, ah)
	a = m.M
	if L == 0 {
		D = L
		goto i
	}
	g = L
G:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = m.G14
	if bK != bL {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au <= bM>>1 {
		goto I
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = av
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+av<<2)))
	aw = bO
J:
	z = aw
K:
	if z == 0 {
		D = g
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4612(m, l, bR, bS, bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4541(m, l, bU, bV, bW)
	a = m.M
	c = l
	d = 256
	goto a
L:
	ac = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[63])))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[64])))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bs, J, bt)
	a = m.M
	if y == 0 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ad {
		p = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
	p = y
	goto h
B:
	if l2 != 0 {
		goto N
	}
	c = l1
	d = 248
	goto a
A:
	bj = m.G5
	if l2 == bj {
		goto O
	}
	V = 245
	if l2 == 0 {
		c = l1
		d = V
		goto a
	}
	bk = m.G1
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+36591)
	a = m.M
	c = l1
	d = V
	goto a
O:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bo = m.G5
	if bn != bo {
		goto L
	}
	bp = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < W {
		goto P
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = W + 1
P:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	br = m.G5
	I = br
	goto g
N:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		x = Z
		goto b
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	x = ab
	goto b
M:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto o
	}
	bu = m.G22
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, ae, bv)
	a = m.M
	if bw != 0 {
		goto Q
	}
	c = l1
	d = 251
	goto a
o:
	af = Fn4521(m, J)
	a = m.M
	if af != 0 {
		p = af
		goto h
	}
	c = l1
	d = 251
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
i:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4612(m, l, bX, bY, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4501(m, b0)
	a = m.M
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4501(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4501(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	aB = 258
	if D == o {
		c = l
		d = aB
		goto a
	}
	r = l
	s = D
	t = aB
	goto c
F:
	O = m.Env.PyObject_GetAttr(m, K, ah)
	a = m.M
	if O == 0 {
		D = O
		goto i
	}
	g = O
	goto G
E:
	bz = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[65])))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ak == 0 {
		goto R
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, N, aj)
	a = m.M
	f = bB
S:
	if f != 0 {
		goto T
	}
	c = l1
	d = 258
	goto a
R:
	bC = m.Env.PyObject_GetAttr(m, N, aj)
	a = m.M
	f = bC
	goto S
T:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bE = m.G14
	if bD != bE {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if al <= bF>>1 {
		goto V
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+am<<2)))
	u = bH
p:
	if u != 0 {
		goto W
	}
	v = f
	w = 258
	goto d
U:
	bJ = Fn4639(m, f)
	a = m.M
	u = bJ
	goto p
V:
	bI = Fn4638(m, f)
	a = m.M
	u = bI
	goto p
W:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		x = ar
		goto b
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	x = at
	goto b
H:
	bQ = Fn4639(m, g)
	a = m.M
	z = bQ
	goto K
I:
	bP = Fn4638(m, g)
	a = m.M
	aw = bP
	goto J
D:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if aC != 0 {
		goto e
	}
	aF = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[63])))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[64])))
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b4, P, b5)
	a = m.M
	if A == 0 {
		goto X
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		j = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	j = A
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = m.G12
	if b9 == ca {
		goto Y
	}
	k = j
	aN = b + 16
	h = 0
	aO = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cc = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb
	cd = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[67])))
	if q == 0 {
		goto aa
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + 1
ab:
	aQ = m.Env.PyObject_Vectorcall(m, k, aN, aO, q)
	a = m.M
	if h == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aQ != 0 {
		goto ac
	}
	c = l1
	d = 252
	goto a
aa:
	H = 252
	if h == 0 {
		r = l1
		s = k
		t = H
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		r = l1
		s = k
		t = H
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		r = l1
		s = k
		t = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = l1
	s = k
	t = H
	goto c
e:
	ce = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[65])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a0 == 0 {
		goto ad
	}
	cg = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, T, aZ)
	a = m.M
	e = cg
ae:
	if e != 0 {
		goto af
	}
	c = l1
	d = 254
	goto a
X:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto w
	}
	b6 = m.G22
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aH, b7)
	a = m.M
	if b8 != 0 {
		goto ag
	}
	c = l1
	d = 252
	goto a
w:
	aI = Fn4521(m, P)
	a = m.M
	if aI != 0 {
		j = aI
		goto t
	}
	c = l1
	d = 252
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	k = Q
	aN = b + 12
	h = R
	aO = 2
	goto Z
ac:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aQ
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	ch = m.Env.PyObject_GetAttr(m, T, aZ)
	a = m.M
	e = ch
	goto ae
af:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G14
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ci != cj {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a1 <= E {
		goto y
	}
	if E <= a1>>1 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E + 1
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ck+E<<2))) = B
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	co = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < a7 {
		goto al
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = a7 + 1
al:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cq = m.G5
	I = cq
	goto g
aj:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	F = m.Env.PyObject_VectorcallMethod(m, cn, b+12, int32(-2147483646), int32(0))
	a = m.M
	if F != 0 {
		goto am
	}
	v = e
	w = 254
	goto d
y:
	cl = m.Env.PyList_Append(m, e, B)
	a = m.M
	if 0 <= cl {
		goto f
	}
	v = e
	w = 254
	goto d
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto f
}
func Fn4974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, bn, b, V, F, G, W, H, X, I, Y, J, bo, bp, Z, bq int32
	var aa, br, ab, v, bs, K, bt, w, ac, L, N, ad, O, ae, bu, af int32
	var bv, ag, n, bw, ah, ai, bx, by, bz, o, aj, bA, p, bB, P, bC int32
	var q, ak, al, bD, bE, bF, am, d, bG, bH, Q, R, an, ao, ap, aq int32
	var k, r, ar, as, s, at, au, av, aw, ax, bI, S, bJ, t, ay, az int32
	var bK, bL, bM, aA, e, bN, bO, T, U, aB, aC, aD, aE, f, c, aF int32
	var aG, bP, h, aH, l, aI, aJ, aK, aL, aM, aN, aO, bQ, aP, bR, aQ int32
	var bS, bT, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var i, j, a5, a6, a7, a8, g, x, a9, ba, y, bb, bc, z, bd, be int32
	var bf, A, bU, bV, bW, B, bg, bh, C, bi, bj, D, bk, bl, bm, u int32
	var bX, bY int64
	_, _, _ = bw, bz, bW
	E = 0
	bn = m.G0
	b = bn - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	V = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	if l3 == E {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 26054
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	bw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	ah = n + 6745
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto J
	}
	ai = 3
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, n+124861, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	bm = m.G1
	Fn4890(m, bm+26022, 65, bm+2233)
	a = m.M
	u = 0
c:
	m.G0 = b + 112
	return u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 26054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, A+124861, b+32)
	a = m.M
	goto e
a:
	aj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[70])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[71])))
	bC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bB, P, bC)
	a = m.M
	if q == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		d = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	d = q
t:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = m.G12
	if bG == bH {
		goto M
	}
	k = 0
	r = d
	ar = b + 84
	as = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	s = Fn4889(m, r, ar, as)
	a = m.M
	if k == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s == 0 {
		goto i
	}
	ax = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[70])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[72])))
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, S, bJ)
	a = m.M
	if t == 0 {
		goto O
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		e = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	e = t
v:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = m.G12
	if bN == bO {
		goto P
	}
	f = e
	c = 0
	aF = b + 80 | 4
	aG = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bP = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[73])))
	if h == 0 {
		goto R
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aH + 1
S:
	l = m.Env.PyObject_Vectorcall(m, f, aF, aG, h)
	a = m.M
	if c == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if l != 0 {
		goto T
	}
	aO = m.G1
	Fn4890(m, aO+26022, 78, aO+2233)
	a = m.M
U:
	a1 = 0
	i = a1
	j = a1
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if j == 0 {
		g = i
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		g = i
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		g = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = i
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		u = g
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		u = g
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = g
	goto c
o:
	switch l2 + -2 {
	case 0:
		L = E
		goto z
	case 1:
		goto V
	default:
		goto G
	}
p:
	J = 0
	bo = m.G1
	bp = Fn4968(m, l3, l1+l2<<2, b+80, J, b+64, l2, F, bo+26054, J)
	a = m.M
	if bp < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		v = Z
		goto W
	}
	bq = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aa {
		goto X
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = aa + 1
X:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	v = ab
W:
	if 1 < uint32(l2) {
		o = v
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bs == 0 {
		bf = l2
		goto s
	}
	K = l2 + 1
	if K == 2 {
		o = v
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bt == 0 {
		bf = K
		goto s
	}
	o = v
	goto a
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto r
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	if L != 0 {
		o = L
		goto a
	}
	bu = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < af {
		goto ad
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = af + 1
ad:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	o = ag
	goto a
V:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	L = w
	goto z
H:
	ah = n + 7219
	goto I
J:
	ai = 2
	goto K
A:
	a4 = m.G1
	Fn4890(m, a4+26022, a2, a4+2233)
	a = m.M
	i = 0
	j = a3
	goto k
B:
	a2 = 78
	a3 = 0
	goto A
i:
	a0 = m.G1
	Fn4890(m, a0+26022, 77, a0+2233)
	a = m.M
	g = 0
	goto d
L:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto af
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, al, bE)
	a = m.M
	if bF == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	am = Fn4892(m, P)
	a = m.M
	if am == 0 {
		goto i
	}
	d = am
	goto t
M:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ah:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto C
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	k = R
	r = Q
	ar = b + 80
	as = 2
	goto N
O:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto ai
	}
	bK = m.G22
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, az, bL)
	a = m.M
	if bM == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aA = Fn4892(m, S)
	a = m.M
	if aA == 0 {
		goto B
	}
	e = aA
	goto v
P:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	f = T
	c = U
	aF = b + 80
	aG = 2
	goto Q
R:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = m.G1
	Fn4890(m, aZ+26022, 78, aZ+2233)
	a = m.M
	goto U
T:
	bQ = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[74])))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aQ == 0 {
		goto al
	}
	bS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, p, aP, l)
	a = m.M
	aR = bS
am:
	if 0 <= aR {
		goto an
	}
	a2 = 82
	a3 = l
	goto A
al:
	bT = m.Env.PyObject_SetAttr(m, p, aP, l)
	a = m.M
	aR = bT
	goto am
an:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		i = aS
		j = l
		goto k
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	i = aU
	j = l
	goto k
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bi, b, W, x, X, G, Y, H, Z, I, aa, bj, bk, J, ab int32
	var K, ac, L, ad, y, bl, bm, bn, bo, bp, ae, af, N, O, bq, P int32
	var Q, l, n, br, bs, bt, bu, ag, c, ah, bv, bw, bx, ai, by, aj int32
	var bz, bA, d, R, bB, ak, bC, al, bD, bE, e, am, bF, S, bG, r int32
	var an, ao, bH, bI, bJ, ap, f, bK, aq, bL, ar, bM, bN, o, as, bO int32
	var bP, T, U, at, au, av, aw, ax, s, p, ay, q, az, aA, aB, aC int32
	var aD, aE, aF, bQ, k, aG, bR, bS, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, g, h, i, j, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, t, a4, u, z, a5, a6, A, a7, a8, B, a9, ba, v int32
	var C, bT, bU, bV, D, bb, bc, E, bd, be, F, bf, bg, bh, w int32
	var bW, bX int64
	_, _ = bn, bV
	V = 0
	bi = m.G0
	b = bi - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	W = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	if l3 == V {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto p
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 20850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, y+124861, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bh = m.G1
	Fn5020(m, bh+20809, 272, bh+1555)
	a = m.M
	w = 0
d:
	m.G0 = b + 112
	return w
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 20850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, C+124861, b+32)
	a = m.M
	goto b
H:
	v = n + 2
	goto a
I:
	v = n + 3
	goto a
J:
	v = l2 + O
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
K:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bx = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[77])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aj == 0 {
		goto L
	}
	bz = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = bz
M:
	R = 0
	if d != 0 {
		goto N
	}
	aS = 285
O:
	aT = 0
	g = R
	h = aT
	i = aT
	j = aS
f:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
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
	if i == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		t = j
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		t = j
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		t = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = j
g:
	a4 = m.G1
	Fn5020(m, a4+20809, t, a4+1555)
	a = m.M
	u = 0
P:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		w = u
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		w = u
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		w = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto d
t:
	ae = 3
	af = l2 & ae
	if af == ae {
		Q = l2
		goto Q
	}
	N = b + 64 + l2<<2
	O = 0
R:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		goto J
	}
	P = O + 1
	if af^P != 3 {
		N = N + 4
		O = P
		goto R
	}
	Q = l2 + P
Q:
	if uint32(l2) < 3 {
		goto e
	}
	l = b + 64 + Q<<2
	n = Q
S:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if br == 0 {
		v = n
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bs != 0 {
		goto T
	}
	v = n + 1
	goto a
E:
	bo = m.G1
	bp = Fn5123(m, l3, X, b+80, b+64, l2, x, bo+20850)
	a = m.M
	if bp < 0 {
		goto b
	}
	goto t
p:
	if l2 != 3 {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bj = m.G1
	bk = Fn5123(m, l3, X, b+80, b+64, l2, x, bj+20850)
	a = m.M
	if bk < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto t
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto r
T:
	bt = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bu == 0 {
		goto I
	}
	ag = n + 4
	if ag != 3 {
		l = l + 16
		n = ag
		goto S
	}
	goto e
L:
	bA = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = bA
	goto M
N:
	bB = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[78])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if al == 0 {
		goto aa
	}
	bD = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	e = bD
ab:
	if e != 0 {
		goto ac
	}
	aS = 286
	goto O
aa:
	bE = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	e = bE
	goto ab
ac:
	am = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[79])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[80])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if r == 0 {
		goto ad
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
u:
	bK = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[81])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ar == 0 {
		goto ae
	}
	bM = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bM
af:
	as = 287
	if o == 0 {
		g = R
		h = f
		i = e
		j = as
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bP = m.G12
	if bO == bP {
		goto ag
	}
	ax = b + 84
	s = f
	p = 0
	ay = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	q = Fn5014(m, s, ax, ay)
	a = m.M
	if p == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aF = 0
	if q != 0 {
		goto ai
	}
	g = 0
	h = aF
	i = e
	j = as
	goto f
x:
	g = R
	h = 0
	i = e
	j = 287
	goto f
ad:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto aj
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ao, bI)
	a = m.M
	if bJ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ap = Fn5023(m, S)
	a = m.M
	if ap == 0 {
		goto x
	}
	f = ap
	goto u
ae:
	bN = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = bN
	goto af
ag:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
ak:
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
al:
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
	ax = b + 80
	s = T
	p = U
	ay = 2
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bQ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[82])))
	if k == 0 {
		goto am
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
an:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[83])))
	aH = m.Env.PyObject_VectorcallMethod(m, bS, b+80, int32(-2147483646), k)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if aH != 0 {
		u = aH
		goto P
	}
	t = 282
	goto g
am:
	g = q
	h = aF
	i = e
	j = 282
	goto f
}
func Fn5913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, ad, bt, A, ae, K, af, L, ag, bu, bv, N, ah, O, ai int32
	var B, bw, bx, by, bz, bA, aj, P, Q, ak, bB, al, am, R, r, s int32
	var bC, bD, bE, bF, an, bG, t, S, e, ao, bH, bI, ap, aq, ar, C int32
	var as, at, bJ, au, T, d, D, f, i, bK, bL, av, bM, U, aw, V int32
	var ax, ay, W, X, az, aA, bN, bO, bP, aB, aC, aD, aE, Y, c, E int32
	var aF, aG, aH, bQ, Z, bR, w, aI, aJ, bS, bT, bU, aK, g, bV, aL int32
	var bW, aM, bX, bY, u, bZ, b0, aa, ab, aN, aO, aP, aQ, x, aR, v int32
	var aS, h, aT, aU, aV, aW, aX, aY, aZ, b1, b2, b3, b4, a0, a1, a2 int32
	var a3, a4, b5, ac, a5, b6, a6, b7, a7, n, o, p, a8, a9, j, k int32
	var l, ba, bb, bc, bd, be, bf, bg, bh, bi, q, F, bj, bk, G, bl int32
	var bm, y, H, b8, b9, ca, I, bn, bo, J, bp, bq, br, z int32
	var cb int64
	_, _ = by, ca
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	cb = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto r
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto s
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 69999
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+124861, b)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	br = m.G1
	Fn5700(m, br+69963, 258, br+3818)
	a = m.M
	z = 0
f:
	m.G0 = b + 80
	return z
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 69999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 27635
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, H+124861, b+32)
	a = m.M
	goto d
J:
	y = r + 2
	goto a
K:
	y = r + 3
	goto a
g:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = 0
	e = m.Env.PyList_New(m, S)
	a = m.M
	if e == S {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bH = m.G14
	if ao == bH {
		goto L
	}
	bI = m.G13
	if ao != bI {
		goto M
	}
L:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap <= 1073741823 {
		goto N
	}
	T = 0
	d = t
	D = 0
t:
	f = 0
	i = T
l:
	if D != 0 {
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G14
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bK != bL {
		goto P
	}
	if av <= i {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bM+i<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if aw < 1073741824 {
		ay = aw
		W = U
		goto u
	}
	X = U
v:
	c = X
	E = i + 1
Q:
	if f == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aH = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[86])))
	Z = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[87])))
	bR = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, Z, bR)
	a = m.M
	if w == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		g = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aI + 1
	g = w
w:
	bV = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[88])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aM == 0 {
		goto S
	}
	bX = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	u = bX
T:
	if u != 0 {
		goto U
	}
	n = g
	o = c
	p = 0
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		j = n
		k = p
		l = d
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		j = n
		k = p
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = n
	k = p
	l = d
c:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if l == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	bi = m.G1
	Fn5700(m, bi+69963, 261, bi+3818)
	a = m.M
	q = S
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		z = q
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		z = q
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		z = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	z = q
	goto f
y:
	aj = (2 - l2) & 3
	if aj == 0 {
		R = l2
		goto V
	}
	P = l2
	Q = b + 56 + l2<<2
	ak = aj
W:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bB == 0 {
		y = P
		goto a
	}
	al = P + 1
	am = ak + -1
	if am != 0 {
		P = al
		Q = Q + 4
		ak = am
		goto W
	}
	R = al
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = R
	s = b + 56 + R<<2
X:
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if bC == 0 {
		y = r
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bD != 0 {
		goto Y
	}
	y = r + 1
	goto a
G:
	bz = m.G1
	bA = Fn5903(m, l3, ae, b+64, b+56, l2, A, bz+69999)
	a = m.M
	if bA < 0 {
		goto d
	}
	goto y
r:
	if l2 != 2 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto g
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bu = m.G1
	bv = Fn5903(m, l3, ae, b+64, b+56, l2, A, bu+69999)
	a = m.M
	if bv < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto s
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bE == 0 {
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bF == 0 {
		goto K
	}
	an = r + 4
	if an != 2 {
		r = an
		s = s + 16
		goto X
	}
	goto g
M:
	ar = 0
	C = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if C != 0 {
		goto ad
	}
	as = 0
	j = ar
	k = as
	l = as
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
	aq = 0
	T = aq
	d = t
	D = aq
	goto t
ad:
	at = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+112))
	if au == at {
		j = ar
		k = at
		l = C
		goto c
	}
	T = -1
	d = C
	D = au
	goto t
ae:
	a7 = 0
	n = a7
	o = c
	p = a7
	goto b
af:
	Y = 0
	if f != 0 {
		n = Y
		o = f
		p = Y
		goto b
	}
	j = 0
	k = Y
	l = d
	goto c
i:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if f != 0 {
		goto ag
	}
	q = e
	goto j
O:
	az = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if az != 0 {
		c = az
		E = i
		goto Q
	}
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto i
	}
	bN = m.G25
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn5724(m, aA, bO)
	a = m.M
	if bP == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
	X = W
	goto v
P:
	if av <= i {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		X = V
		goto v
	}
	ay = ax
	W = V
	goto u
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(aD <= 1073741823) {
		q = e
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		q = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
	goto j
A:
	goto ae
R:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ah
	}
	bS = m.G22
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aJ, bT)
	a = m.M
	if bU == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aK = Fn5703(m, Z)
	a = m.M
	if aK == 0 {
		goto A
	}
	g = aK
	goto w
S:
	bY = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	u = bY
	goto T
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G12
	if bZ == b0 {
		goto ai
	}
	x = g
	aR = -2147483646
	v = 0
	aS = b + 68
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	h = Fn5687(m, x, aS, aR)
	a = m.M
	if v == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	aZ = 0
	if h != 0 {
		goto ak
	}
	n = 0
	o = c
	p = aZ
	goto b
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
al:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	x = aa
	aR = 3
	v = ab
	aS = b + 64
	goto aj
ak:
	b1 = m.G18
	if h == b1 {
		goto E
	}
	b2 = m.G17
	if h == b2 {
		goto E
	}
	b3 = m.G5
	if h != b3 {
		goto an
	}
E:
	b4 = m.G18
	a2 = base.B2i32(h == b4)
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if a2 == 0 {
		f = c
		i = E
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b5 <= ac {
		goto ap
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b6+ac<<2))) = c
	f = c
	i = E
	goto l
an:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto ao
	}
	n = a0
	o = c
	p = h
	goto b
ap:
	a6 = 0
	b7 = m.Env.PyList_Append(m, e, c)
	a = m.M
	if b7 == a6 {
		f = c
		i = E
		goto l
	}
	n = a6
	o = c
	p = aZ
	goto b
}
func Fn6850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, bo, b, U, G, H, V, I, W, J, X, bp, bq, Y, br, Z int32
	var bs, aa, K, ab, bt, ac, bu, ad, L, bv, v, bw, bx, by, w, ae int32
	var af, x, ag, ah, y, ai, N, O, P, aj, bz, ak, bA, al, Q, bB int32
	var am, bC, an, c, o, bD, g, bE, bF, bG, k, bH, ao, ap, aq, bI int32
	var bJ, bK, z, ar, as, A, at, au, av, aw, ax, ay, az, bL, R, bM int32
	var p, aA, aB, bN, bO, bP, aC, d, h, q, bQ, bR, S, T, aD, aE int32
	var aF, aG, aH, r, l, aI, i, aJ, aK, aL, aM, aN, aO, aP, aQ, s int32
	var f, bS, aR, bT, aS, bU, bV, aT, aU, aV, bW, aW, bX, aX, bY, bZ int32
	var aY, j, b0, aZ, b1, a0, b2, b3, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, B, C, bd, be, bf, bg, e, bh, n, D, bi, bj int32
	var E, bk, bl, F, bm, bn, t int32
	var b4, b5 int64
	_, _, _ = by, bH, bK
	u = 0
	bo = m.G0
	b = bo - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	if l3 == u {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 94045
	bH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ao = k + 6745
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 1 {
		goto I
	}
	ap = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	if l2 < 1 {
		goto K
	}
	aq = k + 27635
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, k+124861, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	av = m.G1
	Fn6750(m, av+90515, 230, av+2011)
	a = m.M
	t = 0
d:
	m.G0 = b + 96
	return t
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		t = n
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		t = n
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		t = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = n
	goto d
a:
	bh = m.G1
	Fn6750(m, bh+90515, e, bh+2011)
	a = m.M
	n = 0
	goto i
q:
	if ax == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	f = c
b:
	bS = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[93])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aS == 0 {
		goto N
	}
	bU = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, g, aR, f)
	a = m.M
	aT = bU
O:
	if 0 <= aT {
		goto P
	}
	B = f
	C = 235
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		e = C
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		e = C
		goto a
	}
	bf = B
	bg = C
R:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
S:
	aw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto q
	}
	e = 235
	goto a
e:
	bD = m.G18
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c == bD {
		goto r
	}
	bE = m.G17
	if c == bE {
		goto r
	}
	bF = m.G5
	if c != bF {
		goto S
	}
r:
	bG = m.G18
	ax = base.B2i32(c == bG)
	goto q
m:
	switch l2 + -1 {
	case 0:
		N = 0
		O = u
		goto s
	case 1:
		ah = u
		goto t
	case 2:
		goto T
	default:
		goto F
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
n:
	bp = m.G1
	bq = Fn6833(m, l3, l1+l2<<2, b+64, b+80, l2, G, bp+94045)
	a = m.M
	if bq < 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y != 0 {
		K = Y
		goto U
	}
	br = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Z {
		goto V
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = Z + 1
V:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	K = aa
U:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab != 0 {
		L = ab
		goto W
	}
	bt = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ac {
		goto X
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ac + 1
X:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	L = ad
W:
	if l2 != 0 {
		c = K
		o = L
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bv != 0 {
		c = K
		o = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, v+124861, b+32)
	a = m.M
	goto f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto o
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto p
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	if N != 0 {
		Q = N
		goto ac
	}
	bz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ak {
		goto ad
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ak + 1
ad:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	Q = al
ac:
	if O != 0 {
		c = Q
		o = O
		goto e
	}
	bB = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < am {
		goto ae
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = am + 1
ae:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	c = Q
	o = an
	goto e
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	N = y
	O = ah
	goto s
T:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	ah = x
	goto t
G:
	ao = k + 7219
	goto H
I:
	ap = 1
	goto J
K:
	aq = k + 125320
	goto L
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	a9 = 235
	if h == 0 {
		e = a9
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		e = a9
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	bc = 235
	if bb != 0 {
		e = bc
		goto a
	}
	bf = h
	bg = bc
	goto R
M:
	az = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[91])))
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[92])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bL, R, bM)
	a = m.M
	if p == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		d = p
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
	d = p
w:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto u
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G12
	if bQ == bR {
		goto ai
	}
	aH = b + 68
	r = d
	l = 0
	aI = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn6749(m, r, aH, aI)
	a = m.M
	if l == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if i != 0 {
		goto ak
	}
	e = 235
	goto a
ah:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto A
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aB, bO)
	a = m.M
	if bP != 0 {
		goto al
	}
	e = 235
	goto a
A:
	aC = Fn6752(m, R)
	a = m.M
	if aC != 0 {
		d = aC
		goto w
	}
	e = 235
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ai:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
am:
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
an:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aH = b + 64
	r = S
	l = T
	aI = 3
	goto aj
ak:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	if s == 1073741823 {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		f = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto b
N:
	bV = m.Env.PyObject_SetAttr(m, g, aR, f)
	a = m.M
	aT = bV
	goto O
P:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bW = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[94])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if aX == 0 {
		goto ao
	}
	bY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, o)
	a = m.M
	aY = bY
ap:
	if 0 <= aY {
		goto aq
	}
	e = 236
	goto a
ao:
	bZ = m.Env.PyObject_SetAttr(m, g, aW, o)
	a = m.M
	aY = bZ
	goto ap
aq:
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j == 0 {
		e = 237
		goto a
	}
	b0 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[95])))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if a0 == 0 {
		goto ar
	}
	b2 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, g, aZ, j)
	a = m.M
	a1 = b2
as:
	if 0 <= a1 {
		goto at
	}
	B = j
	C = 237
	goto Q
ar:
	b3 = m.Env.PyObject_SetAttr(m, g, aZ, j)
	a = m.M
	a1 = b3
	goto as
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		n = a4
		goto i
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	n = a6
	goto i
}
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, U, bD, z, am, V, an, W, ao, X, ap, Y, aq, bE, bF int32
	var Z, ar, aa, as, ab, at, ac, au, A, bG, bH, bI, bJ, bK, av, aw int32
	var ad, ax, ae, bL, ay, az, af, n, o, bM, bN, bO, bP, aA, aB, s int32
	var bQ, c, B, bR, aC, bS, bT, bU, aD, bV, bW, aE, bX, aF, aG, aH int32
	var aI, h, aJ, aK, bY, bZ, ag, ah, aL, aM, b0, C, D, t, ai, aj int32
	var aN, f, aO, aP, ak, d, e, b1, i, aQ, aR, aS, E, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, b2, b3, b4, b5, g, a1, b6, a2, a3, a4, a5 int32
	var a6, a7, a8, al, F, G, H, a9, ba, j, k, l, I, bb, bc, u int32
	var v, w, J, bd, be, bf, p, q, r, bg, bh, bi, bj, K, bk, bl int32
	var L, bm, bn, N, bo, bp, O, bq, br, x, P, b7, b8, b9, Q, bs int32
	var bt, R, bu, bv, S, bw, bx, T, by, bz, bA, y int32
	var bB, ca, cb int64
	_, _, _ = bI, bU, b9
	bC = m.G0
	b = bC - 144
	m.G0 = b
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	U = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	ca = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	if l3 == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto t
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 19525
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 27635
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, A+124861, b+16)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bA = m.G1
	Fn8765(m, bA+19485, 2570, bA+3787)
	a = m.M
	y = 0
d:
	m.G0 = b + 144
	return y
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 19525
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 27635
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, P+124861, b+48)
	a = m.M
	goto b
L:
	x = o + 2
	goto a
M:
	x = o + 3
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+124))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	bR = m.G5
	if c != bR {
		goto N
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 20102
	bS = m.G4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aC+125025, b)
	a = m.M
	j = 0
	k = B
	l = 2581
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		u = j
		v = k
		w = l
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		u = j
		v = k
		w = l
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		u = j
		v = k
		w = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = j
	v = k
	w = l
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	bf = m.G1
	Fn8765(m, bf+19485, w, bf+3787)
	a = m.M
	p = 0
	q = u
	r = v
x:
	if r == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if O == 0 {
		y = p
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bq {
		y = p
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = br
	if br != 0 {
		y = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	y = p
	goto d
y:
	av = 0
	aw = (av - l2) & 3
	if aw == av {
		af = l2
		goto O
	}
	ad = b + 112 + l2<<2
	ax = aw
	ae = l2
P:
	bL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bL == 0 {
		x = ae
		goto a
	}
	ay = ae + 1
	az = ax + -1
	if az != 0 {
		ad = ad + 4
		ax = az
		ae = ay
		goto P
	}
	af = ay
O:
	if uint32(l2+-1) < 3 {
		goto e
	}
	n = b + 112 + af<<2
	o = af
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if bM == 0 {
		x = o
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bN != 0 {
		goto R
	}
	x = o + 1
	goto a
I:
	bJ = m.G1
	bK = Fn8903(m, l3, am, b+80, b+112, l2, z, bJ+19525)
	a = m.M
	if bK < 0 {
		goto b
	}
	goto y
t:
	if l2 != 4 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	goto e
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	bE = m.G1
	bF = Fn8903(m, l3, am, b+80, b+112, l2, z, bE+19525)
	a = m.M
	if bF < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto y
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	goto v
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	goto w
R:
	bO = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bO == 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bP == 0 {
		goto M
	}
	aA = 4
	aB = o + aA
	if aB != aA {
		n = n + 16
		o = aB
		goto Q
	}
	goto e
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = m.G16
	bW = m.G1
	if aD == bV {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[99])))
	bX = m.G35
	if aD != bX {
		goto ab
	}
aa:
	aF = m.Env.PyDict_Size(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		t = c
		ai = 1
		aj = aF
		goto z
	}
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + aH
	t = c
	ai = aH
	aj = aF
z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	if t != 0 {
		f = t
		aO = ai
		aP = aj
		goto A
	}
	aN = 0
ac:
	u = aN
	v = 0
	w = 2581
	goto f
A:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	d = ak
	e = ak
B:
	b1 = Fn8923(m, f, aP, b+140, b+136, b+132, aO)
	a = m.M
	switch b1 + 1 {
	case 0:
		F = d
		G = e
		H = 2581
		goto ad
	case 1:
		goto ae
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if e == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d == aS {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	aW = m.Env.PySequence_Contains(m, s, i)
	a = m.M
	if aV <= aW {
		goto af
	}
	al = 2582
C:
	F = E
	G = i
	H = al
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		j = F
		k = G
		l = H
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		j = F
		k = G
		l = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = F
	k = G
	l = H
	goto k
D:
	f = h
	aO = aI
	aP = 0
	goto A
ab:
	if aE == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aI = 0
	h = m.Env.PyObject_VectorcallMethod(m, aE, b+80, int32(-2147483647), aI)
	a = m.M
	if h != 0 {
		goto ah
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	aN = aJ
	goto ac
g:
	t = C
	ai = 0
	aj = D
	goto z
ag:
	b0 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	C = b0
	D = 0
	goto g
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bY = m.G13
	if aK == bY {
		goto D
	}
	bZ = m.G14
	if aK == bZ {
		goto D
	}
	ag = m.Env.PyObject_GetIter(m, h)
	a = m.M
	ah = 0
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		C = ag
		D = ah
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		C = ag
		D = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	C = ag
	D = ah
	goto g
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		p = a6
		q = d
		r = e
		goto x
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	p = a8
	q = d
	r = e
	goto x
af:
	if aW != 1 {
		d = E
		e = i
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	if aZ == 0 {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto F
	}
	b2 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, s, i)
	a = m.M
	g = b2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	a1 = 2583
	if g == 0 {
		al = a1
		goto C
	}
	b6 = m.Env.PyObject_SetItem(m, bQ, E, g)
	a = m.M
	if b6 < 0 {
		al = a1
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d = E
	e = i
	goto B
F:
	if aY == 0 {
		goto ai
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if b3 != 0 {
		b4 = Fn8769(m, s, i)
		a = m.M
		g = b4
		goto G
	}
ai:
	b5 = Fn8770(m, s, i)
	a = m.M
	g = b5
	goto G
}
func Fn9792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bo, b, Z, u, aa, G, ab, H, ac, I, ad, bp, bq, J, ae int32
	var K, af, L, ag, v, br, bs, bt, bu, bv, ah, ai, N, O, bw, P int32
	var Q, n, o, bx, by, bz, bA, aj, e, ak, bB, R, bC, bD, S, T int32
	var al, am, an, ao, q, p, ap, aq, c, ar, as, at, au, av, aw, d int32
	var ax, ay, bE, bF, bG, az, bH, bI, bJ, aA, bK, aB, bL, aC, bM, bN int32
	var f, r, bO, bP, aD, bQ, g, aE, aF, aG, aH, bR, l, aI, bS, bT int32
	var w, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, U, aV, aW int32
	var aX, h, aY, aZ, a0, a1, a2, a3, a4, a5, a6, i, j, a7, bU, V int32
	var W, X, a8, x, y, a9, ba, k, z, bb, bc, A, bd, be, B, bf int32
	var bg, s, C, bV, bW, bX, D, bh, bi, E, bj, bk, F, bl, bm, bn int32
	var t int32
	var bY, bZ int64
	_, _ = bt, bX
	Y = 0
	bo = m.G0
	b = bo - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Z = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	if l3 == Y {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto n
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+124861, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	bn = m.G1
	Fn9657(m, bn+107111, 1296, bn+2429)
	a = m.M
	t = 0
f:
	m.G0 = b + 96
	return t
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, C+124861, b+32)
	a = m.M
	goto d
F:
	s = o + 2
	goto b
G:
	s = o + 3
	goto b
H:
	s = l2 + O
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
I:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G12
	if bC == bD {
		goto J
	}
	q = e
	p = 0
	ap = b + 68
	aq = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = Fn9643(m, q, ap, aq)
	a = m.M
	if p == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if c != 0 {
		goto L
	}
	av = m.G1
	Fn9657(m, av+107111, 1299, av+2429)
	a = m.M
	k = 0
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		t = k
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		t = k
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		t = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto f
r:
	ah = 3
	ai = l2 & ah
	if ai == ah {
		Q = l2
		goto M
	}
	N = b + 80 + l2<<2
	O = 0
N:
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if bw == 0 {
		goto H
	}
	P = O + 1
	if ai^P != 3 {
		N = N + 4
		O = P
		goto N
	}
	Q = l2 + P
M:
	if uint32(l2) < 3 {
		goto g
	}
	n = b + 80 + Q<<2
	o = Q
O:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if bx == 0 {
		s = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if by != 0 {
		goto P
	}
	s = o + 1
	goto b
C:
	bu = m.G1
	bv = Fn9762(m, l3, aa, b+64, b+80, l2, u, bu+107328)
	a = m.M
	if bv < 0 {
		goto d
	}
	goto r
n:
	if l2 != 3 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	bp = m.G1
	bq = Fn9762(m, l3, aa, b+64, b+80, l2, u, bp+107328)
	a = m.M
	if bq < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto r
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto o
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto p
P:
	bz = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bz == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bA == 0 {
		goto G
	}
	aj = o + 4
	if aj != 3 {
		n = n + 16
		o = aj
		goto O
	}
	goto g
J:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
X:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = S
	p = T
	ap = b + 64
	aq = 2
	goto K
L:
	aw = 1300
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto Y
	}
	i = 0
	j = aw
a:
	a7 = m.G1
	Fn9657(m, a7+107111, j, a7+2429)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	V = 0
	W = i
	X = bU
Z:
	if 1073741823 < X {
		goto t
	}
	a8 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if W == 0 {
		k = V
		goto h
	}
	x = V
	y = W
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		k = x
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		k = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = x
	goto h
Y:
	ax = 0
	ay = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[102])))
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[103])))
	bG = m.Env.PyDict_SetItem(m, d, bE, bF)
	a = m.M
	if bG < ax {
		goto u
	}
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[104])))
	bI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[105])))
	bJ = m.Env.PyDict_SetItem(m, d, bH, bI)
	a = m.M
	if bJ < 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
ab:
	bK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[106])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aC == 0 {
		goto ac
	}
	bM = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, R, aB)
	a = m.M
	f = bM
ad:
	r = 0
	if f == r {
		h = r
		goto c
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[107])))
	aD = m.Env.PyDict_GetItemWithError(m, d, f)
	a = m.M
	if aD != 0 {
		g = aD
		goto ae
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ != 0 {
		goto af
	}
	g = bP
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	l = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[109])))
	if l == 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
ai:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[110])))
	w = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483647), l)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if w != 0 {
		goto aj
	}
	i = d
	j = 1301
	goto a
z:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	i = a4
	j = a6
	goto a
c:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a0 = 1301
	if h != 0 {
		goto ak
	}
	i = d
	j = a0
	goto a
ah:
	h = g
	goto c
af:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		h = r
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = r
	goto c
u:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		i = ax
		j = aw
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	U = 0
	aV = 1300
	if aU == U {
		a4 = U
		a5 = d
		a6 = aV
		goto z
	}
	i = U
	j = aV
	goto a
ac:
	bN = m.Env.PyObject_GetAttr(m, R, aB)
	a = m.M
	f = bN
	goto ad
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aR <= 1073741823) {
		x = c
		y = d
		goto aa
	}
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	V = c
	W = d
	X = aS
	goto Z
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(a1 <= 1073741823) {
		i = d
		j = a0
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	a3 = 1301
	if a2 != 0 {
		i = d
		j = a3
		goto a
	}
	a4 = d
	a5 = h
	a6 = a3
	goto z
}
func Fn10198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bw, b, bx, S, T, ai, by, bz, j, D, bA, bB, bC, E, aj int32
	var U, ak, w, bD, V, bE, x, al, F, bF, bG, bH, am, an, ao, bI int32
	var bJ, bK, ap, e, bL, aq, bM, bN, bO, W, bP, bQ, X, Y, ar, as int32
	var at, au, p, y, av, aw, bR, c, ax, ay, az, aA, aB, bS, Z, bT int32
	var z, aC, aD, bU, bV, bW, aE, f, aF, bX, aa, bY, A, aG, aH, bZ int32
	var b0, b1, aI, d, b2, aJ, b3, aK, b4, b5, g, G, H, b6, aL, b7 int32
	var b8, b9, ca, aM, cb, cc, cd, ce, cf, ab, ac, aN, aO, aP, aQ, q int32
	var aR, k, aS, cg, l, aT, r, aU, aV, aW, aX, aY, aZ, a0, a1, ad int32
	var a2, a3, a4, ch, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var I, s, t, u, i, v, bh, bi, bj, bk, J, K, L, N, O, bl int32
	var bm, n, B, o, P, bn, bo, bp, bq, br, ae, ci, af, ag, Q, bs int32
	var h, R, bt, bu, bv, C int32
	var cj, ck int64
	_, _, _, _, _ = bC, bH, bO, b9, cd
	ah = 0
	bw = m.G0
	b = bw - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	bx = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	if l3 == ah {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 74009
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 125320
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, F+124861, b+48)
	a = m.M
a:
	bv = m.G1
	Fn10060(m, bv+73785, 133, bv+1596)
	a = m.M
	C = 0
d:
	m.G0 = b + 128
	return C
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		C = h
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		C = h
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	if bu != 0 {
		C = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = h
	goto d
p:
	if 1073741823 < ag {
		h = Q
		goto b
	}
	bs = ag + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bs
	if bs != 0 {
		h = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	h = Q
	goto b
q:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ae
	ag = ci
	Q = 0
	goto p
e:
	if n == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	br = m.G1
	Fn10060(m, br+73785, P, br+1596)
	a = m.M
	if B != 0 {
		ae = B
		goto q
	}
	h = 0
	goto b
r:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		n = J
		B = K
		o = N
		P = O
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		n = J
		B = K
		o = N
		P = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = J
	B = K
	o = N
	P = O
	goto e
c:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if i == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if t == 0 {
		n = s
		B = c
		o = u
		P = v
		goto e
	}
	J = s
	K = c
	L = t
	N = u
	O = v
	goto r
t:
	I = 0
	s = I
	t = I
	u = I
	i = I
	v = 136
	goto c
u:
	bg = 0
	s = bd
	t = be
	u = bg
	i = bg
	v = bf
	goto c
v:
	bc = m.G1
	Fn10060(m, bc+73785, 136, bc+1596)
	a = m.M
	ae = c
	goto q
i:
	bb = m.G1
	Fn10060(m, bb+73785, 134, bb+1596)
	a = m.M
	h = 0
	goto b
j:
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bL != 0 {
		goto I
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 60988
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aq+62705, b)
	a = m.M
	W = 0
	J = W
	K = W
	L = e
	N = W
	O = 134
	goto r
J:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto K
	}
	bI = m.G22
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ao, bJ)
	a = m.M
	if bK == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ap = Fn10063(m, V)
	a = m.M
	if ap == 0 {
		goto i
	}
	e = ap
	goto j
L:
	if j == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
k:
	ak = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[112])))
	V = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[113])))
	bE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bD, V, bE)
	a = m.M
	if x == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		e = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	e = x
	goto j
n:
	if l2 != 1 {
		goto H
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	U = E
	goto k
o:
	by = m.G1
	bz = Fn10181(m, l3, l1+l2<<2, b+112, b+108, l2, S, by+74009)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bz < 0 {
		goto L
	}
	if l2 != 0 {
		U = j
		goto k
	}
	if j != 0 {
		U = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D + 74009
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D + 125320
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, D+124861, b+80)
	a = m.M
	goto a
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	goto o
I:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = m.G12
	if bP == bQ {
		goto O
	}
	p = 0
	y = e
	av = b + 116
	aw = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	c = Fn10059(m, y, av, aw)
	a = m.M
	if p == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if c == 0 {
		goto i
	}
	aB = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[112])))
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[114])))
	bT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bS, Z, bT)
	a = m.M
	if z == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		f = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
	f = z
x:
	aF = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[112])))
	aa = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[115])))
	bY = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bX, aa, bY)
	a = m.M
	if A == 0 {
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		d = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	d = A
y:
	b2 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[116])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aK == 0 {
		goto S
	}
	b4 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	g = b4
T:
	G = 136
	H = 0
	if g == H {
		bd = d
		be = H
		bf = G
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if b6 != 0 {
		goto U
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 61451
	b7 = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, aL+62705, b+16)
	a = m.M
	s = d
	t = H
	u = g
	i = 0
	v = G
	goto c
O:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
W:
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
	p = Y
	y = X
	av = b + 112
	aw = 3
	goto P
Q:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto X
	}
	bU = m.G22
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aD, bV)
	a = m.M
	if bW == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aE = Fn10063(m, Z)
	a = m.M
	if aE == 0 {
		goto v
	}
	f = aE
	goto x
R:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto Y
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aH, b0)
	a = m.M
	if b1 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aI = Fn10063(m, aa)
	a = m.M
	if aI == 0 {
		goto t
	}
	d = aI
	goto y
S:
	b5 = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	g = b5
	goto T
U:
	ca = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ca == 0 {
		aM = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 61435
		cb = m.G11
		cc = *(*int32)(unsafe.Add(a, uint32(cb)))
		cd = m.Env.PyErr_Format(m, cc, aM+62705, b+32)
		a = m.M
		s = d
		t = H
		u = g
		i = 0
		v = G
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G12
	if ce == cf {
		goto Z
	}
	q = d
	aR = b + 112 | 4
	k = 0
	aS = -2147483648
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	ck = *(*int64)(unsafe.Add(a, uint32(w)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cg = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[117])))
	if l == 0 {
		a2 = q
		a3 = g
		a4 = k
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
ac:
	r = m.Env.PyObject_Vectorcall(m, q, aR, aS, l)
	a = m.M
	if k == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if r != 0 {
		goto ad
	}
	ad = 0
	a2 = ad
	a3 = ad
	a4 = ad
ab:
	s = a2
	t = 0
	u = a3
	i = a4
	v = G
	goto c
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO + 1
af:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	q = ab
	aR = b + 112
	k = ac
	aS = 1
	goto aa
ad:
	ch = m.Env.PyObject_SetAttr(m, c, f, r)
	a = m.M
	if ch == -1 {
		bd = 0
		be = r
		bf = 135
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a9 <= 1073741823) {
		h = c
		goto b
	}
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	af = c
	ag = ba
	Q = c
	goto p
}
func Fn11355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bB, c, bC, w, am, h, r, an, bD, bE, bF, ao, bG, bH, ap, aq int32
	var ar, A, B, bI, as, b, C, N, at, s, bJ, bK, au, bL, O, av int32
	var P, aw, ax, Q, R, ay, az, bM, bN, bO, aA, aB, aC, aD, D, aE int32
	var aF, aG, bP, S, bQ, x, aH, aI, bR, bS, bT, aJ, t, bU, q, f int32
	var aK, aL, T, bV, aM, aN, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, E, b7, F, U, aO, d, V, aP, b8, b9, aQ, ca, cb, cc, e int32
	var W, cd, aR, aS, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, G int32
	var cp, H, X, aT, i, aU, cq, Y, cr, y, aV, aW, cs, ct, cu, aX int32
	var u, cv, aY, g, aZ, a0, Z, cw, a1, a2, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, I, aa, cI, J, ab, a3, j, ac, cJ, cK, cL int32
	var a4, a5, cM, cN, cO, a6, ad, ae, af, ag, a7, v, a8, a9, ba, bb int32
	var bc, bd, cP, ah, cQ, ai, be, bf, K, aj, ak, bg, L, bh, bi, bj int32
	var bk, bl, bm, k, l, n, o, p, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, al, cR, bz, z, bA int32
	_ = bF
	bB = m.G0
	c = bB - 48
	m.G0 = c
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bC != 0 {
		bA = 0
		goto H
	}
	if l2 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = 0
	h = m.Env.PyList_New(m, am)
	a = m.M
	if h == am {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if r != 0 {
		goto I
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 117444
	bD = m.G41
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, an+9038, c)
	a = m.M
	L = 0
f:
	bh = L
	bi = 0
J:
	bj = 0
	bk = bh
	bl = bi
K:
	bm = 0
	k = bj
	l = bk
	n = bl
	o = bm
	p = bm
a:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if l == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b:
	al = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == al {
		z = al
		goto c
	}
	bz = m.G1
	Fn11358(m)
	a = m.M
	Fn11235(m, bz+35888, 83, bz+1772)
	a = m.M
	z = al
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11249(m, l0)
	a = m.M
	bA = z
H:
	m.G0 = c + 48
	return bA
I:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = m.G14
	if ao == bG {
		goto L
	}
	bH = m.G13
	if ao != bH {
		goto M
	}
L:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if ap <= 1073741823 {
		goto N
	}
	b = r
	C = 0
	N = 0
r:
	at = c + 44
	s = N
O:
	if C != 0 {
		goto P
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = m.G14
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bJ != bK {
		goto Q
	}
	if au <= s {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bL+s<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if av < 1073741824 {
		ax = av
		Q = O
		goto s
	}
	R = O
t:
	aC = s + 1
	aD = R
R:
	D = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aD
	if D == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	aG = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[118])))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[119])))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bP, S, bQ)
	a = m.M
	if x == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		t = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
	t = x
u:
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bU
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	f = Fn11241(m, t, at, -2147483647, q)
	a = m.M
	if f == q {
		aj = t
		ak = q
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G27
	if T != bV {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto U
	}
	d = f
m:
	V = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b8 = m.G16
	b9 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[120])))
	if aP == b8 {
		goto V
	}
	ca = m.G35
	if aP != ca {
		goto W
	}
V:
	cb = Fn11357(m, V, aQ)
	a = m.M
	e = cb
X:
	if e == 0 {
		aj = d
		ak = q
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G27
	if W != cd {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto Z
	}
	i = e
n:
	aU = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[118])))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[121])))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cq, Y, cr)
	a = m.M
	if y == 0 {
		goto aa
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		u = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aV + 1
	u = y
w:
	cv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cv
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aY
	g = Fn11241(m, u, at, -2147483647, aY)
	a = m.M
	if g != 0 {
		goto ab
	}
	k = u
	l = b
	n = d
	o = 0
	p = i
	goto a
M:
	ar = 0
	A = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if A != 0 {
		goto ac
	}
	bh = 0
	bi = ar
	goto J
N:
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	aq = 0
	b = r
	C = aq
	N = aq
	goto r
ac:
	B = 0
	bI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if as == B {
		k = B
		l = A
		n = ar
		o = B
		p = B
		goto a
	}
	b = A
	C = as
	N = -1
	goto r
l:
	bg = 0
	k = bg
	l = b
	n = aj
	o = ak
	p = bg
	goto a
ad:
	aj = 0
	ak = v
	goto l
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		z = h
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		z = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	z = h
	goto c
P:
	ay = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ay != 0 {
		aC = s
		aD = ay
		goto R
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto d
	}
	bM = m.G25
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = Fn11262(m, az, bN)
	a = m.M
	if bO == 0 {
		L = b
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
	R = Q
	goto t
Q:
	if au <= s {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+16+s<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		R = P
		goto t
	}
	ax = aw
	Q = P
	goto s
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ae
	}
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aI, bS)
	a = m.M
	if bT == 0 {
		L = b
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aJ = Fn11238(m, S)
	a = m.M
	if aJ == 0 {
		L = b
		goto f
	}
	t = aJ
	goto u
x:
	if 1073741823 < U {
		d = F
		goto m
	}
	aO = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		d = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = F
	goto m
T:
	bW = m.G26
	if T != bW {
		goto af
	}
	bX = m.G26
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	E = bZ
y:
	if E != 0 {
		goto ag
	}
	bj = f
	bk = b
	bl = 0
	goto K
U:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	F = f
	U = aN
	goto x
af:
	b0 = m.G10
	if T == b0 {
		b1 = m.G10
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		E = b3
		goto y
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[122])))
	b6 = m.Env.PyObject_Format(m, f, b5)
	a = m.M
	E = b6
	goto y
ag:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	F = E
	U = b7
	goto x
W:
	cc = m.Env.PyObject_GetItem(m, V, aQ)
	a = m.M
	e = cc
	goto X
z:
	if 1073741823 < X {
		i = H
		goto n
	}
	aT = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		i = H
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = H
	goto n
Y:
	ce = m.G26
	if W != ce {
		goto ah
	}
	cf = m.G26
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+44))
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	G = ch
A:
	if G != 0 {
		goto ai
	}
	k = e
	l = b
	n = d
	o = q
	p = 0
	goto a
Z:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	H = e
	X = aS
	goto z
ah:
	ci = m.G10
	if W == ci {
		cj = m.G10
		ck = *(*int32)(unsafe.Add(a, uint32(cj)+44))
		cl = m.T0[ck].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		G = cl
		goto A
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[122])))
	co = m.Env.PyObject_Format(m, e, cn)
	a = m.M
	G = co
	goto A
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	H = G
	X = cp
	goto z
e:
	ac = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	a5 = 6
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ad = 25
	ae = 31
	af = 2
	ag = 7
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = Fn11352(m, c+16, a5, cM+cN+cO+a5, a6<<(uint(ad)%32)>>(uint(ae)%32)+int32(uint32(a6)>>(uint(af)%32))&ag|(a4<<(uint(ad)%32)>>(uint(ae)%32)+int32(uint32(a4)>>(uint(af)%32))&ag)|(a7<<(uint(ad)%32)>>(uint(ae)%32)+int32(uint32(a7)>>(uint(af)%32))&ag))
	a = m.M
	if v != 0 {
		goto aj
	}
	k = j
	l = b
	n = d
	o = 0
	p = i
	goto a
B:
	if 1073741823 < ab {
		j = J
		goto e
	}
	a3 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		j = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = J
	goto e
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	J = I
	ab = cI
	goto B
o:
	k = 0
	l = b
	n = d
	o = aa
	p = i
	goto a
aa:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto al
	}
	cs = m.G22
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aW, ct)
	a = m.M
	if cu == 0 {
		aa = q
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aX = Fn11238(m, Y)
	a = m.M
	if aX == 0 {
		aa = q
		goto o
	}
	u = aX
	goto w
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = m.G27
	if Z != cw {
		goto am
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 <= 1073741823 {
		goto an
	}
	j = g
	goto e
am:
	cx = m.G26
	if Z != cx {
		goto ao
	}
	cy = m.G26
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+44))
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	I = cA
D:
	if I != 0 {
		goto ak
	}
	aa = g
	goto o
an:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	J = g
	ab = a2
	goto B
ao:
	cB = m.G10
	if Z == cB {
		cC = m.G10
		cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
		cE = m.T0[cD].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		I = cE
		goto D
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[122])))
	cH = m.Env.PyObject_Format(m, g, cG)
	a = m.M
	I = cH
	goto D
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cP <= ah {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(cQ+ah<<2))) = v
	K = 0
p:
	if K == 0 {
		s = aC
		goto O
	}
	goto ad
ap:
	ai = m.Env.PyList_Append(m, h, v)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		K = ai
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		K = ai
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	K = ai
	goto p
}
func Fn11371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, by, S, T, au, bz, bA, p, C, bB, bC, bD, D, av int32
	var c, q, bE, bF, bG, E, bH, bI, bJ, aw, ax, bK, U, ay, bL, bM int32
	var v, bN, bO, bP, az, V, aA, aB, W, aC, aD, aE, aF, bQ, d, aG int32
	var aH, bR, bS, i, bT, bU, bV, bW, bX, X, aI, aJ, Y, bY, bZ, j int32
	var b0, b1, b2, b3, b4, Z, aK, aL, aM, aN, aO, b5, b6, b7, b8, aP int32
	var b9, ca, aQ, aR, aS, aT, aU, f, aV, aW, aa, cb, cc, aX, aY, e int32
	var w, r, aZ, cd, a0, ce, a1, cf, cg, k, ab, ac, ch, a2, ci, a3 int32
	var cj, ck, l, a4, a5, a6, cl, a7, cm, a8, cn, co, ad, a9, cp, cq int32
	var cr, cs, ae, ba, g, bb, bc, bd, af, ct, cu, o, be, ag, bf, bg int32
	var bh, x, ah, n, cv, cw, ai, cx, cy, cz, s, bi, bj, bk, bl, bm int32
	var F, bn, bo, aj, y, z, A, bp, ak, al, am, an, ao, G, H, I int32
	var J, K, L, N, bq, ap, O, aq, cA, P, ar, as, Q, br, t, u int32
	var bs, bt, h, R, bu, bv, bw, B int32
	var cB int64
	_, _ = bD, bJ
	at = 0
	bx = m.G0
	b = bx - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	by = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == at {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 62162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 125320
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, E+124861, b)
	a = m.M
c:
	bw = m.G1
	Fn11235(m, bw+62135, 149, bw+1772)
	a = m.M
	B = 0
d:
	m.G0 = b + 64
	return B
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		B = h
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		B = h
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		B = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = h
	goto d
e:
	if t == 0 {
		h = u
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		h = u
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		h = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto a
p:
	if 1073741823 < as {
		t = P
		u = Q
		goto e
	}
	br = as + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = br
	if br != 0 {
		t = P
		u = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	t = P
	u = Q
	goto e
q:
	if O == 0 {
		t = ap
		u = aq
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ap
	ar = O
	as = cA
	Q = aq
	goto p
f:
	Fn11215(m, K)
	a = m.M
	Fn11215(m, I)
	a = m.M
	Fn11215(m, L)
	a = m.M
	Fn11215(m, N)
	a = m.M
	bq = m.G1
	Fn11235(m, bq+62135, J, bq+1772)
	a = m.M
	ap = G
	O = H
	aq = q
	goto q
G:
	v = 0
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyObject_IsSubclass(m, c, bO)
	a = m.M
	switch bP + 1 {
	case 0:
		G = v
		H = v
		I = v
		J = 153
		K = v
		L = v
		N = v
		goto f
	case 1:
		goto H
	default:
	}
	az = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[127])))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= aA {
		d = V
		goto r
	}
	aD = aA
	aE = V
	aF = az + 1061480
I:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	d = bQ
r:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
J:
	aH = 154
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	i = m.Env.PyObject_RichCompare(m, c, bS, int32(2))
	a = m.M
	if i != 0 {
		goto K
	}
	y = 0
	z = aH
	A = c
g:
	bp = 0
	ak = y
	al = z
	am = A
	an = bp
	ao = bp
s:
	G = 0
	H = d
	I = ak
	J = al
	K = am
	L = an
	N = ao
	goto f
L:
	bK = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[128])))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		h = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[128])))
	h = bM
	goto a
M:
	if p == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
k:
	q = 0
	bE = m.G57
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyObject_IsSubclass(m, c, bF)
	a = m.M
	switch bG + 1 {
	case 0:
		G = q
		H = q
		I = q
		J = 150
		K = q
		L = q
		N = q
		goto f
	case 1:
		goto G
	default:
		goto L
	}
n:
	if l2 != 1 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	c = D
	goto k
o:
	bz = m.G1
	bA = Fn11337(m, l3, l1+l2<<2, b+56, b+52, l2, S, bz+62162)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bA < 0 {
		goto M
	}
	if l2 != 0 {
		c = p
		goto k
	}
	if p != 0 {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 62162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, C+124861, b+32)
	a = m.M
	goto c
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto o
H:
	aB = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[129])))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		d = W
		goto r
	}
	aD = aC
	aE = W
	aF = aB + 1061500
	goto I
K:
	bT = m.G18
	if i == bT {
		goto t
	}
	bU = m.G17
	if i == bU {
		goto t
	}
	bV = m.G5
	if i != bV {
		goto P
	}
t:
	bW = m.G18
	X = base.B2i32(i == bW)
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	Y = 0
	if X < Y {
		aj = Y
		goto l
	}
	if X != 0 {
		goto R
	}
	bY = m.G9
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	j = m.Env.PyObject_RichCompare(m, c, bZ, int32(2))
	a = m.M
	if j == 0 {
		aj = Y
		goto l
	}
	b0 = m.G18
	if j == b0 {
		goto v
	}
	b1 = m.G17
	if j == b1 {
		goto v
	}
	b2 = m.G5
	if j != b2 {
		goto S
	}
v:
	b3 = m.G18
	Z = base.B2i32(j == b3)
T:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aM = 0
	if Z < aM {
		aj = aM
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if Z != 0 {
		goto h
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[130])))
	b7 = m.Env.PyObject_GetOptionalAttr(m, c, b6, b+56)
	a = m.M
	if b7 != 0 {
		goto U
	}
	b8 = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aP {
		goto V
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aP + 1
V:
	ca = m.G5
	e = ca
	w = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != 0 {
		goto W
	}
	if 1073741823 < r {
		goto y
	}
	aZ = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cd = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[131])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if a1 == 0 {
		goto X
	}
	cf = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	k = cf
Y:
	ab = 160
	ac = 0
	if k != 0 {
		goto Z
	}
	bo = ac
aa:
	y = 0
	z = ab
	A = bo
	goto g
P:
	bX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	X = bX
	goto Q
l:
	y = aj
	z = aH
	A = c
	goto g
U:
	aU = 160
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f != 0 {
		goto ab
	}
	aV = 0
	y = aV
	z = aU
	A = aV
	goto g
h:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS <= 1073741823 {
		goto ac
	}
	h = d
	goto a
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
S:
	b4 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	Z = b4
	goto T
ac:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	P = 0
	ar = d
	as = aT
	Q = d
	goto p
ab:
	aW = m.G18
	aa = base.B2i32(f == aW)
	if f == aW {
		e = f
		w = aa
		goto i
	}
	cb = m.G17
	if f == cb {
		e = f
		w = aa
		goto i
	}
	cc = m.G5
	if f == cc {
		e = f
		w = aa
		goto i
	}
	aX = 0
	aY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aX <= aY {
		e = f
		w = aY
		goto i
	}
	y = f
	z = aU
	A = aX
	goto g
j:
	bn = 0
	ak = bn
	al = ab
	am = F
	an = bn
	ao = l
	goto s
b:
	cv = m.G5
	cw = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[132])))
	if d == cv {
		goto ad
	}
	cx = m.G5
	if ai != cx {
		goto ae
	}
ad:
	cy = m.Env.PyNumber_Add(m, d, ai)
	a = m.M
	s = cy
af:
	if s != 0 {
		goto ag
	}
	bj = 0
ah:
	bk = 0
	G = n
	H = d
	I = 0
	J = 161
	K = bj
	L = bk
	N = bk
	goto f
z:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	n = ah
	goto b
Z:
	ch = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[133])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a3 == 0 {
		goto ai
	}
	cj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, k, a2)
	a = m.M
	l = cj
aj:
	if l != 0 {
		goto ak
	}
	a4 = 0
	ak = a4
	al = ab
	am = ac
	an = k
	ao = a4
	goto s
W:
	if 1073741823 < r {
		n = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		n = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		ah = e
		goto z
	}
	n = e
	goto b
X:
	cg = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	k = cg
	goto Y
ai:
	ck = m.Env.PyObject_GetAttr(m, k, a2)
	a = m.M
	l = ck
	goto aj
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cl = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[134])))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cm)+64))
	if a8 == 0 {
		goto al
	}
	cn = m.G1
	co = m.Env.Py_EnterRecursiveCall(m, cn+12782)
	a = m.M
	if co != 0 {
		F = ac
		goto j
	}
	ad = 0
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, l, a7, ad)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a9 != 0 {
		g = a9
		goto B
	}
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp != 0 {
		F = ad
		goto j
	}
	cq = m.G1
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.Env.PyErr_SetString(m, cs, cq+51519)
	a = m.M
	F = ad
	goto j
B:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
am:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	o = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), af)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto m
	}
	ag = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		bg = ag
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf
an:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if o == 0 {
		bo = af
		goto aa
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		n = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	if x == 1073741823 {
		n = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	if x != 0 {
		n = o
		goto b
	}
	ah = o
	goto z
al:
	ae = 0
	ba = m.Env.PyObject_Call(m, l, a7, ae)
	a = m.M
	if ba == ae {
		F = ae
		goto j
	}
	g = ba
	goto B
ae:
	cz = m.Env.PyUnicode_Concat(m, d, ai)
	a = m.M
	s = cz
	goto af
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	ap = n
	O = d
	aq = bi
	goto q
ag:
	bi = m.Env.PyNumber_Add(m, s, n)
	a = m.M
	if bi != 0 {
		goto ao
	}
	bj = s
	goto ah
}
func Fn11710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, r, s, y, t, ao, ap, e, n, aq, ar, as, o int32
	var z, c, at, A, au, B, av, p, aw, ax, ay, C, D, az, f, E int32
	var F, aA, G, aB, u, aC, j, H, I, aD, aE, aF, J, d, aG, K int32
	var aH, L, aI, aJ, g, aK, aL, v, w, N, O, P, Q, k, R, h int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, aM, aN, ad, ae, af int32
	var ag, ah, ai, i, q, aj, ak, al, l int32
	var aO int64
	_, _ = as, ay
	x = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	an = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == x {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+124861, b)
	a = m.M
b:
	al = m.G1
	Fn11546(m, al+9543, 436, al+2541)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
h:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aA = m.G5
	if f != aA {
		goto r
	}
	G = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[139])))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, u, aC)
	a = m.M
	if j == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		d = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	d = j
j:
	aG = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[140])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if L == 0 {
		goto t
	}
	aI = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	g = aI
u:
	if g == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = m.G12
	if aK == aL {
		goto w
	}
	k = d
	R = b + 60
	h = 0
	S = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	T = 0
	U = Fn11533(m, k, R, S, T)
	a = m.M
	if h == T {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if U == 0 {
		goto a
	}
	i = U
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		l = i
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		l = i
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = i
	goto c
y:
	az = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	f = az
	goto h
z:
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
e:
	at = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[137])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if B == 0 {
		goto y
	}
	av = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	f = av
	goto h
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto e
g:
	t = 0
	ao = m.G1
	ap = Fn11665(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ao+9573, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < t {
		goto z
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+124861, b+32)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
a:
	ai = m.G1
	Fn11546(m, ai+9543, 437, ai+2541)
	a = m.M
	i = 0
	goto m
v:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483647), ac)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if ad == 0 {
		goto a
	}
	i = ad
	goto m
s:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto D
	}
	aD = m.G22
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, I, aE)
	a = m.M
	if aF == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	J = Fn11549(m, u)
	a = m.M
	if J == 0 {
		goto a
	}
	d = J
	goto j
t:
	aJ = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	g = aJ
	goto u
w:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	k = v
	R = b + 56
	h = w
	S = 2
	goto x
}
