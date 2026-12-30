//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p109"
	"unsafe"
)

func Fn1033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 21023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21920
	bM = m.G12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, A+104287, b)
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
	Fn868(m, bH+21004, 398, bH+2649)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 21023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21920
	cf = m.G12
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, K+104287, b+32)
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
	Fn868(m, ax+21004, 410, ax+2649)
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
	bQ = Fn1009(m, l3, am, b+64, b+56, l2, z, bP+21023)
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
	bL = Fn1009(m, l3, am, b+64, b+56, l2, z, bK+21023)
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
	bX = m.G32
	if ay == bX {
		goto T
	}
	bY = m.G31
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
	b1 = m.G32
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
	cc = m.G21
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
	Fn868(m, bv+21004, bu, bv+2649)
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
	b3 = m.G23
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn893(m, aI, b4)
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
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aR, b9)
	a = m.M
	if ca == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aS = Fn871(m, aa)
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
	E = Fn1031(m, c, r)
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
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 56638
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 104833
	bE = m.G12
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, D+104287, b)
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
	Fn1109(m, as+56620, 22, as+1554)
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
	Fn1109(m, ba+56620, k, ba+1554)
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
	Fn1109(m, ay+56620, 24, ay+1554)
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
	Fn1109(m, ax+56620, 24, ax+1554)
	a = m.M
	goto x
N:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto z
	}
	bH = m.G16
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
	h = Fn1100(m, by, b+64, 1)
	a = m.M
	if h == 0 {
		goto L
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[7])))
	c = Fn1101(m, h, bA)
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
	bo = Fn1160(m, l3, l1+l2<<2, b+64, S, b+56, l2, Q, bn+56638, S)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 56638
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 104833
	bs = m.G12
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, A+104287, b+32)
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
	au = Fn1111(m, V)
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
	bQ = m.G21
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
	H = Fn1106(m, o, F, G)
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
	bR = m.G49
	aP = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aP {
		goto ab
	}
	bS = m.G49
	*(*int32)(unsafe.Add(a, uint32(bS))) = aP + 1
ab:
	bT = m.G49
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = m.G21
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
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 21480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21920
	bB = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+104287, b)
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
	Fn1109(m, br+21462, 36, br+1554)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 21480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 21920
	bV = m.G12
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, N+104287, b+32)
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
	bK = m.G21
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
	bO = m.G21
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
	bu = Fn1160(m, l3, l1+l2<<2, b+64, U, b+80, l2, R, bt+21480, U)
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
	Fn1109(m, bb+21462, I, bb+1554)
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
	Fn1109(m, a6+21462, 37, a6+1554)
	a = m.M
	f = 0
	goto f
G:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ae
	}
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, ar, bH)
	a = m.M
	if bI == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	as = Fn1111(m, Y)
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
	Fn1109(m, a2+21462, 38, a2+1554)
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
func Fn1481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, br, b, ac, N, O, ad, bs, bt, ae, bu, af, bv, ag, P, ah int32
	var bw, ai, bx, aj, Q, by, y, bz, bA, bB, z, ak, al, R, am, bC int32
	var A, bD, an, bE, S, T, U, ao, B, C, ap, bF, aq, ar, p, bG int32
	var D, bH, bI, bJ, E, as, at, F, au, av, aw, bK, ax, ay, az, aA int32
	var aB, c, q, g, aC, bL, bM, bN, aD, bO, bP, bQ, V, bR, bS, bT int32
	var j, aE, bU, bV, bW, bX, h, aF, aG, aH, aI, aJ, aK, aL, bY, W int32
	var bZ, r, aM, aN, b0, b1, b2, aO, d, aP, b3, X, b4, s, aQ, aR int32
	var b5, b6, b7, aS, G, i, k, Y, t, b8, b9, ca, cb, u, cc, cd int32
	var Z, aa, aT, aU, aV, aW, aX, v, l, aY, ce, cf, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, n, o, bc, bd, be, bf, H int32
	var bg, bh, e, f, bi, w, I, bj, bk, J, bl, bm, K, bn, bo, L int32
	var bp, bq, x int32
	var cg, ch int64
	_, _, _ = bB, bG, bJ
	ab = 0
	br = m.G0
	b = br - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	if l3 == ab {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 9572
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 104833
	bH = m.G12
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, D+104287, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aw = m.G1
	Fn1222(m, aw+9554, 520, aw+1806)
	a = m.M
	x = 0
c:
	m.G0 = b + 112
	return x
p:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		x = w
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		x = w
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = w
	goto c
a:
	bi = m.G1
	Fn1222(m, bi+9554, f, bi+1806)
	a = m.M
	w = 0
	I = e
	goto p
r:
	q = 522
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		e = c
		f = q
		goto a
	}
	aC = 0
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[21])))
	bN = m.Env.PyDict_SetItem(m, g, bM, U)
	a = m.M
	if bN < aC {
		h = aC
		goto d
	}
	aD = 0
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[22])))
	bQ = m.Env.PyDict_SetItem(m, g, bP, T)
	a = m.M
	if bQ < aD {
		h = aD
		goto d
	}
	V = 0
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[23])))
	bT = m.Env.PyDict_SetItem(m, g, bS, C)
	a = m.M
	if bT < V {
		h = V
		goto d
	}
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		h = V
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
J:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(bU))) = C
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[24])))
	bX = m.Env.PyDict_SetItem(m, g, bW, j)
	a = m.M
	if 0 <= bX {
		goto K
	}
	h = j
d:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		e = c
		f = q
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		e = c
		f = q
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		e = c
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = q
	goto a
t:
	bK = *(*int32)(unsafe.Add(a, uint32(B)+152))
	ax = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto r
	}
	ay = 520
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		e = az
		f = ay
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	e = aB
	f = ay
	goto a
j:
	ao = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[19])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[20])))
	if ap < 1 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bF != 12 {
		goto t
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20]))) = ar
	p = *(*int32)(unsafe.Add(a, uint32(aq+881604+ar<<2)+3488))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	bG = m.Env.PyObject_Init(m, p, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto r
n:
	if l2 != 1 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	bC = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(bC)))
	if A < 1073741824 {
		goto M
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
u:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = S
	U = S
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
o:
	bs = m.G1
	bt = Fn1434(m, l3, l1+l2<<2, b+80, b+64, l2, N, bs+9572)
	a = m.M
	if bt < 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae != 0 {
		P = ae
		goto N
	}
	bu = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < af {
		goto O
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	P = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		Q = ah
		goto P
	}
	bw = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ai {
		goto Q
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	Q = aj
P:
	if l2 != 0 {
		T = Q
		U = P
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if by != 0 {
		T = Q
		U = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104833
	bz = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, y+104287, b+32)
	a = m.M
	goto e
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto o
M:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if A == 1073741823 {
		goto u
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = A + 2
	goto u
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aL = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[25])))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[26])))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bY, W, bZ)
	a = m.M
	if r == 0 {
		goto S
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		d = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM + 1
	d = r
w:
	aP = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[25])))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[27])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b3, X, b4)
	a = m.M
	if s == 0 {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		G = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
	G = s
x:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		bb = G
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto U
	}
	n = 0
	o = i
z:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if n == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	H = 524
	if o == 0 {
		e = c
		f = H
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		e = c
		f = H
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		e = c
		f = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = c
	f = H
	goto a
y:
	n = bb
	o = 0
	goto z
B:
	bb = 0
	goto y
l:
	e = c
	f = 524
	goto a
S:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto V
	}
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aN, b1)
	a = m.M
	if b2 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aO = Fn1225(m, W)
	a = m.M
	if aO == 0 {
		goto l
	}
	d = aO
	goto w
T:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto W
	}
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aR, b6)
	a = m.M
	if b7 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aS = Fn1225(m, X)
	a = m.M
	if aS == 0 {
		goto B
	}
	G = aS
	goto x
U:
	Y = 0
	t = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	u = Fn1212(m, t+699748, Y, b8, c, b9, ca, cb)
	a = m.M
	if u == Y {
		n = k
		o = i
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G21
	if cc == cd {
		goto X
	}
	aX = b + 80 | 4
	v = d
	l = Y
	aY = -2147483644
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf
	aZ = 0
	a0 = Fn1211(m, v, aX, aY, aZ)
	a = m.M
	if l == aZ {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if a0 != 0 {
		w = a0
		I = c
		goto p
	}
	goto l
X:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + 1
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	aX = b + 80
	v = Z
	l = aa
	aY = 5
	goto Y
}
func Fn1487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, br, b, ac, N, O, ad, bs, bt, ae, bu, af, bv, ag, P, ah int32
	var bw, ai, bx, aj, Q, by, y, bz, bA, bB, z, ak, al, R, am, bC int32
	var A, bD, an, bE, S, T, U, ao, B, C, ap, bF, aq, ar, p, bG int32
	var D, bH, bI, bJ, E, as, at, F, au, av, aw, bK, ax, ay, az, aA int32
	var aB, c, q, g, aC, bL, bM, bN, aD, bO, bP, bQ, V, bR, bS, bT int32
	var j, aE, bU, bV, bW, bX, h, aF, aG, aH, aI, aJ, aK, aL, bY, W int32
	var bZ, r, aM, aN, b0, b1, b2, aO, d, aP, b3, X, b4, s, aQ, aR int32
	var b5, b6, b7, aS, G, i, k, Y, t, b8, b9, ca, cb, u, cc, cd int32
	var Z, aa, aT, aU, aV, aW, aX, v, l, aY, ce, cf, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, n, o, bc, bd, be, bf, H int32
	var bg, bh, e, f, bi, w, I, bj, bk, J, bl, bm, K, bn, bo, L int32
	var bp, bq, x int32
	var cg, ch int64
	_, _, _ = bB, bG, bJ
	ab = 0
	br = m.G0
	b = br - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	if l3 == ab {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 9649
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 104833
	bH = m.G12
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, D+104287, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aw = m.G1
	Fn1222(m, aw+9631, 562, aw+1806)
	a = m.M
	x = 0
c:
	m.G0 = b + 112
	return x
p:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		x = w
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		x = w
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = w
	goto c
a:
	bi = m.G1
	Fn1222(m, bi+9631, f, bi+1806)
	a = m.M
	w = 0
	I = e
	goto p
r:
	q = 566
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		e = c
		f = q
		goto a
	}
	aC = 0
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[21])))
	bN = m.Env.PyDict_SetItem(m, g, bM, U)
	a = m.M
	if bN < aC {
		h = aC
		goto d
	}
	aD = 0
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[22])))
	bQ = m.Env.PyDict_SetItem(m, g, bP, T)
	a = m.M
	if bQ < aD {
		h = aD
		goto d
	}
	V = 0
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[23])))
	bT = m.Env.PyDict_SetItem(m, g, bS, C)
	a = m.M
	if bT < V {
		h = V
		goto d
	}
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		h = V
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
J:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(bU))) = C
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[24])))
	bX = m.Env.PyDict_SetItem(m, g, bW, j)
	a = m.M
	if 0 <= bX {
		goto K
	}
	h = j
d:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		e = c
		f = q
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		e = c
		f = q
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		e = c
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = q
	goto a
t:
	bK = *(*int32)(unsafe.Add(a, uint32(B)+152))
	ax = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto r
	}
	ay = 562
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		e = az
		f = ay
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	e = aB
	f = ay
	goto a
j:
	ao = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[32])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[33])))
	if ap < 1 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bF != 12 {
		goto t
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[33]))) = ar
	p = *(*int32)(unsafe.Add(a, uint32(aq+881604+ar<<2)+3560))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	bG = m.Env.PyObject_Init(m, p, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto r
n:
	if l2 != 1 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	bC = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(bC)))
	if A < 1073741824 {
		goto M
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
u:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = S
	U = S
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
o:
	bs = m.G1
	bt = Fn1434(m, l3, l1+l2<<2, b+80, b+64, l2, N, bs+9649)
	a = m.M
	if bt < 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae != 0 {
		P = ae
		goto N
	}
	bu = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < af {
		goto O
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	P = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		Q = ah
		goto P
	}
	bw = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ai {
		goto Q
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	Q = aj
P:
	if l2 != 0 {
		T = Q
		U = P
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if by != 0 {
		T = Q
		U = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9649
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104833
	bz = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, y+104287, b+32)
	a = m.M
	goto e
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto o
M:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if A == 1073741823 {
		goto u
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = A + 2
	goto u
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aL = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[25])))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[26])))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bY, W, bZ)
	a = m.M
	if r == 0 {
		goto S
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		d = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM + 1
	d = r
w:
	aP = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[25])))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[34])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b3, X, b4)
	a = m.M
	if s == 0 {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		G = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
	G = s
x:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		bb = G
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto U
	}
	n = 0
	o = i
z:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if n == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	H = 568
	if o == 0 {
		e = c
		f = H
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		e = c
		f = H
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		e = c
		f = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = c
	f = H
	goto a
y:
	n = bb
	o = 0
	goto z
B:
	bb = 0
	goto y
l:
	e = c
	f = 568
	goto a
S:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto V
	}
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aN, b1)
	a = m.M
	if b2 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aO = Fn1225(m, W)
	a = m.M
	if aO == 0 {
		goto l
	}
	d = aO
	goto w
T:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto W
	}
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aR, b6)
	a = m.M
	if b7 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aS = Fn1225(m, X)
	a = m.M
	if aS == 0 {
		goto B
	}
	G = aS
	goto x
U:
	Y = 0
	t = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	u = Fn1212(m, t+699792, Y, b8, c, b9, ca, cb)
	a = m.M
	if u == Y {
		n = k
		o = i
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G21
	if cc == cd {
		goto X
	}
	aX = b + 80 | 4
	v = d
	l = Y
	aY = -2147483644
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf
	aZ = 0
	a0 = Fn1211(m, v, aX, aY, aZ)
	a = m.M
	if l == aZ {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if a0 != 0 {
		w = a0
		I = c
		goto p
	}
	goto l
X:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + 1
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	aX = b + 80
	v = Z
	l = aa
	aY = 5
	goto Y
}
func Fn2236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cv = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 27744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 104833
	bL = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, K+104287, b)
	a = m.M
c:
	bA = m.G1
	Fn2089(m, bA+27721, 153, bA+1200)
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
	bR = m.G29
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
	bI = m.G29
	if av == bI {
		goto N
	}
	bJ = m.G29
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
	bE = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, V, bD+27744)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 27744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 104833
	bF = m.G12
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, I+104287, b+32)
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
	ca = m.G12
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = m.G22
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
	Fn2089(m, bw+27721, u, bw+1200)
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
	bS = m.G28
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
	b7 = m.G29
	if b6 == b7 {
		r = y
		goto i
	}
	b8 = Fn2239(m, b+76)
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
	bU = m.G27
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
	cw = Fn2237(m, c, bW, bX)
	a = m.M
	v = cw
	goto f
ac:
	bY = m.G35
	if x != bY {
		goto ae
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cy = Fn2237(m, c, c+16, bZ)
	a = m.M
	v = cy
	goto f
ad:
	cx = Fn2238(m, c)
	a = m.M
	v = cx
	goto f
ae:
	b0 = m.G36
	if x == b0 {
		b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		cz = Fn2237(m, c, b1, b2)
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
	Fn2089(m, O+27721, 158, O+1200)
	a = m.M
	Fn2227(m, w, b+76, b+72, b+68)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	am = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[41])))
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
	cu = m.G21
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
	F = Fn2085(m, t, P, Q)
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
	Fn2126(m, F, be, be)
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
	cf = m.G18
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
	cg = m.G18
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
	ch = m.G18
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
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aZ, cn)
	a = m.M
	if co == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	a0 = Fn2092(m, am)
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
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bk, b, bl, E, F, N, bm, bn, i, v, bo, bp, bq, w, O int32
	var c, br, P, bs, Q, bt, x, bu, bv, bw, R, S, bx, j, T, U int32
	var V, by, W, bz, X, bA, bB, d, y, Y, Z, bC, G, bD, r, aa int32
	var ab, bE, bF, bG, ac, h, bH, ad, bI, ae, bJ, bK, g, af, ag, bL int32
	var ah, bM, ai, bN, bO, l, bP, bQ, H, I, aj, ak, al, am, s, n int32
	var an, ao, t, ap, aq, ar, as, at, au, av, bR, bS, z, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, bT, aH, bU, bV, aI, bW, aJ, bX int32
	var aK, bY, bZ, k, b0, b1, aL, aM, aN, b2, aO, b3, aP, b4, b5, f int32
	var aQ, aR, aS, b6, b7, A, aT, J, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, o, p, a3, K, a4, a5, a6, a7, a8, a9, ba, bb, B, C, bc int32
	var bd, be, bf, e, bg, q, D, bh, bi, bj, u int32
	var b8 int64
	_, _ = bq, bw
	L = 0
	bk = m.G0
	b = bk - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	bl = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	if l3 == L {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 48736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 104833
	bu = m.G12
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, x+104287, b)
	a = m.M
b:
	bj = m.G1
	Fn2920(m, bj+48555, 166, bj+1339)
	a = m.M
	u = 0
c:
	m.G0 = b + 64
	return u
l:
	if j != 0 {
		goto E
	}
	e = 176
a:
	bg = m.G1
	Fn2920(m, bg+48555, e, bg+1339)
	a = m.M
	q = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		u = q
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		u = q
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		u = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = q
	goto c
F:
	bx = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	j = bx
	goto l
G:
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
d:
	br = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[43])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if Q == 0 {
		goto F
	}
	bt = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	j = bt
	goto l
j:
	if l2 != 1 {
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto d
k:
	bm = m.G1
	bn = Fn2966(m, l3, l1+l2<<2, b+56, b+52, l2, E, bm+48736)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn < 0 {
		goto G
	}
	if l2 != 0 {
		c = i
		goto d
	}
	if i != 0 {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 48736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104833
	bo = m.G12
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+104287, b+32)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto k
E:
	T = m.Env.PyObject_Size(m, j)
	a = m.M
	if T != -1 {
		goto J
	}
	B = j
	C = 176
K:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		e = C
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		e = C
		goto a
	}
	be = B
	bf = C
L:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = bf
	goto a
J:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if T < 1 {
		goto o
	}
	by = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if X == 0 {
		goto M
	}
	bA = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = bA
N:
	y = 177
	if d == 0 {
		e = y
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
O:
	Z = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[47])))
	bD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bC, G, bD)
	a = m.M
	if r == 0 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		h = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
	h = r
p:
	bH = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[48])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ae == 0 {
		goto Q
	}
	bJ = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	g = bJ
R:
	if g == 0 {
		a2 = h
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bL = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[43])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ai == 0 {
		goto S
	}
	bN = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	l = bN
T:
	if l != 0 {
		goto U
	}
	o = 0
	p = g
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto e
	}
	K = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		a5 = K
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4
V:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if o == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if p == 0 {
		e = y
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		e = y
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	bb = 177
	if ba != 0 {
		e = bb
		goto a
	}
	be = p
	bf = bb
	goto L
q:
	o = a2
	p = 0
	goto s
t:
	a2 = 0
	goto q
o:
	bW = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[44])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aK == 0 {
		goto W
	}
	bY = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	k = bY
X:
	if k != 0 {
		goto Y
	}
	e = 181
	goto a
M:
	bB = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = bB
	goto N
P:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto Z
	}
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ab, bF)
	a = m.M
	if bG == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ac = Fn2922(m, G)
	a = m.M
	if ac == 0 {
		goto t
	}
	h = ac
	goto p
Q:
	bK = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	g = bK
	goto R
S:
	bO = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	l = bO
	goto T
U:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = m.G21
	if bP == bQ {
		goto aa
	}
	s = g
	n = 0
	an = b + 60
	ao = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	t = Fn2925(m, s, an, ao)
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
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if t != 0 {
		goto ac
	}
	av = 0
	o = av
	p = av
	goto s
aa:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
ae:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	s = H
	n = I
	an = b + 56
	ao = 2
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	z = m.Env.PyObject_VectorcallMethod(m, bS, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if z == 0 {
		e = y
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[50])))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[43])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aH == 0 {
		goto af
	}
	bU = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, aF)
	a = m.M
	aI = bU
ag:
	if 0 <= aI {
		goto o
	}
	e = 178
	goto a
af:
	bV = m.Env.PyObject_SetAttr(m, c, aG, aF)
	a = m.M
	aI = bV
	goto ag
W:
	bZ = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	k = bZ
	goto X
Y:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[45])))
	aL = m.Env.PyObject_HasAttrWithError(m, k, b1)
	a = m.M
	if aL == -1 {
		B = k
		C = 181
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aL == 0 {
		goto h
	}
	b2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[44])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aP == 0 {
		goto ah
	}
	b4 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	f = b4
ai:
	aQ = 182
	if f == 0 {
		e = aQ
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
aj:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	A = m.Env.PyObject_VectorcallMethod(m, b7, b+56, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto i
	}
	J = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		aV = J
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU
ak:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if A == 0 {
		e = aQ
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		q = aZ
		goto m
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	q = a1
	goto m
ah:
	b5 = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	f = b5
	goto ai
}
func Fn3740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = Fn3709(m, ae, aj, aj, b+28, bz+81279)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[51])))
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
	Fn3622(m, bq+81231, y, bq+2194)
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
	Fn3622(m, aq+81231, 225, aq+2194)
	a = m.M
	A = 0
	goto g
C:
	bE = m.G1
	bF = Fn3710(m, l3, b+20, b+24, 0, B, bE+81279, 1)
	a = m.M
	if -1 < bF {
		goto q
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 81279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 104833
	bB = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, C+104287, b)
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
	bK = m.G32
	if at == bK {
		goto O
	}
	bL = m.G31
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
	bP = m.G32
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
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[52])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[53])))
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
	bR = m.G23
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn3644(m, aG, bS)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[54])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[52])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[55])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[56])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[52])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[54])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[57])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[54])))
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
func Fn3789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 41634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, q+104287, b)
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
	Fn3622(m, aC+41620, 500, aC+2194)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 41634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	aS = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+104287, b+32)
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
	e = Fn3750(m, l, k)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[57])))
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
	f = Fn3749(m, e, d, ab)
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
	r = Fn3720(m, k, f, ag)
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
	aK = Fn3708(m, l3, K, b+64, b+80, l2, p, aJ+41634, T)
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
	aF = Fn3708(m, l3, K, b+64, b+80, l2, p, aE+41634, P)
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
	Fn3622(m, ap+41620, 509, ap+2194)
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
	Fn3622(m, ao+41620, 509, ao+2194)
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
func Fn4117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bX = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 3199
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 21920
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, B+104287, b+16)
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
	Fn4053(m, bd+3176, 184, bd+1180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 3199
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 21920
	bU = m.G12
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, N+104287, b+48)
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
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[62])))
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
	Fn4053(m, a2+3176, w, a2+1180)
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
	bm = Fn4093(m, l3, ae, b+72, b+88, l2, A, bl+3199)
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
	bh = Fn4093(m, l3, ae, b+72, b+88, l2, A, bg+3199)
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	bx = m.G6
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	s = Fn4046(m, by, b+76, -2147483647, D)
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
	bG = m.G34
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = Fn4095(m, t, bH)
	a = m.M
	if bI != 0 {
		goto W
	}
	Fn4104(m, t, k, E, l)
	a = m.M
	e = 194
	f = aa
	goto a
Q:
	at = 0
	Fn4097(m, s, at)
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
		bE = Fn4118(m, c, C)
		a = m.M
		n = bE
		goto v
	}
Z:
	bF = Fn4119(m, c, C)
	a = m.M
	n = bF
	goto v
W:
	ab = m.G1
	Fn4053(m, ab+3176, 194, ab+1180)
	a = m.M
	Fn4096(m, t, b+108, b+104, b+100)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[64])))
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aK + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[65])))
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
	bL = m.G27
	if aO == bL {
		goto y
	}
	bM = m.G5
	if h == bM {
		goto y
	}
	aP = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = m.G12
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aP+21685, b)
	a = m.M
	d = h
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4104(m, t, k, E, l)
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
	bR = m.G34
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	x = Fn4046(m, bS, b+76, -2147483647, v)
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
	Fn4097(m, x, bT)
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
func Fn5322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bZ = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 61383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 104833
	bW = m.G12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, H+104287, b)
	a = m.M
c:
	bd = m.G1
	Fn5173(m, bd+61366, 61, bd+1582)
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
	bl = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[67])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[69])))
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
	Fn5173(m, a6+61366, e, a6+1582)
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
	bh = Fn5314(m, l3, l1+l2<<2, b+56, b+52, l2, I, bg+61383)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 61383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 104833
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, B+104287, b+32)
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
	bE = m.G21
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
	d = Fn5166(m, v, ay, ax)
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
	bF = m.G9
	if d == bF {
		goto p
	}
	bG = m.G10
	if d == bG {
		goto p
	}
	bH = m.G5
	if d != bH {
		goto N
	}
p:
	bI = m.G9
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
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		f = aG
		goto b
	}
	aI = m.G10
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
	by = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[67])))
	L = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[70])))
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
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ab, bo)
	a = m.M
	if bp != 0 {
		goto V
	}
	e = 62
	goto a
r:
	ac = Fn5176(m, K)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[71])))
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
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ap, bB)
	a = m.M
	if bC != 0 {
		goto Z
	}
	e = 65
	goto a
u:
	aq = Fn5176(m, L)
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
	bL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[67])))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[70])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[72])))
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
	bV = m.G21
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
	j = Fn5166(m, y, aT, aU)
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
	bN = m.G16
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
	aM = Fn5176(m, P)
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
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bZ = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50428
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	bL = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto H
	}
	aI = o + 5130
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	if l2 < 3 {
		goto J
	}
	aJ = 6
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	bM = m.G12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, o+104287, b)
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
	Fn5366(m, br+50395, 116, br+1486)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 50428
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21920
	bW = m.G12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, z+104287, b+32)
	a = m.M
	goto e
a:
	bP = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[77])))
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
	e = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[78])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[79])))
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
	bv = Fn5454(m, l3, l1+l2<<2, b+64, O, b+96, l2, G, bu+50428, O)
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
	bA = m.G9
	ar = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ar {
		goto W
	}
	bB = m.G9
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar + 1
W:
	as = m.G9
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
	bJ = m.G9
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aG {
		goto al
	}
	bK = m.G9
	*(*int32)(unsafe.Add(a, uint32(bK))) = aG + 1
al:
	aH = m.G9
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
	aI = o + 5883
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
	Fn5366(m, a2+50395, 124, a2+1486)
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
func Fn6158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	b1 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 88121
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21920
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+104287, b)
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
	Fn5898(m, bb+88081, 644, bb+1745)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 88121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21920
	bY = m.G12
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, F+104287, b+32)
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
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[82])))
	S = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[83])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[84])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[85])))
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
	Fn5898(m, a2+88081, j, a2+1745)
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
	bk = Fn6017(m, l3, aa, b+56, O, b+72, l2, v, bj+88121, O)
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
	bf = Fn6017(m, l3, aa, b+56, K, b+72, l2, v, be+88121, K)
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
	Fn5898(m, aY+88081, i, aY+1745)
	a = m.M
	f = 0
	goto d
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto r
	}
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, am, bt)
	a = m.M
	if bu != 0 {
		goto Y
	}
	i = 645
	goto a
r:
	an = Fn5901(m, S)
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
	Fn5898(m, aW+88081, 648, aW+1745)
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[86])))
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
	bD = m.G27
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[87])))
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
	bE = m.G28
	if T != bE {
		goto ai
	}
	bF = m.G28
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
	bI = m.G29
	if T == bI {
		bJ = m.G29
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)+44))
		bL = m.T0[bK].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		y = bL
		goto w
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[88])))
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
	bR = m.G12
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	s = Fn5893(m, bS, b+60, -2147483647, aB)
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
	Fn5932(m, s, aE, aE)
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[89])))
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
func Fn8738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cd = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[91])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 21920
	bp = m.G12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, F+104287, b)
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
	Fn8478(m, bk+89848, 305, bk+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21920
	ca = m.G12
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, L+104287, b+32)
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
	bz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[93])))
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
	Fn8439(m, n)
	a = m.M
	Fn8439(m, o)
	a = m.M
	Fn8439(m, q)
	a = m.M
	ba = m.G1
	Fn8478(m, ba+89848, p, ba+2303)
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
	bt = Fn8676(m, l3, ag, b+56, U, b+72, l2, E, bs+90028, U)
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
	bo = Fn8676(m, l3, ag, b+56, R, b+72, l2, E, bn+90028, R)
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
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, as, bC)
	a = m.M
	if bD == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	at = Fn8485(m, Y)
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
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		Z = ax
		goto U
	}
	az = m.G10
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
	aA = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[94])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[94])))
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
	d = Fn8739(m, i, t)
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
	bM = m.G9
	if d == bM {
		goto u
	}
	bN = m.G10
	if d == bN {
		goto u
	}
	bO = m.G5
	if d != bO {
		goto Z
	}
u:
	bP = m.G9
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
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[95])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[95])))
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
	e = Fn8739(m, j, v)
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
	bY = m.G9
	if e == bY {
		goto y
	}
	bZ = m.G10
	if e == bZ {
		goto y
	}
	b0 = m.G5
	if e != b0 {
		goto ah
	}
y:
	b1 = m.G9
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
	aZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[96])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[96])))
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
	l = Fn8739(m, k, x)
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
func Fn9823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	b9 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	bI = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto D
	}
	aE = l + 5130
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 3 {
		goto F
	}
	aF = 6
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	bJ = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, l+104287, b)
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
	Fn9652(m, bq+76295, 495, bq+2501)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21920
	b6 = m.G12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, B+104287, b+32)
	a = m.M
	goto e
a:
	bM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[102])))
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
	Fn9652(m, a1+76295, n, a1+2501)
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
	bu = Fn9778(m, l3, l1+l2<<2, b+64, b+96, l2, I, bt+80351)
	a = m.M
	if bu < 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		i = ai
		goto L
	}
	bv = m.G9
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aj {
		goto M
	}
	bw = m.G9
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj + 1
M:
	ak = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	i = ak
L:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al != 0 {
		j = al
		goto N
	}
	bx = m.G9
	am = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < am {
		goto O
	}
	by = m.G9
	*(*int32)(unsafe.Add(a, uint32(by))) = am + 1
O:
	an = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	j = an
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao != 0 {
		k = ao
		goto P
	}
	bz = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[101])))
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
	bD = m.G9
	az = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < az {
		goto ac
	}
	bE = m.G9
	*(*int32)(unsafe.Add(a, uint32(bE))) = az + 1
ac:
	aA = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	Y = aA
ab:
	if U != 0 {
		Z = U
		goto ad
	}
	bF = m.G9
	aB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aB {
		goto ae
	}
	bG = m.G9
	*(*int32)(unsafe.Add(a, uint32(bG))) = aB + 1
ae:
	aC = m.G9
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
	u = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[101])))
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
	aE = l + 5883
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
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[103])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[104])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[105])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[106])))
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
func Fn10057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bn, b, e, ae, bo, x, af, L, ag, N, ah, bp, bq, O, ai int32
	var P, aj, y, br, bs, bt, bu, bv, ak, Q, R, al, bw, am, an, S int32
	var j, k, bx, by, bz, bA, ao, ap, bB, l, bC, T, bD, o, aq, ar int32
	var bE, bF, bG, as, g, d, at, au, bH, bI, bJ, av, aw, bK, bL, bM int32
	var U, bN, bO, bP, bQ, bR, bS, ax, V, bT, ay, bU, az, bV, bW, aA int32
	var bX, bY, bZ, b0, aB, c, aC, aD, aE, aF, aG, aH, W, b1, b2, f int32
	var aI, aJ, aK, aL, X, b3, b4, n, aM, Y, aN, aO, aP, b5, b6, p int32
	var aQ, aR, b7, b8, aS, aT, aU, aV, aW, aX, aY, aZ, a0, z, A, Z int32
	var aa, B, ab, ac, a1, a2, q, r, s, t, a3, a4, h, C, u, a5 int32
	var a6, a7, ad, D, E, a8, a9, i, F, ba, bb, G, bc, bd, be, bf int32
	var v, H, b9, ca, cb, I, bg, bh, J, bi, bj, bk, bl, bm, w int32
	var cc int64
	_, _ = bt, cb
	K = 0
	bn = m.G0
	b = bn - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == K {
		w = K
		goto b
	}
	ae = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	cc = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 41265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21920
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+104287, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bm = m.G1
	Fn9920(m, bm+41256, 398, bm+1941)
	a = m.M
	w = K
b:
	m.G0 = b + 80
	return w
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 41265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21920
	b9 = m.G12
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, H+104287, b+32)
	a = m.M
	goto c
I:
	v = j + 2
	goto a
J:
	v = j + 3
	goto a
e:
	ap = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	T = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[110])))
	bD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bC, T, bD)
	a = m.M
	if o == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
	g = o
r:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto L
	}
	at = 0
	z = at
	A = at
i:
	Z = z
	aa = A
	B = g
	ab = 410
	ac = 0
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if Z == 0 {
		h = aa
		C = ab
		u = ac
		goto j
	}
	q = Z
	r = aa
	s = ab
	t = ac
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		h = r
		C = s
		u = t
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		h = r
		C = s
		u = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = r
	C = s
	u = t
j:
	if h == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a7 = m.G1
	Fn9920(m, a7+41256, C, a7+1941)
	a = m.M
	ad = 0
	if u == ad {
		i = ad
		goto f
	}
	D = ad
	E = u
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		i = D
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		i = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	i = D
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= be {
		w = i
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		w = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	w = i
	goto b
u:
	ak = (2 - l2) & 3
	if ak == 0 {
		S = l2
		goto O
	}
	Q = l2
	R = b + 72 + l2<<2
	al = ak
P:
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if bw == 0 {
		v = Q
		goto a
	}
	am = Q + 1
	an = al + -1
	if an != 0 {
		Q = am
		R = R + 4
		al = an
		goto P
	}
	S = am
O:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = S
	k = b + 72 + S<<2
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if bx == 0 {
		v = j
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if by != 0 {
		goto R
	}
	v = j + 1
	goto a
F:
	bu = m.G1
	bv = Fn9995(m, l3, af, b+56, e, b+72, l2, x, bu+41265, 1)
	a = m.M
	if bv < 0 {
		goto c
	}
	goto u
o:
	if l2 != 2 {
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto e
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bp = m.G1
	bq = Fn9995(m, l3, af, b+56, e, b+72, l2, x, bp+41265, 1)
	a = m.M
	if bq < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
R:
	bz = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bz == 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bA == 0 {
		goto J
	}
	ao = j + 4
	if ao != 2 {
		j = ao
		k = k + 16
		goto Q
	}
	goto e
v:
	z = a0
	A = d
	goto i
g:
	z = d
	A = V
	goto i
w:
	aZ = m.G1
	Fn9920(m, aZ+41256, 410, aZ+1941)
	a = m.M
	i = 0
	goto f
K:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto W
	}
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ar, bF)
	a = m.M
	if bG == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	as = Fn9914(m, T)
	a = m.M
	if as == 0 {
		goto w
	}
	g = as
	goto r
L:
	au = 0
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[111])))
	bJ = m.Env.PyDict_SetItem(m, d, bI, bB)
	a = m.M
	if bJ < au {
		a0 = au
		goto v
	}
	av = 0
	aw = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[112])))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[113])))
	bM = m.Env.PyDict_SetItem(m, d, bK, bL)
	a = m.M
	if bM < av {
		a0 = av
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(U)+84))
	bO = m.G33
	if U == bO {
		goto x
	}
	if bN&536870912 != 0 {
		goto x
	}
	bP = m.G33
	bQ = m.Env.PyType_IsSubtype(m, U, bP)
	a = m.M
	if bQ == 0 {
		goto X
	}
x:
	bR = Fn10051(m, d, e)
	a = m.M
	ax = bR
Y:
	V = 0
	if ax < V {
		goto g
	}
	bT = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[114])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bU)+64))
	if az == 0 {
		goto Z
	}
	bV = m.G1
	bW = m.Env.Py_EnterRecursiveCall(m, bV+11065)
	a = m.M
	if bW != 0 {
		goto g
	}
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, g, ay, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aA != 0 {
		c = aA
		goto y
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX != 0 {
		goto g
	}
	bY = m.G1
	bZ = m.G19
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.Env.PyErr_SetString(m, b0, bY+43629)
	a = m.M
	z = d
	A = V
	goto i
X:
	bS = Fn10052(m, d, e)
	a = m.M
	ax = bS
	goto Y
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
ab:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	f = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483647), W)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aK = 411
	if f != 0 {
		goto ac
	}
	q = c
	r = W
	s = aK
	t = c
	goto t
Z:
	aB = m.Env.PyObject_Call(m, g, ay, d)
	a = m.M
	if aB == 0 {
		goto g
	}
	c = aB
	goto y
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
ad:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	n = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483647), X)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto n
	}
	Y = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		aO = Y
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN
ae:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if n == 0 {
		q = c
		r = X
		s = aK
		t = c
		goto t
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[117])))
	p = m.Env.PyUnicode_Join(m, b6, n)
	a = m.M
	if p == 0 {
		Z = c
		aa = 0
		B = n
		ab = 411
		ac = c
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aS = m.Env.PyObject_VectorcallMethod(m, b8, b+56, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if aS != 0 {
		aY = aS
		goto af
	}
	aX = m.G1
	Fn9920(m, aX+41256, 411, aX+1941)
	a = m.M
	aY = 0
af:
	D = aY
	E = c
	goto N
}
func Fn10204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cj = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 55635
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104833
	bu = m.G12
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, y+104287, b)
	a = m.M
b:
	bh = m.G1
	Fn10080(m, bh+55555, 213, bh+2360)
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
	Fn10080(m, bc+55555, g, bc+2360)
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
	T = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[120])))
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
	bn = Fn10172(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, bm+55635, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 55635
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104833
	bo = m.G12
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+104287, b+32)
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
	by = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[121])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[122])))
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
	bE = m.G21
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
	n = Fn10092(m, r, af, ag)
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
	an = Fn10205(m, j, n)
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	as = 230
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	s = Fn10092(m, bI, b+60, -2147483647)
	a = m.M
	if s == L {
		f = L
		g = as
		goto a
	}
	N = 0
	Fn10206(m, s, N)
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
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, Z, bB)
	a = m.M
	if bC == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn10099(m, I)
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
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[124])))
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
	bN = m.G28
	bO = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[125])))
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
	bV = m.G29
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
	bR = m.G28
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
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[124])))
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
	b3 = m.G9
	if c == b3 {
		goto z
	}
	b4 = m.G10
	if c == b4 {
		goto z
	}
	b5 = m.G5
	if c != b5 {
		goto ag
	}
z:
	b6 = m.G9
	aL = base.B2i32(c == b6)
ah:
	if aL != 0 {
		goto e
	}
	b7 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[120])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[126])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[127])))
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
func Fn10270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 55546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	bp = m.G12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, s+104287, b)
	a = m.M
b:
	bf = m.G1
	Fn10080(m, bf+55528, 755, bf+2360)
	a = m.M
	C = 0
c:
	m.G0 = b + 80
	return C
t:
	bt = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[128])))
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
	bx = m.G9
	if d == bx {
		goto u
	}
	by = m.G10
	if d == by {
		goto u
	}
	bz = m.G5
	if d != bz {
		goto I
	}
u:
	bA = m.G9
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
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[128])))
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
	Fn10080(m, aK+55528, h, aK+2360)
	a = m.M
	Fn10081(m, G, b+76, b+68, b+72)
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
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[129])))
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
	Fn10080(m, bc+55528, aY, bc+2360)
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
	bj = Fn10172(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, bi+55546, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 55546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	bk = m.G12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, q+104287, b+32)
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
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[125])))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[130])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[131])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[132])))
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
func Fn10303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bV = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 35640
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	bs = m.G12
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, t+104287, b)
	a = m.M
a:
	bi = m.G1
	Fn10080(m, bi+35623, 1167, bi+2360)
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
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[133])))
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
	bm = Fn10172(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, bl+35640, K)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 35640
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	bn = m.G12
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, q+104287, b+32)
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
	Fn10080(m, be+35623, o, be+2360)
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
	Fn10080(m, P+35623, 1181, P+2360)
	a = m.M
	Fn10081(m, s, b+76, b+72, b+68)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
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
	bD = m.G9
	if f == bD {
		goto C
	}
	bE = m.G10
	if f == bE {
		goto C
	}
	bF = m.G5
	if f != bF {
		goto Y
	}
C:
	bG = m.G9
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
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[135])))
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
	bK = m.G16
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
	R = Fn10099(m, Q)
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
func Fn10335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, bK, b, am, s, bL, R, n, bM, an, S, ao, T, ap, bN, C int32
	var c, d, aq, bO, U, bP, u, ar, as, bQ, bR, bS, V, e, at, bT int32
	var W, bU, v, au, av, bV, bW, bX, X, g, bY, bZ, t, w, aw, ax int32
	var Y, Z, ay, az, D, h, E, o, aA, i, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, b0, b1, b2, b3, p, aK, aL, aM, aN, aO, F, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, G, aY, aZ, aa, a0, b4, H, q, j int32
	var b5, a1, b6, b7, b8, b9, ca, ab, a2, ac, a3, cb, a4, ad, a5, cc int32
	var cd, ae, I, ce, af, cf, x, a6, a7, cg, ch, ci, a8, f, cj, ck int32
	var y, z, a9, ba, ag, ah, bb, bc, J, k, K, r, bd, A, be, bf int32
	var bg, bh, ai, bi, bj, aj, bk, bl, ak, bm, bn, bo, L, bp, bq, br int32
	var bs, bt, bu, bv, B, bw, N, bx, by, bz, bA, bB, bC, O, bD, bE int32
	var P, bF, bG, Q, bH, bI, bJ, l int32
	al = 0
	bK = m.G0
	b = bK - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	am = b + 16
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(s)+92))
	R = bL
J:
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	if n == 0 {
		goto K
	}
	bM = m.G5
	if n != bM {
		goto L
	}
K:
	an = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if an != 0 {
		R = an
		goto J
	}
	S = 0
	C = S
	c = S
	d = S
M:
	aq = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[121])))
	U = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	bP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bO, U, bP)
	a = m.M
	if u == 0 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	e = u
P:
	at = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[121])))
	W = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[122])))
	bU = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bT, W, bU)
	a = m.M
	if v == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	g = v
S:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G21
	if bY == bZ {
		goto T
	}
	D = am
	h = 0
	E = -2147483648
	o = g
f:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn10092(m, o, D, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if h == aA {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	if i == aF {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	if aI == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aJ == 0 {
		goto x
	}
	b0 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, i)
	a = m.M
	p = b0
y:
	if p == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aO = *(*int32)(unsafe.Add(a, uint32(s)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = C
	if F == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		l = p
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		l = p
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU == 0 {
		bv = p
		goto B
	}
	l = p
a:
	m.G0 = b + 32
	return l
L:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
U:
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
V:
	bN = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	C = n
	c = T
	d = bN
	goto M
b:
	bw = *(*int32)(unsafe.Add(a, uint32(s)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = C
	if N == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Q == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	bJ = m.G1
	Fn10080(m, bJ+68030, B, bJ+2360)
	a = m.M
	l = 0
	goto a
p:
	B = 1617
	goto b
B:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = bv
	goto a
c:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == aX {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+88))
	b4 = m.G34
	H = 1615
	if a0 == aa {
		B = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b4)))
	if q == j {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if a1&67108864 == 0 {
		goto W
	}
	b6 = Fn10097(m, q, j)
	a = m.M
	ae = b6
C:
	if ae == 0 {
		B = H
		goto b
	}
r:
	I = m.G1
	Fn10080(m, I+68030, 1615, I+2360)
	a = m.M
	Fn10081(m, s, b+20, b+24, b+28)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	af = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	cf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ce, af, cf)
	a = m.M
	if x == 0 {
		goto X
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		f = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a6 + 1
	f = x
D:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ck = m.G21
	if cj == ck {
		goto Y
	}
	J = am
	k = 0
	K = -2147483648
	r = f
s:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	A = Fn10092(m, r, J, K)
	a = m.M
	if k == bd {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if A == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(s)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = C
	if L == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto u
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto v
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d == 0 {
		l = A
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		l = A
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		l = A
		goto a
	}
	bv = A
	goto B
N:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto Z
	}
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, as, bR)
	a = m.M
	if bS == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	V = Fn10099(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if V == 0 {
		goto c
	}
	e = V
	goto P
d:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
Q:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto I
	}
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, av, bW)
	a = m.M
	if bX != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto d
I:
	X = Fn10099(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	if X == 0 {
		goto d
	}
	g = X
	goto S
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
T:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	Y = 1
	Z = b + 12
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		D = Z
		h = w
		E = Y
		o = t
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		D = Z
		h = w
		E = Y
		o = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = Z
	h = w
	E = Y
	o = t
	goto f
x:
	if aH == 0 {
		goto ad
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if b1 != 0 {
		b2 = Fn10186(m, e, i)
		a = m.M
		p = b2
		goto y
	}
ad:
	b3 = Fn10187(m, e, i)
	a = m.M
	p = b3
	goto y
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto e
	}
	if -1 < a1 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if b9&1073741824 == 0 {
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if ca&64 == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ab == 0 {
		goto ae
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if a2 < 1 {
		B = H
		goto b
	}
	ac = ab + 16
	a3 = a2
af:
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cb == j {
		goto r
	}
	a4 = a3 + -1
	if a4 == 0 {
		B = H
		goto b
	}
	ac = ac + 4
	a3 = a4
	goto af
e:
	cd = m.Env.PyErr_GivenExceptionMatches(m, q, j)
	a = m.M
	ae = cd
	goto C
ae:
	ad = q
ag:
	if ad == 0 {
		goto ah
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if a5 != j {
		ad = a5
		goto ag
	}
	goto r
ah:
	cc = m.G18
	ae = base.B2i32(j == cc)
	goto C
X:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ai
	}
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, a7, ch)
	a = m.M
	if ci == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	a8 = Fn10099(m, af)
	a = m.M
	if a8 == 0 {
		goto p
	}
	f = a8
	goto D
Y:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a9 + 1
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ba + 1
ak:
	ag = 1
	ah = b + 12
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		J = ah
		k = z
		K = ag
		r = y
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		J = ah
		k = z
		K = ag
		r = y
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	J = ah
	k = z
	K = ag
	r = y
	goto s
}
func Fn10337(m *base.Module, l0 int32, l1 int32) int32 {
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
	bw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[121])))
	N = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[138])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[139])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[140])))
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
	bF = m.G21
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
	x = Fn10092(m, w, av, aw)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[121])))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[136])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[121])))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[141])))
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
	Fn10064(m, r)
	a = m.M
	a9 = m.G1
	Fn10080(m, a9+7155, 1640, a9+2360)
	a = m.M
	Fn10081(m, y, b+28, b+24, b+20)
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
	d = Fn10093(m, c, C, 0)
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
	b0 = m.G9
	if d == b0 {
		goto w
	}
	b1 = m.G10
	if d == b1 {
		goto w
	}
	b2 = m.G5
	if d != b2 {
		goto Z
	}
w:
	b3 = m.G9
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
	Fn10170(m, b5, Y, Z, s)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	I = H
g:
	Fn10082(m, y, l, F, n)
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
	Fn10080(m, bu+7155, 1639, bu+2360)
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
	by = m.G16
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
	O = Fn10099(m, N)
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
	Fn10064(m, Y)
	a = m.M
	Fn10064(m, Z)
	a = m.M
	Fn10064(m, s)
	a = m.M
	Fn10082(m, y, l, F, n)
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
	b7 = m.Env.Py_EnterRecursiveCall(m, b6+11065)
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
	ca = m.G19
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+43629)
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
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aM, bM)
	a = m.M
	if bN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	U = Fn10099(m, T)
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
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aU, bV)
	a = m.M
	if bW == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	X = Fn10099(m, W)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[142])))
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
func Fn11578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 42016
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 104833
	b3 = m.G12
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, P+104287, b+48)
	a = m.M
b:
	bw = m.G1
	Fn11364(m, bw+41911, 397, bw+2380)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[144])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[145])))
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
	bK = m.G31
	if ap == bK {
		goto M
	}
	bL = m.G32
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
	bY = m.G21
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
	q = Fn11362(m, p, L, K, ab)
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
	Fn11364(m, a7+41911, a5, a7+2380)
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
	bA = Fn11492(m, l3, l1+l2<<2, b+104, S, b+100, l2, Q, bz+42016, S)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 42016
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 104833
	bB = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+104287, b+80)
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
	Fn11364(m, bl+41911, 399, bl+2380)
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
	bZ = Fn11532(m)
	a = m.M
	if bZ != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	bb = m.G1
	if h != 0 {
		goto W
	}
	bc = 21920
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + bc
	b0 = m.G22
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bb+45284, b+32)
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
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+104371, b)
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
	ax = 21920
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw + ax
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aw+45284, b+16)
	a = m.M
	goto e
af:
	ax = 104833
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
	bW = Fn11535(m, bV)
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
	bc = 104833
	goto X
}
func Fn11906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bU = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21920
	bf = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, s+104287, b)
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
	Fn11626(m, ba+79313, 902, ba+2932)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21920
	bR = m.G12
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, v+104287, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[150])))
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
	Fn11626(m, aL+79313, f, aL+2932)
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
	bj = Fn11780(m, l3, T, b+64, b+96, l2, r, bi+80351)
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
	be = Fn11780(m, l3, T, b+64, b+96, l2, r, bd+80351)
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
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[151])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[152])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[153])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[154])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[155])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[155])))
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
func Fn11917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b4 = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 31643
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 104833
	bm = m.G12
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, x+104287, b)
	a = m.M
b:
	W = m.G1
	Fn11626(m, W+31624, 1030, W+2932)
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
	Fn11626(m, a6+31624, a3, a6+2932)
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
	Fn11626(m, a2+31624, a1, a2+2932)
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
	Fn11626(m, aI+31624, i, aI+2932)
	a = m.M
	l = 0
	goto e
g:
	bs = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[159])))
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
	bx = m.G21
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
	o = Fn11635(m, t, ad, ae)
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
	bp = m.G16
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
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[157])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[158])))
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
	bg = Fn11780(m, l3, l1+l2<<2, b+56, b+52, l2, C, bf+31643)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 31643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104833
	bh = m.G12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+104287, b+32)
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
	V = Fn11645(m, E)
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
	al = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[160])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[161])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[163])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[164])))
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
	bM = m.G28
	bN = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[162])))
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
	bU = m.G29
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
	bQ = m.G28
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
	aN = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[164])))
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
	Fn11626(m, a0+31624, aX, a0+2932)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[160])))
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
	y = Fn11817(m, r, 11, 0)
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
func Fn11940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cn = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 43473
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 104833
	bD = m.G12
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, N+104287, b)
	a = m.M
b:
	bs = m.G1
	Fn11626(m, bs+43406, 1316, bs+2932)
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
	bH = m.G9
	if d == bH {
		goto l
	}
	bI = m.G10
	if d == bI {
		goto l
	}
	bJ = m.G5
	if d != bJ {
		goto E
	}
l:
	bK = m.G9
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
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	ar = 1318
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	A = Fn11635(m, bO, b+60, -2147483647)
	a = m.M
	if A == T {
		ac = T
		ad = ar
		goto n
	}
	B = 0
	Fn11676(m, A, B, B, B)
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
	Fn11604(m, n)
	a = m.M
	Fn11604(m, o)
	a = m.M
	Fn11604(m, p)
	a = m.M
	Fn11604(m, l)
	a = m.M
	bo = m.G1
	Fn11626(m, bo+43406, q, bo+2932)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[165])))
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
	bw = Fn11780(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bv+43473)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 43473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 104833
	bx = m.G12
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, K+104287, b+32)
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
	at = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[166])))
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
	bT = m.G9
	if e == bT {
		goto p
	}
	bU = m.G10
	if e == bU {
		goto p
	}
	bV = m.G5
	if e != bV {
		goto O
	}
p:
	bW = m.G9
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[168])))
	i = Fn11624(m, bY)
	a = m.M
	if i == 0 {
		z = O
		goto c
	}
	bZ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[169])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[170])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[171])))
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
	g = Fn11825(m, j, s, aU)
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
	b4 = m.G21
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
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	D = Fn11635(m, C, aJ, aK)
	a = m.M
	Fn11604(m, W)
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
	Fn11676(m, D, E, E, E)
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
	h = Fn11827(m, u, v, bc)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[173])))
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
	u = Fn11921(m, g, y, a4)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[174])))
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
