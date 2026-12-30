//go:build !arm64 && !amd64

package p109

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p108"
	"unsafe"
)

func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, al, bJ, z, am, O, an, P, ao, bK, bL, Q, ap, R, aq int32
	var A, bM, bN, bO, bP, bQ, ar, S, T, as, bR, at, au, U, o, p int32
	var bS, bT, bU, bV, av, bW, s, aw, B, ax, ay, bX, bY, az, aA, C int32
	var bZ, aB, aC, d, V, c, e, f, b0, b1, aD, b2, W, aE, X, aF int32
	var aG, Y, Z, aH, aI, b3, b4, b5, aJ, aK, aL, aM, h, D, aN, aO int32
	var aP, b6, aa, b7, t, aQ, aR, b8, b9, ca, aS, g, cb, cc, ab, ac int32
	var aT, aU, aV, aW, q, aX, j, aY, cd, k, aZ, r, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, E, a9, ba, bb, bc, bd, be, bf, bg, ad, ae int32
	var af, ag, ah, bh, bi, u, v, bj, w, bk, F, bl, bm, bn, bo, bp int32
	var bq, br, bs, ai, bt, bu, bv, ce, aj, G, ak, H, bw, l, n, bx int32
	var by, i, I, bz, bA, J, bB, bC, x, K, cf, cg, ch, L, bD, bE int32
	var N, bF, bG, bH, y int32
	var ci int64
	_, _ = bO, ch
	bI = m.G0
	b = bI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	al = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	ci = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto r
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto s
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 20701
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21592
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, A+102398, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bH = m.G1
	Fn956(m, bH+20682, 398, bH+2608)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 20701
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21592
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, K+102398, b+32)
	a = m.M
	goto b
I:
	x = o + 2
	goto a
J:
	x = o + 3
	goto a
e:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aw = 0
	B = m.Env.PySet_New(m, aw)
	a = m.M
	if B != 0 {
		goto K
	}
	ax = m.G1
	Fn956(m, ax+20682, 410, ax+2608)
	a = m.M
	i = aw
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		y = i
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		y = i
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		y = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = i
	goto d
t:
	ar = (2 - l2) & 3
	if ar == 0 {
		U = l2
		goto L
	}
	S = l2
	T = b + 56 + l2<<2
	as = ar
M:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if bR == 0 {
		x = S
		goto a
	}
	at = S + 1
	au = as + -1
	if au != 0 {
		S = at
		T = T + 4
		as = au
		goto M
	}
	U = at
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = U
	p = b + 56 + U<<2
N:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if bS == 0 {
		x = o
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bT != 0 {
		goto O
	}
	x = o + 1
	goto a
F:
	bP = m.G1
	bQ = Fn1096(m, l3, am, b+64, b+56, l2, z, bP+20701)
	a = m.M
	if bQ < 0 {
		goto b
	}
	goto t
r:
	if l2 != 2 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto e
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bK = m.G1
	bL = Fn1096(m, l3, am, b+64, b+56, l2, z, bK+20701)
	a = m.M
	if bL < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto s
O:
	bU = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bU == 0 {
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bV == 0 {
		goto J
	}
	av = o + 4
	if av != 2 {
		o = av
		p = p + 16
		goto N
	}
	goto e
K:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bX = m.G12
	if ay == bX {
		goto T
	}
	bY = m.G29
	if ay != bY {
		goto U
	}
T:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		aA = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	aA = 0
V:
	aC = 0
	d = s
	V = aA
W:
	c = B
	e = 0
	f = aC
j:
	if V != 0 {
		goto X
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 != b1 {
		goto Y
	}
	if aD <= f {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b2+f<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	if aE < 1073741824 {
		aG = aE
		Y = W
		goto u
	}
	Z = W
v:
	h = Z
	D = f + 1
Z:
	if e == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aa, b7)
	a = m.M
	if t == 0 {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		g = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
	g = t
w:
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cc = m.G28
	if cb == cc {
		goto ab
	}
	q = g
	aX = -2147483647
	j = 0
	aY = b + 68
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	cd = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[4])))
	if k == 0 {
		a7 = q
		a8 = j
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ + 1
ae:
	r = m.Env.PyObject_Vectorcall(m, q, aY, aX, k)
	a = m.M
	if j == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if r != 0 {
		goto af
	}
	a6 = 0
	a7 = a6
	a8 = a6
ad:
	bi = h
	u = a7
	v = 0
	bj = 412
	w = a8
	bk = c
	F = d
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if v == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ai = bk
	bt = bi
	bu = bj
ah:
	bv = m.G1
	Fn956(m, bv+20682, bu, bv+2608)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = ai
	G = bt
	ak = ce
	H = 0
ai:
	if 1073741823 < ak {
		l = G
		n = H
		goto p
	}
	bw = ak + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw
	if bw != 0 {
		l = G
		n = H
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	l = G
	n = H
p:
	if l == 0 {
		i = n
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		i = n
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = n
	goto f
q:
	bh = 0
	bi = ad
	u = bh
	v = ae
	bj = af
	w = bh
	bk = ag
	F = ah
	goto ag
A:
	ad = bd
	ae = 0
	af = be
	ag = bf
	ah = bg
	goto q
U:
	C = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if C == 0 {
		ai = B
		bt = 0
		bu = 411
		goto ah
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	if aB != 0 {
		aC = -1
		d = C
		V = aB
		goto W
	}
	bd = 0
	be = 411
	bf = B
	bg = C
	goto A
aj:
	bd = h
	be = 412
	bf = c
	bg = d
	goto A
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		l = e
		n = c
		goto p
	}
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	aj = c
	G = e
	ak = aM
	H = c
	goto ai
X:
	aH = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aH != 0 {
		h = aH
		D = f
		goto Z
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto g
	}
	b3 = m.G30
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn981(m, aI, b4)
	a = m.M
	if b5 != 0 {
		goto ak
	}
	ad = e
	ae = 0
	af = 411
	ag = c
	ah = d
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
	Z = Y
	goto v
Y:
	if aD <= f {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		Z = X
		goto v
	}
	aG = aF
	Y = X
	goto u
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
C:
	goto aj
aa:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto al
	}
	b8 = m.G17
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aR, b9)
	a = m.M
	if ca == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aS = Fn959(m, aa)
	a = m.M
	if aS == 0 {
		goto C
	}
	g = aS
	goto w
ab:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	q = ab
	aX = 2
	j = ac
	aY = b + 64
	goto ac
af:
	E = Fn1118(m, c, r)
	a = m.M
	if E == 0 {
		ad = h
		ae = r
		af = 412
		ag = c
		ah = d
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		c = E
		e = h
		f = D
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		c = E
		e = h
		f = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = E
	e = h
	f = D
	goto j
}
func Fn1253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, aa, bm, Q, R, ab, S, bn, bo, ac, bp, ad, bq, ae, T int32
	var br, A, bs, bt, bu, B, af, ag, U, ah, bv, ai, bw, aj, n, C int32
	var ak, al, bx, by, h, bz, bA, c, q, am, an, bB, ao, bC, V, bD int32
	var r, ap, D, bE, bF, bG, E, aq, ar, as, at, bH, bI, bJ, bK, bL int32
	var au, av, aw, ax, ay, s, bM, az, bN, aA, bO, d, aB, bP, aC, bQ int32
	var t, u, aD, aE, W, X, aF, aG, i, F, o, G, H, aH, aI, aJ int32
	var aK, aL, aM, f, aN, e, aO, bR, aP, bS, bT, bU, bV, v, w, aQ int32
	var aR, Y, Z, aS, aT, I, g, j, J, bW, p, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, x, K, a4, a5, a6, a7, L, a8, a9, k, l int32
	var ba, bb, bc, bd, be, y, N, bf, bg, O, bh, bi, P, bj, bk, z int32
	var bX int64
	_, _ = bu, bG
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aa = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	bX = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	if l3 == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 55163
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 102944
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, D+102398, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	as = m.G1
	Fn1196(m, as+55145, 22, as+1522)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
s:
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		z = y
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		z = y
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		z = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = y
	goto c
u:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	y = bb
	N = bc
	goto s
a:
	ba = m.G1
	Fn1196(m, ba+55145, k, ba+1522)
	a = m.M
	bb = 0
	bc = l
	goto u
d:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bP&16 == 0 {
		goto H
	}
	f = d
h:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
I:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto J
	}
	x = 0
	K = c
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if x == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	L = 30
	if e == 0 {
		k = L
		l = f
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		k = L
		l = f
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		k = L
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = L
	l = f
	goto a
j:
	bM = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < az {
		d = s
		goto d
	}
	bN = m.G5
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = aA
	if aA != 0 {
		d = s
		goto d
	}
	bO = m.G5
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	d = s
	goto d
x:
	y = 0
	N = n
	goto s
L:
	ay = m.G1
	Fn1196(m, ay+55145, 24, ay+1522)
	a = m.M
	goto x
M:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	ax = m.G1
	Fn1196(m, ax+55145, 24, ax+1522)
	a = m.M
	goto x
N:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto z
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.G5
	bK = m.Env.PyErr_GivenExceptionMatches(m, at, bI)
	a = m.M
	if bK != 0 {
		goto O
	}
	k = 27
	l = bJ
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
P:
	al = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	h = Fn1187(m, by, b+64, 1)
	a = m.M
	if h == 0 {
		goto L
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[7])))
	c = Fn1188(m, h, bA)
	a = m.M
	if c == 0 {
		goto M
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	if q == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto A
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	bB = m.G5
	if n != bB {
		d = n
		goto d
	}
	ao = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[9])))
	V = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[10])))
	bD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bC, V, bD)
	a = m.M
	if r == 0 {
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		s = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	s = r
	goto j
q:
	if l2 != 1 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bv = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ai {
		goto R
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai + 1
R:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	n = aj
	goto k
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
r:
	S = 0
	bn = m.G1
	bo = Fn1247(m, l3, l1+l2<<2, b+64, S, b+56, l2, Q, bn+55163, S)
	a = m.M
	if bo < S {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac != 0 {
		T = ac
		goto S
	}
	bp = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ad {
		goto T
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad + 1
T:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	T = ae
S:
	if l2 != 0 {
		n = T
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if br != 0 {
		n = T
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 55163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, A+102398, b+32)
	a = m.M
	goto e
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	goto r
z:
	bL = m.G5
	au = Fn1198(m, V)
	a = m.M
	if au != 0 {
		s = au
		goto j
	}
	k = 27
	l = bL
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
H:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
V:
	bQ = m.G28
	if aB == bQ {
		goto W
	}
	i = 0
	F = b + 68
	o = d
	G = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	H = Fn1193(m, o, F, G)
	a = m.M
	if i == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if H != 0 {
		goto X
	}
	k = 29
	l = d
	goto a
W:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
Z:
	W = 2
	X = b + 64
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		i = u
		F = X
		o = t
		G = W
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		i = u
		F = X
		o = t
		G = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = u
	F = X
	o = t
	G = W
	goto m
X:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		f = H
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		f = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = H
	goto h
J:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	bR = m.G50
	aP = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aP {
		goto ab
	}
	bS = m.G50
	*(*int32)(unsafe.Add(a, uint32(bS))) = aP + 1
ab:
	bT = m.G50
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = m.G28
	if bU == bV {
		goto ac
	}
	I = b + 68
	g = 0
	j = c
	J = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bW = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[11])))
	if p == 0 {
		x = g
		K = j
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU + 1
ad:
	aV = m.Env.PyObject_Vectorcall(m, j, I, J, p)
	a = m.M
	if g == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if aV != 0 {
		bb = aV
		bc = f
		goto u
	}
	k = 30
	l = f
	goto a
ac:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
ae:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + 1
af:
	Y = 2
	Z = b + 64
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		I = Z
		g = w
		j = v
		J = Y
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		I = Z
		g = w
		j = v
		J = Y
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = Z
	g = w
	j = v
	J = Y
	goto o
}
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bs, b, ad, R, S, ae, T, af, U, bt, bu, ag, bv, ah, bw int32
	var ai, x, bx, V, by, W, aj, X, ak, bz, al, bA, am, y, bB, bC int32
	var bD, l, an, ao, ap, bE, Y, bF, n, aq, ar, bG, bH, bI, as, d int32
	var bJ, bK, z, g, at, au, av, aw, bL, ax, Z, bM, ay, h, az, o int32
	var p, aA, aB, c, aC, aD, aE, aF, aG, aH, aI, bN, bO, A, q, aJ int32
	var aK, aL, aM, bP, aN, aa, bQ, aO, aP, r, i, s, aQ, aR, e, aS int32
	var aT, aU, aV, aW, aX, bR, aY, bS, aZ, bT, bU, t, B, a0, a1, a2 int32
	var a3, a4, a5, a6, C, u, D, E, a7, a8, F, G, H, a9, ba, I int32
	var v, bb, ab, j, k, bc, bd, f, J, be, bf, K, bg, bh, L, bi int32
	var bj, bk, N, bV, bW, bX, O, bl, bm, P, bn, bo, Q, bp, bq, br int32
	var w int32
	var bY, bZ int64
	_, _ = bD, bX
	ac = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ad = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	if l3 == ac {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto h
	}
	if R == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 21158
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+102398, b)
	a = m.M
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	br = m.G1
	Fn1196(m, br+21140, 36, br+1522)
	a = m.M
	w = 0
b:
	m.G0 = b + 96
	return w
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bl {
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bm
	if bm != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 21158
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 21592
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, N+102398, b+32)
	a = m.M
	goto h
c:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	Y = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[14])))
	bF = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bE, Y, bF)
	a = m.M
	if n == 0 {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		d = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	d = n
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G28
	if bJ != bK {
		goto H
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
I:
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = au + 1
J:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bL = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if ax == 0 {
		goto K
	}
	h = ax
	az = b + 64
	o = z
	p = g
	aA = 2
L:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
M:
	c = m.Env.PyObject_Vectorcall(m, o, az, aA, h)
	a = m.M
	if p == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if c == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
N:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = m.G28
	if bN != bO {
		goto O
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ + 1
P:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bP = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[11])))
	if aN == 0 {
		goto R
	}
	aP = b + 64
	r = q
	i = aN
	s = A
	aQ = 1
S:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
T:
	e = m.Env.PyObject_Vectorcall(m, s, aP, aQ, i)
	a = m.M
	if r == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if e == 0 {
		goto d
	}
	bR = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[16])))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aZ == 0 {
		goto U
	}
	bT = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, e, aY)
	a = m.M
	t = bT
V:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == 0 {
		goto W
	}
	if 1073741823 < B {
		j = t
		k = c
		goto e
	}
	a0 = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		j = t
		k = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = t
	k = c
e:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		f = j
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		f = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = j
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto o
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		w = f
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		w = f
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		w = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	w = f
	goto b
r:
	if l2 != 2 {
		goto F
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	bz = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < al {
		goto Z
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = al + 1
Z:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	l = am
	goto c
s:
	U = 0
	bt = m.G1
	bu = Fn1247(m, l3, l1+l2<<2, b+64, U, b+80, l2, R, bt+21158, U)
	a = m.M
	if bu < U {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag != 0 {
		x = ag
		goto aa
	}
	bv = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ah {
		goto ab
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ah + 1
ab:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	x = ai
aa:
	if 1 < uint32(l2) {
		l = x
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bx == 0 {
		bk = l2
		goto u
	}
	V = l2 + 1
	if V == 2 {
		l = x
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+80+V<<2)))
	if by == 0 {
		bk = V
		goto u
	}
	l = x
	goto c
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	goto s
E:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	goto t
g:
	bb = m.G1
	Fn1196(m, bb+21140, I, bb+1522)
	a = m.M
	ab = 0
	if v == ab {
		f = ab
		goto f
	}
	j = ab
	k = v
	goto e
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		I = F
		v = G
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		I = F
		v = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = F
	v = G
	goto g
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if E == 0 {
		I = C
		v = D
		goto g
	}
	F = C
	G = D
	H = E
	goto C
q:
	C = 37
	u = z
	D = 0
	E = 0
	goto p
l:
	a6 = m.G1
	Fn1196(m, a6+21140, 37, a6+1522)
	a = m.M
	f = 0
	goto f
G:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ae
	}
	bG = m.G17
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, ar, bH)
	a = m.M
	if bI == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	as = Fn1198(m, Y)
	a = m.M
	if as == 0 {
		goto l
	}
	d = as
	goto v
af:
	F = 38
	G = c
	H = c
	goto C
ag:
	a5 = 0
	C = 37
	u = d
	D = a5
	E = a5
	goto p
R:
	C = 38
	u = q
	D = c
	E = A
	goto p
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto q
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bM = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[15])))
	if ay == Z {
		goto ag
	}
	h = ay
	az = b + 68
	o = d
	p = Z
	aA = -2147483647
	goto L
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	bQ = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[11])))
	if aO == aa {
		goto af
	}
	aP = b + 68
	r = aa
	i = aO
	s = c
	aQ = -2147483648
	goto S
d:
	a2 = m.G1
	Fn1196(m, a2+21140, 38, a2+1522)
	a = m.M
	j = 0
	k = c
	goto e
U:
	bU = m.Env.PyObject_GetAttr(m, e, aY)
	a = m.M
	t = bU
	goto V
W:
	if 1073741823 < B {
		goto d
	}
	a1 = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bp, d, bq, i, n, W, br, bs, bt, X, bu, bv, Y, Z, B, bw int32
	var aa, b, G, ab, k, bx, by, ac, bz, H, ad, I, ae, J, af, K int32
	var ag, ah, bA, bB, bC, ai, aj, ak, al, am, c, an, ao, bD, bE, ap int32
	var aq, C, ar, bF, as, L, at, au, t, bG, bH, bI, bJ, N, av, aw int32
	var bK, bL, bM, D, ax, O, ay, az, P, aA, u, v, aB, aC, e, aD int32
	var aE, bN, Q, j, w, aF, bO, bP, aG, aH, aI, aJ, aK, x, y, E int32
	var aL, aM, F, aN, aO, bQ, R, aP, bR, bS, bT, aQ, aR, S, bU, T int32
	var bV, aS, z, bW, o, aT, aU, aV, bX, aW, aX, aY, aZ, bY, a0, bZ int32
	var a1, b0, a2, b1, b2, b3, b4, b5, b6, b7, a3, a4, a5, a6, a7, b8 int32
	var a8, a9, b9, ca, cb, U, ba, bb, f, g, h, bc, p, A, q, r int32
	var s, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, V, cc, bn, l, bo int32
	_, _, _, _, _, _ = bt, bJ, bM, bT, b7, cb
	bp = m.G0
	d = bp - 96
	m.G0 = d
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bq != 0 {
		bo = 0
		goto B
	}
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != 0 {
		goto C
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 95682
	br = m.G43
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, W+7274, d)
	a = m.M
b:
	V = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cc == V {
		l = V
		goto c
	}
	bn = m.G1
	Fn1532(m)
	a = m.M
	Fn1309(m, bn+26275, 623, bn+1774)
	a = m.M
	l = V
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1328(m, l0)
	a = m.M
	bo = l
B:
	m.G0 = d + 96
	return bo
C:
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bu = m.G12
	if X == bu {
		goto D
	}
	bv = m.G29
	if X != bv {
		goto E
	}
D:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		Z = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	Z = 0
F:
	b = n
	G = Z
	ab = 0
G:
	k = ab
H:
	if G != 0 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bx != by {
		goto J
	}
	if ac <= k {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bz+k<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad < 1073741824 {
		J = H
		af = ad
		goto l
	}
	K = H
m:
	c = K
	an = k + 1
K:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G29
	if ao == bD {
		goto L
	}
	bE = m.G12
	if ao != bE {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap != 2 {
		t = ap
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		as = aq
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = bF
N:
	L = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if at <= 1073741823 {
		az = C
		P = L
		aA = at
		goto o
	}
	u = C
	v = L
p:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		x = u
		y = v
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aI = c
		aJ = u
		aK = v
		goto q
	}
	x = u
	y = v
e:
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	if E == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	if F == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if R != 0 {
		goto O
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP + 4090
	bR = m.G18
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aP+55644, d+16)
	a = m.M
	aQ = 0
	f = aQ
	g = b
	h = aQ
a:
	bc = 0
	p = f
	A = g
	q = h
	r = bc
	s = bc
r:
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto s
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if p == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if q == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if s == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
t:
	bb = 0
	f = bb
	g = ba
	h = bb
	goto a
E:
	B = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if B == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	if aa == 0 {
		ba = B
		goto t
	}
	b = B
	G = aa
	ab = -1
	goto G
k:
	f = U
	g = b
	h = 0
	goto a
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	a7 = 0
	b8 = Fn1319(m)
	a = m.M
	if b8 != 0 {
		f = a7
		g = b
		h = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a4
	a8 = m.G1
	if j != 0 {
		goto P
	}
	a9 = 21592
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a8 + a9
	b9 = m.G35
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, a8+44210, d+80)
	a = m.M
	f = a7
	g = b
	h = j
	goto a
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b3
	b4 = m.G1
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, b4+60018, d+32)
	a = m.M
	a3 = 0
	f = a3
	g = b
	h = a3
	goto a
R:
	bY = m.G23
	a0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < a0 {
		goto S
	}
	bZ = m.G23
	*(*int32)(unsafe.Add(a, uint32(bZ))) = a0 + 1
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	b0 = m.G23
	if 1073741823 < a1 {
		l = b0
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	b1 = m.G23
	if a2 != 0 {
		l = b1
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b2 = m.G23
	l = b2
	goto c
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
x:
	ak = m.G24
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		l = ak
		goto c
	}
	am = m.G24
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	l = am
	goto c
I:
	ag = m.T0[G].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ag != 0 {
		c = ag
		an = k
		goto K
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto d
	}
	bA = m.G30
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = Fn1339(m, ah, bB)
	a = m.M
	if bC == 0 {
		ba = b
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
	K = J
	goto m
J:
	if ac <= k {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16+k<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		K = I
		goto m
	}
	J = I
	af = ae
	goto l
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	x = aJ
	y = aK
	goto e
M:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		U = c
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bN)+112))
	j = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto T
	}
	a4 = 0
	goto u
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
	u = az
	v = P
	goto p
U:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
V:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= ay {
		u = D
		v = O
		goto p
	}
	az = D
	P = O
	aA = ay
	goto o
n:
	if t < 3 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 2
	bG = m.G1
	bH = m.G35
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, bG+102482, d+48)
	a = m.M
	f = c
	g = b
	h = 0
	goto a
L:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au == 2 {
		goto U
	}
	t = au
	goto n
W:
	N = 0
	if t < N {
		f = c
		g = b
		h = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = t
	av = m.G1
	if t == 1 {
		goto X
	}
	aw = 21592
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = av + aw
	bK = m.G35
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, av+44210, d+64)
	a = m.M
	f = c
	g = b
	h = N
	goto a
X:
	aw = 102944
	goto Y
T:
	w = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if w == 0 {
		a4 = 1
		goto u
	}
	aF = 0
	bO = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bP = Fn1582(m, bO)
	a = m.M
	if bP < aF {
		p = aF
		A = b
		q = j
		r = w
		s = e
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		x = j
		y = w
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		x = j
		y = w
		goto e
	}
	aI = e
	aJ = j
	aK = w
	goto q
O:
	aR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	if S == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bU == 0 {
		goto w
	}
	T = 0
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = m.G5
	z = m.Env.PySlice_New(m, bV, aS, aS)
	a = m.M
	if z == T {
		U = T
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, R, z)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if o == 0 {
		U = T
		goto k
	}
	aV = 0
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aW = m.Env.PySequence_Contains(m, o, bX)
	a = m.M
	if !(aV <= aW) {
		aX = 0
		p = o
		A = b
		q = aX
		r = aX
		s = aV
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aW != 1 {
		k = an
		goto H
	}
	goto R
P:
	a9 = 102944
	goto Q
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bB, b, bC, V, W, as, bD, bE, p, I, bF, bG, bH, J, at int32
	var c, au, av, bI, bJ, bK, aw, K, bL, bM, bN, ax, ay, w, bO, X int32
	var q, bP, az, Y, aA, Z, aB, bQ, aa, h, i, x, bR, aC, bS, aD int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, y, b6, b7 int32
	var b8, z, r, aE, L, aF, aG, aH, aI, aJ, aK, aL, aM, ab, aN, b9 int32
	var d, ca, s, cb, f, cc, cd, ce, A, ac, ad, aO, aP, ae, af, aQ int32
	var ag, cf, ah, aR, cg, aS, ai, aT, aj, ak, aU, aV, al, aW, ch, e int32
	var N, ci, cj, aX, O, ck, am, cl, B, aY, aZ, cm, cn, co, a0, j int32
	var cp, a1, cq, a2, cr, cs, k, C, a3, a4, ct, cu, D, E, a5, a6 int32
	var an, ao, a7, a8, o, P, t, Q, a9, F, ba, bb, bc, bd, G, be int32
	var bf, bg, g, u, bh, R, bi, bj, bk, bl, bm, bn, S, bo, bp, T int32
	var bq, br, U, bs, bt, bu, bv, bw, ap, bx, l, n, by, bz, bA, H int32
	var cv int64
	var cw, cx, cy, cz, cA, v, aq float64
	_, _ = bH, bN
	ar = 0
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	bC = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	if l3 == ar {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto c
	}
	if V == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 27416
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 102944
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, K+102398, b)
	a = m.M
c:
	bA = m.G1
	Fn2173(m, bA+27393, 153, bA+1168)
	a = m.M
	H = 0
g:
	m.G0 = b + 80
	return H
b:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		H = n
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		H = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	H = n
	goto g
G:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(w)+92))
	X = bO
H:
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	if q == 0 {
		goto I
	}
	bP = m.G5
	if q != bP {
		goto J
	}
I:
	az = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if az != 0 {
		X = az
		goto H
	}
	Y = 0
	aa = Y
	h = Y
	i = Y
K:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G22
	if x != bR {
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		r = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	r = c
i:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aa
	if L == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i == 0 {
		l = c
		n = r
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		l = c
		n = r
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		l = c
		n = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = c
	n = r
	goto b
M:
	if p == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
l:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = m.G22
	if av == bI {
		goto N
	}
	bJ = m.G22
	bK = m.Env.PyType_IsSubtype(m, av, bJ)
	a = m.M
	if bK == 0 {
		goto G
	}
N:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = c
		n = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	l = c
	n = c
	goto b
w:
	if l2 != 1 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = at + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	c = J
	goto l
x:
	bD = m.G1
	bE = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, V, bD+27416)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bE < 0 {
		goto M
	}
	if l2 != 0 {
		c = p
		goto l
	}
	if p != 0 {
		c = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 27416
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 102944
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, I+102398, b+32)
	a = m.M
	goto c
E:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto x
J:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
R:
	bQ = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	aa = q
	h = Z
	i = bQ
	goto K
d:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	aN = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if aN == ab {
		d = ab
		goto S
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	d = b9
S:
	ca = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = m.G35
	if d == s {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(cb)))
	if d == f {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if -1 < cd {
		goto y
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if ce&64 == 0 {
		goto y
	}
	if s == 0 {
		goto T
	}
	A = 1
	if d == s {
		e = A
		goto a
	}
	if d == f {
		e = A
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ac != 0 {
		goto U
	}
	ad = d
V:
	if ad == 0 {
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if aO != s {
		ad = aO
		goto V
	}
	e = A
a:
	N = e
m:
	aX = N
X:
	if aX != 0 {
		goto h
	}
	g = 0
	u = 158
e:
	bh = *(*int32)(unsafe.Add(a, uint32(w)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aa
	if R == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto t
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bw = m.G1
	Fn2173(m, bw+27393, u, bw+1168)
	a = m.M
	ap = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bx == ap {
		H = ap
		goto g
	}
	l = bx
	n = ap
	goto b
Y:
	if z == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
L:
	bS = m.G25
	if x != bS {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aD) {
		goto aa
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = base.F64_convert_i32_s(bT * (1 - aD&3))
z:
	b5 = m.Env.PyFloat_FromDouble(m, aq)
	a = m.M
	y = b5
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if y == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b7 = m.G22
	if b6 == b7 {
		r = y
		goto i
	}
	b8 = Fn2322(m, b+76)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b8 < 0 {
		goto Y
	}
	r = z
	goto i
f:
	if base.F64_ne(v, float64(-1)) != 0 {
		aq = v
		goto z
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 != 0 {
		goto d
	}
	aq = float64(-1)
	goto z
aa:
	cA = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	v = cA
	goto f
Z:
	bU = m.G11
	if x != bU {
		goto ac
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bV&64 == 0 {
		goto ad
	}
	bW = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+56)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cw = Fn2320(m, c, bW, bX)
	a = m.M
	v = cw
	goto f
ac:
	bY = m.G10
	if x != bY {
		goto ae
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cy = Fn2320(m, c, c+16, bZ)
	a = m.M
	v = cy
	goto f
ad:
	cx = Fn2321(m, c)
	a = m.M
	v = cx
	goto f
ae:
	b0 = m.G26
	if x == b0 {
		b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		cz = Fn2320(m, c, b1, b2)
		a = m.M
		v = cz
		goto f
	}
	b3 = m.Env.PyNumber_Float(m, c)
	a = m.M
	y = b3
	goto ab
h:
	O = m.G1
	Fn2173(m, O+27393, 158, O+1168)
	a = m.M
	Fn2310(m, w, b+76, b+72, b+68)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18])))
	am = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[19])))
	cl = *(*int32)(unsafe.Add(a, uint32(am)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ck, am, cl)
	a = m.M
	if B == 0 {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		j = B
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aY + 1
	j = B
A:
	cp = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[20])))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a2 == 0 {
		goto ag
	}
	cr = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, j, a1)
	a = m.M
	k = cr
ah:
	C = 160
	if k == 0 {
		g = j
		u = C
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = m.G28
	if ct == cu {
		goto ai
	}
	o = 0
	P = b + 60
	t = k
	Q = -2147483648
u:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	F = Fn2169(m, t, P, Q)
	a = m.M
	if o == a9 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto v
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	G = 0
	if F == G {
		g = G
		u = C
		goto e
	}
	be = 0
	Fn2210(m, F, be, be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		g = G
		u = C
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		g = G
		u = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	g = G
	u = C
	goto e
y:
	ci = m.Env.PyErr_GivenExceptionMatches(m, d, s)
	a = m.M
	if ci != 0 {
		goto h
	}
	cj = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	aX = cj
	goto X
T:
	aS = 1
	if d == f {
		e = aS
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ai == 0 {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if 1 <= aT {
		goto ak
	}
	N = 0
	goto m
W:
	cf = m.G20
	if s == cf {
		e = A
		goto a
	}
	ah = d
al:
	if ah == 0 {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if aR != f {
		ah = aR
		goto al
	}
	e = A
	goto a
U:
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if !(1 <= aP) {
		N = 0
		goto m
	}
	ae = ac + 16
	af = aP + -1
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = base.B2i32(aQ == s) | base.B2i32(aQ == f)
	if ag != 0 {
		e = ag
		goto a
	}
	if af != 0 {
		ae = ae + 4
		af = af + -1
		goto an
	}
	e = ag
	goto a
am:
	cg = m.G20
	N = base.B2i32(f == cg)
	goto m
aj:
	al = d
ao:
	if al == 0 {
		goto ap
	}
	aW = *(*int32)(unsafe.Add(a, uint32(al)+128))
	if aW != f {
		al = aW
		goto ao
	}
	e = aS
	goto a
ak:
	aj = ai + 16
	ak = aT + -1
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	aV = base.B2i32(aU == f)
	if aU == f {
		e = aV
		goto a
	}
	if ak != 0 {
		aj = aj + 4
		ak = ak + -1
		goto aq
	}
	e = aV
	goto a
ap:
	ch = m.G20
	e = base.B2i32(f == ch)
	goto a
D:
	g = 0
	u = 160
	goto e
af:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ar
	}
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aZ, cn)
	a = m.M
	if co == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	a0 = Fn2176(m, am)
	a = m.M
	if a0 == 0 {
		goto D
	}
	j = a0
	goto A
ag:
	cs = m.Env.PyObject_GetAttr(m, j, a1)
	a = m.M
	k = cs
	goto ah
ai:
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6 + 1
at:
	an = 1
	ao = b + 56
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		o = E
		P = ao
		t = D
		Q = an
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		o = E
		P = ao
		t = D
		Q = an
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = E
	P = ao
	t = D
	Q = an
	goto u
}
func Fn2928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, h, bj, l, I, J, aa, K, ab, L, bk, bl, ac, bm, ad int32
	var bn, ae, n, af, bo, ag, bp, ah, o, ai, bq, aj, br, ak, p, al int32
	var bs, am, bt, an, q, ao, bu, ap, bv, aq, r, ar, bw, as, bx, at int32
	var s, au, by, av, bz, aw, t, ax, bA, ay, bB, az, u, bC, N, bD int32
	var O, aA, P, aB, bE, i, bF, aC, aD, bG, aE, bH, bI, aF, Q, bJ int32
	var bK, aG, v, bL, bM, bN, bO, bP, R, bQ, bR, aH, bS, bT, S, bU int32
	var bV, aI, bW, bX, T, bY, bZ, aJ, b0, b1, U, b2, b3, d, w, x int32
	var y, z, A, B, C, D, aK, b4, b5, b6, V, b7, j, aL, aM, b8 int32
	var b9, ca, aN, e, cb, cc, W, X, aO, aP, aQ, aR, c, f, aS, aT int32
	var aU, cd, g, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, Y, E, a9, ba, bb, bc, F, ce, cf, cg, G, Z, H, bd, be int32
	var bf, bg, bh int32
	var k, ch, ci, cj, ck, cl int64
	_, _ = bN, cg
	bi = m.G0
	b = bi - 160
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	h = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	ch = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	if l3 == 0 {
		goto h
	}
	l = 0
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < l {
		G = l
		goto c
	}
	if I == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 70123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, v+102398, b)
	a = m.M
	G = 0
c:
	Z = G
t:
	H = *(*int32)(unsafe.Add(a, uint32(b+64+Z)))
	if H == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
d:
	bf = Z + 4
	if bf != 40 {
		Z = bf
		goto t
	}
	bg = m.G1
	Fn2729(m, bg+70097, 3226, bg+2572)
	a = m.M
	bh = 0
u:
	m.G0 = b + 160
	return bh
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 70123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21592
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, F+102398, b+32)
	a = m.M
	G = l
	goto c
b:
	aK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[28])))
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b6, V, b7)
	a = m.M
	if j == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		e = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
	e = j
l:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cc = m.G28
	if cb == cc {
		goto w
	}
	c = 0
	f = e
	aS = b + 112 | 4
	aT = -2147483648
x:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	aU = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	g = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	if g == 0 {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aV + 1
z:
	aW = m.Env.PyObject_Vectorcall(m, f, aS, aT, g)
	a = m.M
	if c == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if aW == 0 {
		goto a
	}
	a8 = aW
A:
	Y = 0
B:
	E = *(*int32)(unsafe.Add(a, uint32(b+64+Y)))
	if E == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	bb = Y + 4
	if bb != 40 {
		Y = bb
		goto B
	}
	bh = a8
	goto u
o:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	if 1073741823 < R {
		goto C
	}
	bR = m.G5
	aH = R + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = aH
	S = aH
D:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	if 1073741823 < S {
		goto E
	}
	bV = m.G5
	aI = S + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = aI
	T = aI
F:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	if 1073741823 < T {
		goto G
	}
	bZ = m.G5
	aJ = T + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aJ
	U = aJ
H:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	if 1073741823 < U {
		goto I
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = U + 1
I:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	w = d
	x = d
	y = d
	z = d
	A = d
	B = d
	C = d
	D = d
	goto b
p:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	R = bP
	goto o
h:
	if l2 != 2 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aB {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	bE = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(bE)))
	if i < 1073741824 {
		goto L
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
M:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	bG = *(*int32)(unsafe.Add(a, uint32(aD)))
	Q = bG
N:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	if 1073741823 < Q {
		goto p
	}
	bK = m.G5
	aG = Q + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = aG
	R = aG
	goto o
i:
	L = 0
	bk = m.G1
	bl = Fn2834(m, l3, l1+l2<<2, b+112, L, b+64, l2, I, bk+70123, L)
	a = m.M
	if bl < L {
		G = l
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		n = ac
		goto O
	}
	bm = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ad {
		goto P
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = ad + 1
P:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	n = ae
O:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af != 0 {
		o = af
		goto Q
	}
	bo = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ag {
		goto R
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ag + 1
R:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	o = ah
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai != 0 {
		p = ai
		goto S
	}
	bq = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aj {
		goto T
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = aj + 1
T:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	p = ak
S:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al != 0 {
		q = al
		goto U
	}
	bs = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < am {
		goto V
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = am + 1
V:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	q = an
U:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		r = ao
		goto W
	}
	bu = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ap {
		goto X
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ap + 1
X:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	r = aq
W:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ar != 0 {
		s = ar
		goto Y
	}
	bw = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < as {
		goto Z
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = as + 1
Z:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	s = at
Y:
	au = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if au != 0 {
		t = au
		goto aa
	}
	by = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < av {
		goto ab
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = av + 1
ab:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	t = aw
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax != 0 {
		u = ax
		goto ac
	}
	bA = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ay {
		goto ad
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ay + 1
ad:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	u = az
ac:
	if 1 < uint32(l2) {
		w = n
		x = u
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bC == 0 {
		bc = l2
		goto k
	}
	N = l2 + 1
	if N == 2 {
		w = n
		x = u
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+64+N<<2)))
	if bD == 0 {
		bc = N
		goto k
	}
	w = n
	x = u
	y = o
	z = p
	A = q
	B = r
	C = s
	D = t
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	goto i
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	goto j
ag:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	if i < 1073741822 {
		goto ah
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	goto p
L:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if i != 1073741823 {
		goto ag
	}
	goto M
ah:
	bI = m.G5
	aF = i + 3
	*(*int32)(unsafe.Add(a, uint32(bI))) = aF
	Q = aF
	goto N
C:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	S = bT
	goto D
E:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	T = bX
	goto F
G:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	U = b1
	goto H
a:
	a7 = m.G1
	Fn2729(m, a7+70097, 3294, a7+2572)
	a = m.M
	a8 = 0
	goto A
v:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ai
	}
	b8 = m.G17
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aM, b9)
	a = m.M
	if ca == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aN = Fn2745(m, V)
	a = m.M
	if aN == 0 {
		goto a
	}
	e = aN
	goto l
w:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aO + 1
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	c = X
	f = W
	aS = b + 112
	aT = 1
	goto x
y:
	if c == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bv, b, B, P, ac, bw, bx, ad, Q, R, ae, af, S, T, ag int32
	var by, ah, ai, aj, bz, bA, U, ak, V, al, am, W, an, C, bB, bC int32
	var bD, bE, bF, D, ao, ap, aq, bG, ar, e, bH, as, bI, bJ, f, at int32
	var bK, bL, au, av, aw, ax, ay, E, bM, az, bN, F, X, G, H, aA int32
	var I, u, c, n, g, bO, bP, aB, bQ, Y, aC, Z, aD, aa, aE, ab int32
	var aF, aG, bR, bS, bT, aH, aI, aJ, d, aK, aL, bU, aM, bV, aN, bW int32
	var bX, o, bY, bZ, aO, aP, aQ, b0, aR, b1, aS, b2, b3, p, b4, b5 int32
	var aT, aU, aV, b6, aW, b7, aX, b8, b9, k, ca, aY, cb, aZ, cc, cd int32
	var a0, a1, a2, ce, a3, cf, a4, cg, ch, q, ci, cj, a5, a6, a7, ck int32
	var a8, cl, a9, cm, cn, l, co, ba, cp, bb, cq, cr, bc, bd, be, bf int32
	var bg, bh, bi, r, bj, bk, bl, v, w, J, x, K, L, bm, bn, h int32
	var i, j, bo, bp, y, z, bq, s, t, br, bs, N, bt, bu, A int32
	_ = bD
	O = 0
	bv = m.G0
	b = bv - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	if l3 == O {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto n
	}
	if l2 != 1 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+87)))
	if bx&4 == 0 {
		goto C
	}
	ad = l1 + l2<<2
	Q = 0
D:
	R = Q << 2
	ae = *(*int32)(unsafe.Add(a, uint32(l3+16+R)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if af == 0 {
		goto E
	}
	S = b + 24
	T = b + 24
	ag = af
F:
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	if by == ae {
		goto G
	}
	ah = 4
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if ai != 0 {
		S = S + ah
		T = T + ah
		ag = ai
		goto F
	}
E:
	aj = b + 20
	bz = m.G1
	bA = Fn3787(m, ae, aj, aj, b+28, bz+79662)
	a = m.M
	switch bA + 1 {
	case 0:
		goto e
	default:
	case 2:
		goto H
	}
p:
	am = Q + 1
	if am != B {
		Q = am
		goto D
	}
q:
	bG = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[31])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if as == 0 {
		goto I
	}
	bI = m.T0[as].(func(*base.Module, int32, int32) int32)(m, e, ar)
	a = m.M
	f = bI
J:
	if f != 0 {
		goto K
	}
	y = 234
	z = 0
f:
	bq = m.G1
	Fn3701(m, bq+79614, y, bq+2189)
	a = m.M
	s = z
	t = 0
r:
	if s == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == 0 {
		A = t
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		A = t
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		A = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = t
g:
	m.G0 = b + 32
	return A
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	aq = m.G1
	Fn3701(m, aq+79614, 225, aq+2189)
	a = m.M
	A = 0
	goto g
C:
	bE = m.G1
	bF = Fn3788(m, l3, b+20, b+24, 0, B, bE+79662, 1)
	a = m.M
	if -1 < bF {
		goto q
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 79662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 102944
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, C+102398, b)
	a = m.M
	goto e
n:
	if l2 != 1 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	goto q
H:
	V = *(*int32)(unsafe.Add(a, uint32(ad+R)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	goto p
G:
	U = *(*int32)(unsafe.Add(a, uint32(ad+R)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	goto p
I:
	bJ = m.Env.PyObject_GetAttr(m, e, ar)
	a = m.M
	f = bJ
	goto J
K:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bK = m.G12
	if at == bK {
		goto O
	}
	bL = m.G29
	if at != bL {
		goto P
	}
O:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au <= 1073741823 {
		goto Q
	}
	I = 0
	u = 0
	c = f
k:
	n = I
	g = 0
R:
	if u != 0 {
		goto S
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bO != bP {
		goto T
	}
	if aB <= n {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(bQ+n<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aC < 1073741824 {
		aa = Y
		aE = aC
		goto s
	}
	ab = Y
t:
	aJ = n + 1
	d = ab
U:
	if g == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bU = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[32])))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aN == 0 {
		goto V
	}
	bW = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, d, aM)
	a = m.M
	o = bW
W:
	if o != 0 {
		goto X
	}
	h = 235
	i = c
	j = d
a:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		y = h
		z = j
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		y = h
		z = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = h
	z = j
	goto f
m:
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if K == 0 {
		y = J
		z = L
		goto f
	}
	h = J
	i = K
	j = L
	goto a
v:
	if 1073741823 < X {
		I = F
		u = G
		c = H
		goto k
	}
	aA = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		I = F
		u = G
		c = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = F
	u = G
	c = H
	goto k
P:
	ax = 0
	ay = 234
	E = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if E != 0 {
		goto Y
	}
	J = ay
	x = f
	K = 0
	L = ax
	goto m
Q:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	aw = 0
	F = aw
	X = av
	G = aw
	H = f
	goto v
Y:
	bM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bM)+112))
	if az == 0 {
		J = ay
		x = f
		K = E
		L = ax
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	F = -1
	X = bN
	G = az
	H = E
	goto v
c:
	J = v
	x = w
	K = c
	L = d
	goto m
d:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		s = r
		t = bj
		goto r
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	s = r
	t = bl
	goto r
w:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = bi
	goto d
b:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg <= 1073741823 {
		goto Z
	}
	r = d
	goto d
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto b
aa:
	ck = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[33])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if a9 == 0 {
		goto ab
	}
	cm = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, e, a8)
	a = m.M
	l = cm
ac:
	if l != 0 {
		goto ad
	}
	h = 242
	i = c
	j = d
	goto a
h:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		r = g
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI == 0 {
		bi = g
		goto w
	}
	r = g
	goto d
S:
	aF = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aF != 0 {
		aJ = n
		d = aF
		goto U
	}
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto h
	}
	bR = m.G30
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn3723(m, aG, bS)
	a = m.M
	if bT != 0 {
		goto ae
	}
	h = 234
	i = c
	j = g
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aE + 1
	ab = aa
	goto t
T:
	if aB <= n {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		ab = Z
		goto t
	}
	aa = Z
	aE = aD
	goto s
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
V:
	bX = m.Env.PyObject_GetAttr(m, d, aM)
	a = m.M
	o = bX
	goto W
X:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[34])))
	aO = m.Env.PySequence_Contains(m, o, bZ)
	a = m.M
	if !(0 <= aO) {
		v = 235
		w = o
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if aO == 1 {
		goto b
	}
	b0 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[32])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aS == 0 {
		goto af
	}
	b2 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, aR)
	a = m.M
	p = b2
ag:
	if p != 0 {
		goto ah
	}
	h = 238
	i = c
	j = d
	goto a
af:
	b3 = m.Env.PyObject_GetAttr(m, d, aR)
	a = m.M
	p = b3
	goto ag
ah:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[35])))
	aT = m.Env.PySequence_Contains(m, p, b5)
	a = m.M
	if !(0 <= aT) {
		v = 238
		w = p
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if aT != 1 {
		goto ai
	}
	b6 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[36])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aX == 0 {
		goto aj
	}
	b8 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, e, aW)
	a = m.M
	k = b8
ak:
	if k != 0 {
		goto al
	}
	h = 239
	i = c
	j = d
	goto a
ai:
	ce = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[32])))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a4 == 0 {
		goto am
	}
	cg = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, d, a3)
	a = m.M
	q = cg
an:
	if q != 0 {
		goto ao
	}
	h = 241
	i = c
	j = d
	goto a
aj:
	b9 = m.Env.PyObject_GetAttr(m, e, aW)
	a = m.M
	k = b9
	goto ak
al:
	ca = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[34])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if aZ == 0 {
		goto ap
	}
	cc = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, e, aY, k)
	a = m.M
	a0 = cc
aq:
	if 0 <= a0 {
		goto ar
	}
	v = 239
	w = k
	goto c
ap:
	cd = m.Env.PyObject_SetAttr(m, e, aY, k)
	a = m.M
	a0 = cd
	goto aq
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 == 0 {
		bf = k
		goto x
	}
	goto b
am:
	ch = m.Env.PyObject_GetAttr(m, d, a3)
	a = m.M
	q = ch
	goto an
ao:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[37])))
	a5 = m.Env.PySequence_Contains(m, q, cj)
	a = m.M
	if !(0 <= a5) {
		v = 241
		w = q
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if a5 != 1 {
		n = aJ
		g = d
		goto R
	}
	goto aa
ab:
	cn = m.Env.PyObject_GetAttr(m, e, a8)
	a = m.M
	l = cn
	goto ac
ad:
	co = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[34])))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if bb == 0 {
		goto as
	}
	cq = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, e, ba, l)
	a = m.M
	bc = cq
at:
	if 0 <= bc {
		goto au
	}
	v = 242
	w = l
	goto c
as:
	cr = m.Env.PyObject_SetAttr(m, e, ba, l)
	a = m.M
	bc = cr
	goto at
au:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto b
	}
	bf = l
	goto x
Z:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		r = d
		goto d
	}
	bi = d
	goto w
}
func Fn4195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, ad, bf, A, ae, Q, af, R, ag, bg, bh, S, ah, T, ai int32
	var B, bi, bj, bk, bl, bm, aj, U, V, ak, bn, al, am, W, q, r int32
	var bo, bp, bq, br, an, C, i, ao, ap, bs, bt, c, aq, ar, as, bu int32
	var D, bv, bw, bx, by, s, at, au, av, t, bz, X, j, bA, aw, Y int32
	var ax, Z, ay, bB, E, k, l, az, aA, aB, aC, bC, bD, bE, bF, n int32
	var aa, bG, bH, bI, aD, F, aE, aF, aG, aH, aI, aJ, ab, u, aK, bJ int32
	var bK, aL, h, aM, aN, aO, bL, bM, aP, bN, bO, bP, bQ, v, bR, bS int32
	var x, aQ, aR, bT, aS, aT, d, G, H, aU, aV, e, f, I, aW, aX int32
	var w, g, J, aY, aZ, a0, a1, a2, ac, o, a3, a4, p, K, a5, a6 int32
	var L, a7, a8, y, N, bU, bV, bW, O, a9, ba, P, bb, bc, bd, z int32
	var bX int64
	_, _, _ = bk, bQ, bW
	be = m.G0
	b = be - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ad = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bX = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	if l3 == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto q
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto r
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 3158
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 21592
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, B+102398, b+16)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bd = m.G1
	Fn4131(m, bd+3135, 184, bd+1148)
	a = m.M
	z = 0
g:
	m.G0 = b + 112
	return z
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 3158
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 21592
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, N+102398, b+48)
	a = m.M
	goto e
D:
	y = q + 2
	goto b
E:
	y = q + 3
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
F:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bt, b+72, int32(-2147483647), ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	if c != 0 {
		goto G
	}
	w = 190
	g = as
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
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
	a2 = m.G1
	Fn4131(m, a2+3135, w, a2+1148)
	a = m.M
	ac = 0
	if c == ac {
		p = ac
		goto m
	}
	o = ac
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		p = o
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		p = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		z = p
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		z = p
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		z = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	z = p
	goto g
t:
	aj = (2 - l2) & 3
	if aj == 0 {
		W = l2
		goto H
	}
	U = l2
	V = b + 88 + l2<<2
	ak = aj
I:
	bn = *(*int32)(unsafe.Add(a, uint32(V)))
	if bn == 0 {
		y = U
		goto b
	}
	al = U + 1
	am = ak + -1
	if am != 0 {
		U = al
		V = V + 4
		ak = am
		goto I
	}
	W = al
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = W
	r = b + 88 + W<<2
J:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if bo == 0 {
		y = q
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bp != 0 {
		goto K
	}
	y = q + 1
	goto b
A:
	bl = m.G1
	bm = Fn4171(m, l3, ae, b+72, b+88, l2, A, bl+3158)
	a = m.M
	if bm < 0 {
		goto e
	}
	goto t
q:
	if l2 != 2 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	goto h
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	bg = m.G1
	bh = Fn4171(m, l3, ae, b+72, b+88, l2, A, bg+3158)
	a = m.M
	if bh < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	goto r
K:
	bq = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bq == 0 {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if br == 0 {
		goto E
	}
	an = q + 4
	if an != 2 {
		q = an
		r = r + 16
		goto J
	}
	goto h
G:
	bu = m.G5
	if c != bu {
		goto P
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	bx = m.G6
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	s = Fn4124(m, by, b+76, -2147483647, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto Q
	}
	w = 192
	g = D
	goto c
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		w = e
		g = f
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		w = e
		g = f
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		w = e
		g = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = e
	g = f
	goto c
P:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(t)+92))
	X = bz
R:
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	if j == 0 {
		goto S
	}
	bA = m.G5
	if j != bA {
		goto T
	}
S:
	aw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aw != 0 {
		X = aw
		goto R
	}
	Y = 0
	E = Y
	k = Y
	l = Y
U:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if aB == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if aC == 0 {
		goto u
	}
	bC = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	n = bC
v:
	if n != 0 {
		goto V
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	bG = m.G31
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = Fn4173(m, t, bH)
	a = m.M
	if bI != 0 {
		goto W
	}
	Fn4182(m, t, k, E, l)
	a = m.M
	e = 194
	f = aa
	goto a
Q:
	at = 0
	Fn4175(m, s, at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = 192
	f = at
	goto a
T:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
X:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
Y:
	bB = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	E = j
	k = Z
	l = bB
	goto U
u:
	if aA == 0 {
		goto Z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if bD != 0 {
		bE = Fn4196(m, c, C)
		a = m.M
		n = bE
		goto v
	}
Z:
	bF = Fn4197(m, c, C)
	a = m.M
	n = bF
	goto v
W:
	ab = m.G1
	Fn4131(m, ab+3135, 194, ab+1148)
	a = m.M
	Fn4174(m, t, b+108, b+104, b+100)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aK + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aL = 0
	h = m.Env.PyObject_VectorcallMethod(m, bK, b+72, int32(-2147483646), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if h == 0 {
		d = aL
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = m.G11
	if aO == bL {
		goto y
	}
	bM = m.G5
	if h == bM {
		goto y
	}
	aP = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aP+21363, b)
	a = m.M
	d = h
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4182(m, t, k, E, l)
	a = m.M
	H = 196
	if G == 0 {
		e = H
		f = d
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		e = H
		f = d
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		e = H
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = H
	f = d
	goto a
V:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = E
	if F == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		o = n
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		o = n
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		o = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
	goto i
y:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	bR = m.G31
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	x = Fn4124(m, bS, b+76, -2147483647, v)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if x == 0 {
		d = v
		goto d
	}
	bT = m.G5
	Fn4175(m, x, bT)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		d = v
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		d = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = v
	goto d
}
func Fn5395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, be, b, bf, I, J, V, bg, bh, l, B, bi, bj, bk, C, W int32
	var r, X, Y, c, Z, bl, K, bm, s, aa, ab, bn, bo, bp, ac, h int32
	var bq, ad, br, ae, bs, bt, k, af, ag, ah, D, ai, bu, aj, bv, ak int32
	var bw, bx, t, al, am, an, by, L, bz, u, ao, ap, bA, bB, bC, aq int32
	var ar, as, i, bD, bE, N, O, at, au, av, aw, ax, v, o, ay, d int32
	var az, aA, aB, aC, w, bF, bG, bH, bI, aD, aE, n, aF, bJ, bK, aG int32
	var aH, aI, aJ, bL, P, bM, x, aK, aL, bN, bO, bP, aM, g, bQ, aN int32
	var bR, aO, bS, bT, p, bU, bV, Q, R, aP, aQ, aR, aS, y, q, aT int32
	var aU, j, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, E, F, a4, a5 int32
	var S, T, e, a6, f, a7, a8, G, a9, ba, bb, bc, H, bW, bX, bY int32
	var bd, A int32
	var bZ int64
	_, _ = bk, bY
	U = 0
	be = m.G0
	b = be - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	bf = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	if l3 == U {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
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
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 59908
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 102944
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, H+102398, b)
	a = m.M
c:
	bd = m.G1
	Fn5247(m, bd+59891, 61, bd+1550)
	a = m.M
	A = 0
d:
	m.G0 = b + 64
	return A
C:
	if l == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
e:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
D:
	Y = b + 60
	c = r
f:
	Z = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[45])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bl, K, bm)
	a = m.M
	if s == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		h = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
	h = s
l:
	bq = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[47])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ae == 0 {
		goto F
	}
	bs = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	k = bs
G:
	if k != 0 {
		goto H
	}
	E = h
	F = 62
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		e = F
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		e = F
		goto a
	}
	S = E
	T = F
m:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = T
a:
	a6 = m.G1
	Fn5247(m, a6+59891, e, a6+1550)
	a = m.M
	f = 0
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		A = f
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		A = f
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		A = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = f
	goto d
j:
	if l2 != 1 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	r = C
	goto e
k:
	bg = m.G1
	bh = Fn5387(m, l3, l1+l2<<2, b+56, b+52, l2, I, bg+59908)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bh < 0 {
		goto C
	}
	if l2 != 0 {
		r = l
		goto e
	}
	if l != 0 {
		r = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 59908
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 102944
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, B+102398, b+32)
	a = m.M
	goto c
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto k
g:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bE = m.G28
	if bD == bE {
		goto L
	}
	ax = -2147483647
	v = i
	o = 0
	ay = Y
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	d = Fn5240(m, v, ay, ax)
	a = m.M
	if o == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = 65
	if d == 0 {
		e = w
		goto a
	}
	bF = m.G23
	if d == bF {
		goto p
	}
	bG = m.G24
	if d == bG {
		goto p
	}
	bH = m.G5
	if d != bH {
		goto N
	}
p:
	bI = m.G23
	aE = base.B2i32(d == bI)
O:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE != 0 {
		goto P
	}
	if 1073741823 < n {
		goto q
	}
	aF = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+64))
	if bK != 0 {
		goto Q
	}
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		f = aG
		goto b
	}
	aI = m.G24
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	f = aI
	goto b
R:
	if D <= 1073741823 {
		goto S
	}
	e = 62
	goto a
T:
	an = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[45])))
	L = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[48])))
	bz = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, by, L, bz)
	a = m.M
	if u == 0 {
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		i = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
	i = u
	goto g
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ab, bo)
	a = m.M
	if bp != 0 {
		goto V
	}
	e = 62
	goto a
r:
	ac = Fn5250(m, K)
	a = m.M
	if ac != 0 {
		h = ac
		goto l
	}
	e = 62
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
F:
	bt = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	k = bt
	goto G
H:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ah = m.Env.PyObject_IsInstance(m, c, k)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah == -1 {
		goto R
	}
	if 1073741823 < D {
		goto t
	}
	ai = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if ah == 0 {
		goto T
	}
	bu = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[49])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ak == 0 {
		goto W
	}
	bw = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	t = bw
X:
	if t != 0 {
		goto Y
	}
	e = 63
	goto a
W:
	bx = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	t = bx
	goto X
Y:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		c = t
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		c = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = t
	goto f
U:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto u
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ap, bB)
	a = m.M
	if bC != 0 {
		goto Z
	}
	e = 65
	goto a
u:
	aq = Fn5250(m, L)
	a = m.M
	if aq != 0 {
		i = aq
		goto g
	}
	e = 65
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
S:
	ar = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	as = 62
	if ar == 0 {
		S = k
		T = as
		goto m
	}
	e = as
	goto a
L:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	ax = 2
	v = N
	o = O
	ay = b + 56
	goto M
N:
	aD = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto O
	}
	E = d
	F = 65
	goto I
Q:
	aJ = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[45])))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[48])))
	bM = *(*int32)(unsafe.Add(a, uint32(P)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bL, P, bM)
	a = m.M
	if x == 0 {
		goto ac
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		g = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
	g = x
w:
	bQ = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[50])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aO == 0 {
		goto ad
	}
	bS = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	p = bS
ae:
	if p == 0 {
		goto af
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bV = m.G28
	if bU == bV {
		goto ag
	}
	y = g
	q = 0
	aT = Y
	aU = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	j = Fn5240(m, y, aT, aU)
	a = m.M
	if q == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if j == 0 {
		e = w
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z <= 1073741823 {
		goto ai
	}
	f = j
	goto b
P:
	if 1073741823 < n {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto b
ac:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aj
	}
	bN = m.G17
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aL, bO)
	a = m.M
	if bP == 0 {
		e = w
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aM = Fn5250(m, P)
	a = m.M
	if aM == 0 {
		e = w
		goto a
	}
	g = aM
	goto w
ad:
	bT = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	p = bT
	goto ae
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		e = w
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	a3 = 65
	if a2 != 0 {
		e = a3
		goto a
	}
	S = g
	T = a3
	goto m
ag:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aP + 1
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + 1
al:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	y = Q
	q = R
	aT = b + 56
	aU = 2
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	if z == 1073741823 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = j
	goto b
}
func Fn5544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, s, bt, G, H, ae, I, af, J, ag, K, ah, L, ai, N int32
	var aj, O, bu, bv, ak, bw, al, bx, am, k, an, by, ao, bz, ap, l int32
	var aq, bA, ar, bB, as, n, bC, P, bD, Q, bE, f, t, at, au, u int32
	var av, aw, ax, v, ay, R, S, T, U, az, V, aA, W, aB, bF, aC int32
	var bG, aD, X, bH, aE, bI, aF, Y, bJ, aG, bK, aH, o, bL, aI, aJ int32
	var bM, bN, bO, d, g, h, bP, aK, p, q, i, bQ, aL, bR, bS, c int32
	var Z, aM, aa, bT, e, aN, bU, bV, w, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, ab, aZ, a0, a1, a2, j, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, x, bb, bc, y, bd, be, ac, z, bW, bX, bY, A, bf, bg int32
	var B, bh, bi, C, bj, bk, D, bl, bm, E, bn, bo, F, bp, bq, br int32
	var r int32
	var ad, bZ, b0, b1 int64
	_, _, _ = bL, bO, bY
	bs = m.G0
	b = bs - 128
	m.G0 = b
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	s = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bZ = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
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
		goto u
	case 6:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 49125
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	bL = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto H
	}
	aI = o + 4913
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	if l2 < 3 {
		goto J
	}
	aJ = 6
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, o+102398, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	br = m.G1
	Fn5439(m, br+49092, 116, br+1454)
	a = m.M
	r = 0
d:
	m.G0 = b + 128
	return r
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 49125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21592
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, z+102398, b+32)
	a = m.M
	goto e
a:
	bP = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[55])))
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aL == 0 {
		goto L
	}
	bR = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	c = bR
M:
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		aa = Z
		goto N
	}
	aM = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	aa = aM
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bT = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[56])))
	if e == 0 {
		goto O
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
P:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[57])))
	w = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483645), e)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if w == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		j = aW
		goto z
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	j = aY
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if q == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if p == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		r = j
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		r = j
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		r = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = j
	goto d
o:
	f = 0
	switch l2 + -3 {
	case 0:
		R = f
		S = f
		T = f
		goto C
	case 1:
		aw = f
		ax = f
		goto D
	case 2:
		au = f
		goto E
	case 3:
		goto Q
	default:
		goto G
	}
p:
	O = 0
	bu = m.G1
	bv = Fn5526(m, l3, l1+l2<<2, b+64, O, b+96, l2, G, bu+49125, O)
	a = m.M
	if bv < O {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		k = ak
		goto R
	}
	bw = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < al {
		goto S
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = al + 1
S:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	k = am
R:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an != 0 {
		l = an
		goto T
	}
	by = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ao {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ao + 1
U:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	l = ap
T:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq != 0 {
		n = aq
		goto V
	}
	bA = m.G23
	ar = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ar {
		goto W
	}
	bB = m.G23
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar + 1
W:
	as = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	n = as
V:
	if 2 < uint32(l2) {
		d = k
		g = l
		h = n
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bC != 0 {
		goto X
	}
	ac = l2
	goto k
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto p
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto q
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto r
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto s
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	goto t
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto u
X:
	P = l2 + 1
	if P == 3 {
		d = k
		g = l
		h = n
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bD == 0 {
		ac = P
		goto k
	}
	Q = l2 + 2
	if Q == 3 {
		d = k
		g = l
		h = n
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bE == 0 {
		ac = Q
		goto k
	}
	d = k
	g = l
	h = n
	goto a
C:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	if R != 0 {
		X = R
		goto ah
	}
	bF = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aC {
		goto ai
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = aC + 1
ai:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	X = aD
ah:
	if S != 0 {
		Y = S
		goto aj
	}
	bH = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aE {
		goto ak
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aE + 1
ak:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	Y = aF
aj:
	if T != 0 {
		d = X
		g = Y
		h = T
		goto a
	}
	bJ = m.G23
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aG {
		goto al
	}
	bK = m.G23
	*(*int32)(unsafe.Add(a, uint32(bK))) = aG + 1
al:
	aH = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	d = X
	g = Y
	h = aH
	goto a
D:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	R = v
	S = aw
	T = ax
	goto C
E:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aw = u
	ax = au
	goto D
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	au = t
	goto E
H:
	aI = o + 5666
	goto I
J:
	aJ = 3
	goto K
L:
	bS = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	c = bS
	goto M
b:
	a2 = m.G1
	Fn5439(m, a2+49092, 124, a2+1454)
	a = m.M
	j = 0
	goto z
O:
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		a0 = ab
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ
ap:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn6049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, b, Z, bd, v, aa, I, ab, J, ac, K, be, bf, L, ad, N int32
	var ae, w, bg, bh, bi, O, bj, bk, af, P, Q, ag, bl, ah, ai, R int32
	var k, l, bm, bn, bo, bp, aj, ak, o, n, bq, S, br, p, al, am int32
	var bs, bt, bu, an, g, ao, x, ap, bv, aq, bw, ar, bx, by, e, q int32
	var bz, as, bA, at, bB, bC, c, au, av, T, bD, aw, ax, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, y, U, V, z, ay, h, bP, bQ int32
	var r, az, aA, aB, bR, bS, s, aC, aD, aE, aF, aG, aH, aI, bT, bU int32
	var d, aJ, aK, aL, bV, bW, A, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, bX, B, W, aX, i, aY, C, aZ, a0, a1, X, Y, j, a2 int32
	var f, D, a3, a4, E, a5, a6, t, F, bY, bZ, b0, G, a7, a8, H int32
	var a9, ba, bb, u int32
	var b1 int64
	_, _ = bi, b0
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	b1 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto m
	}
	aa = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 86504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21592
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+102398, b)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	bb = m.G1
	Fn5790(m, bb+86464, 644, bb+1713)
	a = m.M
	u = 0
g:
	m.G0 = b + 80
	return u
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 86504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21592
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, F+102398, b+32)
	a = m.M
	goto e
E:
	t = k + 2
	goto c
F:
	t = k + 3
	goto c
h:
	ak = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[60])))
	S = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[61])))
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bq, S, br)
	a = m.M
	if p == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		g = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	g = p
o:
	ao = m.Env.PyObject_IsInstance(m, o, g)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if ao == -1 {
		goto H
	}
	if 1073741823 < x {
		goto p
	}
	ap = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ao != 0 {
		goto I
	}
	bv = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[62])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ar == 0 {
		goto J
	}
	bx = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, o, aq)
	a = m.M
	e = bx
K:
	q = 646
	if e == 0 {
		i = q
		goto a
	}
	bz = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[63])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if at == 0 {
		goto L
	}
	bB = m.T0[at].(func(*base.Module, int32, int32) int32)(m, e, as)
	a = m.M
	c = bB
M:
	if c != 0 {
		goto N
	}
	C = e
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aZ <= 1073741823 {
		goto P
	}
	j = 646
b:
	a2 = m.G1
	Fn5790(m, a2+86464, j, a2+1713)
	a = m.M
	f = 0
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		u = f
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		u = f
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		u = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = f
	goto g
q:
	af = (2 - l2) & 3
	if af == 0 {
		R = l2
		goto Q
	}
	P = l2
	Q = b + 72 + l2<<2
	ag = af
R:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bl == 0 {
		t = P
		goto c
	}
	ah = P + 1
	ai = ag + -1
	if ai != 0 {
		P = ah
		Q = Q + 4
		ag = ai
		goto R
	}
	R = ah
Q:
	if uint32(l2+1) < 3 {
		goto h
	}
	k = R
	l = b + 72 + R<<2
S:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if bm == 0 {
		t = k
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bn != 0 {
		goto T
	}
	t = k + 1
	goto c
B:
	O = 0
	bj = m.G1
	bk = Fn5908(m, l3, aa, b+56, O, b+72, l2, v, bj+86504, O)
	a = m.M
	if bk < O {
		goto e
	}
	goto q
m:
	if l2 != 2 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = 0
	be = m.G1
	bf = Fn5908(m, l3, aa, b+56, K, b+72, l2, v, be+86504, K)
	a = m.M
	if bf < K {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto q
C:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto n
T:
	bo = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bo == 0 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bp == 0 {
		goto F
	}
	aj = k + 4
	if aj != 2 {
		k = aj
		l = l + 16
		goto S
	}
	goto h
k:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	j = X
	goto b
a:
	aY = m.G1
	Fn5790(m, aY+86464, i, aY+1713)
	a = m.M
	f = 0
	goto d
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto r
	}
	bs = m.G17
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, am, bt)
	a = m.M
	if bu != 0 {
		goto Y
	}
	i = 645
	goto a
r:
	an = Fn5793(m, S)
	a = m.M
	if an != 0 {
		g = an
		goto o
	}
	i = 645
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	if 1073741823 < W {
		f = B
		goto d
	}
	aX = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		f = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = B
	goto d
Z:
	aW = m.G1
	Fn5790(m, aW+86464, 648, aW+1713)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	B = 0
	W = bX
	goto s
aa:
	if U <= 1073741823 {
		goto ab
	}
	j = 646
	goto b
H:
	if x <= 1073741823 {
		goto ac
	}
	j = 645
	goto b
I:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aH + 1
ad:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	d = m.Env.PyObject_VectorcallMethod(m, bU, b+56, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if d != 0 {
		goto ae
	}
	i = 647
	goto a
J:
	by = m.Env.PyObject_GetAttr(m, o, aq)
	a = m.M
	e = by
	goto K
L:
	bC = m.Env.PyObject_GetAttr(m, e, as)
	a = m.M
	c = bC
	goto M
N:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	if T != bD {
		goto af
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw <= 1073741823 {
		goto ag
	}
	h = c
l:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[65])))
	r = m.Env.PyUnicode_Concat(m, bQ, h)
	a = m.M
	if r != 0 {
		goto ah
	}
	C = h
	goto O
v:
	if 1073741823 < V {
		h = z
		goto l
	}
	ay = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		h = z
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = z
	goto l
af:
	bE = m.G25
	if T != bE {
		goto ai
	}
	bF = m.G25
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+44))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = bH
w:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto aa
	}
	V = U
	z = y
	goto v
ag:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	V = ax
	z = c
	goto v
ai:
	bI = m.G22
	if T == bI {
		bJ = m.G22
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)+44))
		bL = m.T0[bK].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		y = bL
		goto w
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[66])))
	bO = m.Env.PyObject_Format(m, c, bN)
	a = m.M
	y = bO
	goto w
ah:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	s = Fn5785(m, bS, b+60, -2147483647, aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if s == 0 {
		i = q
		goto a
	}
	aE = 0
	Fn5824(m, s, aE, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		i = q
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = q
	goto a
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	A = m.Env.PyObject_VectorcallMethod(m, bW, b+56, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if A == 0 {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aQ <= 1073741823) {
		f = d
		goto d
	}
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	B = d
	W = aR
	goto s
ac:
	aS = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	aT = 645
	if aS == 0 {
		X = aT
		Y = g
		goto k
	}
	j = aT
	goto b
ab:
	aU = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	aV = 646
	if aU != 0 {
		j = aV
		goto b
	}
	X = aV
	Y = c
	goto k
P:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	a1 = 646
	if a0 != 0 {
		j = a1
		goto b
	}
	X = a1
	Y = C
	goto k
}
func Fn8372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, af, bm, E, ag, P, ah, Q, ai, R, bn, bo, S, aj, T int32
	var ak, F, bp, bq, br, U, bs, bt, al, V, W, am, bu, an, ao, X int32
	var y, z, bv, bw, bx, by, ap, aq, h, c, bz, Y, bA, A, ar, as int32
	var bB, bC, bD, at, s, au, av, aw, ax, ay, az, Z, bE, aA, bF, aB int32
	var bG, bH, i, G, H, bI, aC, bJ, aD, bK, bL, t, d, aE, aF, aG int32
	var aH, bM, bN, bO, bP, aI, aJ, aK, u, aL, bQ, aM, bR, aN, bS, bT int32
	var j, I, bU, aO, bV, aP, bW, bX, v, aQ, e, aR, aS, aT, aU, bY int32
	var bZ, b0, b1, aV, aW, aX, w, aY, b2, aZ, b3, a0, b4, b5, k, aa int32
	var b6, a1, b7, a2, b8, b9, x, l, a3, a4, a5, a6, B, J, ab, ac int32
	var ad, a7, a8, a9, n, o, p, q, ba, ae, bb, f, g, bc, bd, r int32
	var K, be, bf, C, L, ca, cb, cc, N, bg, bh, O, bi, bj, bk, D int32
	var cd int64
	_, _ = br, cc
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cd = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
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
	ag = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 21592
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, F+102398, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bk = m.G1
	Fn8113(m, bk+88231, 305, bk+2298)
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
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21592
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, L+102398, b+32)
	a = m.M
	goto d
F:
	C = y + 2
	goto c
G:
	C = y + 3
	goto c
g:
	aq = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[70])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[71])))
	bA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bz, Y, bA)
	a = m.M
	if A == 0 {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		s = A
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
	s = A
o:
	au = m.Env.PyObject_IsInstance(m, h, s)
	a = m.M
	if au != -1 {
		goto I
	}
	a7 = s
	a8 = 307
J:
	a9 = 0
	n = a7
	o = a9
	p = a8
	q = a9
b:
	Fn8074(m, n)
	a = m.M
	Fn8074(m, o)
	a = m.M
	Fn8074(m, q)
	a = m.M
	ba = m.G1
	Fn8113(m, ba+88231, p, ba+2298)
	a = m.M
	ae = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ae {
		r = ae
		goto h
	}
	f = ae
	g = bb
a:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		r = f
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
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
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		D = r
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		D = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = r
	goto f
p:
	al = (2 - l2) & 3
	if al == 0 {
		X = l2
		goto K
	}
	V = l2
	W = b + 72 + l2<<2
	am = al
L:
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if bu == 0 {
		C = V
		goto c
	}
	an = V + 1
	ao = am + -1
	if ao != 0 {
		V = an
		W = W + 4
		am = ao
		goto L
	}
	X = an
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = X
	z = b + 72 + X<<2
M:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if bv == 0 {
		C = y
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bw != 0 {
		goto N
	}
	C = y + 1
	goto c
C:
	U = 0
	bs = m.G1
	bt = Fn8310(m, l3, ag, b+56, U, b+72, l2, E, bs+88411, U)
	a = m.M
	if bt < U {
		goto d
	}
	goto p
m:
	if l2 != 2 {
		goto E
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto g
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = 0
	bn = m.G1
	bo = Fn8310(m, l3, ag, b+56, R, b+72, l2, E, bn+88411, R)
	a = m.M
	if bo < R {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto n
N:
	bx = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if bx == 0 {
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if by == 0 {
		goto G
	}
	ap = y + 4
	if ap != 2 {
		y = ap
		z = z + 16
		goto M
	}
	goto g
q:
	a7 = 0
	a8 = 307
	goto J
H:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto S
	}
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, as, bC)
	a = m.M
	if bD == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	at = Fn8120(m, Y)
	a = m.M
	if at == 0 {
		goto q
	}
	s = at
	goto o
I:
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
	if au != 0 {
		goto T
	}
	ax = m.G24
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		Z = ax
		goto U
	}
	az = m.G24
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	Z = az
U:
	if c != 0 {
		f = Z
		g = c
		goto a
	}
	r = Z
	goto h
T:
	bE = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[72])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aB == 0 {
		goto V
	}
	bG = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	i = bG
W:
	G = 308
	H = 0
	if i == H {
		ab = G
		goto j
	}
	bI = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[72])))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aD == 0 {
		goto X
	}
	bK = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	t = bK
Y:
	if t == 0 {
		ac = i
		ad = G
		goto k
	}
	d = Fn8373(m, i, t)
	a = m.M
	if d == 0 {
		n = i
		o = t
		p = G
		q = H
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bM = m.G23
	if d == bM {
		goto u
	}
	bN = m.G24
	if d == bN {
		goto u
	}
	bO = m.G5
	if d != bO {
		goto Z
	}
u:
	bP = m.G23
	aK = base.B2i32(d == bP)
aa:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK == 0 {
		goto ab
	}
	if 1073741823 < u {
		goto v
	}
	aL = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bQ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[73])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aN == 0 {
		goto ac
	}
	bS = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	j = bS
ad:
	I = 309
	if j == 0 {
		ab = I
		goto j
	}
	bU = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[73])))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aP == 0 {
		goto ae
	}
	bW = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	v = bW
af:
	if v != 0 {
		goto ag
	}
	aQ = 0
	n = aQ
	o = aQ
	p = I
	q = j
	goto b
V:
	bH = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	i = bH
	goto W
k:
	n = ac
	o = 0
	p = ad
	q = H
	goto b
j:
	ac = 0
	ad = ab
	goto k
X:
	bL = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	t = bL
	goto Y
Z:
	aI = 0
	aJ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aI <= aJ {
		aK = aJ
		goto aa
	}
	n = aI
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
	bX = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	v = bX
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
	bT = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	j = bT
	goto ad
ag:
	e = Fn8373(m, j, v)
	a = m.M
	if e == 0 {
		n = 0
		o = v
		p = I
		q = j
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	bY = m.G23
	if e == bY {
		goto y
	}
	bZ = m.G24
	if e == bZ {
		goto y
	}
	b0 = m.G5
	if e != b0 {
		goto ah
	}
y:
	b1 = m.G23
	aX = base.B2i32(e == b1)
ai:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aX == 0 {
		goto aj
	}
	if 1073741823 < w {
		goto z
	}
	aY = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	b2 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[74])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if a0 == 0 {
		goto ak
	}
	b4 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	k = b4
al:
	aa = 310
	if k == 0 {
		ab = aa
		goto j
	}
	b6 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[74])))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if a2 == 0 {
		goto am
	}
	b8 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, h, a1)
	a = m.M
	x = b8
an:
	if x == 0 {
		ac = k
		ad = aa
		goto k
	}
	l = Fn8373(m, k, x)
	a = m.M
	if l == 0 {
		n = k
		o = x
		p = aa
		q = H
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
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
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aV <= aW {
		aX = aW
		goto ai
	}
	n = e
	o = aV
	p = I
	q = 0
	goto b
am:
	b9 = m.Env.PyObject_GetAttr(m, h, a1)
	a = m.M
	x = b9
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
	b5 = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	k = b5
	goto al
}
func Fn9454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, p, bs, I, J, ac, K, ad, L, ae, N, af, O, ag, P int32
	var ah, bt, bu, ai, bv, aj, bw, ak, i, al, bx, am, by, an, j, ao int32
	var bz, q, ap, k, bA, Q, bB, R, bC, g, r, aq, ar, s, as, at int32
	var au, t, av, S, T, U, V, aw, W, ax, X, ay, bD, az, bE, aA int32
	var Y, bF, aB, bG, aC, Z, bH, u, aD, l, bI, aE, aF, bJ, bK, bL int32
	var d, e, f, bM, aG, aH, aI, c, bN, aJ, bO, bP, aK, aL, bQ, aM int32
	var bR, aN, bS, bT, aO, bU, aP, bV, aQ, bW, bX, aR, bY, aS, bZ, aT int32
	var b0, b1, aU, b2, aV, b3, aW, b4, b5, aX, aY, aZ, a0, n, a1, h int32
	var v, a2, a3, w, a4, a5, x, a6, a7, y, a8, a9, z, ba, bb, A int32
	var bc, bd, aa, B, b6, b7, b8, C, be, bf, D, bg, bh, E, bi, bj int32
	var F, bk, bl, G, bm, bn, H, bo, bp, bq, o int32
	var ab, b9, ca, cb int64
	_, _, _ = bI, bL, b8
	br = m.G0
	b = br - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	p = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	b9 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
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
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	bI = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto D
	}
	aE = l + 4913
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 3 {
		goto F
	}
	aF = 6
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, l+102398, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bq = m.G1
	Fn9284(m, bq+74786, 495, bq+2460)
	a = m.M
	o = 0
c:
	m.G0 = b + 128
	return o
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21592
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, B+102398, b+32)
	a = m.M
	goto e
a:
	bM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[80])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+76))
	if aJ == 0 {
		goto H
	}
	bO = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, aI)
	a = m.M
	aK = bO
I:
	aL = 0
	if aL <= aK {
		goto J
	}
	n = 503
d:
	a1 = m.G1
	Fn9284(m, a1+74786, n, a1+2460)
	a = m.M
	h = aL
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		o = h
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		o = h
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		o = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = h
	goto c
q:
	g = 0
	switch l2 + -3 {
	case 0:
		S = g
		T = g
		U = g
		goto y
	case 1:
		at = g
		au = g
		goto z
	case 2:
		ar = g
		goto A
	case 3:
		goto K
	default:
		goto C
	}
r:
	bt = m.G1
	bu = Fn9409(m, l3, l1+l2<<2, b+64, b+96, l2, I, bt+78734)
	a = m.M
	if bu < 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		i = ai
		goto L
	}
	bv = m.G23
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aj {
		goto M
	}
	bw = m.G23
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj + 1
M:
	ak = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	i = ak
L:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al != 0 {
		j = al
		goto N
	}
	bx = m.G23
	am = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < am {
		goto O
	}
	by = m.G23
	*(*int32)(unsafe.Add(a, uint32(by))) = am + 1
O:
	an = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	j = an
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao != 0 {
		k = ao
		goto P
	}
	bz = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[79])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	k = q
P:
	if 2 < uint32(l2) {
		d = k
		e = i
		f = j
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bA != 0 {
		goto R
	}
	aa = l2
	goto k
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto s
u:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	goto t
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto u
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	goto v
B:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	goto w
R:
	Q = l2 + 1
	if Q == 3 {
		d = k
		e = i
		f = j
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bB == 0 {
		aa = Q
		goto k
	}
	R = l2 + 2
	if R == 3 {
		d = k
		e = i
		f = j
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bC == 0 {
		aa = R
		goto k
	}
	d = k
	e = i
	f = j
	goto a
y:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if T != 0 {
		Y = T
		goto ab
	}
	bD = m.G23
	az = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < az {
		goto ac
	}
	bE = m.G23
	*(*int32)(unsafe.Add(a, uint32(bE))) = az + 1
ac:
	aA = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	Y = aA
ab:
	if U != 0 {
		Z = U
		goto ad
	}
	bF = m.G23
	aB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aB {
		goto ae
	}
	bG = m.G23
	*(*int32)(unsafe.Add(a, uint32(bG))) = aB + 1
ae:
	aC = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	Z = aC
ad:
	if S != 0 {
		d = S
		e = Y
		f = Z
		goto a
	}
	bH = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[79])))
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	d = u
	e = Y
	f = Z
	goto a
z:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	S = at
	T = t
	U = au
	goto y
A:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	at = ar
	au = s
	goto z
K:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	ar = r
	goto A
D:
	aE = l + 5666
	goto E
F:
	aF = 3
	goto G
H:
	bP = m.Env.PyObject_SetAttr(m, c, aG, aI)
	a = m.M
	aK = bP
	goto I
J:
	bQ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[81])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aN == 0 {
		goto aj
	}
	bS = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, aH)
	a = m.M
	aO = bS
ak:
	if 0 <= aO {
		goto al
	}
	n = 504
	goto d
aj:
	bT = m.Env.PyObject_SetAttr(m, c, aM, aH)
	a = m.M
	aO = bT
	goto ak
al:
	bU = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[82])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if aQ == 0 {
		goto am
	}
	bW = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, e)
	a = m.M
	aR = bW
an:
	if 0 <= aR {
		goto ao
	}
	n = 505
	goto d
am:
	bX = m.Env.PyObject_SetAttr(m, c, aP, e)
	a = m.M
	aR = bX
	goto an
ao:
	bY = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[83])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aT == 0 {
		goto ap
	}
	b0 = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, f)
	a = m.M
	aU = b0
aq:
	if 0 <= aU {
		goto ar
	}
	n = 506
	goto d
ap:
	b1 = m.Env.PyObject_SetAttr(m, c, aS, f)
	a = m.M
	aU = b1
	goto aq
ar:
	b2 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[84])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	if aW == 0 {
		goto as
	}
	b4 = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, d)
	a = m.M
	aX = b4
at:
	if 0 <= aX {
		goto au
	}
	n = 507
	goto d
as:
	b5 = m.Env.PyObject_SetAttr(m, c, aV, d)
	a = m.M
	aX = b5
	goto at
au:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		h = aY
		goto x
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	h = a0
	goto x
}
func Fn9834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, bk, b, bl, F, G, R, H, bm, bn, k, w, bo, bp, bq, x int32
	var S, d, br, T, bs, U, bt, y, bu, bv, bw, V, W, bx, j, X int32
	var by, I, bz, q, Y, Z, bA, bB, bC, aa, i, bD, bE, J, K, ab int32
	var ac, ad, ae, af, r, l, ag, ah, n, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, L, bF, bG, as, bH, bI, s, N, at, au, av, bJ, aw int32
	var bK, ax, bL, bM, e, ay, bN, bO, az, O, bP, aA, aB, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, aC, aD, bY, c, aE, aF, bZ, aG, b0, aH, b1 int32
	var b2, aI, aJ, t, b3, b4, b5, b6, aK, aL, b7, aM, b8, aN, b9, ca int32
	var cb, cc, aO, cd, aP, ce, aQ, cf, cg, h, aR, aS, aT, ch, ci, z int32
	var aU, P, aV, aW, aX, aY, aZ, a0, a1, a2, a3, A, u, B, a4, a5 int32
	var a6, C, D, a7, a8, a9, ba, bb, f, g, bc, o, p, bd, be, E int32
	var bf, bg, bh, v int32
	var cj, ck, cl, bi, bj int64
	var cm float64
	_, _ = bq, bw
	Q = 0
	bk = m.G0
	b = bk - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	bl = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	if l3 == Q {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 54191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 102944
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, y+102398, b)
	a = m.M
b:
	bh = m.G1
	Fn9710(m, bh+54111, 213, bh+2355)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
n:
	if j != 0 {
		goto C
	}
	f = 0
	g = 229
a:
	bc = m.G1
	Fn9710(m, bc+54111, g, bc+2355)
	a = m.M
	o = f
	p = 0
o:
	if o == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		v = p
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		v = p
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		v = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = p
	goto d
D:
	bx = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	j = bx
	goto n
E:
	if k == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
g:
	br = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[86])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if U == 0 {
		goto D
	}
	bt = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	j = bt
	goto n
l:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	d = x
	goto g
m:
	H = 0
	bm = m.G1
	bn = Fn9802(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, bm+54191, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn < H {
		goto E
	}
	if l2 != 0 {
		d = k
		goto g
	}
	if k != 0 {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 54191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 102944
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+102398, b+32)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto m
C:
	X = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[88])))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, by, I, bz)
	a = m.M
	if q == 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		i = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
	i = q
p:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bE = m.G28
	if bD == bE {
		goto I
	}
	af = b + 60
	r = i
	l = 0
	ag = -2147483648
J:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	n = Fn9722(m, r, af, ag)
	a = m.M
	if l == ah {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	am = 229
	if n == 0 {
		a3 = am
		goto r
	}
	an = Fn9835(m, j, n)
	a = m.M
	if an < 0 {
		A = n
		u = j
		B = am
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if an == 0 {
		goto K
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	as = 230
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	s = Fn9722(m, bI, b+60, -2147483647)
	a = m.M
	if s == L {
		f = L
		g = as
		goto a
	}
	N = 0
	Fn9836(m, s, N)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		f = N
		g = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	av = 230
	if au != 0 {
		f = N
		g = av
		goto a
	}
	a9 = s
	ba = av
L:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bb = ba
M:
	f = 0
	g = bb
	goto a
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		bb = D
		goto M
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		f = 0
		g = D
		goto a
	}
	a9 = C
	ba = D
	goto L
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	a6 = 0
	if A == a6 {
		f = a6
		g = B
		goto a
	}
	C = A
	D = B
	goto u
r:
	A = 0
	u = j
	B = a3
	goto i
w:
	a3 = 229
	goto r
H:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, Z, bB)
	a = m.M
	if bC == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn9729(m, I)
	a = m.M
	if aa == 0 {
		goto w
	}
	i = aa
	goto p
I:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto x
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	af = b + 56
	r = J
	l = K
	ag = 1
	goto J
K:
	bJ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[90])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ax == 0 {
		goto Q
	}
	bL = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	e = bL
R:
	if e != 0 {
		goto S
	}
	f = 0
	g = 231
	goto a
Q:
	bM = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	e = bM
	goto R
S:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = m.G25
	bO = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[91])))
	if ay != bN {
		goto T
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O&1 == 0 {
		goto U
	}
	bP = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = bP
c:
	if c != 0 {
		goto V
	}
	C = e
	D = 231
	goto u
W:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aA != 0 {
		goto X
	}
	aD = aC
Y:
	bY = m.Env.PyLong_FromLong(m, aD+-1)
	a = m.M
	c = bY
	goto c
T:
	bV = m.G22
	if ay != bV {
		goto Z
	}
	cm = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bW = m.Env.PyFloat_FromDouble(m, base.F64_add(cm, float64(-1)))
	a = m.M
	c = bW
	goto c
U:
	aA = O & 2
	aB = int32(uint32(O) >> 3)
	if aB == 1 {
		goto W
	}
	if aB != 2 {
		goto aa
	}
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bi = ck<<30 | cl
	if aA != 0 {
		goto ab
	}
	bj = bi
ac:
	bQ = m.Env.PyLong_FromLongLong(m, bj+-1)
	a = m.M
	c = bQ
	goto c
aa:
	bR = m.G25
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+48))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bU = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, e, az)
	a = m.M
	c = bU
	goto c
ab:
	bj = 0 - bi
	goto ac
Z:
	bX = m.Env.PyNumber_Subtract(m, e, az)
	a = m.M
	c = bX
	goto c
X:
	aD = 0 - aC
	goto Y
V:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bZ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[90])))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aH == 0 {
		goto ad
	}
	b1 = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, d, aG, c)
	a = m.M
	aI = b1
ae:
	aJ = 0
	if aJ <= aI {
		goto af
	}
	A = aJ
	u = c
	B = 231
	goto i
ad:
	b2 = m.Env.PyObject_SetAttr(m, d, aG, c)
	a = m.M
	aI = b2
	goto ae
af:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	b3 = m.G23
	if c == b3 {
		goto z
	}
	b4 = m.G24
	if c == b4 {
		goto z
	}
	b5 = m.G5
	if c != b5 {
		goto ag
	}
z:
	b6 = m.G23
	aL = base.B2i32(c == b6)
ah:
	if aL != 0 {
		goto e
	}
	b7 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[86])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if aN == 0 {
		goto ai
	}
	b9 = m.G5
	ca = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, d, aM, b9)
	a = m.M
	aO = ca
aj:
	if 0 <= aO {
		goto ak
	}
	f = c
	g = 233
	goto a
ag:
	aK = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aK {
		aL = aK
		goto ah
	}
	f = c
	g = 232
	goto a
e:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		o = c
		p = a0
		goto o
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	o = c
	p = a2
	goto o
ai:
	cb = m.G5
	cc = m.Env.PyObject_SetAttr(m, d, aM, cb)
	a = m.M
	aO = cc
	goto aj
ak:
	cd = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[92])))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aQ == 0 {
		goto al
	}
	cf = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, aP)
	a = m.M
	h = cf
am:
	aR = 234
	if h == 0 {
		f = c
		g = aR
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aS + 1
an:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	z = m.Env.PyObject_VectorcallMethod(m, ci, b+56, int32(-2147483647), aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto k
	}
	P = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		aW = P
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV
ao:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if z == 0 {
		f = c
		g = aR
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
al:
	cg = m.Env.PyObject_GetAttr(m, d, aP)
	a = m.M
	h = cg
	goto am
}
func Fn9900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, bg, b, bh, D, E, O, F, bi, bj, i, q, bk, bl, bm, r int32
	var P, c, Q, G, bn, H, j, bo, R, I, s, bp, bq, br, S, T int32
	var U, J, V, bs, k, f, g, bt, W, bu, X, bv, bw, d, t, bx int32
	var by, bz, bA, Y, Z, aa, ab, ac, ad, ae, bB, bC, n, af, ag, ah int32
	var ai, aj, ak, al, bD, am, bE, bF, an, bG, ao, bH, ap, bI, bJ, e int32
	var aq, ar, as, bK, bL, o, at, K, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, h, aK, aL, aM, bM, bN, u, aN int32
	var aO, aP, aQ, aR, l, v, w, bO, bP, x, aS, aT, aU, aV, aW, aX int32
	var L, aY, aZ, y, a0, a1, a2, a3, a4, a5, z, a6, a7, A, a8, a9 int32
	var B, ba, bb, bc, p, bd, be, bf, C int32
	var bQ int64
	_, _, _ = bm, br, bP
	N = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	bh = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	if l3 == N {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 54102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, s+102398, b)
	a = m.M
b:
	bf = m.G1
	Fn9710(m, bf+54084, 755, bf+2355)
	a = m.M
	C = 0
c:
	m.G0 = b + 80
	return C
t:
	bt = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[94])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if X == 0 {
		goto G
	}
	bv = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = bv
H:
	t = 757
	if d == 0 {
		h = t
		goto a
	}
	bx = m.G23
	if d == bx {
		goto u
	}
	by = m.G24
	if d == by {
		goto u
	}
	bz = m.G5
	if d != bz {
		goto I
	}
u:
	bA = m.G23
	Z = base.B2i32(d == bA)
J:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto v
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	if Z == ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
K:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, bC, b+56, int32(-2147483647), ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto x
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if n != 0 {
		goto L
	}
	h = 758
a:
	aK = m.G1
	Fn9710(m, aK+54084, h, aK+2355)
	a = m.M
	Fn9711(m, G, b+76, b+68, b+72)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
M:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bN, b+56, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if u != 0 {
		goto N
	}
	aY = 764
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+92))
	y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k
	if y == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
d:
	if f == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	bc = m.G1
	Fn9710(m, bc+54084, aY, bc+2355)
	a = m.M
	p = 0
z:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		C = p
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		C = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = p
	goto c
P:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
R:
	bs = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	f = J
	g = bs
	goto t
S:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(G)+92))
	H = bn
T:
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	if j == 0 {
		goto U
	}
	bo = m.G5
	if j != bo {
		goto P
	}
U:
	R = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if R != 0 {
		H = R
		goto T
	}
	I = 0
	k = I
	f = I
	g = I
	goto t
r:
	if l2 != 1 {
		goto F
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto j
s:
	F = 0
	bi = m.G1
	bj = Fn9802(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, bi+54102, F)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj < F {
		goto S
	}
	if l2 != 0 {
		c = i
		goto j
	}
	if i != 0 {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 54102
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, q+102398, b+32)
	a = m.M
	goto b
E:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto s
G:
	bw = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = bw
	goto H
X:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		h = t
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = t
	goto a
I:
	Y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Y < 0 {
		goto X
	}
	Z = Y
	goto J
w:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[91])))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[96])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if am == 0 {
		goto Y
	}
	bE = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, ak)
	a = m.M
	an = bE
Z:
	if 0 <= an {
		goto aa
	}
	h = 760
	goto a
L:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto A
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto w
Y:
	bF = m.Env.PyObject_SetAttr(m, c, al, ak)
	a = m.M
	an = bF
	goto Z
aa:
	bG = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[97])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ap == 0 {
		goto ab
	}
	bI = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = bI
ac:
	aq = 761
	if e == 0 {
		h = aq
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
ad:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	o = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at < 1073741824 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
k:
	if o == 0 {
		h = aq
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto B
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if f == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		p = aF
		goto z
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	p = aH
	goto z
ab:
	bJ = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = bJ
	goto ac
ae:
	K = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	av = K
ag:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto k
af:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto k
	}
	av = au
	goto ag
N:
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
	aR = m.Env.PyThreadState_Get(m)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bO == l {
		goto D
	}
	bP = m.Env.PyException_SetTraceback(m, w, l)
	a = m.M
D:
	x = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	*(*int32)(unsafe.Add(a, uint32(aR)+88)) = w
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
	if v == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if l == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aY = 765
	goto O
}
func Fn9933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bj, b, bk, I, J, Y, K, bl, bm, h, q, bn, bo, bp, r int32
	var Z, c, aa, s, bq, L, i, br, ab, N, t, bs, bt, bu, ac, ad int32
	var ae, O, af, bv, j, d, e, ag, ah, bw, bx, u, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, by, as, bz, P, at, bA, au, bB, bC, f int32
	var v, w, bD, bE, bF, bG, av, aw, ax, ay, az, bH, Q, bI, l, aA int32
	var bJ, aB, aC, bK, bL, bM, R, bN, n, S, aD, bO, bP, bQ, aE, bR int32
	var T, aF, aG, U, aH, aI, V, aJ, aK, aL, x, aM, aN, aO, aP, aQ int32
	var aR, bS, aS, k, y, z, bT, bU, A, aT, aU, aV, aW, aX, aY, B int32
	var g, o, aZ, C, a0, a1, a2, a3, a4, a5, D, a6, a7, E, a8, a9 int32
	var F, ba, bb, bc, bd, be, W, bf, G, H, bg, bh, bi, p int32
	var bV int64
	_, _, _ = bp, bu, bU
	X = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bk = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	if l3 == X {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 35138
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, t+102398, b)
	a = m.M
a:
	bi = m.G1
	Fn9710(m, bi+35121, 1167, bi+2355)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
L:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto z
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if u == 0 {
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto A
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if d == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if j == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if e == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	by = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < as {
		goto b
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = as + 1
b:
	bS = m.G5
	G = c
	H = bS
N:
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		p = H
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		p = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = H
	goto d
O:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
P:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	d = O
	e = bv
	goto y
R:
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
i:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(s)+92))
	L = bq
S:
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	if i == 0 {
		goto T
	}
	br = m.G5
	if i != br {
		goto O
	}
T:
	ab = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ab != 0 {
		L = ab
		goto S
	}
	N = 0
	j = N
	d = N
	e = N
	goto y
w:
	if l2 != 1 {
		goto K
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto i
x:
	K = 0
	bl = m.G1
	bm = Fn9802(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, bl+35138, K)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bm < K {
		goto R
	}
	if l2 != 0 {
		c = h
		goto i
	}
	if h != 0 {
		c = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 35138
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, q+102398, b+32)
	a = m.M
	goto a
J:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto x
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j
	if C == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	be = m.G1
	Fn9710(m, be+35121, o, be+2355)
	a = m.M
	W = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf == W {
		p = W
		goto d
	}
	G = bf
	H = W
	goto N
e:
	aS = m.Env.PyThreadState_Get(m)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if bT == k {
		goto B
	}
	bU = m.Env.PyException_SetTraceback(m, z, k)
	a = m.M
B:
	A = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	*(*int32)(unsafe.Add(a, uint32(aS)+88)) = z
	if A == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	g = B
	o = 1185
	goto c
M:
	P = m.G1
	Fn9710(m, P+35121, 1181, P+2355)
	a = m.M
	Fn9711(m, s, b+76, b+72, b+68)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[100])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if au == 0 {
		goto W
	}
	bB = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	f = bB
X:
	v = 1183
	w = 0
	if f == w {
		g = w
		o = v
		goto c
	}
	bD = m.G23
	if f == bD {
		goto C
	}
	bE = m.G24
	if f == bE {
		goto C
	}
	bF = m.G5
	if f != bF {
		goto Y
	}
C:
	bG = m.G23
	aw = base.B2i32(f == bG)
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if aw == 0 {
		goto e
	}
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[87])))
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[101])))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bH, Q, bI)
	a = m.M
	if l == 0 {
		goto aa
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if aA < 1073741824 {
		goto ab
	}
	bJ = m.G5
	if l != bJ {
		goto e
	}
t:
	bQ = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aE {
		goto ac
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aE + 1
ac:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aF {
		goto E
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aG
	if aG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto F
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aI
	if aI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	aL = *(*int32)(unsafe.Add(a, uint32(s)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = j
	if x == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
W:
	bC = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	f = bC
	goto X
Y:
	av = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= av {
		aw = av
		goto Z
	}
	g = f
	o = v
	goto c
H:
	if 1073741823 < S {
		goto I
	}
	aD = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bO = m.G5
	if n != bO {
		goto e
	}
	goto t
aa:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto ad
	}
	bK = m.G17
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aC, bL)
	a = m.M
	if bM == 0 {
		g = w
		o = v
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	R = Fn9729(m, Q)
	a = m.M
	if R == 0 {
		g = w
		o = v
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	n = R
	S = bN
	goto H
ab:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	n = l
	S = aB
	goto H
I:
	bP = m.G5
	if n != bP {
		goto e
	}
	goto t
	goto t
}
func Fn9967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, bv, b, ab, bw, N, bx, v, ac, ad, by, bz, bA, ae, O, af int32
	var f, bB, ag, ah, h, bC, ai, aj, ak, c, bD, al, am, i, an, ao int32
	var ap, D, bE, j, aq, bF, E, P, ar, as, at, au, w, o, av, aw int32
	var ax, x, ay, az, aA, aB, aC, aD, aE, aF, aG, y, bG, Q, k, bH int32
	var aH, R, aI, S, aJ, bI, F, l, n, aK, bJ, T, bK, z, aL, aM int32
	var bL, bM, bN, U, bO, bP, V, aN, aO, bQ, bR, p, aP, aQ, aR, aS int32
	var bS, W, bT, A, aT, aU, bU, bV, bW, X, aV, q, aW, aX, aY, B int32
	var aZ, G, a0, a1, a2, a3, a4, a5, a6, bX, a7, bY, a8, bZ, r, a9 int32
	var Y, Z, s, C, d, ba, bb, bc, bd, b0, b1, b2, b3, b4, aa, be int32
	var bf, b5, H, I, b6, b7, bg, b8, b9, ca, cb, t, bh, bi, bj, bk int32
	var bl, bm, bn, g, J, bo, bp, e, K, bq, br, bs, bt, bu, u int32
	L = 0
	bv = m.G0
	b = bv - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	ab = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[87])))
	N = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bw, N, bx)
	a = m.M
	if v == L {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	f = v
F:
	bB = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[103])))
	h = m.Env.X_PyType_Lookup(m, ag, ah)
	a = m.M
	if h == 0 {
		goto G
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bC)+136))
	if ai != 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		c = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
	c = h
o:
	bD = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[104])))
	i = m.Env.X_PyType_Lookup(m, al, am)
	a = m.M
	if i == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+136))
	if ao != 0 {
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = i
	aq = an
L:
	bF = m.G28
	if aq == bF {
		goto M
	}
	w = j
	o = 0
	av = b + 12
	aw = -2147483648
N:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	x = Fn9722(m, w, av, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if o == ax {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	if x == aC {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(y)+92))
	Q = bG
O:
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	if k == 0 {
		goto P
	}
	bH = m.G5
	if k != bH {
		goto Q
	}
P:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aH != 0 {
		Q = aH
		goto O
	}
	R = 0
	F = R
	l = R
	n = R
R:
	aK = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[87])))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[105])))
	bK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, T, bK)
	a = m.M
	if z == 0 {
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aL + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	p = z
U:
	aP = m.Env.PyObject_Size(m, p)
	a = m.M
	if aP == -1 {
		r = p
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aS = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[87])))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[106])))
	bT = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bS, W, bT)
	a = m.M
	if A == 0 {
		goto V
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aT + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	q = A
X:
	aW = m.Env.PyObject_Size(m, q)
	a = m.M
	if aW == -1 {
		r = q
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto t
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	B = m.Env.PyLong_FromSsize_t(m, aW+aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if B != 0 {
		goto Y
	}
	r = 0
a:
	Fn9694(m, r)
	a = m.M
	a9 = m.G1
	Fn9710(m, a9+6938, 1640, a9+2355)
	a = m.M
	Fn9711(m, y, b+28, b+24, b+20)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	C = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if C == 0 {
		I = s
		goto g
	}
	d = Fn9723(m, c, C, 0)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if d == 0 {
		I = s
		goto g
	}
	b0 = m.G23
	if d == b0 {
		goto w
	}
	b1 = m.G24
	if d == b1 {
		goto w
	}
	b2 = m.G5
	if d != b2 {
		goto Z
	}
w:
	b3 = m.G23
	aa = base.B2i32(d == b3)
aa:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if aa < 0 {
		I = s
		goto g
	}
	if aa != 0 {
		goto ab
	}
	b5 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9800(m, b5, Y, Z, s)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	I = H
g:
	Fn9712(m, y, l, F, n)
	a = m.M
	g = I
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J == 0 {
		e = g
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		e = g
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = g
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	bu = m.G1
	Fn9710(m, bu+6938, 1639, bu+2355)
	a = m.M
	u = 0
c:
	m.G0 = b + 32
	return u
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto y
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ad, bz)
	a = m.M
	if bA != 0 {
		goto ac
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	e = ae
	goto b
y:
	O = Fn9729(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	af = 0
	if O == af {
		e = af
		goto b
	}
	f = O
	goto F
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
j:
	g = 0
	goto d
ab:
	Fn9694(m, Y)
	a = m.M
	Fn9694(m, Z)
	a = m.M
	Fn9694(m, s)
	a = m.M
	Fn9712(m, y, l, F, n)
	a = m.M
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		u = bl
		goto c
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	u = bn
	goto c
k:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if t == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		u = B
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		u = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = B
	goto c
ad:
	b6 = m.G1
	b7 = m.Env.Py_EnterRecursiveCall(m, b6+10679)
	a = m.M
	if b7 != 0 {
		goto A
	}
	bg = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bg != 0 {
		t = bg
		goto k
	}
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 != 0 {
		goto A
	}
	b9 = m.G1
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+42561)
	a = m.M
A:
	t = 0
	goto k
B:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	r = aV
	goto a
G:
	bQ = m.G4
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetObject(m, bR, ah)
	a = m.M
	goto j
H:
	ak = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, h, f, ag)
	a = m.M
	if ak == 0 {
		goto j
	}
	c = ak
	goto o
f:
	V = 0
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		g = V
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		g = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = V
	goto d
I:
	bO = m.G4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetObject(m, bP, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto f
J:
	D = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, i, f, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = D
	aq = bE
	goto L
M:
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ae:
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto C
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	w = E
	o = P
	av = b + 8
	aw = 1
	goto N
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aI + 1
ag:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ + 1
ah:
	bI = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	F = k
	l = S
	n = bI
	goto R
S:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ai
	}
	bL = m.G17
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aM, bM)
	a = m.M
	if bN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	U = Fn9729(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	if U != 0 {
		p = U
		goto U
	}
	r = 0
	goto a
V:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto aj
	}
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aU, bV)
	a = m.M
	if bW == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	X = Fn9729(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	if X != 0 {
		q = X
		goto X
	}
	r = 0
	goto a
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+92))
	G = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = F
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	if G == a0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	bX = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[107])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(bY)+64))
	if a8 != 0 {
		goto ad
	}
	bZ = m.Env.PyObject_Call(m, c, a7, int32(0))
	a = m.M
	t = bZ
	goto k
Z:
	b4 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	aa = b4
	goto aa
}
func Fn10514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bf, b, bg, K, L, ab, N, bh, bi, n, C, bj, bk, bl, D int32
	var ac, O, o, bm, bn, bo, E, bp, bq, br, ad, ae, af, ag, ah, F int32
	var P, bs, bt, bu, ai, aj, bv, bw, d, ak, al, am, an, bx, by, c int32
	var ao, Q, ap, aq, ar, u, bz, R, p, bA, as, S, at, T, au, bB int32
	var q, r, s, x, y, k, av, bC, bD, aw, bE, bF, bG, h, ax, ay int32
	var az, bH, U, bI, z, aA, aB, bJ, bK, bL, aC, t, aD, aE, aF, aG int32
	var aH, aI, aJ, v, aK, bM, bN, bO, aL, aM, G, V, W, i, bP, aN int32
	var bQ, bR, j, bS, bT, bU, bV, bW, X, aO, aP, aQ, aR, aS, bX, aT int32
	var bY, aU, bZ, aV, b0, b1, A, aW, aX, aY, aZ, a0, a1, a2, a3, e int32
	var f, g, b2, b3, b4, H, a4, a5, a6, w, a7, a8, a9, b5, Y, Z int32
	var I, ba, bb, bc, l, J, bd, be, B int32
	var b6 int64
	_, _ = bl, br
	aa = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	bg = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == aa {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 92834
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 102944
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+102398, b)
	a = m.M
b:
	bb = m.G1
	Fn10340(m, bb+92786, 308, bb+2409)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		B = l
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		B = l
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		B = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	B = l
	goto d
f:
	bc = m.G1
	Fn10340(m, bc+92786, 309, bc+2409)
	a = m.M
	l = 0
	goto c
C:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ag = b + 68
	ah = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[109])))
	P = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[110])))
	if P != bs {
		goto E
	}
	ai = 24
F:
	aj = *(*int32)(unsafe.Add(a, uint32(F+ai)))
	if aj == 0 {
		goto o
	}
	bv = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, ag, -2147483646, 0)
	a = m.M
	d = bv
G:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if d == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
H:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto g
	}
	Q = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		aq = Q
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap
I:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if c == 0 {
		goto f
	}
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(u)+92))
	R = bz
J:
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	if p == 0 {
		goto K
	}
	bA = m.G5
	if p != bA {
		goto L
	}
K:
	as = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if as != 0 {
		R = as
		goto J
	}
	S = 0
	q = S
	r = S
	s = S
M:
	x = 311
	y = 0
	k = Fn10494(m, c, 1, y)
	a = m.M
	if k == y {
		a2 = y
		a3 = x
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bC = m.G9
	bD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[112])))
	if av == bC {
		goto N
	}
	bE = m.G33
	if av != bE {
		goto O
	}
N:
	bF = Fn10515(m, k, aw)
	a = m.M
	h = bF
P:
	if h != 0 {
		goto Q
	}
	e = 0
	f = k
	g = x
a:
	Fn10302(m, f)
	a = m.M
	Fn10302(m, e)
	a = m.M
	b2 = m.G69
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = Fn10489(m, u, b3)
	a = m.M
	if b4 == 0 {
		goto R
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+88))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = a4
	if H == a4 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	Fn10490(m, u, r, q, s)
	a = m.M
	w = c
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a7 <= 1073741823 {
		goto T
	}
	l = w
	goto c
U:
	if n == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto C
	}
	bm = m.G1
	bn = m.G6
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.Env.PyErr_SetString(m, bo, bm+42410)
	a = m.M
	goto f
m:
	if l2 != 1 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	O = D
	goto i
n:
	N = 0
	bh = m.G1
	bi = Fn10470(m, l3, l1+l2<<2, b+64, N, b+60, l2, K, bh+92834, N)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < N {
		goto U
	}
	if l2 != 0 {
		O = n
		goto i
	}
	if n != 0 {
		O = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 92834
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 102944
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, C+102398, b+32)
	a = m.M
	goto b
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto n
o:
	bw = m.Env.PyObject_VectorcallDict(m, F, ag, int32(-2147483646), int32(0))
	a = m.M
	d = bw
	goto G
E:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+85)))
	if bt&8 == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(P)+28))
	ai = bu
	goto F
L:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
X:
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
Y:
	bB = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	r = T
	s = bB
	goto M
r:
	if 1073741823 < Z {
		l = I
		goto c
	}
	ba = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	if ba != 0 {
		l = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	l = I
	goto c
R:
	Fn10490(m, u, r, q, s)
	a = m.M
	a9 = m.G1
	Fn10340(m, a9+92786, g, a9+2409)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = c
	Z = b5
	I = 0
	goto r
q:
	e = 0
	f = a2
	g = a3
	goto a
O:
	bG = m.Env.PyObject_GetItem(m, k, aw)
	a = m.M
	h = bG
	goto P
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[113])))
	U = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[114])))
	bI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bH, U, bI)
	a = m.M
	if z == 0 {
		goto Z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		t = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
	t = z
t:
	aD = Fn10516(m, h, t)
	a = m.M
	if 0 <= aD {
		goto aa
	}
	e = h
	f = t
	g = x
	goto a
Z:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ab
	}
	bJ = m.G17
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aB, bK)
	a = m.M
	if bL == 0 {
		e = h
		f = y
		g = x
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aC = Fn10347(m, U)
	a = m.M
	if aC == 0 {
		e = h
		f = y
		g = x
		goto a
	}
	t = aC
	goto t
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if aD != 0 {
		goto ac
	}
	A = c
e:
	if r == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	w = A
	goto S
ac:
	aI = 312
	aJ = 0
	v = Fn10494(m, c, 1, aJ)
	a = m.M
	if v == 0 {
		e = aJ
		f = 0
		g = aI
		goto a
	}
	aK = 0
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[112])))
	bO = m.Env.PyObject_DelItem(m, v, bN)
	a = m.M
	if bO < aK {
		e = aK
		f = v
		g = aI
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	G = 313
	V = 0
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == V {
		a2 = V
		a3 = G
		goto q
	}
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		e = 0
		f = W
		g = G
		goto a
	}
	bP = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aN {
		goto ad
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aN + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = W
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bR
	j = m.Env.PyObject_RichCompare(m, c, i, int32(2))
	a = m.M
	if j == 0 {
		e = i
		f = V
		g = G
		goto a
	}
	bS = m.G23
	if j == bS {
		goto x
	}
	bT = m.G24
	if j == bT {
		goto x
	}
	bU = m.G5
	if j != bU {
		goto ae
	}
x:
	bV = m.G23
	X = base.B2i32(j == bV)
af:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aQ = 0
	if X < aQ {
		e = i
		f = aQ
		g = G
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if X != 0 {
		goto ag
	}
	A = c
	goto e
ae:
	bW = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	X = bW
	goto af
ag:
	bX = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aT {
		goto ah
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aT + 1
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = m.G5
	if 1073741823 < aU {
		A = bZ
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	b0 = m.G5
	if aV != 0 {
		A = b0
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b1 = m.G5
	A = b1
	goto e
T:
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	Y = w
	Z = a8
	I = w
	goto r
}
func Fn10524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bX, e, aH, bY, ap, bZ, E, aI, aJ, b0, b1, b2, aK, F, aL, b3 int32
	var aq, b4, G, aM, aN, b5, b6, b7, aO, W, aP, d, aQ, b8, ar, b9 int32
	var H, aR, aS, ca, cb, cc, aT, I, aU, cd, as, ce, J, aV, aW, cf int32
	var cg, ch, aX, X, i, aY, ci, at, cj, K, aZ, a0, ck, cl, cm, a1 int32
	var L, a2, cn, au, co, N, a3, a4, cp, cq, cr, a5, Y, O, b, av int32
	var a6, a7, a8, j, aw, k, a9, cs, c, ba, bb, ct, cu, bc, cv, cw int32
	var cx, cy, cz, P, cA, cB, cC, cD, ax, bd, be, bf, cE, cF, cG, f int32
	var bg, g, bh, bi, bj, bk, bl, bm, bn, cH, bo, cI, bp, cJ, cK, bq int32
	var br, cL, bs, cM, bt, cN, cO, bu, bv, bw, bx, by, bz, bA, bB, cP int32
	var cQ, cR, cS, bC, bD, bE, bF, Z, aa, ab, ac, Q, R, ay, l, s int32
	var t, u, v, bG, bH, h, ad, w, ae, af, ag, ah, ai, aj, bI, bJ int32
	var az, aA, aB, aC, aD, aE, aF, x, y, z, A, B, C, D, bK, bL int32
	var n, S, o, ak, T, U, bM, bN, bO, bP, bQ, aG, al, am, an, ao int32
	var bR, bS, p, q, r, bT, bU, bV, bW, V int32
	_, _, _ = cy, cD, cG
	bX = m.G0
	e = bX - 48
	m.G0 = e
	aH = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[113])))
	ap = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[115])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bY, ap, bZ)
	a = m.M
	if E == 0 {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		F = E
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aI + 1
	F = E
m:
	aL = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[113])))
	aq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[116])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, b3, aq, b4)
	a = m.M
	if G == 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		W = G
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
	W = G
n:
	aP = 0
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto H
	}
	l = F
	s = W
	t = aP
	u = 0
	v = 436
a:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	h = 0
	if s == h {
		az = h
		aA = h
		aB = t
		aC = u
		aD = v
		aE = h
		aF = h
		goto I
	}
	ad = h
	w = s
	ae = h
	af = t
	ag = u
	ah = v
	ai = h
	aj = h
d:
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	az = ad
	aA = ai
	aB = af
	aC = ag
	aD = ah
	aE = ae
	aF = aj
I:
	if aC == 0 {
		n = az
		S = aA
		o = aB
		ak = aD
		T = aE
		U = aF
		goto e
	}
	x = az
	y = aA
	z = aB
	A = aC
	B = aD
	C = aE
	D = aF
f:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		n = x
		S = y
		o = z
		ak = B
		T = C
		U = D
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		n = x
		S = y
		o = z
		ak = B
		T = C
		U = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = x
	S = y
	o = z
	ak = B
	T = C
	U = D
e:
	if o == 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	bQ = m.G1
	Fn10340(m, bQ+46204, ak, bQ+2409)
	a = m.M
	aG = 0
	if T == aG {
		p = aG
		q = S
		r = U
		goto i
	}
	al = aG
	am = S
	an = T
	ao = U
J:
	bR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bR {
		p = al
		q = am
		r = ao
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bS
	if bS != 0 {
		p = al
		q = am
		r = ao
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	p = al
	q = am
	r = ao
i:
	if r == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if q == 0 {
		V = p
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		V = p
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		V = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	V = p
b:
	m.G0 = e + 48
	return V
q:
	ay = 0
	l = F
	s = ay
	t = ay
	u = ay
	v = 436
	goto a
r:
	R = 0
	x = R
	y = R
	z = R
	A = d
	B = 437
	C = R
	D = R
	goto f
s:
	Q = 0
	ad = Q
	w = I
	ae = Q
	af = Q
	ag = d
	ah = 437
	ai = Q
	aj = Q
	goto d
t:
	ac = 0
	x = ac
	y = ac
	z = i
	A = d
	B = 438
	C = ac
	D = ac
	goto f
u:
	l = L
	s = 0
	t = i
	u = d
	v = 438
	goto a
c:
	ad = Z
	w = b
	ae = b
	af = 0
	ag = aa
	ah = ab
	ai = j
	aj = k
	goto d
v:
	bF = 0
	ad = bF
	w = b
	ae = b
	af = bF
	ag = bD
	ah = bE
	ai = g
	aj = f
	goto d
w:
	al = bC
	am = j
	an = b
	ao = k
	goto J
x:
	cP = m.G1
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+59857)
	a = m.M
	cS = m.G5
	Z = cS
	aa = 0
	ab = 440
	goto c
y:
	bB = m.G1
	Fn10340(m, bB+46204, 436, bB+2409)
	a = m.M
	V = 0
	goto b
F:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto K
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b1)
	a = m.M
	if b2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	aK = Fn10347(m, ap)
	a = m.M
	if aK == 0 {
		goto y
	}
	F = aK
	goto m
G:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto L
	}
	b5 = m.G17
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aN, b6)
	a = m.M
	if b7 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aO = Fn10347(m, aq)
	a = m.M
	if aO == 0 {
		goto q
	}
	W = aO
	goto n
H:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	aQ = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[113])))
	ar = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[117])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ar, b9)
	a = m.M
	if H == 0 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		I = H
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
	I = H
z:
	aU = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[113])))
	as = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[118])))
	ce = *(*int32)(unsafe.Add(a, uint32(as)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cd, as, ce)
	a = m.M
	if J == 0 {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aV {
		X = J
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aV + 1
	X = J
A:
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i != 0 {
		goto O
	}
	l = X
	s = I
	t = aP
	u = d
	v = 437
	goto a
M:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto P
	}
	ca = m.G17
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aS, cb)
	a = m.M
	if cc == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aT = Fn10347(m, ar)
	a = m.M
	if aT == 0 {
		goto r
	}
	I = aT
	goto z
N:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto Q
	}
	cf = m.G17
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aW, cg)
	a = m.M
	if ch == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	aX = Fn10347(m, as)
	a = m.M
	if aX == 0 {
		goto s
	}
	X = aX
	goto A
O:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	aY = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[113])))
	at = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[119])))
	cj = *(*int32)(unsafe.Add(a, uint32(at)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ci, at, cj)
	a = m.M
	if K == 0 {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aZ {
		L = K
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ + 1
	L = K
B:
	a2 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[113])))
	au = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[120])))
	co = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cn, au, co)
	a = m.M
	if N == 0 {
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		Y = N
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a3 + 1
	Y = N
C:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto T
	}
	l = L
	s = Y
	t = i
	u = d
	v = 438
	goto a
R:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto U
	}
	ck = m.G17
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, a0, cl)
	a = m.M
	if cm == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	a1 = Fn10347(m, at)
	a = m.M
	if a1 == 0 {
		goto t
	}
	L = a1
	goto B
S:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto V
	}
	cp = m.G17
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, a4, cq)
	a = m.M
	if cr == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	a5 = Fn10347(m, au)
	a = m.M
	if a5 == 0 {
		goto u
	}
	Y = a5
	goto C
T:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = L
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		av = 0
		x = O
		y = av
		z = i
		A = d
		B = 436
		C = av
		D = av
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a6 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 1
W:
	a7 = 0
	a8 = -1
	j = a7
	aw = b + 16
	k = a7
X:
	a9 = a8 + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cs <= a9 {
		goto Y
	}
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
Z:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G29
	if bb == ct {
		goto aa
	}
	cu = m.G5
	if c == cu {
		goto x
	}
	bc = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bc + 58022
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cv
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, bc+21363, e+32)
	a = m.M
ab:
	Z = c
	aa = 0
	ab = 440
	goto c
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	by = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		bC = by
		goto w
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	bC = bA
	goto w
ac:
	bD = bv
	bE = 442
	goto v
ad:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
ae:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bh + 1
af:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if k == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	cH = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[121])))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if bp == 0 {
		goto ag
	}
	cJ = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, f, bo, g)
	a = m.M
	bq = cJ
ah:
	br = 0
	if br <= bq {
		goto ai
	}
	bD = br
	bE = 441
	goto v
aj:
	ax = 0
	bd = 440
	if P < ax {
		Z = c
		aa = ax
		ab = bd
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	be = m.G1
	if P == 1 {
		goto ak
	}
	bf = 21592
al:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = be + bf
	cE = m.G35
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, be+44210, e+16)
	a = m.M
	Z = c
	aa = ax
	ab = bd
	goto c
aa:
	cz = m.G5
	if c == cz {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P == 2 {
		goto ad
	}
	if P < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	cA = m.G1
	cB = m.G35
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+102482, e)
	a = m.M
	goto ab
ak:
	bf = 102944
	goto al
ag:
	cK = m.Env.PyObject_SetAttr(m, f, bo, g)
	a = m.M
	bq = cK
	goto ah
ai:
	cL = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[122])))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if bt == 0 {
		goto am
	}
	cN = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, g, bs, f)
	a = m.M
	bu = cN
an:
	bv = 0
	if bv <= bu {
		a8 = a9
		j = g
		aw = aw + 4
		k = f
		goto X
	}
	goto ac
am:
	cO = m.Env.PyObject_SetAttr(m, g, bs, f)
	a = m.M
	bu = cO
	goto an
}
func Fn11163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bz, b, ak, P, Q, al, R, am, S, an, T, bA, bB, ao, bC int32
	var ap, bD, aq, u, bE, U, bF, v, ar, V, W, as, X, at, bG, au int32
	var bH, av, n, bI, aw, ax, bJ, bK, bL, d, Y, Z, l, bM, aa, i int32
	var bN, ay, ab, az, ac, aA, bO, ad, f, g, bP, aB, bQ, aC, bR, bS int32
	var e, aD, aE, aF, aG, bT, bU, bV, bW, c, aH, aI, aJ, bX, bY, o int32
	var p, aK, aL, ae, af, aM, aN, w, h, j, x, ag, k, aO, aP, aQ int32
	var aR, bZ, aS, aT, b0, b1, b2, y, z, aU, aV, aW, aX, aY, ah, ai int32
	var A, aj, B, C, D, aZ, E, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var F, a9, ba, bb, bc, bd, be, bf, bg, q, r, s, bh, bi, bj, bk int32
	var G, bl, bm, H, bn, bo, I, bp, bq, br, J, b3, b4, b5, K, bs int32
	var bt, L, bu, bv, N, bw, bx, by, t int32
	var b6, b7 int64
	_, _, _ = bI, bL, b5
	O = 0
	bz = m.G0
	b = bz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ak = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == O {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 9858
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	bI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aw = n + 4913
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 2 {
		goto K
	}
	ax = 3
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+102398, b)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	by = m.G1
	Fn10991(m, by+9725, 160, by+2375)
	a = m.M
	t = 0
c:
	m.G0 = b + 96
	return t
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 9858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21592
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, J+102398, b+32)
	a = m.M
	goto e
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aa = bM
M:
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	if i == 0 {
		goto N
	}
	bN = m.G5
	if i != bN {
		goto O
	}
N:
	ay = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ay != 0 {
		aa = ay
		goto M
	}
	ab = 0
	ad = ab
	f = ab
	g = ab
P:
	bP = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[125])))
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aC == 0 {
		goto Q
	}
	bR = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	e = bR
R:
	if e == 0 {
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if aF == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto B
	}
	bT = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	c = bT
C:
	if c == 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
S:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G28
	if bX != bY {
		w = -2147483648
		h = 0
		j = c
		x = b + 68
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
T:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aL + 1
U:
	ae = 1
	af = b + 64
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		w = ae
		h = p
		j = o
		x = af
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		w = ae
		h = p
		j = o
		x = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = ae
	h = p
	j = o
	x = af
h:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	k = Fn10989(m, j, x, w, ag)
	a = m.M
	if h == ag {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if k != 0 {
		goto V
	}
	a6 = c
	a7 = 166
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ad
	if F == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bf = m.G1
	Fn10991(m, bf+9725, a7, bf+2375)
	a = m.M
	bg = 0
	q = a6
	r = bg
	s = bg
X:
	if q == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		t = s
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		t = s
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	t = s
	goto c
v:
	switch l2 + -2 {
	case 0:
		V = O
		goto F
	case 1:
		goto Y
	default:
		goto H
	}
w:
	T = 0
	bA = m.G1
	bB = Fn11118(m, l3, l1+l2<<2, b+64, T, b+80, l2, P, bA+9858, T)
	a = m.M
	if bB < T {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		u = ao
		goto Z
	}
	bC = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ap {
		goto aa
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap + 1
aa:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	u = aq
Z:
	if 1 < uint32(l2) {
		d = u
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bE == 0 {
		br = l2
		goto z
	}
	U = l2 + 1
	if U == 2 {
		d = u
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+80+U<<2)))
	if bF == 0 {
		br = U
		goto z
	}
	d = u
	goto a
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	goto w
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto x
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto y
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if V != 0 {
		d = V
		goto a
	}
	bG = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < au {
		goto ag
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = au + 1
ag:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	d = av
	goto a
Y:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	V = v
	goto F
I:
	aw = n + 5666
	goto J
K:
	ax = 2
	goto L
O:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
ai:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
aj:
	bO = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	ad = i
	f = ac
	g = bO
	goto P
Q:
	bS = m.Env.PyObject_GetAttr(m, Z, aB)
	a = m.M
	e = bS
	goto R
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ad
	if E == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	q = D
	r = B
	s = C
	goto X
t:
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
	B = ai
	C = A
	D = ah
	goto d
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= aY {
		B = k
		C = k
		D = c
		goto d
	}
	ah = c
	ai = k
	A = k
	aj = aY
	goto t
A:
	Fn10961(m, e)
	a = m.M
	b0 = m.G31
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = Fn11119(m, l, b1)
	a = m.M
	if b2 != 0 {
		goto al
	}
	a6 = 0
	a7 = 162
	goto W
B:
	if aE == 0 {
		goto am
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if bU != 0 {
		bV = Fn11144(m, e, Y)
		a = m.M
		c = bV
		goto C
	}
am:
	bW = Fn11145(m, e, Y)
	a = m.M
	c = bW
	goto C
V:
	bZ = m.G5
	if k != bZ {
		goto ak
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = m.G5
	if aS < 1073741824 {
		ah = c
		ai = aT
		A = d
		aj = aS
		goto t
	}
	B = aT
	C = d
	D = c
	goto d
al:
	y = *(*int32)(unsafe.Add(a, uint32(l)+88))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = z
	if y == z {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX < 1073741824 {
		ah = aW
		ai = z
		A = d
		aj = aX
		goto t
	}
	B = z
	C = d
	D = aW
	goto d
}
func Fn11175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bx, b, by, Q, R, ae, S, bz, bA, j, G, bB, bC, bD, H int32
	var af, u, T, k, l, ag, n, bE, ah, bF, ai, bG, bH, f, aj, ak int32
	var bI, bJ, c, al, U, am, an, ao, ap, bK, bL, aq, ar, I, as, bM int32
	var at, V, au, av, v, bN, bO, bP, bQ, aw, ax, bR, bS, bT, J, ay int32
	var W, az, X, aA, aB, w, x, aC, aD, e, aE, aF, bU, Y, h, o int32
	var bV, bW, aG, aH, aI, aJ, aK, d, g, aL, aM, aN, aO, aP, bX, bY int32
	var y, z, aQ, aR, Z, aa, aS, aT, p, i, K, L, ab, q, aU, aV int32
	var aW, aX, aY, aZ, a0, N, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bZ, bb, bc, b0, b1, b2, bd, A, be, bf, bg, bh, bi, bj, bk, bl int32
	var ac, B, C, D, E, bm, bn, r, s, t, bo, bp, bq, br, O, bs int32
	var bt, bu, bv, P, b3, b4, b5, bw, F int32
	var b6 int64
	_, _, _, _, _ = bD, bQ, bT, b2, b5
	ad = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	by = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	if l3 == ad {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 41317
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 102944
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, P+102398, b+48)
	a = m.M
b:
	bw = m.G1
	Fn10991(m, bw+41246, 204, bw+2375)
	a = m.M
	F = 0
c:
	m.G0 = b + 112
	return F
G:
	if j == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	T = 0
	k = T
	l = T
	ag = 1
	n = T
H:
	bE = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[125])))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ai == 0 {
		goto I
	}
	bG = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, u, ah)
	a = m.M
	f = bG
J:
	if f == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
K:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bJ, b+104, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto g
	}
	U = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		an = U
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto g
	}
	an = am
L:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if c == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G29
	if ap == bK {
		goto M
	}
	bL = m.G12
	if ap != bL {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq != 2 {
		v = aq
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		at = ar
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = bM
O:
	V = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if au <= 1073741823 {
		X = V
		aA = au
		aB = I
		goto s
	}
	w = V
	x = I
t:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = w
		g = x
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = w
		aJ = c
		aK = x
		goto u
	}
	d = w
	g = x
d:
	if l == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
P:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G28
	if bX == bY {
		goto Q
	}
	p = d
	i = 0
	K = -2147483648
	L = b + 108
j:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	q = Fn10989(m, p, L, K, ab)
	a = m.M
	if i == ab {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q != 0 {
		goto R
	}
	a5 = 207
	a6 = n
S:
	a7 = m.G1
	Fn10991(m, a7+41246, a5, a7+2375)
	a = m.M
	B = d
	C = 0
	D = g
	E = a6
w:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		r = B
		s = C
		t = E
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		r = B
		s = C
		t = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = B
	s = C
	t = E
l:
	if r == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		F = s
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		F = s
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		F = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = s
	goto c
p:
	if l2 != 1 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	u = H
	goto f
q:
	S = 0
	bz = m.G1
	bA = Fn11118(m, l3, l1+l2<<2, b+104, S, b+100, l2, Q, bz+41317, S)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bA < S {
		goto G
	}
	if l2 != 0 {
		u = j
		goto f
	}
	if j != 0 {
		u = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 41317
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 102944
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+102398, b+80)
	a = m.M
	goto b
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto q
a:
	bl = m.G1
	Fn10991(m, bl+41246, 206, bl+2375)
	a = m.M
	ac = 0
	if l == ac {
		r = k
		s = ac
		t = n
		goto l
	}
	B = k
	C = ac
	D = l
	E = n
	goto w
x:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto a
e:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto a
	}
	bk = c
	goto x
y:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if A == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto a
	}
	bk = A
	goto x
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bZ = Fn11158(m)
	a = m.M
	if bZ != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	bb = m.G1
	if h != 0 {
		goto W
	}
	bc = 21592
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + bc
	b0 = m.G35
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bb+44210, b+32)
	a = m.M
V:
	bd = 0
	if h == bd {
		goto a
	}
	A = bd
	goto y
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	A = e
	goto y
Z:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto aa
	}
	a5 = 209
	a6 = q
	goto S
I:
	bH = m.Env.PyObject_GetAttr(m, u, ah)
	a = m.M
	f = bH
	goto J
u:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = aI
	g = aK
	goto d
N:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	h = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if h != 0 {
		goto ab
	}
	a8 = 0
	goto A
s:
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
	w = X
	x = aB
	goto t
ac:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
ad:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741824 <= az {
		w = W
		x = J
		goto t
	}
	X = W
	aA = az
	aB = J
	goto s
r:
	if v < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bN = m.G1
	bO = m.G35
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+102482, b)
	a = m.M
	goto e
M:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av == 2 {
		goto ac
	}
	v = av
	goto r
ae:
	if v < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aw = m.G1
	if v == 1 {
		goto af
	}
	ax = 21592
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw + ax
	bR = m.G35
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aw+44210, b+16)
	a = m.M
	goto e
af:
	ax = 102944
	goto ag
ab:
	o = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if o == 0 {
		a8 = 1
		goto A
	}
	bV = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bW = Fn11161(m, bV)
	a = m.M
	if bW < 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		d = o
		g = h
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		d = o
		g = h
		goto d
	}
	aI = o
	aJ = e
	aK = h
	goto u
Q:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
ai:
	Z = 1
	aa = b + 104
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		p = y
		i = z
		K = Z
		L = aa
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		p = y
		i = z
		K = Z
		L = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = y
	i = z
	K = Z
	L = aa
	goto j
R:
	if ag&1 != 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	a0 = m.G5
	if q == a0 {
		k = d
		l = g
		ag = 0
		n = a0
		goto H
	}
	goto Z
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = g
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a2 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = q
	B = d
	C = N
	D = g
	E = q
	goto w
W:
	bc = 102944
	goto X
}
func Fn11204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bx, b, by, Q, R, ae, S, bz, bA, j, G, bB, bC, bD, H int32
	var af, u, T, k, l, ag, n, bE, ah, bF, ai, bG, bH, f, aj, ak int32
	var bI, bJ, c, al, U, am, an, ao, ap, bK, bL, aq, ar, I, as, bM int32
	var at, V, au, av, v, bN, bO, bP, bQ, aw, ax, bR, bS, bT, J, ay int32
	var W, az, aA, aB, X, w, x, aC, aD, e, aE, aF, bU, Y, h, o int32
	var bV, bW, aG, aH, aI, aJ, aK, d, g, aL, aM, aN, aO, aP, bX, bY int32
	var y, z, aQ, aR, Z, aa, aS, aT, p, i, K, L, ab, q, aU, aV int32
	var aW, aX, aY, aZ, a0, N, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bZ, bb, bc, b0, b1, b2, bd, A, be, bf, bg, bh, bi, bj, bk, bl int32
	var ac, B, C, D, E, bm, bn, r, s, t, bo, bp, bq, br, O, bs int32
	var bt, bu, bv, P, b3, b4, b5, bw, F int32
	var b6 int64
	_, _, _, _, _ = bD, bQ, bT, b2, b5
	ad = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	by = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	if l3 == ad {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 41317
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 102944
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, P+102398, b+48)
	a = m.M
b:
	bw = m.G1
	Fn10991(m, bw+41212, 397, bw+2375)
	a = m.M
	F = 0
c:
	m.G0 = b + 112
	return F
G:
	if j == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	T = 0
	k = T
	l = T
	ag = 1
	n = T
H:
	bE = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[125])))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ai == 0 {
		goto I
	}
	bG = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, u, ah)
	a = m.M
	f = bG
J:
	if f == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
K:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bJ, b+104, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto g
	}
	U = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		an = U
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto g
	}
	an = am
L:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if c == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G29
	if ap == bK {
		goto M
	}
	bL = m.G12
	if ap != bL {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq != 2 {
		v = aq
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		at = ar
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = bM
O:
	V = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if au <= 1073741823 {
		aA = I
		aB = au
		X = V
		goto s
	}
	w = I
	x = V
t:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = w
		g = x
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = w
		aJ = c
		aK = x
		goto u
	}
	d = w
	g = x
d:
	if k == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
P:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G28
	if bX == bY {
		goto Q
	}
	p = d
	i = 0
	K = -2147483648
	L = b + 108
j:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	q = Fn10989(m, p, L, K, ab)
	a = m.M
	if i == ab {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q != 0 {
		goto R
	}
	a5 = 400
	a6 = n
S:
	a7 = m.G1
	Fn10991(m, a7+41212, a5, a7+2375)
	a = m.M
	B = g
	C = 0
	D = d
	E = a6
w:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		r = B
		s = C
		t = E
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		r = B
		s = C
		t = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = B
	s = C
	t = E
l:
	if r == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		F = s
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		F = s
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		F = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = s
	goto c
p:
	if l2 != 1 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	u = H
	goto f
q:
	S = 0
	bz = m.G1
	bA = Fn11118(m, l3, l1+l2<<2, b+104, S, b+100, l2, Q, bz+41317, S)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bA < S {
		goto G
	}
	if l2 != 0 {
		u = j
		goto f
	}
	if j != 0 {
		u = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 41317
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 102944
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+102398, b+80)
	a = m.M
	goto b
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto q
a:
	bl = m.G1
	Fn10991(m, bl+41212, 399, bl+2375)
	a = m.M
	ac = 0
	if k == ac {
		r = l
		s = ac
		t = n
		goto l
	}
	B = l
	C = ac
	D = k
	E = n
	goto w
x:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto a
e:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto a
	}
	bk = c
	goto x
y:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if A == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto a
	}
	bk = A
	goto x
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bZ = Fn11158(m)
	a = m.M
	if bZ != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	bb = m.G1
	if h != 0 {
		goto W
	}
	bc = 21592
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + bc
	b0 = m.G35
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bb+44210, b+32)
	a = m.M
V:
	bd = 0
	if h == bd {
		goto a
	}
	A = bd
	goto y
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	A = e
	goto y
Z:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto aa
	}
	a5 = 402
	a6 = q
	goto S
I:
	bH = m.Env.PyObject_GetAttr(m, u, ah)
	a = m.M
	f = bH
	goto J
u:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = aI
	g = aK
	goto d
N:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	h = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if h != 0 {
		goto ab
	}
	a8 = 0
	goto A
s:
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
	w = aA
	x = X
	goto t
ac:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
ad:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741824 <= az {
		w = J
		x = W
		goto t
	}
	aA = J
	aB = az
	X = W
	goto s
r:
	if v < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bN = m.G1
	bO = m.G35
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+102482, b)
	a = m.M
	goto e
M:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av == 2 {
		goto ac
	}
	v = av
	goto r
ae:
	if v < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aw = m.G1
	if v == 1 {
		goto af
	}
	ax = 21592
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw + ax
	bR = m.G35
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aw+44210, b+16)
	a = m.M
	goto e
af:
	ax = 102944
	goto ag
ab:
	o = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if o == 0 {
		a8 = 1
		goto A
	}
	bV = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bW = Fn11161(m, bV)
	a = m.M
	if bW < 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		d = h
		g = o
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		d = h
		g = o
		goto d
	}
	aI = h
	aJ = e
	aK = o
	goto u
Q:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
ai:
	Z = 1
	aa = b + 104
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		p = y
		i = z
		K = Z
		L = aa
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		p = y
		i = z
		K = Z
		L = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = y
	i = z
	K = Z
	L = aa
	goto j
R:
	if ag&1 != 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	a0 = m.G5
	if q == a0 {
		k = d
		l = g
		ag = 0
		n = a0
		goto H
	}
	goto Z
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = q
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = g
	B = g
	C = N
	D = d
	E = q
	goto w
W:
	bc = 102944
	goto X
}
func Fn11531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, q, bc, r, T, C, U, D, V, E, W, F, X, G, Y int32
	var H, Z, bd, be, I, aa, J, ab, K, ac, L, ad, N, ae, O, af int32
	var s, bf, bg, bh, bi, bj, ag, P, ah, Q, bk, ai, aj, R, g, h int32
	var bl, bm, bn, bo, ak, bp, al, i, j, k, l, d, c, bq, am, br int32
	var bs, an, ao, bt, ap, bu, aq, bv, bw, ar, bx, as, by, at, bz, bA int32
	var au, bB, av, bC, aw, bD, bE, ax, bF, ay, bG, az, bH, bI, aA, bJ int32
	var aB, bK, aC, bL, bM, e, t, bN, aD, bO, aE, bP, bQ, aF, u, aG int32
	var aH, aI, aJ, aK, f, aL, n, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, o, v, bR, bS, bT, w, aY, aZ, x, a0, a1, y, a2 int32
	var a3, z, a4, a5, A, a6, a7, B, a8, a9, ba, p int32
	var S, bU, bV, bW int64
	_, _ = bh, bT
	bb = m.G0
	b = bb - 128
	m.G0 = b
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	q = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bU = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto p
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, s+102398, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	ba = m.G1
	Fn11252(m, ba+77696, 902, ba+2891)
	a = m.M
	p = 0
e:
	m.G0 = b + 128
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, v+102398, b+32)
	a = m.M
	goto c
C:
	o = h + 2
	goto b
D:
	o = h + 3
	goto b
f:
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[132])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+116))
	j = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if am == 0 {
		goto E
	}
	br = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, d)
	a = m.M
	an = br
F:
	ao = 0
	if ao <= an {
		goto G
	}
	f = 903
a:
	aL = m.G1
	Fn11252(m, aL+77696, f, aL+2891)
	a = m.M
	n = ao
v:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if d == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if i == 0 {
		p = n
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		p = n
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		p = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = n
	goto e
x:
	ag = (2 - l2) & 3
	if ag == 0 {
		R = l2
		goto H
	}
	P = b + 96 + l2<<2
	ah = ag
	Q = l2
I:
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if bk == 0 {
		o = Q
		goto b
	}
	ai = Q + 1
	aj = ah + -1
	if aj != 0 {
		P = P + 4
		ah = aj
		Q = ai
		goto I
	}
	R = ai
H:
	if uint32(l2+-3) < 3 {
		goto f
	}
	g = b + 96 + R<<2
	h = R
J:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl == 0 {
		o = h
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bm != 0 {
		goto K
	}
	o = h + 1
	goto b
z:
	bi = m.G1
	bj = Fn11405(m, l3, T, b+64, b+96, l2, r, bi+78734)
	a = m.M
	if bj < 0 {
		goto c
	}
	goto x
p:
	if l2 != 6 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	goto f
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	bd = m.G1
	be = Fn11405(m, l3, T, b+64, b+96, l2, r, bd+78734)
	a = m.M
	if be < 0 {
		goto c
	}
	if 5 < uint32(l2) {
		goto f
	}
	goto x
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto s
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	goto t
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	goto u
K:
	bn = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bn == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bo == 0 {
		goto D
	}
	ak = h + 4
	if ak != 6 {
		g = g + 16
		h = ak
		goto J
	}
	goto f
E:
	bs = m.Env.PyObject_SetAttr(m, c, al, d)
	a = m.M
	an = bs
	goto F
G:
	bt = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[133])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if aq == 0 {
		goto X
	}
	bv = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, l)
	a = m.M
	ar = bv
Y:
	if 0 <= ar {
		goto Z
	}
	f = 904
	goto a
X:
	bw = m.Env.PyObject_SetAttr(m, c, ap, l)
	a = m.M
	ar = bw
	goto Y
Z:
	bx = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[134])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if at == 0 {
		goto aa
	}
	bz = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, k)
	a = m.M
	au = bz
ab:
	if 0 <= au {
		goto ac
	}
	f = 905
	goto a
aa:
	bA = m.Env.PyObject_SetAttr(m, c, as, k)
	a = m.M
	au = bA
	goto ab
ac:
	bB = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[135])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if aw == 0 {
		goto ad
	}
	bD = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, j)
	a = m.M
	ax = bD
ae:
	if 0 <= ax {
		goto af
	}
	f = 906
	goto a
ad:
	bE = m.Env.PyObject_SetAttr(m, c, av, j)
	a = m.M
	ax = bE
	goto ae
af:
	bF = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[136])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if az == 0 {
		goto ag
	}
	bH = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, i)
	a = m.M
	aA = bH
ah:
	if 0 <= aA {
		goto ai
	}
	f = 907
	goto a
ag:
	bI = m.Env.PyObject_SetAttr(m, c, ay, i)
	a = m.M
	aA = bI
	goto ah
ai:
	bJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[137])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aC == 0 {
		goto aj
	}
	bL = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	e = bL
ak:
	t = 908
	if e == 0 {
		f = t
		goto a
	}
	bN = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[137])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if aE == 0 {
		goto al
	}
	bP = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, e)
	a = m.M
	aF = bP
am:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF < 0 {
		goto an
	}
	if 1073741823 < u {
		goto y
	}
	aG = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		n = aH
		goto v
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	n = aJ
	goto v
aj:
	bM = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	e = bM
	goto ak
al:
	bQ = m.Env.PyObject_SetAttr(m, c, aD, e)
	a = m.M
	aF = bQ
	goto am
an:
	if 1073741823 < u {
		f = t
		goto a
	}
	aK = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = t
	goto a
}
func Fn11542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, bd, b, be, C, D, O, bf, bg, n, v, bh, bi, bj, w, P int32
	var c, Q, bk, E, bl, s, R, x, bm, bn, bo, S, T, U, bp, bq int32
	var br, V, W, e, bs, X, bt, Y, bu, bv, p, bw, bx, F, G, Z int32
	var aa, ab, ac, ad, t, q, ae, o, af, ag, ah, ai, aj, ak, by, al int32
	var bz, am, bA, bB, an, ao, ap, aq, bC, ar, bD, as, bE, bF, g, at int32
	var au, av, bG, bH, h, aw, H, ax, ay, az, bI, aA, bJ, aB, bK, bL int32
	var d, aC, bM, bN, aD, I, bO, aE, aF, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, J, aG, aH, i, aI, aJ, aK, bX, f, aL, aM, bY, aN, bZ, aO int32
	var b0, b1, aP, aQ, aR, aS, b2, b3, r, aT, aU, y, aV, aW, z, aX int32
	var aY, aZ, a0, a1, a2, A, a3, K, a4, a5, a6, L, j, k, a7, a8 int32
	var l, B, a9, ba, u int32
	var b4, b5, b6, bb, bc int64
	var b7 float64
	_, _ = bj, bo
	N = 0
	bd = m.G0
	b = bd - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	be = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == N {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 31176
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 102944
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, x+102398, b)
	a = m.M
b:
	W = m.G1
	Fn11252(m, W+31157, 1030, W+2891)
	a = m.M
	u = 0
f:
	m.G0 = b + 64
	return u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		u = l
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		u = l
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		u = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = l
	goto f
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		l = j
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto e
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	a6 = m.G1
	Fn11252(m, a6+31157, a3, a6+2891)
	a = m.M
	L = 0
	if K == L {
		l = L
		goto e
	}
	j = L
	k = K
	goto c
o:
	a2 = m.G1
	Fn11252(m, a2+31157, a1, a2+2891)
	a = m.M
	j = 0
	k = h
	goto c
d:
	if f != 0 {
		goto A
	}
	A = d
	a3 = 1038
	K = h
	goto m
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aE != 0 {
		goto C
	}
	aK = aJ
D:
	bX = m.Env.PyLong_FromLong(m, aK+-12)
	a = m.M
	f = bX
	goto d
a:
	aI = m.G1
	Fn11252(m, aI+31157, i, aI+2891)
	a = m.M
	l = 0
	goto e
g:
	bs = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[141])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if Y == 0 {
		goto E
	}
	bu = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	p = bu
F:
	if p == 0 {
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = m.G28
	if bw == bx {
		goto H
	}
	ad = b + 60
	t = e
	q = 0
	ae = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	o = Fn11261(m, t, ad, ae)
	a = m.M
	if q == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if o != 0 {
		goto J
	}
	i = 1031
	goto a
K:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto r
	}
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, U, bq)
	a = m.M
	if br != 0 {
		goto L
	}
	i = 1031
	goto a
M:
	if n == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	Q = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[139])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bk, E, bl)
	a = m.M
	if s == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		e = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
	e = s
	goto g
k:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto i
l:
	bf = m.G1
	bg = Fn11405(m, l3, l1+l2<<2, b+56, b+52, l2, C, bf+31176)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bg < 0 {
		goto M
	}
	if l2 != 0 {
		c = n
		goto i
	}
	if n != 0 {
		c = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 31176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 102944
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+102398, b+32)
	a = m.M
	goto b
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto l
r:
	V = Fn11271(m, E)
	a = m.M
	if V != 0 {
		e = V
		goto g
	}
	i = 1031
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
E:
	bv = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	p = bv
	goto F
G:
	J = 1031
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		i = J
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		i = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = J
	goto a
H:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ad = b + 56
	t = F
	q = G
	ae = 2
	goto I
J:
	by = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[142])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if am == 0 {
		goto R
	}
	bA = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, o)
	a = m.M
	an = bA
S:
	ao = 0
	if ao <= an {
		goto T
	}
	A = o
	a3 = 1031
	K = ao
	goto m
R:
	bB = m.Env.PyObject_SetAttr(m, c, al, o)
	a = m.M
	an = bB
	goto S
T:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	bC = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[143])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if as == 0 {
		goto U
	}
	bE = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	g = bE
V:
	at = 1037
	if g == 0 {
		i = at
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
W:
	av = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = m.Env.PyObject_VectorcallMethod(m, bH, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto j
	}
	H = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		ay = H
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax
X:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if h == 0 {
		i = at
		goto a
	}
	bI = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[146])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aB == 0 {
		goto Y
	}
	bK = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	d = bK
Z:
	if d != 0 {
		goto aa
	}
	a1 = 1038
	goto o
U:
	bF = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	g = bF
	goto V
Y:
	bL = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	d = bL
	goto Z
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G25
	bN = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[144])))
	if aC != bM {
		goto ab
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I&1 == 0 {
		goto ac
	}
	bO = m.Env.PyLong_FromLong(m, int32(-12))
	a = m.M
	f = bO
	goto d
ab:
	bU = m.G22
	if aC != bU {
		goto ad
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bV = m.Env.PyFloat_FromDouble(m, base.F64_add(b7, float64(-12)))
	a = m.M
	f = bV
	goto d
ac:
	aE = I & 2
	aF = int32(uint32(I) >> 3)
	if aF == 1 {
		goto B
	}
	if aF != 2 {
		goto ae
	}
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bb = b5<<30 | b6
	if aE != 0 {
		goto af
	}
	bc = bb
ag:
	bP = m.Env.PyLong_FromLongLong(m, bc+-12)
	a = m.M
	f = bP
	goto d
ae:
	bQ = m.G25
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+48))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	f = bT
	goto d
af:
	bc = 0 - bb
	goto ag
ad:
	bW = m.Env.PyNumber_InPlaceSubtract(m, d, aD)
	a = m.M
	f = bW
	goto d
C:
	aK = 0 - aJ
	goto D
A:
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
	bY = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[146])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aO == 0 {
		goto ah
	}
	b0 = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, f)
	a = m.M
	aP = b0
ai:
	if 0 <= aP {
		goto aj
	}
	z = f
	aX = 1038
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	a0 = m.G1
	Fn11252(m, a0+31157, aX, a0+2891)
	a = m.M
	j = 0
	k = h
	goto c
ah:
	b1 = m.Env.PyObject_SetAttr(m, c, aN, f)
	a = m.M
	aP = b1
	goto ai
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	r = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if r == 0 {
		a1 = 1039
		goto o
	}
	y = Fn11442(m, r, 11, 0)
	a = m.M
	if y == 0 {
		z = r
		aX = 1039
		goto ak
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		j = y
		k = h
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		j = y
		k = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = y
	k = h
	goto c
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bt, b, bu, Q, R, af, bv, bw, r, K, bx, by, bz, L, ag int32
	var c, bA, ah, bB, ai, bC, N, bD, bE, bF, aj, ak, bG, d, al, S int32
	var bH, bI, bJ, bK, am, an, ao, ap, aq, T, bL, bM, ar, bN, bO, A int32
	var B, as, bP, at, bQ, au, bR, bS, e, av, bT, bU, bV, bW, aw, ax int32
	var ay, az, aA, O, bX, bY, i, bZ, aB, b0, aC, b1, b2, f, aD, aE int32
	var b3, b4, U, V, aF, aG, aH, aI, aJ, W, C, aK, b5, b6, D, aL int32
	var aM, E, aN, aO, aP, X, b7, aQ, b8, aR, b9, ca, j, k, cb, aS int32
	var cc, aT, cd, ce, s, aU, g, aV, aW, aX, aY, cf, aZ, cg, a0, ch int32
	var ci, t, P, a1, a2, a3, y, a4, u, a5, a6, a7, a8, cj, a9, ck int32
	var ba, cl, cm, v, bb, bc, h, bd, be, bf, bg, F, bh, bi, Y, bj int32
	var bk, z, bl, Z, aa, ab, bm, ac, ad, G, H, I, bn, l, n, o int32
	var p, q, bo, bp, w, x, bq, br, bs, J int32
	var cn int64
	_, _ = bz, bF
	ae = 0
	bt = m.G0
	b = bt - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	bu = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == ae {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 42405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 102944
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, N+102398, b)
	a = m.M
b:
	bs = m.G1
	Fn11252(m, bs+42338, 1316, bs+2891)
	a = m.M
	J = 0
d:
	m.G0 = b + 64
	return J
k:
	al = 1317
	S = 0
	if d == S {
		z = al
		goto c
	}
	bH = m.G23
	if d == bH {
		goto l
	}
	bI = m.G24
	if d == bI {
		goto l
	}
	bJ = m.G5
	if d != bJ {
		goto E
	}
l:
	bK = m.G23
	ao = base.B2i32(d == bK)
F:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if ao == 0 {
		goto G
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	ar = 1318
	bN = m.G35
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	A = Fn11261(m, bO, b+60, -2147483647)
	a = m.M
	if A == T {
		ac = T
		ad = ar
		goto n
	}
	B = 0
	Fn11302(m, A, B, B, B)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as <= 1073741823 {
		goto H
	}
	ac = B
	ad = ar
n:
	G = ac
	H = 0
	I = ad
e:
	bn = 0
	l = bn
	n = bn
	o = G
	p = H
	q = I
a:
	Fn11230(m, n)
	a = m.M
	Fn11230(m, o)
	a = m.M
	Fn11230(m, p)
	a = m.M
	Fn11230(m, l)
	a = m.M
	bo = m.G1
	Fn11252(m, bo+42338, q, bo+2891)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bp == 0 {
		J = S
		goto d
	}
	w = bp
	x = S
f:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		J = x
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		J = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	J = x
	goto d
I:
	bG = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = bG
	goto k
J:
	if r == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
g:
	bA = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[147])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ai == 0 {
		goto I
	}
	bC = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bC
	goto k
i:
	if l2 != 1 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	c = L
	goto g
j:
	bv = m.G1
	bw = Fn11405(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bv+42405)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bw < 0 {
		goto J
	}
	if l2 != 0 {
		c = r
		goto g
	}
	if r != 0 {
		c = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 42405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 102944
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, K+102398, b+32)
	a = m.M
	goto b
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto j
h:
	bm = 0
	l = bm
	n = Z
	o = aa
	p = bm
	q = ab
	goto a
c:
	bl = 0
	G = bl
	H = bl
	I = z
	goto e
E:
	am = 0
	an = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if an < am {
		Z = d
		aa = am
		ab = al
		goto h
	}
	ao = an
	goto F
o:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	z = bk
	goto c
H:
	bh = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	bi = 1318
	Y = 0
	if bh != 0 {
		l = Y
		n = Y
		o = B
		p = Y
		q = bi
		goto a
	}
	bj = A
	bk = bi
	goto o
G:
	bP = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[148])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if au == 0 {
		goto M
	}
	bR = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	e = bR
N:
	av = 1319
	if e == 0 {
		z = av
		goto c
	}
	bT = m.G23
	if e == bT {
		goto p
	}
	bU = m.G24
	if e == bU {
		goto p
	}
	bV = m.G5
	if e != bV {
		goto O
	}
p:
	bW = m.G23
	ay = base.B2i32(e == bW)
P:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if ay != 0 {
		goto Q
	}
	O = 1320
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[150])))
	i = Fn11250(m, bY)
	a = m.M
	if i == 0 {
		z = O
		goto c
	}
	bZ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[151])))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aC == 0 {
		goto R
	}
	b1 = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, i, aB)
	a = m.M
	f = b1
S:
	if f != 0 {
		goto T
	}
	G = 0
	H = i
	I = O
	goto e
M:
	bS = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	e = bS
	goto N
O:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ax < aw {
		Z = e
		aa = aw
		ab = av
		goto h
	}
	ay = ax
	goto P
Q:
	b7 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[152])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aR == 0 {
		goto U
	}
	b9 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	j = b9
V:
	k = 1321
	if j == 0 {
		z = k
		goto c
	}
	cb = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[153])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aT == 0 {
		goto W
	}
	cd = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	s = cd
X:
	if s == 0 {
		bb = j
		goto r
	}
	aU = 0
	g = Fn11450(m, j, s, aU)
	a = m.M
	if g != 0 {
		goto Y
	}
	l = s
	n = j
	o = 0
	p = aU
	q = k
	goto a
R:
	b2 = m.Env.PyObject_GetAttr(m, i, aB)
	a = m.M
	f = b2
	goto S
T:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = m.G28
	if b3 == b4 {
		goto Z
	}
	aJ = b + 60
	W = 0
	C = f
	aK = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	D = Fn11261(m, C, aJ, aK)
	a = m.M
	Fn11230(m, W)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if D == 0 {
		z = O
		goto c
	}
	E = 0
	Fn11302(m, D, E, E, E)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		ac = E
		ad = O
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	aP = 1320
	X = 0
	if aO != 0 {
		l = X
		n = X
		o = E
		p = X
		q = aP
		goto a
	}
	bj = D
	bk = aP
	goto o
Z:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aJ = b + 56
	W = V
	C = U
	aK = 2
	goto aa
U:
	ca = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	j = ca
	goto V
W:
	ce = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	s = ce
	goto X
ad:
	bc = 0
	h = Fn11452(m, u, v, bc)
	a = m.M
	if h != 0 {
		goto ae
	}
	l = v
	n = u
	o = bc
	p = 0
	q = k
	goto a
r:
	Z = bb
	aa = 0
	ab = k
	goto h
Y:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto w
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	cf = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[155])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if a0 == 0 {
		goto af
	}
	ch = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	t = ch
ag:
	P = 0
	if t == P {
		G = g
		H = P
		I = k
		goto e
	}
	a1 = m.Env.PyObject_Size(m, t)
	a = m.M
	if a1 != -1 {
		goto ah
	}
	l = t
	n = 0
	o = g
	p = P
	q = k
	goto a
af:
	ci = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	t = ci
	goto ag
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	y = m.Env.PyLong_FromSsize_t(m, a1)
	a = m.M
	if y == 0 {
		G = g
		H = P
		I = k
		goto e
	}
	a4 = 0
	u = Fn11546(m, g, y, a4)
	a = m.M
	if u == 0 {
		l = y
		n = 0
		o = g
		p = a4
		q = k
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	cj = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[156])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if ba == 0 {
		goto ai
	}
	cl = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	v = cl
aj:
	if v != 0 {
		goto ad
	}
	bb = u
	goto r
ai:
	cm = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	v = cm
	goto aj
ae:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(F < 1073741824) {
		w = c
		x = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	if F == 1073741823 {
		w = c
		x = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		w = c
		x = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = c
	x = h
	goto f
}
