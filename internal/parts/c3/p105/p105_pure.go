//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p104"
	"math"
	"unsafe"
)

func Fn1249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, b, X, bd, w, Y, G, Z, H, aa, be, bf, I, ab, J, ac int32
	var x, bg, bh, bi, bj, bk, ad, K, L, ae, bl, af, ag, N, h, i int32
	var bm, bn, bo, bp, ah, ai, y, bq, O, br, o, aj, ak, al, bs, bt int32
	var bu, P, bv, Q, p, am, an, bw, R, bx, q, ao, ap, by, bz, bA int32
	var aq, ar, bB, S, bC, r, as, at, bD, bE, bF, au, c, av, bG, T int32
	var bH, s, aw, ax, bI, bJ, bK, ay, z, e, g, bL, bM, bN, az, bO int32
	var aA, bP, bQ, U, bR, bS, aB, bT, aC, bU, bV, bW, bX, j, aD, aE int32
	var aF, aG, bY, bZ, V, W, aH, aI, aJ, aK, k, aL, t, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, l, n, aW, aX, aY, aZ, A, a0, a1 int32
	var d, a2, f, B, a3, a4, C, a5, a6, u, D, b0, b1, b2, E, a7 int32
	var a8, F, a9, ba, bb, v int32
	var b3 int64
	_, _ = bi, b2
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	X = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	b3 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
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
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 87259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, x+99579, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	bb = m.G1
	Fn942(m, bb+87232, 838, bb+1742)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 87259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 20997
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, D+99579, b+32)
	a = m.M
	goto c
K:
	u = h + 2
	goto b
L:
	u = h + 3
	goto b
f:
	ai = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	br = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bq, O, br)
	a = m.M
	if o == 0 {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if aj < 1073741824 {
		goto N
	}
	if y == o {
		goto i
	}
q:
	ar = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if r == 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		c = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	c = r
r:
	av = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5])))
	bH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bG, T, bH)
	a = m.M
	if s == 0 {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		z = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	z = s
s:
	e = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e == 0 {
		aV = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto Q
	}
	l = e
	n = 0
u:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if n == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	A = 841
	if l == 0 {
		d = A
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		d = A
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		d = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = A
a:
	a2 = m.G1
	Fn942(m, a2+87232, d, a2+1742)
	a = m.M
	f = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		v = f
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		v = f
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		v = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = f
	goto e
w:
	ad = (2 - l2) & 3
	if ad == 0 {
		N = l2
		goto R
	}
	K = l2
	L = b + 56 + l2<<2
	ae = ad
S:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if bl == 0 {
		u = K
		goto b
	}
	af = K + 1
	ag = ae + -1
	if ag != 0 {
		K = af
		L = L + 4
		ae = ag
		goto S
	}
	N = af
R:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = N
	i = b + 56 + N<<2
T:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if bm == 0 {
		u = h
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bn != 0 {
		goto U
	}
	u = h + 1
	goto b
H:
	bj = m.G1
	bk = Fn1153(m, l3, Y, b+64, b+56, l2, w, bj+87259)
	a = m.M
	if bk < 0 {
		goto c
	}
	goto w
o:
	if l2 != 2 {
		goto J
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	be = m.G1
	bf = Fn1153(m, l3, Y, b+64, b+56, l2, w, be+87259)
	a = m.M
	if bf < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
I:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto p
U:
	bo = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bo == 0 {
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bp == 0 {
		goto L
	}
	ah = h + 4
	if ah != 2 {
		h = ah
		i = i + 16
		goto T
	}
	goto f
i:
	an = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if q == 0 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
	goto g
x:
	if 1073741823 < Q {
		goto y
	}
	am = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if y != p {
		goto q
	}
	goto i
M:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto z
	}
	bs = m.G18
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, al, bt)
	a = m.M
	if bu != 0 {
		goto aa
	}
	d = 839
	goto a
N:
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	Q = ak
	p = o
	goto x
z:
	P = Fn945(m, O)
	a = m.M
	if P != 0 {
		goto ab
	}
	d = 839
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bv
	p = P
	goto x
y:
	if y != p {
		goto q
	}
	goto i
Z:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto A
	}
	by = m.G18
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ap, bz)
	a = m.M
	if bA != 0 {
		goto ac
	}
	d = 840
	goto a
A:
	aq = Fn945(m, R)
	a = m.M
	if aq != 0 {
		f = aq
		goto g
	}
	d = 840
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
t:
	l = 0
	n = aV
	goto u
l:
	aV = 0
	goto t
m:
	d = 841
	goto a
O:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto ad
	}
	bD = m.G18
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, at, bE)
	a = m.M
	if bF == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	au = Fn945(m, S)
	a = m.M
	if au == 0 {
		goto m
	}
	c = au
	goto r
P:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto ae
	}
	bI = m.G18
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ax, bJ)
	a = m.M
	if bK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ay = Fn945(m, T)
	a = m.M
	if ay == 0 {
		goto l
	}
	z = ay
	goto s
Q:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[7])))
	bN = m.Env.PyDict_SetItem(m, g, bM, y)
	a = m.M
	if bN < 0 {
		l = e
		n = g
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	az = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	aA = b + 64 | 4
	bP = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9])))
	bQ = m.G8
	U = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bP != U {
		goto af
	}
	aB = 24
ag:
	bT = m.G8
	aC = *(*int32)(unsafe.Add(a, uint32(bT+aB)))
	if aC == 0 {
		goto B
	}
	bU = m.G8
	bV = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, bU, aA, -2147483645, 0)
	a = m.M
	j = bV
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto D
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if j == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G23
	if bY == bZ {
		goto ai
	}
	k = 0
	aL = b + 68
	t = c
	aM = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aN = 0
	aO = Fn931(m, t, aL, aM, aN)
	a = m.M
	if k == aN {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	if aO != 0 {
		f = aO
		goto g
	}
	goto m
B:
	bW = m.G8
	bX = m.Env.PyObject_VectorcallDict(m, bW, aA, int32(-2147483645), int32(0))
	a = m.M
	j = bX
	goto ah
af:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if bR&8 == 0 {
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aB = bS
	goto ag
ai:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aI + 1
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	k = W
	aL = b + 64
	t = V
	aM = 2
	goto aj
}
func Fn1298(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn1302(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn1759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bj, b, bk, J, K, V, L, bl, bm, i, z, bn, bo, bp, A int32
	var W, d, X, Y, bq, N, br, r, Z, B, bs, bt, bu, aa, ab, ac int32
	var bv, bw, bx, ad, j, ae, af, ag, ah, by, O, bz, s, ai, aj, bA int32
	var bB, bC, ak, k, al, am, an, bD, ao, bE, bF, bG, bH, ap, aq, C int32
	var ar, bI, as, bJ, at, au, P, av, D, bK, bL, aw, ax, c, ay, bM int32
	var Q, bN, t, az, aA, bO, bP, bQ, aB, g, R, bR, aC, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, E, aD, l, b3, b4, u, v, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, b5, b6, S, T, aM, aN, aO, aP, o int32
	var w, aQ, aR, aS, F, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var n, h, a4, G, H, a5, a6, a7, a8, a9, ba, e, f, bb, p, q int32
	var x, bc, bd, be, bf, I, bg, bh, bi, y int32
	var b7 int64
	_, _ = bp, bu
	U = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	bk = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == U {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 15359
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 100125
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, B+99579, b)
	a = m.M
b:
	bi = m.G1
	Fn1535(m, bi+15330, 601, bi+1545)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
e:
	if p == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		y = q
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		y = q
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		y = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = q
	goto d
a:
	bb = m.G1
	Fn1535(m, bb+15330, f, bb+1545)
	a = m.M
	p = e
	q = 0
	x = d
	goto e
m:
	e = 0
	f = 603
	goto a
g:
	ae = m.Env.PyObject_IsInstance(m, d, j)
	a = m.M
	if ae != -1 {
		goto G
	}
	G = j
	H = 603
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a5 <= 1073741823 {
		goto I
	}
	e = 0
	f = H
	goto a
J:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto K
	}
	bv = m.G18
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, ac, bw)
	a = m.M
	if bx == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ad = Fn1538(m, N)
	a = m.M
	if ad == 0 {
		goto m
	}
	j = ad
	goto g
L:
	if i == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
M:
	Y = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	N = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if r == 0 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		j = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
	j = r
	goto g
j:
	if l2 != 1 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	d = A
	goto h
k:
	L = 0
	bl = m.G1
	bm = Fn1673(m, l3, l1+l2<<2, b+64, L, b+60, l2, J, bl+15359, L)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm < L {
		goto L
	}
	if l2 != 0 {
		d = i
		goto h
	}
	if i != 0 {
		d = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 15359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 100125
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, z+99579, b+32)
	a = m.M
	goto b
E:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto k
n:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	e = a8
	f = ba
	goto a
G:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if ae == 0 {
		goto P
	}
	n = 0
	h = d
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4 <= 1073741823 {
		goto Q
	}
	p = n
	q = h
	x = h
	goto e
p:
	e = 0
	f = 605
	goto a
P:
	ah = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	O = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	bz = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, by, O, bz)
	a = m.M
	if s == 0 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		k = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ai + 1
	k = s
q:
	al = m.Env.PyObject_IsInstance(m, d, k)
	a = m.M
	if al != -1 {
		goto S
	}
	G = k
	H = 605
	goto H
R:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto T
	}
	bA = m.G18
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aj, bB)
	a = m.M
	if bC == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ak = Fn1538(m, O)
	a = m.M
	if ak == 0 {
		goto p
	}
	k = ak
	goto q
S:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if al == 0 {
		goto U
	}
	bD = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ao {
		goto V
	}
	bE = m.G11
	*(*int32)(unsafe.Add(a, uint32(bE))) = ao + 1
V:
	bF = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[14])))
	ap = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = 0
	C = m.Env.PyObject_VectorcallMethod(m, bH, b+64, int32(-2147483645), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ar {
		goto s
	}
	bI = m.G11
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = as
	if as != 0 {
		goto s
	}
	bJ = m.G11
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
s:
	if C != 0 {
		goto W
	}
	e = aq
	f = 606
	goto a
t:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	n = a1
	h = a2
	goto c
U:
	av = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[15])))
	bK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[16])))
	bL = m.Env.PyObject_GetOptionalAttr(m, d, bK, b+64)
	a = m.M
	if bL != 0 {
		goto X
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		c = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
	c = D
u:
	ay = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[11])))
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bM, Q, bN)
	a = m.M
	if t == 0 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		g = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
	g = t
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G14
	if R != bR {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		l = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	l = c
w:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[18])))
	u = m.Env.PyUnicode_Concat(m, b4, l)
	a = m.M
	if u != 0 {
		goto aa
	}
	v = l
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aG = 611
	if v == 0 {
		e = c
		f = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		e = c
		f = aG
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	aJ = 611
	if aI == 0 {
		a8 = c
		a9 = v
		ba = aJ
		goto n
	}
	e = c
	f = aJ
	goto a
W:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(at <= 1073741823) {
		n = 0
		h = C
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	P = 0
	if au == P {
		a1 = P
		a2 = C
		a3 = d
		goto t
	}
	n = P
	h = C
	goto c
X:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax != 0 {
		c = ax
		goto u
	}
	e = 0
	f = 608
	goto a
Y:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	bO = m.G18
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aA, bP)
	a = m.M
	if bQ != 0 {
		goto ac
	}
	e = c
	f = 609
	goto a
y:
	aB = Fn1538(m, Q)
	a = m.M
	if aB != 0 {
		g = aB
		goto v
	}
	e = c
	f = 609
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b6 = m.G23
	if b5 == b6 {
		goto ad
	}
	o = 0
	w = g
	aQ = b + 68
	aR = -2147483646
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aS = 0
	F = Fn1528(m, w, aQ, aR, aS)
	a = m.M
	if o == aS {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if F != 0 {
		goto af
	}
	e = c
	f = 609
	goto a
Z:
	bS = m.G12
	if R != bS {
		goto ag
	}
	bT = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
	bV = m.T0[bU].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = bV
C:
	aD = 0
	if E == aD {
		v = aD
		goto ab
	}
	l = E
	goto w
ag:
	bW = m.G34
	if R == bW {
		bX = m.G34
		bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
		bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		E = bZ
		goto C
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[19])))
	b2 = m.Env.PyObject_Format(m, c, b1)
	a = m.M
	E = b2
	goto C
ad:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	o = T
	w = S
	aQ = b + 64
	aR = 3
	goto ae
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if !(aZ <= 1073741823) {
		n = c
		h = d
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		n = c
		h = d
		goto c
	}
	a1 = c
	a2 = d
	a3 = F
	goto t
Q:
	*(*int32)(unsafe.Add(a, uint32(h))) = a4 + 1
	p = n
	q = h
	x = h
	goto e
I:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	a7 = 0
	if a6 != 0 {
		e = a7
		f = H
		goto a
	}
	a8 = a7
	a9 = G
	ba = H
	goto n
}
func Fn2535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, n, bs, A, B, aa, C, bt, bu, g, bv, ab, bw, ac, D int32
	var ad, bx, ae, by, af, E, ag, bz, ah, bA, ai, F, aj, bB, ak, bC int32
	var al, G, am, bD, an, bE, ao, H, ap, bF, aq, bG, ar, I, as, bH int32
	var bI, bJ, at, J, au, av, o, K, bK, aw, bL, bM, L, bN, bO, ax int32
	var h, bP, ay, az, bQ, bR, bS, aA, aB, p, aC, aD, q, aE, aF, r int32
	var aG, aH, s, aI, aJ, t, aK, aL, aM, aN, bT, bU, aO, N, bV, bW int32
	var aP, bX, bY, O, bZ, b0, aQ, b1, b2, P, b3, b4, i, Q, R, S int32
	var T, U, V, aR, b5, W, b6, j, aS, aT, b7, b8, b9, aU, d, ca int32
	var cb, X, Y, aV, aW, aX, aY, c, e, aZ, a0, a1, cc, f, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, k, u, bf, bg, v int32
	var bh, bi, w, bj, bk, x, bl, bm, y, bn, bo, z, bp, bq, l int32
	var Z, cd, ce, cf int64
	_ = bS
	br = m.G0
	b = br - 96
	m.G0 = b
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	n = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	cd = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	if l3 == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A <= -1 {
		goto b
	}
	if A == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 67670
	bP = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	if -1 < l2 {
		goto B
	}
	ay = h + 5543
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if -1 < l2 {
		goto D
	}
	az = h + 20997
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, h+99579, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aM = m.G1
	Fn2362(m, aM+67644, 2111, aM+2486)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
i:
	aR = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[24])))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[25])))
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b5, W, b6)
	a = m.M
	if j == 0 {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		d = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
	d = j
s:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G23
	if ca == cb {
		goto G
	}
	c = 0
	e = d
	aZ = b + 64 | 4
	a0 = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	a1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	f = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[27])))
	if f == 0 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
J:
	a3 = m.Env.PyObject_Vectorcall(m, e, aZ, a0, f)
	a = m.M
	if c == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if a3 == 0 {
		goto a
	}
	k = a3
K:
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if u == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if y == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		l = k
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		l = k
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = k
	goto c
v:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bV
	if 1073741823 < N {
		goto L
	}
	bW = m.G5
	aP = N + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = aP
	O = aP
M:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bZ
	if 1073741823 < O {
		goto N
	}
	b0 = m.G5
	aQ = O + 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = aQ
	P = aQ
O:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3
	if 1073741823 < P {
		goto P
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = P + 1
P:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	Q = i
	R = aO
	S = i
	T = i
	U = i
	V = i
	goto i
w:
	bT = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aO = aN
	N = bU
	goto v
Q:
	if g == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
q:
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		goto A
	}
r:
	C = 0
	bt = m.G1
	bu = Fn2467(m, l3, l1+l2<<2, b+64, C, b+32, l2, A, bt+67670, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bu < C {
		goto Q
	}
	if g != 0 {
		D = g
		goto T
	}
	bv = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ab {
		goto U
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ab + 1
U:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	D = ac
T:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ad != 0 {
		E = ad
		goto V
	}
	bx = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ae {
		goto W
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ae + 1
W:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	E = af
V:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ag != 0 {
		F = ag
		goto X
	}
	bz = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ah {
		goto Y
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ah + 1
Y:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	F = ai
X:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aj != 0 {
		G = aj
		goto Z
	}
	bB = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ak {
		goto aa
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ak + 1
aa:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	G = al
Z:
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if am != 0 {
		H = am
		goto ab
	}
	bD = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < an {
		goto ac
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = an + 1
ac:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	H = ao
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap != 0 {
		Q = ap
		R = D
		S = E
		T = F
		U = G
		V = H
		goto i
	}
	bF = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aq {
		goto ad
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = aq + 1
ad:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	Q = ar
	R = D
	S = E
	T = F
	U = G
	V = H
	goto i
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	goto r
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if 1073741823 < K {
		goto af
	}
	bK = m.G5
	aw = K + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw
	L = aw
ag:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	if 1073741823 < L {
		aN = o
		goto w
	}
	bO = m.G5
	ax = L + 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ax
	aO = o
	N = ax
	goto v
R:
	bJ = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if at < 1073741824 {
		goto ah
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	aN = J
	goto w
S:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
ai:
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	o = I
	K = bI
	goto x
ah:
	au = m.G5
	av = at + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	o = au
	K = av
	goto x
af:
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	L = bM
	goto ag
B:
	ay = h + 4790
	goto C
D:
	az = h + 100125
	goto E
L:
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	O = bY
	goto M
N:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	P = b2
	goto O
a:
	be = m.G1
	Fn2362(m, be+67644, 2147, be+2486)
	a = m.M
	k = 0
	goto K
F:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto aj
	}
	b7 = m.G18
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aT, b8)
	a = m.M
	if b9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aU = Fn2378(m, W)
	a = m.M
	if aU == 0 {
		goto a
	}
	d = aU
	goto s
G:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aV + 1
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	c = Y
	e = X
	aZ = b + 64
	a0 = 1
	goto H
I:
	if c == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	ch = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 68409
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 20997
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, v+99579, b)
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
	Fn2362(m, bg+68383, 3226, bg+2486)
	a = m.M
	bh = 0
u:
	m.G0 = b + 160
	return bh
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 68409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 20997
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, F+99579, b+32)
	a = m.M
	G = l
	goto c
b:
	aK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[25])))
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
	cc = m.G23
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
	cd = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	g = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[35])))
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
	bl = Fn2467(m, l3, l1+l2<<2, b+112, L, b+64, l2, I, bk+68409, L)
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
	Fn2362(m, a7+68383, 3294, a7+2486)
	a = m.M
	a8 = 0
	goto A
v:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ai
	}
	b8 = m.G18
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aM, b9)
	a = m.M
	if ca == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aN = Fn2378(m, V)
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
func Fn2582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, bj, b, i, q, l, bk, bl, T, bm, U, bn, V, r, W, bo int32
	var X, bp, Y, s, Z, bq, aa, br, ab, t, ac, bs, ad, bt, ae, u int32
	var af, bu, ag, bv, ah, v, ai, bw, aj, bx, ak, w, al, by, am, bz int32
	var an, x, ao, bA, ap, bB, aq, y, ar, bC, as, bD, at, z, au, bE int32
	var av, bF, aw, A, ax, bG, ay, bH, az, bI, c, bJ, aA, bK, aB, bL int32
	var aC, bM, aD, bN, aE, bO, aF, bP, aG, bQ, aH, bR, aI, bS, aJ, bT int32
	var d, aK, n, bU, bV, bW, aL, B, o, aM, aN, aO, aP, C, D, E int32
	var F, G, H, I, J, K, L, N, aQ, bX, O, bY, j, aR, aS, bZ int32
	var b0, b1, aT, f, b2, b3, P, Q, aU, aV, aW, aX, e, g, aY, aZ int32
	var a0, b4, h, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, R, p, bf, bg, bh, bi int32
	var k, b5, b6, b7, b8, b9, ca int64
	_ = bW
	S = 0
	bj = m.G0
	b = bj - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	i = m.G1
	b5 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	if l3 == S {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto g
	}
	if q == 0 {
		goto f
	}
	if l2 != 0 {
		goto h
	}
	l = 0
	bk = m.G1
	bl = Fn2467(m, l3, l1+l2<<2, b+80, l, b+32, l, q, bk+68667, l)
	a = m.M
	if bl < l {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if T != 0 {
		r = T
		goto p
	}
	bm = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < U {
		goto q
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = U + 1
q:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	r = V
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W != 0 {
		s = W
		goto r
	}
	bo = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < X {
		goto s
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = X + 1
s:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	s = Y
r:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 0 {
		t = Z
		goto t
	}
	bq = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aa {
		goto u
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = aa + 1
u:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	t = ab
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ac != 0 {
		u = ac
		goto v
	}
	bs = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ad {
		goto w
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ad + 1
w:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	u = ae
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if af != 0 {
		v = af
		goto x
	}
	bu = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ag {
		goto y
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ag + 1
y:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	v = ah
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai != 0 {
		w = ai
		goto z
	}
	bw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < aj {
		goto A
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = aj + 1
A:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	w = ak
z:
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if al != 0 {
		x = al
		goto B
	}
	by = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < am {
		goto C
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = am + 1
C:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	x = an
B:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao != 0 {
		y = ao
		goto D
	}
	bA = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ap {
		goto E
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ap + 1
E:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	y = aq
D:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar != 0 {
		z = ar
		goto F
	}
	bC = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < as {
		goto G
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = as + 1
G:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	z = at
F:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au != 0 {
		A = au
		goto H
	}
	bE = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < av {
		goto I
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = av + 1
I:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	A = aw
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		C = r
		D = ax
		E = s
		F = t
		G = u
		H = v
		I = w
		J = x
		K = y
		L = z
		N = A
		goto i
	}
	bG = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ay {
		goto J
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ay + 1
J:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	C = r
	D = az
	E = s
	F = t
	G = u
	H = v
	I = w
	J = x
	K = y
	L = z
	N = A
i:
	aQ = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24])))
	O = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[25])))
	bY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bX, O, bY)
	a = m.M
	if j == 0 {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
	f = j
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b3 = m.G23
	if b2 == b3 {
		goto L
	}
	e = 0
	g = f
	aY = b + 80 | 4
	aZ = -2147483648
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	a0 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	h = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
	if h == 0 {
		goto N
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
O:
	a2 = m.Env.PyObject_Vectorcall(m, g, aY, aZ, h)
	a = m.M
	if e == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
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
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if a2 == 0 {
		goto a
	}
	be = a2
P:
	R = 0
Q:
	p = *(*int32)(unsafe.Add(a, uint32(b+32+R)))
	if p == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	bh = R + 4
	if bh != 44 {
		R = bh
		goto Q
	}
	bi = be
R:
	m.G0 = b + 144
	return bi
m:
	B = aL
S:
	o = *(*int32)(unsafe.Add(a, uint32(b+32+B)))
	if o == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	aO = B + 4
	if aO != 44 {
		B = aO
		goto S
	}
	aP = m.G1
	Fn2362(m, aP+68641, 4561, aP+2486)
	a = m.M
	bi = 0
	goto R
g:
	aL = 0
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, n+99579, b)
	a = m.M
	aL = aK
	goto m
f:
	if l2 != 0 {
		goto h
	}
	bI = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bI)))
	if c < 1073741824 {
		goto T
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
U:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
V:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
W:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
X:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
Y:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
Z:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
aa:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
ab:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
ac:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
n:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	C = d
	D = d
	E = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	goto i
ad:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c + 10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	if 1073741813 < c {
		goto n
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = c + 11
	goto n
ae:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	if c != 1073741815 {
		goto ad
	}
	goto ac
af:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	if c < 1073741816 {
		goto ae
	}
	goto ab
ag:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	if c != 1073741817 {
		goto af
	}
	goto aa
ah:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	if c < 1073741818 {
		goto ag
	}
	goto Z
ai:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	if c != 1073741819 {
		goto ah
	}
	goto Y
aj:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	if c < 1073741820 {
		goto ai
	}
	goto X
ak:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	if c != 1073741821 {
		goto aj
	}
	goto W
al:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	if c < 1073741822 {
		goto ak
	}
	goto V
T:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	if c != 1073741823 {
		goto al
	}
	goto U
a:
	bd = m.G1
	Fn2362(m, bd+68641, 4600, bd+2486)
	a = m.M
	be = 0
	goto P
K:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto am
	}
	bZ = m.G18
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aS, b0)
	a = m.M
	if b1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aT = Fn2378(m, O)
	a = m.M
	if aT == 0 {
		goto a
	}
	f = aT
	goto j
L:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aV + 1
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	e = Q
	g = P
	aY = b + 80
	aZ = 1
	goto M
N:
	if e == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, bj, b, i, q, l, bk, bl, T, bm, U, bn, V, r, W, bo int32
	var X, bp, Y, s, Z, bq, aa, br, ab, t, ac, bs, ad, bt, ae, u int32
	var af, bu, ag, bv, ah, v, ai, bw, aj, bx, ak, w, al, by, am, bz int32
	var an, x, ao, bA, ap, bB, aq, y, ar, bC, as, bD, at, z, au, bE int32
	var av, bF, aw, A, ax, bG, ay, bH, az, bI, c, bJ, aA, bK, aB, bL int32
	var aC, bM, aD, bN, aE, bO, aF, bP, aG, bQ, aH, bR, aI, bS, aJ, bT int32
	var d, aK, n, bU, bV, bW, aL, B, o, aM, aN, aO, aP, C, D, E int32
	var F, G, H, I, J, K, L, N, aQ, bX, O, bY, j, aR, aS, bZ int32
	var b0, b1, aT, f, b2, b3, P, Q, aU, aV, aW, aX, e, g, aY, aZ int32
	var a0, b4, h, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, R, p, bf, bg, bh, bi int32
	var k, b5, b6, b7, b8, b9, ca int64
	_ = bW
	S = 0
	bj = m.G0
	b = bj - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	i = m.G1
	b5 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	if l3 == S {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto g
	}
	if q == 0 {
		goto f
	}
	if l2 != 0 {
		goto h
	}
	l = 0
	bk = m.G1
	bl = Fn2467(m, l3, l1+l2<<2, b+80, l, b+32, l, q, bk+68619, l)
	a = m.M
	if bl < l {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if T != 0 {
		r = T
		goto p
	}
	bm = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < U {
		goto q
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = U + 1
q:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	r = V
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W != 0 {
		s = W
		goto r
	}
	bo = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < X {
		goto s
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = X + 1
s:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	s = Y
r:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 0 {
		t = Z
		goto t
	}
	bq = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aa {
		goto u
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = aa + 1
u:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	t = ab
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ac != 0 {
		u = ac
		goto v
	}
	bs = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ad {
		goto w
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ad + 1
w:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	u = ae
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if af != 0 {
		v = af
		goto x
	}
	bu = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ag {
		goto y
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ag + 1
y:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	v = ah
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai != 0 {
		w = ai
		goto z
	}
	bw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < aj {
		goto A
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = aj + 1
A:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	w = ak
z:
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if al != 0 {
		x = al
		goto B
	}
	by = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < am {
		goto C
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = am + 1
C:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	x = an
B:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao != 0 {
		y = ao
		goto D
	}
	bA = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ap {
		goto E
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ap + 1
E:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	y = aq
D:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar != 0 {
		z = ar
		goto F
	}
	bC = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < as {
		goto G
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = as + 1
G:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	z = at
F:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au != 0 {
		A = au
		goto H
	}
	bE = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < av {
		goto I
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = av + 1
I:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	A = aw
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		C = r
		D = ax
		E = s
		F = t
		G = u
		H = v
		I = w
		J = x
		K = y
		L = z
		N = A
		goto i
	}
	bG = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ay {
		goto J
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ay + 1
J:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	C = r
	D = az
	E = s
	F = t
	G = u
	H = v
	I = w
	J = x
	K = y
	L = z
	N = A
i:
	aQ = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24])))
	O = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[25])))
	bY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bX, O, bY)
	a = m.M
	if j == 0 {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
	f = j
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b3 = m.G23
	if b2 == b3 {
		goto L
	}
	e = 0
	g = f
	aY = b + 80 | 4
	aZ = -2147483648
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	a0 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	h = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
	if h == 0 {
		goto N
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
O:
	a2 = m.Env.PyObject_Vectorcall(m, g, aY, aZ, h)
	a = m.M
	if e == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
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
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if a2 == 0 {
		goto a
	}
	be = a2
P:
	R = 0
Q:
	p = *(*int32)(unsafe.Add(a, uint32(b+32+R)))
	if p == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	bh = R + 4
	if bh != 44 {
		R = bh
		goto Q
	}
	bi = be
R:
	m.G0 = b + 144
	return bi
m:
	B = aL
S:
	o = *(*int32)(unsafe.Add(a, uint32(b+32+B)))
	if o == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	aO = B + 4
	if aO != 44 {
		B = aO
		goto S
	}
	aP = m.G1
	Fn2362(m, aP+68593, 4630, aP+2486)
	a = m.M
	bi = 0
	goto R
g:
	aL = 0
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68619
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, n+99579, b)
	a = m.M
	aL = aK
	goto m
f:
	if l2 != 0 {
		goto h
	}
	bI = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bI)))
	if c < 1073741824 {
		goto T
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
U:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
V:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
W:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
X:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
Y:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
Z:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
aa:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
ab:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
ac:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
n:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	C = d
	D = d
	E = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	goto i
ad:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c + 10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	if 1073741813 < c {
		goto n
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = c + 11
	goto n
ae:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	if c != 1073741815 {
		goto ad
	}
	goto ac
af:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	if c < 1073741816 {
		goto ae
	}
	goto ab
ag:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	if c != 1073741817 {
		goto af
	}
	goto aa
ah:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	if c < 1073741818 {
		goto ag
	}
	goto Z
ai:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	if c != 1073741819 {
		goto ah
	}
	goto Y
aj:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	if c < 1073741820 {
		goto ai
	}
	goto X
ak:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	if c != 1073741821 {
		goto aj
	}
	goto W
al:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	if c < 1073741822 {
		goto ak
	}
	goto V
T:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	if c != 1073741823 {
		goto al
	}
	goto U
a:
	bd = m.G1
	Fn2362(m, bd+68593, 4669, bd+2486)
	a = m.M
	be = 0
	goto P
K:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto am
	}
	bZ = m.G18
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aS, b0)
	a = m.M
	if b1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aT = Fn2378(m, O)
	a = m.M
	if aT == 0 {
		goto a
	}
	f = aT
	goto j
L:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aV + 1
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	e = Q
	g = P
	aY = b + 80
	aZ = 1
	goto M
N:
	if e == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn3053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a8, b, d, J, K, a9, ba, bb, bc, L, bd, B, be, n, N, O int32
	var bf, bg, bh, P, e, g, Q, bi, bj, bk, R, bl, bm, o, S, T int32
	var bn, bo, C, D, U, V, W, X, p, i, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, s, ai, aj, t, ak, bp, bq, br, bs, bt, bu, bv int32
	var al, E, bw, am, F, q, bx, by, an, ao, j, ap, aq, bz, bA, u int32
	var ar, as, at, au, h, av, bB, bC, bD, aw, ax, bE, bF, v, ay, az int32
	var aA, aB, k, aC, bG, bH, bI, bJ, bK, bL, bM, aD, bN, bO, bP, bQ int32
	var bR, aE, w, aF, bS, bT, bU, aG, bV, f, bW, bX, bY, G, H, aH int32
	var aI, aJ, aK, r, aL, l, aM, bZ, aN, x, aO, aP, aQ, aR, aS, aT int32
	var b0, aU, b1, y, b2, aV, aW, aX, aY, aZ, a0, b3, b4, b5, z, a1 int32
	var a2, a3, a4, A, a5, a6, c, a7, I int32
	_, _, _, _, _, _, _, _ = bb, bk, br, bD, bI, bR, bU, b5
	a8 = m.G0
	b = a8 - 128
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != 0 {
		goto y
	}
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 45334
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, K+54049, b)
	a = m.M
	c = 1951
a:
	a7 = m.G1
	Fn2794(m, a7+62629, c, a7+779)
	a = m.M
	I = 0
h:
	m.G0 = b + 128
	return I
y:
	bc = m.G5
	if J != bc {
		goto b
	}
	L = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[46])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[47])))
	be = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bd, B, be)
	a = m.M
	if n == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		e = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	e = n
i:
	g = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if g != 0 {
		goto A
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 31632
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, Q+54049, b+16)
	a = m.M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	A = 1954
	if g == 0 {
		c = A
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		c = A
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = A
	goto a
k:
	if aE == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if w != 0 {
		goto C
	}
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF + 63185
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aF+54049, b+96)
	a = m.M
	c = 1960
	goto a
l:
	bN = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	bO = m.G1
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, bO+36157, b+48)
	a = m.M
	c = 1955
	goto a
b:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 0 {
		goto D
	}
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av + 45334
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, av+54049, b+64)
	a = m.M
	c = 1958
	goto a
z:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto m
	}
	bf = m.G18
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, O, bg)
	a = m.M
	if bh != 0 {
		goto E
	}
	c = 1954
	goto a
m:
	P = Fn2797(m, B)
	a = m.M
	if P != 0 {
		e = P
		goto i
	}
	c = 1954
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
A:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
F:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[48])))
	o = m.Env.PyBytes_Join(m, bm, g)
	a = m.M
	if o == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G23
	if bn == bo {
		goto G
	}
	p = e
	i = 0
	Y = b + 124
	Z = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	aa = 0
	ab = Fn2784(m, p, Y, Z, aa)
	a = m.M
	if i == aa {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if ab != 0 {
		goto I
	}
	c = 1954
	goto a
G:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
J:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
K:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	p = C
	i = D
	Y = b + 120
	Z = 2
	goto H
I:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	if s == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if t == 0 {
		ak = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 31632
		bp = m.G16
		bq = *(*int32)(unsafe.Add(a, uint32(bp)))
		br = m.Env.PyErr_Format(m, bq, ak+54049, b+32)
		a = m.M
		c = 1955
		goto a
	}
	bs = m.G5
	if t == bs {
		bt = m.G1
		bu = m.G15
		bv = *(*int32)(unsafe.Add(a, uint32(bu)))
		m.Env.PyErr_SetString(m, bv, bt+57993)
		a = m.M
		c = 1955
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	E = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if E == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bw == 0 {
		goto l
	}
	am = 1955
	F = m.G5
	q = m.Env.PySlice_New(m, F, F, F)
	a = m.M
	if q == 0 {
		c = am
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	by = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, t, q, 0)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if by < 0 {
		c = am
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
L:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	u = m.Env.PyObject_VectorcallMethod(m, bA, b+120, int32(-2147483647), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if u == 0 {
		c = 1956
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
D:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aw + 1
M:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	v = m.Env.PyObject_VectorcallMethod(m, bF, b+120, int32(-2147483647), ax)
	a = m.M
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
	if v == 0 {
		c = 1958
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	k = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if k == 0 {
		aC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 63185
		bG = m.G16
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, aC+54049, b+80)
		a = m.M
		c = 1959
		goto a
	}
	bJ = m.G9
	if k == bJ {
		goto v
	}
	bK = m.G10
	if k == bK {
		goto v
	}
	bL = m.G5
	if k != bL {
		goto N
	}
v:
	bM = m.G9
	aE = base.B2i32(k == bM)
	goto k
N:
	aD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto k
	}
	c = 1959
	goto a
O:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + 45334
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, a0+54049, b+112)
	a = m.M
	z = 1960
	if f == 0 {
		c = z
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		c = z
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = z
	goto a
c:
	b0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aU {
		goto P
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aU + 1
P:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b2
	if y == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		I = aX
		goto h
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	I = aZ
	goto h
C:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		f = w
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	bV = *(*int32)(unsafe.Add(a, uint32(d)+60))
	f = bV
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bW == 0 {
		goto O
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = m.G23
	if bX == bY {
		goto R
	}
	r = f
	aL = b + 124
	l = 0
	aM = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	aN = 0
	x = Fn2784(m, r, aL, aM, aN)
	a = m.M
	if l == aN {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if x != 0 {
		goto T
	}
	c = 1960
	goto a
R:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aH + 1
U:
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aI + 1
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	r = G
	aL = b + 120
	l = H
	aM = 2
	goto S
T:
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, bi, b, T, C, D, U, E, V, F, W, bj, bk, X, bl, Y int32
	var bm, Z, G, aa, bn, ab, bo, ac, H, bp, s, bq, br, bs, t, ad int32
	var ae, u, af, ag, v, ah, I, J, K, ai, bt, aj, bu, ak, L, bv int32
	var al, bw, am, j, c, k, an, bx, by, bz, bA, l, bB, ao, ap, aq int32
	var bC, bD, bE, w, ar, as, x, at, au, av, aw, ax, bF, ay, bG, az int32
	var bH, aA, bI, bJ, aB, bK, bL, aC, bM, bN, aD, bO, bP, n, aE, aF int32
	var aG, d, bQ, aH, bR, aI, bS, bT, h, N, aJ, bU, bV, g, aK, O int32
	var aL, aM, aN, bW, bX, bY, bZ, aO, aP, aQ, aR, aS, b0, b1, o, aT int32
	var aU, aV, b2, aW, b3, aX, b4, b5, i, aY, aZ, a0, b6, b7, a1, a2 int32
	var P, a3, a4, a5, a6, a7, a8, Q, R, S, e, f, a9, y, p, ba int32
	var bb, z, bc, bd, A, be, bf, B, bg, bh, q int32
	var b8, b9 int64
	_, _, _ = bs, bB, bE
	r = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == r {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto f
	}
	if C == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 9686
	bB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	ao = l + 4790
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 1 {
		goto D
	}
	ap = 3
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	if l2 < 1 {
		goto F
	}
	aq = l + 20997
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, l+99579, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	av = m.G1
	Fn3082(m, av+9649, 338, av+2307)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
r:
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		q = p
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		q = p
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	q = p
	goto c
a:
	a9 = m.G1
	Fn3082(m, a9+9649, f, a9+2307)
	a = m.M
	y = e
	p = 0
	goto r
t:
	if ax != 0 {
		goto H
	}
	bF = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ay {
		goto I
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ay + 1
I:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = m.G5
	if 1073741823 < az {
		d = bH
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	bI = m.G5
	if aA != 0 {
		d = bI
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bJ = m.G5
	d = bJ
d:
	bQ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[52])))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aI == 0 {
		goto J
	}
	bS = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, k, aH)
	a = m.M
	h = bS
K:
	N = 353
	if h == 0 {
		e = d
		f = N
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	g = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483645), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto k
	}
	O = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		aM = O
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL
M:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		e = d
		f = N
		goto a
	}
	bW = m.G9
	if g == bW {
		goto u
	}
	bX = m.G10
	if g == bX {
		goto u
	}
	bY = m.G5
	if g != bY {
		goto N
	}
u:
	bZ = m.G9
	aP = base.B2i32(g == bZ)
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if aP != 0 {
		goto P
	}
	aS = 354
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[54])))
	o = Fn3091(m, b1)
	a = m.M
	if o == 0 {
		e = d
		f = aS
		goto a
	}
	Fn3145(m, o)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		e = d
		f = aS
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	aV = 354
	if aU == 0 {
		Q = d
		R = o
		S = aV
		goto l
	}
	e = d
	f = aV
	goto a
Q:
	aw = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto t
	}
	e = c
	f = 349
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
R:
	bx = m.G9
	if j == bx {
		goto w
	}
	by = m.G10
	if j == by {
		goto w
	}
	bz = m.G5
	if j != bz {
		goto Q
	}
w:
	bA = m.G9
	ax = base.B2i32(j == bA)
	goto t
n:
	switch l2 + -1 {
	case 0:
		I = 0
		J = r
		goto x
	case 1:
		ag = r
		goto y
	case 2:
		goto S
	default:
		goto A
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
o:
	bj = m.G1
	bk = Fn3137(m, l3, l1+l2<<2, b+64, b+80, l2, C, bj+9686)
	a = m.M
	if bk < 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X != 0 {
		G = X
		goto T
	}
	bl = m.G9
	Y = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Y {
		goto U
	}
	bm = m.G9
	*(*int32)(unsafe.Add(a, uint32(bm))) = Y + 1
U:
	Z = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	G = Z
T:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aa != 0 {
		H = aa
		goto V
	}
	bn = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ab {
		goto W
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ab + 1
W:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	H = ac
V:
	if l2 != 0 {
		j = G
		c = H
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bp != 0 {
		j = G
		c = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 100125
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, s+99579, b+32)
	a = m.M
	goto f
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	goto o
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto p
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto q
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if I != 0 {
		L = I
		goto ab
	}
	bt = m.G9
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto ac
	}
	bu = m.G9
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
ac:
	ak = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	L = ak
ab:
	if J != 0 {
		j = L
		c = J
		goto e
	}
	bv = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < al {
		goto ad
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = al + 1
ad:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	j = L
	c = am
	goto e
y:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	I = v
	J = ag
	goto x
S:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = af + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	ag = u
	goto y
B:
	ao = l + 5543
	goto C
D:
	ap = 1
	goto E
F:
	aq = l + 100125
	goto G
l:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = Q
	f = S
	goto a
H:
	aB = m.G5
	if c == aB {
		d = aB
		goto d
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[55])))
	aC = Fn3144(m, c, bL)
	a = m.M
	if !(0 <= aC) {
		e = c
		f = 351
		goto a
	}
	if aC == 0 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	aD = 352
	bO = m.G26
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	n = Fn3096(m, bP, b+68, -2147483647)
	a = m.M
	if n == 0 {
		e = c
		f = aD
		goto a
	}
	Fn3145(m, n)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(aE <= 1073741823) {
		e = c
		f = aD
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	aG = 352
	if aF == 0 {
		Q = c
		R = n
		S = aG
		goto l
	}
	e = c
	f = aG
	goto a
J:
	bT = m.Env.PyObject_GetAttr(m, k, aH)
	a = m.M
	h = bT
	goto K
ag:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		e = d
		f = N
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	a8 = 353
	if a7 != 0 {
		e = d
		f = a8
		goto a
	}
	Q = d
	R = g
	S = a8
	goto l
N:
	aO = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aO < 0 {
		goto ag
	}
	aP = aO
	goto O
P:
	b2 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[57])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aX == 0 {
		goto ah
	}
	b4 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, k, aW)
	a = m.M
	i = b4
ai:
	aY = 355
	if i == 0 {
		e = d
		f = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ + 1
aj:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	a1 = m.Env.PyObject_VectorcallMethod(m, b7, b+64, int32(-2147483647), a0)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto m
	}
	P = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		a4 = P
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3
ak:
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if a1 == 0 {
		e = d
		f = aY
		goto a
	}
	y = d
	p = a1
	goto r
ah:
	b5 = m.Env.PyObject_GetAttr(m, k, aW)
	a = m.M
	i = b5
	goto ai
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, R, a7, y, S, G, T, H, U, a8, a9, I, V, J, W int32
	var z, ba, bb, bc, bd, be, X, K, L, Y, bf, Z, aa, N, j, k int32
	var bg, bh, bi, bj, ab, bk, ac, ad, l, bl, ae, bm, bn, c, af, bo int32
	var bp, r, ag, O, ah, ai, aj, bq, ak, br, al, bs, bt, e, am, bu int32
	var an, bv, ao, bw, bx, d, A, ap, aq, by, bz, ar, n, as, P, at int32
	var au, av, bA, bB, o, aw, bC, bD, f, ax, ay, s, bE, az, bF, bG int32
	var aA, bH, bI, t, aB, aC, bJ, aD, bK, aE, bL, bM, h, i, aF, aG int32
	var aH, aI, Q, aJ, bN, bO, bP, bQ, aK, bR, aL, aM, aN, aO, aP, aQ int32
	var u, v, aR, aS, p, q, aT, aU, aV, aW, g, B, aX, aY, C, aZ int32
	var a0, w, D, bS, bT, bU, E, a1, a2, F, a3, a4, a5, x int32
	var bV int64
	_, _, _ = bc, bQ, bU
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	R = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	bV = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	if l3 == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto m
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 87259
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 20997
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, z+99579, b+16)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	a5 = m.G1
	Fn3764(m, a5+87150, 73, a5+1116)
	a = m.M
	x = 0
f:
	m.G0 = b + 96
	return x
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 87259
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 20997
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, D+99579, b+48)
	a = m.M
	goto d
A:
	w = j + 2
	goto b
B:
	w = j + 3
	goto b
g:
	bk = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61])))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ae == 0 {
		goto C
	}
	bm = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l, ac)
	a = m.M
	c = bm
D:
	if c == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	r = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto j
	}
	O = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		ai = O
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah
F:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if r == 0 {
		goto o
	}
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[61])))
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if al == 0 {
		goto G
	}
	bs = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l, ak)
	a = m.M
	e = bs
H:
	am = 75
	if e != 0 {
		goto I
	}
	h = 0
	i = am
a:
	aF = m.G1
	Fn3764(m, aF+87150, i, aF+1116)
	a = m.M
	p = 0
	q = h
p:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if q == 0 {
		g = p
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		g = p
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		g = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = p
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if C == 0 {
		x = g
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		x = g
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		x = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = g
	goto f
r:
	X = (2 - l2) & 3
	if X == 0 {
		N = l2
		goto J
	}
	K = l2
	L = b + 88 + l2<<2
	Y = X
K:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if bf == 0 {
		w = K
		goto b
	}
	Z = K + 1
	aa = Y + -1
	if aa != 0 {
		K = Z
		L = L + 4
		Y = aa
		goto K
	}
	N = Z
J:
	if uint32(l2+1) < 3 {
		goto g
	}
	j = N
	k = b + 88 + N<<2
L:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if bg == 0 {
		w = j
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bh != 0 {
		goto M
	}
	w = j + 1
	goto b
x:
	bd = m.G1
	be = Fn3804(m, l3, S, b+72, b+88, l2, y, bd+87259)
	a = m.M
	if be < 0 {
		goto d
	}
	goto r
m:
	if l2 != 2 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	goto g
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	a8 = m.G1
	a9 = Fn3804(m, l3, S, b+72, b+88, l2, y, a8+87259)
	a = m.M
	if a9 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	goto n
M:
	bi = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bi == 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bj == 0 {
		goto B
	}
	ab = j + 4
	if ab != 2 {
		j = ab
		k = k + 16
		goto L
	}
	goto g
C:
	bn = m.Env.PyObject_GetAttr(m, l, ac)
	a = m.M
	c = bn
	goto D
s:
	p = n
	q = n
	goto p
o:
	aS = m.G1
	Fn3764(m, aS+87150, 74, aS+1116)
	a = m.M
	g = 0
	goto h
G:
	bt = m.Env.PyObject_GetAttr(m, l, ak)
	a = m.M
	e = bt
	goto H
c:
	aR = m.G1
	Fn3764(m, aR+87150, u, aR+1116)
	a = m.M
	p = 0
	q = v
	goto p
t:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	u = aO
	v = aQ
	goto c
R:
	aJ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aJ+20768, b)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = m.G5
	if aK <= 1073741823 {
		goto S
	}
	u = 77
	v = bR
	goto c
T:
	if A <= 1073741823 {
		goto U
	}
	u = 75
	v = 0
	goto c
V:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aG + 1
	goto s
I:
	bu = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[63])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ao == 0 {
		goto W
	}
	bw = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	d = bw
X:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto T
	}
	if 1073741823 < A {
		goto u
	}
	ap = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ar = 0
	n = m.Env.PyObject_VectorcallMethod(m, bz, b+72, int32(-2147483646), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto l
	}
	P = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		au = P
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto l
	}
	au = at
Z:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if n == 0 {
		h = ar
		i = am
		goto a
	}
	bA = m.G5
	if n != bA {
		goto V
	}
	bB = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[65])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	f = m.Env.PyObject_VectorcallMethod(m, bD, b+72, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	s = 77
	bE = m.G5
	if f == 0 {
		h = bE
		i = s
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G14
	if az == bF {
		goto ab
	}
	bG = m.G5
	if f != bG {
		goto R
	}
ab:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bH = m.G38
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	t = Fn3757(m, bI, b+76, -2147483647, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bJ = m.G5
	if t == 0 {
		h = bJ
		i = s
		goto a
	}
	Fn3808(m, t, 0)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = m.G5
	if 1073741823 < aD {
		h = bK
		i = s
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	bL = m.G5
	if aE != 0 {
		h = bL
		i = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bM = m.G5
	h = bM
	i = s
	goto a
W:
	bx = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	d = bx
	goto X
U:
	aH = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	aI = 75
	Q = 0
	if aH == Q {
		aO = aI
		aP = e
		aQ = Q
		goto t
	}
	u = aI
	v = Q
	goto c
S:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	aM = 77
	aN = m.G5
	if aL != 0 {
		u = aM
		v = aN
		goto c
	}
	aO = aM
	aP = f
	aQ = aN
	goto t
}
func Fn4031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, bj, b, U, G, H, V, I, W, J, X, bk, bl, Y, bm, Z int32
	var bn, aa, K, ab, bo, ac, bp, ad, L, bq, s, br, bs, bt, t, ae int32
	var af, u, ag, ah, v, ai, N, O, P, aj, bu, ak, bv, al, Q, bw int32
	var am, bx, an, e, k, by, R, ao, bz, bA, w, bB, bC, l, ap, aq int32
	var ar, i, bD, as, at, au, bE, bF, bG, x, av, aw, y, ax, ay, az int32
	var aA, bH, S, bI, n, aB, aC, bJ, bK, bL, aD, d, bM, bN, z, f int32
	var aE, aF, aG, aH, bO, aI, T, bP, aJ, o, g, p, aK, aL, aM, c int32
	var aN, aO, aP, aQ, aR, aS, bQ, aT, bR, aU, bS, bT, bU, bV, aV, bW int32
	var bX, bY, bZ, aW, aX, aY, A, aZ, a0, a1, a2, a3, a4, a5, b0, a6 int32
	var b1, b2, a7, a8, B, a9, C, ba, bb, j, bc, h, D, bd, be, E int32
	var bf, bg, F, bh, bi, q int32
	var b3, b4 int64
	_, _, _ = bt, bD, bG
	r = 0
	bj = m.G0
	b = bj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == r {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto g
	}
	if G == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8707
	bD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	as = i + 4790
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 1 {
		goto I
	}
	at = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if l2 < 1 {
		goto K
	}
	au = i + 20997
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, i+99579, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	az = m.G1
	Fn3911(m, az+8680, 304, az+720)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		q = h
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		q = h
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		q = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	q = h
	goto c
r:
	h = 0
	goto d
a:
	bc = m.G1
	Fn3911(m, bc+8680, j, bc+720)
	a = m.M
	goto r
M:
	aA = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[69])))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[70])))
	bI = *(*int32)(unsafe.Add(a, uint32(S)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bH, S, bI)
	a = m.M
	if n == 0 {
		goto N
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		d = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
	d = n
s:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G23
	if bM != bN {
		goto O
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
P:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aF + 1
Q:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bO = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[71])))
	if aI == 0 {
		goto R
	}
	o = z
	g = aI
	p = f
	aK = b + 64
	aL = 2
S:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
T:
	c = m.Env.PyObject_Vectorcall(m, o, aK, aL, g)
	a = m.M
	if p == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if c == 0 {
		goto e
	}
	bQ = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[72])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aU == 0 {
		goto U
	}
	bS = m.G9
	bT = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, bS)
	a = m.M
	aV = bT
V:
	if 0 <= aV {
		goto W
	}
	B = 309
m:
	a9 = m.G1
	Fn3911(m, a9+8680, B, a9+720)
	a = m.M
	C = 0
X:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		h = C
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		h = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = C
	goto d
f:
	by = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != R {
		goto M
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	w = 307
	bB = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	l = Fn3903(m, bC, b+68, -2147483647)
	a = m.M
	if l == ao {
		j = w
		goto a
	}
	ap = 0
	Fn3947(m, l, ap, ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		j = w
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		j = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = w
	goto a
n:
	switch l2 + -1 {
	case 0:
		N = 0
		O = r
		goto w
	case 1:
		ah = r
		goto x
	case 2:
		goto Y
	default:
		goto F
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	bk = m.G1
	bl = Fn3990(m, l3, l1+l2<<2, b+64, b+80, l2, G, bk+8707)
	a = m.M
	if bl < 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y != 0 {
		K = Y
		goto Z
	}
	bm = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Z {
		goto aa
	}
	bn = m.G10
	*(*int32)(unsafe.Add(a, uint32(bn))) = Z + 1
aa:
	aa = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	K = aa
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab != 0 {
		L = ab
		goto ab
	}
	bo = m.G9
	ac = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ac {
		goto ac
	}
	bp = m.G9
	*(*int32)(unsafe.Add(a, uint32(bp))) = ac + 1
ac:
	ad = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	L = ad
ab:
	if l2 != 0 {
		e = K
		k = L
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bq != 0 {
		e = K
		k = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 8707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 100125
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, s+99579, b+32)
	a = m.M
	goto g
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto p
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto q
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	if N != 0 {
		Q = N
		goto ah
	}
	bu = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ak {
		goto ai
	}
	bv = m.G10
	*(*int32)(unsafe.Add(a, uint32(bv))) = ak + 1
ai:
	al = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	Q = al
ah:
	if O != 0 {
		e = Q
		k = O
		goto f
	}
	bw = m.G9
	am = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < am {
		goto aj
	}
	bx = m.G9
	*(*int32)(unsafe.Add(a, uint32(bx))) = am + 1
aj:
	an = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	e = Q
	k = an
	goto f
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ai + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	N = v
	O = ah
	goto w
Y:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	ah = u
	goto x
G:
	as = i + 5543
	goto H
I:
	at = 1
	goto J
K:
	au = i + 100125
	goto L
N:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto y
	}
	bJ = m.G18
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aC, bK)
	a = m.M
	if bL != 0 {
		goto am
	}
	j = 308
	goto a
y:
	aD = Fn3920(m, S)
	a = m.M
	if aD != 0 {
		d = aD
		goto s
	}
	j = 308
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
z:
	if a2 != 0 {
		goto A
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[74])))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[75])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if a6 == 0 {
		goto an
	}
	b1 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, a4)
	a = m.M
	a7 = b1
ao:
	if 0 <= a7 {
		goto A
	}
	B = 311
	goto m
e:
	a1 = m.G1
	Fn3911(m, a1+8680, 308, a1+720)
	a = m.M
	goto r
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
R:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	A = z
	goto B
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bP = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[71])))
	if aJ == T {
		A = d
		goto B
	}
	o = d
	g = aJ
	p = T
	aK = b + 68
	aL = -2147483647
	goto S
U:
	bU = m.G9
	bV = m.Env.PyObject_SetAttr(m, c, aT, bU)
	a = m.M
	aV = bV
	goto V
W:
	bW = m.G9
	if e == bW {
		goto D
	}
	bX = m.G10
	if e == bX {
		goto D
	}
	bY = m.G5
	if e != bY {
		goto ap
	}
D:
	bZ = m.G9
	a2 = base.B2i32(e == bZ)
	goto z
ap:
	aW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aW {
		a2 = aW
		goto z
	}
	B = 310
	goto m
A:
	a8 = m.Env.PySequence_List(m, c)
	a = m.M
	if a8 != 0 {
		C = a8
		goto X
	}
	B = 312
	goto m
an:
	b2 = m.Env.PyObject_SetAttr(m, c, a5, a4)
	a = m.M
	a7 = b2
	goto ao
}
func Fn4316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a9, b, ba, D, E, Q, bb, R, bc, k, v, bd, be, bf, w int32
	var S, F, T, bg, G, bh, p, U, x, bi, bj, bk, V, W, X, bl int32
	var bm, bn, Y, f, bo, Z, bp, aa, bq, br, d, y, ab, ac, bs, bt int32
	var n, ad, H, ae, af, ag, ah, bu, I, bv, q, ai, aj, bw, bx, by int32
	var ak, g, bz, al, bA, am, bB, bC, e, z, an, ao, bD, bE, c, ap int32
	var J, aq, ar, as, K, bF, bG, bH, bI, at, au, av, aw, ax, bJ, L int32
	var bK, r, ay, az, bL, bM, bN, aA, aB, aC, aD, aE, aF, aG, aH, h int32
	var bO, aI, bP, aJ, bQ, bR, i, A, aK, bS, bT, N, O, aL, aM, aN int32
	var aO, s, o, aP, aQ, aR, B, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var j, a1, a2, a3, t, a4, a5, l, C, a6, a7, a8, u int32
	var bU int64
	_, _ = bf, bk
	P = 0
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	ba = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == P {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 273
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 100125
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, x+99579, b)
	a = m.M
b:
	a8 = m.G1
	Fn4056(m, a8+266, 1317, a8+2134)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		u = l
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		u = l
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		u = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = l
	goto d
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		l = t
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		l = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	l = t
	goto e
q:
	t = 0
	goto g
E:
	if 1073741823 < A {
		goto r
	}
	a2 = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	a3 = m.G1
	Fn4056(m, a3+266, 1321, a3+2134)
	a = m.M
	goto q
a:
	a1 = m.G1
	Fn4056(m, a1+266, j, a1+2134)
	a = m.M
	goto q
f:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		t = aY
		goto g
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	t = a0
	goto g
h:
	bO = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[80])))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aJ == 0 {
		goto F
	}
	bQ = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, h, aI)
	a = m.M
	i = bQ
G:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto E
	}
	if 1073741823 < A {
		goto s
	}
	aK = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = m.G23
	if bS == bT {
		goto H
	}
	s = i
	o = 0
	aP = b + 60
	aQ = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	aR = 0
	B = Fn4081(m, s, aP, aQ, aR)
	a = m.M
	if o == aR {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if B != 0 {
		goto J
	}
	j = 1321
	goto a
j:
	j = 1320
	goto a
u:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto j
c:
	aG = m.G1
	Fn4056(m, aG+266, 1319, aG+2134)
	a = m.M
	l = 0
	goto e
k:
	bo = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[79])))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aa == 0 {
		goto K
	}
	bq = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, f, Z)
	a = m.M
	d = bq
L:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto M
	}
	if 1073741823 < y {
		goto v
	}
	ab = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	n = m.Env.PyObject_VectorcallMethod(m, bt, b+56, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto l
	}
	H = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		af = H
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto l
	}
	af = ae
O:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if n == 0 {
		goto c
	}
	ah = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[77])))
	I = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[78])))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bu, I, bv)
	a = m.M
	if q == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		g = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
	g = q
w:
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[79])))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto Q
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	e = bB
R:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto S
	}
	if 1073741823 < z {
		goto x
	}
	an = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto m
	}
	J = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		ar = J
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq
U:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	K = 1320
	if c == 0 {
		j = K
		goto a
	}
	bF = m.G9
	if c == bF {
		goto y
	}
	bG = m.G10
	if c == bG {
		goto y
	}
	bH = m.G5
	if c != bH {
		goto V
	}
y:
	bI = m.G9
	au = base.B2i32(c == bI)
W:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if au != 0 {
		goto f
	}
	ax = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[77])))
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[78])))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, L, bK)
	a = m.M
	if r == 0 {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		h = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	h = r
	goto h
Y:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Z
	}
	bl = m.G18
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, X, bm)
	a = m.M
	if bn == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	Y = Fn4080(m, G)
	a = m.M
	if Y == 0 {
		goto c
	}
	f = Y
	goto k
aa:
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
n:
	T = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[77])))
	G = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[78])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bg, G, bh)
	a = m.M
	if p == 0 {
		goto Y
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		f = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
	f = p
	goto k
o:
	if l2 != 1 {
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	F = w
	goto n
p:
	bb = m.G1
	R = 0
	bc = Fn4199(m, l3, l1+l2<<2, b+56, b+52, l2, D, bb+273, R)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc < R {
		goto aa
	}
	if l2 != 0 {
		F = k
		goto n
	}
	if k != 0 {
		F = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 273
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 100125
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+99579, b+32)
	a = m.M
	goto b
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto p
K:
	br = m.Env.PyObject_GetAttr(m, f, Z)
	a = m.M
	d = br
	goto L
M:
	if 1073741823 < y {
		goto c
	}
	aF = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
P:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto ad
	}
	bw = m.G18
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aj, bx)
	a = m.M
	if by == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ak = Fn4080(m, I)
	a = m.M
	if ak == 0 {
		goto j
	}
	g = ak
	goto w
Q:
	bC = m.Env.PyObject_GetAttr(m, g, al)
	a = m.M
	e = bC
	goto R
S:
	aD = 1320
	if 1073741823 < z {
		j = aD
		goto a
	}
	aE = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE == 0 {
		aH = g
		goto u
	}
	j = aD
	goto a
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		j = K
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		j = K
		goto a
	}
	aH = c
	goto u
V:
	at = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if at < 0 {
		goto ae
	}
	au = at
	goto W
X:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto A
	}
	bL = m.G18
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, az, bM)
	a = m.M
	if bN != 0 {
		goto af
	}
	j = 1321
	goto a
A:
	aA = Fn4080(m, L)
	a = m.M
	if aA != 0 {
		h = aA
		goto h
	}
	j = 1321
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
F:
	bR = m.Env.PyObject_GetAttr(m, h, aI)
	a = m.M
	i = bR
	goto G
H:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	s = N
	o = O
	aP = b + 56
	aQ = 2
	goto I
J:
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
}
func Fn5665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, bN, c, e, bO, bP, aj, bQ, bR, bS, t, ak, al, bT, bU, f int32
	var am, an, ao, bV, bW, ap, aq, ar, as, J, bX, at, bY, K, L, N int32
	var U, au, av, V, bZ, b0, A, b, q, k, b1, b2, aw, b3, W, ax int32
	var X, ay, Y, az, Z, aA, aB, b4, b5, b6, aC, aD, aE, aF, b7, O int32
	var d, aG, b8, b9, aH, aI, P, aJ, ca, aK, aa, aL, aM, B, cb, cc int32
	var cd, ce, aN, aO, aP, cf, cg, ch, Q, aQ, ab, aR, aS, ac, aT, C int32
	var D, aU, aV, g, aW, aX, ci, ad, l, E, cj, ck, aY, aZ, a0, a1 int32
	var a2, F, G, R, a3, a4, S, a5, a6, a7, cl, ae, cm, H, a8, a9 int32
	var cn, co, cp, ba, r, cq, bb, bc, bd, u, be, bf, cr, cs, I, bg int32
	var bh, bi, af, bj, bk, bl, ag, bm, bn, T, bo, bp, bq, br, bs, bt int32
	var bu, ct, bv, bw, cu, cv, cw, h, i, j, ah, bx, by, n, o, p int32
	var bz, bA, bB, bC, v, w, x, y, z, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, s, cx, bL, cy, bM int32
	_, _, _ = ce, ch, cw
	ai = 0
	bN = m.G0
	c = bN - 64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ai
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bO {
	case 0:
		goto J
	case 1:
		goto K
	default:
		bM = ai
	}
L:
	m.G0 = c + 64
	return bM
o:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bM = cy
	goto L
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5436(m, l0)
	a = m.M
	goto o
b:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cx == 0 {
		goto e
	}
	bL = m.G1
	Fn5605(m)
	a = m.M
	Fn5423(m, bL+51614, s, bL+1681)
	a = m.M
	goto e
h:
	if w == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if z == 0 {
		s = v
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bJ {
		s = v
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bK
	if bK != 0 {
		s = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = v
	goto b
p:
	v = bz
	w = bA
	x = bB
	y = bC
	z = 0
	goto h
a:
	bz = n
	bA = o
	bB = p
	bC = 0
	goto p
c:
	ah = 0
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		n = i
		o = j
		p = ah
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		n = i
		o = j
		p = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	o = j
	p = ah
	goto a
d:
	k = A
q:
	if q != 0 {
		goto M
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = m.G31
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b1 != b2 {
		goto N
	}
	if aw <= k {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b3+k<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if ax < 1073741824 {
		Y = W
		az = ax
		goto r
	}
	Z = W
s:
	O = k + 1
	d = Z
O:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = m.G32
	if aG == b8 {
		goto P
	}
	b9 = m.G31
	if aG != b9 {
		goto Q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aH != 2 {
		B = aH
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		aK = aI
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = ca
R:
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aL <= 1073741823 {
		aS = P
		ac = aa
		aT = aL
		goto u
	}
	C = P
	D = aa
v:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		F = C
		G = D
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV == 0 {
		a0 = d
		a1 = C
		a2 = D
		goto w
	}
	F = C
	G = D
g:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if R == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	if S == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	a7 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[83])))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[84])))
	cm = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ae, cm)
	a = m.M
	if H == 0 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		r = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	r = H
x:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = m.Env.PyObject_IsInstance(m, cq, r)
	a = m.M
	if bb != -1 {
		goto T
	}
	h = r
	i = 520
	j = b
	goto c
K:
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	if l2 == V {
		goto U
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	A = b0
	b = av
	q = bZ
	goto d
J:
	bP = m.G5
	if l2 == bP {
		goto V
	}
	aj = 518
	if l2 == 0 {
		s = aj
		goto b
	}
	bQ = m.G1
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+54604)
	a = m.M
	s = aj
	goto b
V:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
W:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	f = m.Env.PyObject_VectorcallMethod(m, bU, c+52, int32(-2147483647), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto y
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if f == 0 {
		s = 519
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G31
	if ao == bV {
		goto X
	}
	bW = m.G32
	if ao != bW {
		goto Y
	}
X:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if ap <= 1073741823 {
		goto Z
	}
	A = 0
	b = f
	q = 0
	goto d
z:
	if 1073741823 < U {
		A = K
		b = L
		q = N
		goto d
	}
	au = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		A = K
		b = L
		q = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	A = K
	b = L
	q = N
	goto d
Y:
	as = 519
	J = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if J != 0 {
		goto aa
	}
	h = f
	i = as
	j = 0
	goto c
Z:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	ar = 0
	K = ar
	L = f
	N = ar
	U = aq
	goto z
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if at == 0 {
		h = f
		i = as
		j = J
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	K = -1
	L = J
	N = at
	U = bY
	goto z
U:
	n = 521
	o = av
	p = V
	goto a
A:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto B
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bt = 519
	bu = 0
	ct = Fn5550(m)
	a = m.M
	if ct != 0 {
		bz = bt
		bA = b
		bB = l
		bC = bu
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bq
	bv = m.G1
	if l != 0 {
		goto ab
	}
	bw = 20997
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bv + bw
	cu = m.G26
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, bv+42843, c+32)
	a = m.M
	v = bt
	w = b
	x = l
	y = bu
	z = 0
	goto h
C:
	n = 520
	o = b
	p = 0
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto o
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		goto e
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aF + 1
	goto e
M:
	aA = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aA != 0 {
		O = k
		d = aA
		goto O
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto f
	}
	b4 = m.G27
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn5458(m, aB, b5)
	a = m.M
	if b6 != 0 {
		goto ae
	}
	n = 519
	o = b
	p = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
	Z = Y
	goto s
N:
	if aw <= k {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+16+k<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		Z = X
		goto s
	}
	Y = X
	az = ay
	goto r
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
w:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	F = a1
	G = a2
	goto g
Q:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto af
	}
	h = d
	i = 519
	j = b
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT + 1
	C = aS
	D = ac
	goto v
ag:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + 1
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741824 <= aR {
		C = Q
		D = ab
		goto v
	}
	aS = Q
	ac = ab
	aT = aR
	goto u
t:
	if B < 3 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	cb = m.G1
	cc = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, cb+99663, c)
	a = m.M
	h = d
	i = 519
	j = b
	goto c
P:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM == 2 {
		goto ag
	}
	B = aM
	goto t
ai:
	aN = 519
	if B < 0 {
		h = d
		i = aN
		j = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	aO = m.G1
	if B == 1 {
		goto aj
	}
	aP = 20997
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aO + aP
	cf = m.G26
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aO+42843, c+16)
	a = m.M
	h = d
	i = aN
	j = b
	goto c
aj:
	aP = 100125
	goto ak
af:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	l = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if l == 0 {
		bq = 0
		goto A
	}
	E = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if E == 0 {
		bq = 1
		goto A
	}
	cj = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ck = Fn5547(m, cj, 2)
	a = m.M
	if !(0 <= ck) {
		v = 519
		w = b
		x = l
		y = E
		z = g
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		F = l
		G = E
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		F = l
		G = E
		goto g
	}
	a0 = g
	a1 = l
	a2 = E
	goto w
S:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto al
	}
	cn = m.G18
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, a9, co)
	a = m.M
	if cp == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	ba = Fn5426(m, ae)
	a = m.M
	if ba == 0 {
		goto C
	}
	r = ba
	goto x
T:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if bb == 0 {
		k = O
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = be + 1
am:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bf
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	I = m.Env.PyObject_VectorcallMethod(m, cs, c+52, int32(-2147483647), bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	bi = 521
	af = 0
	if I == af {
		n = bi
		o = b
		p = af
		goto a
	}
	bj = Fn5654(m, l0, I, c+60)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if bj == 1 {
		goto ad
	}
	if bj != 0 {
		n = bi
		o = b
		p = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	k = O
	goto q
ab:
	bw = 100125
	goto ac
}
func Fn5678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bl, b, bm, U, V, ah, W, bn, bo, l, H, bp, bq, br, I int32
	var ai, d, bs, aj, bt, ak, bu, J, bv, bw, bx, al, am, by, h, an int32
	var bz, ao, bA, ap, bB, bC, c, X, aq, ar, as, Y, bD, bE, y, at int32
	var au, av, Z, bF, e, aw, ax, ay, az, aA, r, bG, aB, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, K, bS, aC, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, L, N, aa, ab, aD, f, b4, aE, b5, aF int32
	var b6, b7, n, ac, aG, b8, O, b9, ca, cb, aH, i, aI, aJ, aK, cc int32
	var cd, aL, ce, cf, aM, aN, aO, aP, aQ, P, aR, aS, aT, aU, g, cg int32
	var ad, aV, Q, ch, ci, cj, aW, j, aX, ck, cl, aY, cm, cn, ae, aZ int32
	var a0, a1, a2, R, a3, a4, a5, a6, s, t, z, A, B, C, a7, a8 int32
	var u, v, w, x, a9, ba, D, S, o, bb, bc, bd, af, E, F, be int32
	var bf, p, q, bg, bh, k, T, bi, bj, bk, G int32
	var co int64
	_, _ = br, bx
	ag = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bm = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 100125
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, J+99579, b)
	a = m.M
a:
	bk = m.G1
	Fn5423(m, bk+82468, 593, bk+1681)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
p:
	if h != 0 {
		goto F
	}
	an = m.G1
	Fn5423(m, an+82468, 594, an+1681)
	a = m.M
	k = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		G = k
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		G = k
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		G = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = k
	goto c
G:
	by = m.Env.PyObject_GetAttr(m, d, aj)
	a = m.M
	h = by
	goto p
H:
	if l == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
f:
	bs = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[88])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ak == 0 {
		goto G
	}
	bu = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, aj)
	a = m.M
	h = bu
	goto p
n:
	if l2 != 1 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	d = I
	goto f
o:
	W = 0
	bn = m.G1
	bo = Fn5541(m, l3, l1+l2<<2, b+64, W, b+60, l2, U, bn+84038, W)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bo < W {
		goto H
	}
	if l2 != 0 {
		d = l
		goto f
	}
	if l != 0 {
		d = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 100125
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, H+99579, b+32)
	a = m.M
	goto a
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ah + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto o
F:
	bz = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[89])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ap == 0 {
		goto K
	}
	bB = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, h, ao)
	a = m.M
	c = bB
L:
	if c != 0 {
		goto M
	}
	X = 0
	t = h
	z = X
	A = X
	B = 594
	C = X
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if A == 0 {
		D = z
		S = B
		o = C
		goto h
	}
	u = z
	v = A
	w = B
	x = C
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		D = u
		S = w
		o = x
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		D = u
		S = w
		o = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	D = u
	S = w
	o = x
h:
	if o == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	bd = m.G1
	Fn5423(m, bd+82468, S, bd+1681)
	a = m.M
	af = 0
	if c == af {
		p = af
		q = D
		goto k
	}
	E = af
	F = D
r:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		p = E
		q = F
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		p = E
		q = F
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = E
	q = F
k:
	if q == 0 {
		k = p
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		k = p
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		k = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = p
	goto d
K:
	bC = m.Env.PyObject_GetAttr(m, h, ao)
	a = m.M
	c = bC
	goto L
M:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
N:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	y = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483647), Y)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	av = 595
	if y == 0 {
		aa = Y
		ab = av
		goto l
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	bF = m.G11
	e = Fn5418(m, bF, b+68, -2147483647, Z)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if e == 0 {
		aa = Z
		ab = av
		goto l
	}
	ay = 596
	az = m.Env.PyDict_Size(m, e)
	a = m.M
	if az == -1 {
		N = ay
		goto e
	}
	aA = m.Env.PyObject_Size(m, d)
	a = m.M
	if aA == -1 {
		N = ay
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az != aA {
		goto O
	}
	bG = m.G14
	if r != bG {
		goto P
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		g = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
	g = c
v:
	cg = m.G1
	ad = 597
	aV = 0
	Q = m.Env.PyObject_Repr(m, e)
	a = m.M
	if Q != 0 {
		goto Q
	}
	u = e
	v = g
	w = ad
	x = aV
	goto i
b:
	E = s
	F = e
	goto r
m:
	b4 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[91])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aF == 0 {
		goto R
	}
	b6 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	n = b6
S:
	ac = 598
	aG = 0
	if n != 0 {
		goto T
	}
	t = f
	z = e
	A = 0
	B = ac
	C = aG
	goto g
l:
	aD = m.G1
	Fn5423(m, aD+82468, ab, aD+1681)
	a = m.M
	E = 0
	F = aa
	goto r
e:
	aa = e
	ab = N
	goto l
O:
	bS = m.G14
	if r != bS {
		goto U
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		f = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	f = c
	goto m
P:
	bH = m.G12
	if r != bH {
		goto V
	}
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+44))
	bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = bK
w:
	if K != 0 {
		g = K
		goto v
	}
	N = 597
	goto e
V:
	bL = m.G34
	if r == bL {
		bM = m.G34
		bN = *(*int32)(unsafe.Add(a, uint32(bM)+44))
		bO = m.T0[bN].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = bO
		goto w
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[92])))
	bR = m.Env.PyObject_Format(m, c, bQ)
	a = m.M
	K = bR
	goto w
U:
	bT = m.G12
	if r != bT {
		goto W
	}
	bU = m.G12
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+44))
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = bW
x:
	if L != 0 {
		f = L
		goto m
	}
	N = 598
	goto e
W:
	bX = m.G34
	if r == bX {
		bY = m.G34
		bZ = *(*int32)(unsafe.Add(a, uint32(bY)+44))
		b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = b0
		goto x
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[92])))
	b3 = m.Env.PyObject_Format(m, c, b2)
	a = m.M
	L = b3
	goto x
R:
	b7 = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	n = b7
	goto S
T:
	b8 = m.G1
	O = m.Env.PyObject_Repr(m, n)
	a = m.M
	if O == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[92])))
	ca = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cb = m.G14
	if ca == cb {
		i = O
		goto X
	}
	aH = Fn5601(m, O, b9)
	a = m.M
	if aH == 0 {
		goto y
	}
	i = aH
X:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aK = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ce = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aN = 25
	aO = 31
	aP = 2
	aQ = 7
	P = Fn5548(m, b+64, 4, ce+cf+6, aM<<(uint(aN)%32)>>(uint(aO)%32)+int32(uint32(aM)>>(uint(aP)%32))&aQ|(aL<<(uint(aN)%32)>>(uint(aO)%32)+int32(uint32(aL)>>(uint(aP)%32))&aQ))
	a = m.M
	if P != 0 {
		goto Y
	}
	t = f
	z = e
	A = i
	B = ac
	C = aG
	goto g
y:
	t = f
	z = e
	A = 0
	B = ac
	C = n
	goto g
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		s = P
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		s = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = P
	goto b
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[92])))
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cj = m.G14
	if ci == cj {
		j = Q
		goto B
	}
	aW = Fn5601(m, Q, ch)
	a = m.M
	if aW != 0 {
		j = aW
		goto B
	}
	u = e
	v = g
	w = ad
	x = aV
	goto i
B:
	aX = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a0 = 25
	a1 = 31
	a2 = 7
	R = Fn5548(m, b+64, 4, cm+cn+ae, aZ<<(uint(a0)%32)>>(uint(a1)%32)+int32(uint32(aZ)>>(uint(ae)%32))&a2|(aY<<(uint(a0)%32)>>(uint(a1)%32)+int32(uint32(aY)>>(uint(ae)%32))&a2))
	a = m.M
	if R == 0 {
		u = e
		v = g
		w = ad
		x = j
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		s = R
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		s = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = R
	goto b
}
func Fn5686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a2, b, O, r, P, z, Q, A, R, B, S, C, a3, a4, D int32
	var T, E, U, F, V, s, a5, a6, a7, G, a8, a9, W, X, H, I int32
	var ba, J, K, n, o, bb, bc, bd, be, Y, g, Z, e, j, aa, bf int32
	var bg, f, ab, ac, ad, ae, bh, bi, k, af, L, ag, ah, ai, aj, ak int32
	var bj, bk, h, al, am, bl, an, bm, ao, bn, bo, c, d, ap, aq, bp int32
	var bq, ar, t, as, br, bs, bt, at, u, au, av, bu, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, l, aL, aM, aN, aO int32
	var i, aP, aQ, aR, aS, aT, aU, p, v, bv, bw, bx, w, aV, aW, x int32
	var aX, aY, y, aZ, a0, a1, q int32
	var by, bz int64
	_, _ = a7, bx
	N = 0
	a2 = m.G0
	b = a2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == N {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto o
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 62175
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 20997
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+99579, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	a1 = m.G1
	Fn5423(m, a1+62135, 673, a1+1681)
	a = m.M
	q = 0
e:
	m.G0 = b + 96
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 62175
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 20997
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, v+99579, b+32)
	a = m.M
	goto c
E:
	p = o + 2
	goto a
F:
	p = o + 3
	goto a
G:
	p = l2 + I
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
H:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	f = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
I:
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	k = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto j
	}
	L = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		ah = L
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag
J:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if k == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
K:
	ak = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	h = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if h != 0 {
		goto L
	}
	aJ = 678
M:
	aK = m.G1
	Fn5423(m, aK+62135, aJ, aK+1681)
	a = m.M
	l = 0
k:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if h == 0 {
		i = l
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		i = l
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		i = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = l
g:
	if j == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if e == 0 {
		q = i
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		q = i
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		q = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = i
	goto e
w:
	W = 3
	X = l2 & W
	if X == W {
		K = l2
		goto N
	}
	H = b + 80 + l2<<2
	I = 0
O:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		goto G
	}
	J = I + 1
	if X^J != 3 {
		H = H + 4
		I = J
		goto O
	}
	K = l2 + J
N:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + K<<2
	o = K
P:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if bb == 0 {
		p = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bc != 0 {
		goto Q
	}
	p = o + 1
	goto a
B:
	G = 0
	a8 = m.G1
	a9 = Fn5541(m, l3, P, b+64, G, b+80, l2, r, a8+62175, G)
	a = m.M
	if a9 < G {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = 0
	a3 = m.G1
	a4 = Fn5541(m, l3, P, b+64, C, b+80, l2, r, a3+62175, C)
	a = m.M
	if a4 < C {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto p
C:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto q
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bd == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if be == 0 {
		goto F
	}
	Y = o + 4
	if Y != 3 {
		n = n + 16
		o = Y
		goto P
	}
	goto f
b:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		l = aG
		goto k
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	l = aI
	goto k
s:
	aB = m.G1
	Fn5423(m, aB+62135, 677, aB+1681)
	a = m.M
	i = 0
	goto g
L:
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[101])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ao == 0 {
		goto X
	}
	bn = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, j, an)
	a = m.M
	c = bn
Y:
	if c != 0 {
		goto Z
	}
	aJ = 679
	goto M
X:
	bo = m.Env.PyObject_GetAttr(m, j, an)
	a = m.M
	c = bo
	goto Y
Z:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G31
	if bp != bq {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar <= t {
		goto z
	}
	if t <= ar>>1 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(br+t<<2))) = d
	goto b
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if d == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aA = m.G1
	Fn5423(m, aA+62135, 679, aA+1681)
	a = m.M
	l = 0
	goto k
z:
	bu = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= bu {
		goto b
	}
	goto m
ac:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	at = 0
	u = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483646), at)
	a = m.M
	if u == at {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
}
func Fn6474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, d, bH, ad, e, ae, f, bI, L, af, bJ, bK, y, t, ag, bL int32
	var bM, bN, bO, bP, bQ, bR, ah, ai, aj, N, ak, al, O, am, bS, bT int32
	var bU, an, ao, ap, aq, ar, P, g, as, bV, bW, at, au, av, aw, ax int32
	var B, ay, bX, az, bY, Q, C, D, E, aA, F, c, z, b, q, bZ int32
	var b0, aB, b1, R, aC, S, aD, T, aE, U, aF, aG, b2, b3, b4, aH int32
	var aI, aJ, aK, aL, aM, G, aN, aO, aP, H, aQ, aR, aS, b5, b6, u int32
	var V, aT, aU, aV, b7, b8, b9, ca, cb, cc, cd, ce, aW, aX, cf, v int32
	var p, aY, aZ, a0, o, a1, cg, ch, ci, a2, cj, a3, I, a4, ck, cl int32
	var cm, a5, cn, a6, co, a7, cp, cq, r, a8, cr, J, a9, cs, ct, cu int32
	var cv, ba, cw, bb, cx, cy, w, cz, cA, s, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, cB, W, cC, X, bl, bm, K, bn, bo, Y, Z, aa, ab int32
	var bp, h, i, j, k, l, n, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, x, ac, cD, bC, A, bD int32
	var cE, cF, bE, bF, cG int64
	var cH float64
	_, _, _, _, _ = bN, bU, ci, cm, cu
	bG = m.G0
	d = bG - 112
	m.G0 = d
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bH != 0 {
		bD = 0
		goto D
	}
	ad = 201
	if l2 == 0 {
		x = ad
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = 0
	f = m.Env.PyList_New(m, ae)
	a = m.M
	if f == ae {
		x = ad
		goto b
	}
	bI = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[103])))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		y = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[103])))
	y = bK
E:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto F
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 93017
	bL = m.G39
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, ag+7102, d)
	a = m.M
G:
	bn = 207
	bo = 0
H:
	Y = bn
	Z = y
	aa = bo
	ab = 0
n:
	bp = 0
	h = bp
	i = Y
	j = Z
	k = aa
	l = bp
	n = ab
a:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if j == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if h == 0 {
		x = i
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		x = i
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		x = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = i
b:
	ac = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cD == ac {
		A = ac
		goto d
	}
	bC = m.G1
	Fn6462(m)
	a = m.M
	Fn6339(m, bC+25400, x, bC+1169)
	a = m.M
	A = ac
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6349(m, l0)
	a = m.M
	bD = A
D:
	m.G0 = d + 112
	return bD
F:
	bO = m.G9
	if t == bO {
		goto p
	}
	bP = m.G10
	if t == bP {
		goto p
	}
	bQ = m.G5
	if t != bQ {
		goto I
	}
p:
	bR = m.G9
	aj = base.B2i32(t == bR)
J:
	if aj == 0 {
		goto K
	}
	N = e + 12
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al < 1073741824 {
		ap = N
		aq = al
		ar = ak
		goto q
	}
	P = N
r:
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bV = m.G31
	if as == bV {
		goto L
	}
	bW = m.G32
	if as != bW {
		goto M
	}
L:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at <= 1073741823 {
		goto N
	}
	F = 0
	c = g
	z = 0
j:
	b = y
	q = F
O:
	if z != 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = m.G31
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != b0 {
		goto Q
	}
	if aB <= q {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b1+q<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if aC < 1073741824 {
		T = R
		aE = aC
		goto s
	}
	U = R
t:
	aL = U
	aM = q + 1
R:
	G = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aL
	if G == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aP {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 1
S:
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	if H == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b5 = m.G12
	b6 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[104])))
	if aS != b5 {
		goto T
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V&1 == 0 {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		p = u
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aT + 1
	p = u
u:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if o != 0 {
		goto V
	}
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a1 + 45245
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, a1+54049, d+32)
	a = m.M
	Y = 201
	Z = p
	aa = 0
	ab = c
	goto n
I:
	ah = 0
	ai = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if ah <= ai {
		aj = ai
		goto J
	}
	bn = 207
	bo = ah
	goto H
q:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	P = ap
	goto r
K:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if O == 0 {
		am = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = am + 93009
		bS = m.G39
		bT = *(*int32)(unsafe.Add(a, uint32(bS)))
		bU = m.Env.PyErr_Format(m, bT, am+7102, d+16)
		a = m.M
		goto G
	}
	an = e + 16
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		P = an
		goto r
	}
	ap = an
	aq = ao
	ar = O
	goto q
w:
	if 1073741823 < Q {
		F = C
		c = D
		z = E
		goto j
	}
	aA = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		F = C
		c = D
		z = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	F = C
	c = D
	z = E
	goto j
M:
	aw = 207
	ax = 0
	B = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if B != 0 {
		goto W
	}
	ay = 0
	h = ax
	i = aw
	j = y
	k = g
	l = ay
	n = ay
	goto a
N:
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	av = 0
	Q = au
	C = av
	D = g
	E = av
	goto w
W:
	bX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if az == 0 {
		h = ax
		i = aw
		j = y
		k = g
		l = 0
		n = B
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = bY
	C = -1
	D = B
	E = az
	goto w
x:
	Y = 207
	Z = b
	aa = 0
	ab = c
	goto n
y:
	h = r
	i = 205
	j = p
	k = a8
	l = o
	n = c
	goto a
X:
	h = bj
	i = bi
	j = p
	k = s
	l = 0
	n = c
	goto a
e:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		A = f
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		A = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	A = f
	goto d
P:
	aF = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aF != 0 {
		aL = aF
		aM = q
		goto R
	}
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto e
	}
	b2 = m.G27
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = Fn6373(m, aG, b3)
	a = m.M
	if b4 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
	U = T
	goto t
Q:
	if aB <= q {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aD {
		U = S
		goto t
	}
	T = S
	aE = aD
	goto s
c:
	if v == 0 {
		goto x
	}
	p = v
	goto u
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aU != 0 {
		goto Z
	}
	aX = aW
aa:
	cf = m.Env.PyLong_FromLong(m, aX+1)
	a = m.M
	v = cf
	goto c
T:
	cc = m.G34
	if aS != cc {
		goto ab
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+8))
	cd = m.Env.PyFloat_FromDouble(m, base.F64_add(cH, float64(1)))
	a = m.M
	v = cd
	goto c
U:
	aU = V & 2
	aV = int32(uint32(V) >> 3)
	if aV == 1 {
		goto Y
	}
	if aV != 2 {
		goto ac
	}
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bE = cE<<30 | cF
	if aU != 0 {
		goto ad
	}
	bF = bE
ae:
	b7 = m.Env.PyLong_FromLongLong(m, bF+1)
	a = m.M
	v = b7
	goto c
ac:
	b8 = m.G12
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, b, u)
	a = m.M
	v = cb
	goto c
ad:
	bF = 0 - bE
	goto ae
ab:
	ce = m.Env.PyNumber_Add(m, b, u)
	a = m.M
	v = ce
	goto c
Z:
	aX = 0 - aW
	goto aa
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		a3 = a0
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = cj
af:
	I = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if I == 0 {
		a4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = a4 + 55031
		ck = m.G16
		cl = *(*int32)(unsafe.Add(a, uint32(ck)))
		cm = m.Env.PyErr_Format(m, cl, a4+54049, d+48)
		a = m.M
		a5 = 0
		h = a5
		i = 204
		j = p
		k = a5
		l = o
		n = c
		goto a
	}
	cn = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[105])))
	co = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a7 == 0 {
		goto ag
	}
	cp = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, I, a6)
	a = m.M
	r = cp
ah:
	a8 = 0
	if r != 0 {
		goto ai
	}
	h = 0
	i = 204
	j = p
	k = a8
	l = o
	n = c
	goto a
ag:
	cq = m.Env.PyObject_GetAttr(m, I, a6)
	a = m.M
	r = cq
	goto ah
ai:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if J == 0 {
		a9 = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+64)) = a9 + 55031
		cs = m.G16
		ct = *(*int32)(unsafe.Add(a, uint32(cs)))
		cu = m.Env.PyErr_Format(m, ct, a9+54049, d+64)
		a = m.M
		goto y
	}
	cv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[106])))
	cw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bb == 0 {
		goto aj
	}
	cx = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, J, ba)
	a = m.M
	w = cx
ak:
	if w == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = r
	cG = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = cG
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = o
	s = m.Env.PyObject_VectorcallMethod(m, cA, d+80, int32(-2147483643), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bi = 201
	bj = 0
	if s != 0 {
		goto al
	}
	bk = 0
	h = bj
	i = bi
	j = p
	k = bk
	l = bk
	n = c
	goto a
aj:
	cy = m.Env.PyObject_GetAttr(m, J, ba)
	a = m.M
	w = cy
	goto ak
al:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cB <= W {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W + 1
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cC+W<<2))) = s
	K = 0
m:
	if K == 0 {
		b = p
		q = aM
		goto O
	}
	goto X
am:
	X = m.Env.PyList_Append(m, f, s)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		K = X
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		K = X
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	K = X
	goto m
}
func Fn9106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bs, b, J, Z, bt, aa, j, bu, ab, bv, bw, bx, ac, by, K, bz int32
	var x, ad, ae, bA, bB, bC, af, f, bD, ag, bE, ah, bF, bG, k, ai int32
	var aj, L, bH, d, ak, al, am, bI, N, bJ, y, an, ao, bK, bL, bM int32
	var ap, g, bN, aq, bO, ar, bP, bQ, l, as, at, p, au, av, e, aw int32
	var ax, ay, az, aA, bR, O, bS, z, aB, aC, bT, bU, bV, aD, h, bW int32
	var aE, bX, aF, bY, bZ, n, aG, aH, q, aI, aJ, r, aK, aL, aM, aN int32
	var aO, b0, P, b1, A, aP, aQ, b2, b3, b4, aR, i, b5, aS, b6, aT int32
	var b7, b8, c, aU, aV, b9, ca, cb, Q, R, aW, aX, aY, aZ, s, B int32
	var a0, a1, cc, cd, ce, a2, a3, a4, a5, a6, F, a7, a8, S, a9, cf int32
	var ba, cg, ch, ci, bb, bc, bd, be, T, U, V, C, G, H, bf, bg int32
	var t, u, bh, bi, D, W, X, I, bj, bk, bl, bm, Y, v, w, bn int32
	var bo, bp, o, bq, br, E int32
	_, _ = bx, ci
	bs = m.G0
	b = bs - 48
	m.G0 = b
	if l2 == 0 {
		goto l
	}
	J = 0
	Z = m.Env.PyDict_Size(m, l2)
	a = m.M
	if Z < J {
		E = J
		goto a
	}
	if Z == 0 {
		goto l
	}
	bt = m.G1
	Fn9048(m, bt+31321, l2)
	a = m.M
	E = J
a:
	m.G0 = b + 48
	return E
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + 1
J:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bu != 0 {
		goto K
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 17124
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, ab+54049, b)
	a = m.M
c:
	bp = m.G1
	Fn8917(m, bp+31298, 713, bp+2374)
	a = m.M
	o = 0
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bq {
		E = o
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = br
	if br != 0 {
		E = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	E = o
	goto a
K:
	ac = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[108])))
	K = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[109])))
	bz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, by, K, bz)
	a = m.M
	if x == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		f = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
	f = x
m:
	bD = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[110])))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ah == 0 {
		goto M
	}
	bF = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	k = bF
N:
	if k == 0 {
		T = f
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	L = 0
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = Fn8910(m, bH, k, L)
	a = m.M
	if d == L {
		t = L
		u = k
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	am = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[108])))
	N = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[109])))
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bI, N, bJ)
	a = m.M
	if y == 0 {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		g = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = an + 1
	g = y
p:
	bN = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[111])))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ar == 0 {
		goto P
	}
	bP = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, g, aq)
	a = m.M
	l = bP
Q:
	if l != 0 {
		goto R
	}
	C = d
	G = 0
	H = g
q:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if H == 0 {
		D = G
		goto f
	}
	t = G
	u = H
e:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		D = t
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		D = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	D = t
f:
	if D == 0 {
		goto c
	}
	W = D
s:
	X = 0
	I = W
	bj = 713
S:
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	bm = m.G1
	Fn8917(m, bm+31298, bj, bm+2374)
	a = m.M
	Y = 0
	if X == Y {
		o = Y
		goto b
	}
	v = X
	w = Y
g:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		o = w
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		o = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = w
	goto b
L:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto T
	}
	bA = m.G18
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ae, bB)
	a = m.M
	if bC == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	af = Fn8930(m, K)
	a = m.M
	if af == 0 {
		goto c
	}
	f = af
	goto m
M:
	bG = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	k = bG
	goto N
h:
	C = U
	G = V
	H = 0
	goto q
d:
	U = T
	V = 0
	goto h
O:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto U
	}
	bK = m.G18
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ao, bL)
	a = m.M
	if bM == 0 {
		T = d
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ap = Fn8930(m, N)
	a = m.M
	if ap == 0 {
		T = d
		goto d
	}
	g = ap
	goto p
P:
	bQ = m.Env.PyObject_GetAttr(m, g, aq)
	a = m.M
	l = bQ
	goto Q
R:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	p = m.Env.PyNumber_Invert(m, l)
	a = m.M
	if p == 0 {
		U = d
		V = l
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	e = Fn9107(m, d, p)
	a = m.M
	if e == 0 {
		C = d
		G = 0
		H = p
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aA = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[108])))
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[109])))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bR, O, bS)
	a = m.M
	if z == 0 {
		goto V
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		h = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
	h = z
y:
	bW = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[112])))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aF == 0 {
		goto W
	}
	bY = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	n = bY
X:
	if n == 0 {
		t = e
		u = h
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	q = m.Env.PyNumber_Invert(m, n)
	a = m.M
	if q == 0 {
		U = n
		V = e
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	r = Fn9107(m, e, q)
	a = m.M
	if r == 0 {
		t = e
		u = q
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aO = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[108])))
	P = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[109])))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b0, P, b1)
	a = m.M
	if A == 0 {
		goto Y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		i = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + 1
	i = A
D:
	b5 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[113])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aT == 0 {
		goto Z
	}
	b7 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, i, aS)
	a = m.M
	c = b7
aa:
	if c != 0 {
		goto ab
	}
	X = r
	I = i
	bj = 714
	goto S
V:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto ac
	}
	bT = m.G18
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aC, bU)
	a = m.M
	if bV == 0 {
		W = e
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aD = Fn8930(m, O)
	a = m.M
	if aD == 0 {
		W = e
		goto s
	}
	h = aD
	goto y
W:
	bZ = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	n = bZ
	goto X
E:
	v = r
	w = 0
	goto g
i:
	be = m.G1
	Fn8917(m, be+31298, 714, be+2374)
	a = m.M
	goto E
Y:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto ad
	}
	b2 = m.G18
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aQ, b3)
	a = m.M
	if b4 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aR = Fn8930(m, P)
	a = m.M
	if aR == 0 {
		goto i
	}
	i = aR
	goto D
Z:
	b8 = m.Env.PyObject_GetAttr(m, i, aS)
	a = m.M
	c = b8
	goto aa
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b9 == 0 {
		goto ae
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G23
	if ca == cb {
		goto af
	}
	s = 0
	B = c
	a0 = b + 32 | 4
	a1 = -2147483645
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	cc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	a2 = Fn8911(m, B, a0, a1)
	a = m.M
	if s == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if a2 == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	if F == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a9 {
		v = r
		w = S
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a9 + 1
	cf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = r
	w = cf
	goto g
ae:
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba + 29673
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, ba+54049, b+16)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bd = m.G1
	Fn8917(m, bd+31298, 714, bd+2374)
	a = m.M
	goto E
af:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	s = R
	B = Q
	a0 = b + 32
	a1 = 4
	goto ag
}
func Fn9565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a4, b, a5, G, H, N, I, a6, a7, p, x, a8, a9, ba, y int32
	var O, c, q, bb, P, bc, Q, bd, z, be, bf, bg, R, S, bh, s int32
	var T, U, bi, bj, V, bk, W, bl, bm, d, i, X, A, bn, Y, bo int32
	var Z, bp, bq, h, br, bs, aa, ab, ac, ad, bt, J, B, ae, e, bu int32
	var af, bv, ag, bw, bx, f, ah, ai, by, aj, bz, bA, bB, bC, C, ak int32
	var al, bD, D, am, an, ao, g, bE, ap, bF, bG, aq, bH, ar, bI, bJ int32
	var as, E, at, au, av, aw, ax, ay, az, aA, bK, aB, bL, aC, bM, bN int32
	var aD, K, bO, aE, bP, aF, bQ, bR, aG, bS, aH, bT, aI, bU, bV, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, bW, j, k, l, n, o, u, r, bX int32
	var aR, bY, aS, bZ, b0, aT, b1, aU, b2, aV, b3, b4, aW, b5, aX, b6 int32
	var aY, b7, b8, aZ, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var v, a0, t, F, a1, a2, a3, w int32
	var cl int64
	_, _ = ba, bg
	L = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	a5 = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	if l3 == L {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto b
	}
	if G == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 35117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 100125
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+99579, b)
	a = m.M
b:
	a3 = m.G1
	Fn9343(m, a3+35100, 1150, a3+2269)
	a = m.M
	w = 0
d:
	m.G0 = b + 96
	return w
l:
	if s != 0 {
		goto x
	}
	X = 1160
y:
	A = 0
	j = A
	k = A
	l = X
	n = A
	o = A
a:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	Fn9327(m, k)
	a = m.M
	Fn9327(m, j)
	a = m.M
	Fn9327(m, n)
	a = m.M
	Fn9327(m, o)
	a = m.M
	Fn9497(m, u, b+72, b+68, b+64)
	a = m.M
	Fn9344(m, u, b+84, b+80, b+76)
	a = m.M
	bX = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[116])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if aS == r {
		goto z
	}
	bZ = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, 0)
	a = m.M
	aT = bZ
A:
	if aT < 0 {
		goto g
	}
	b1 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[117])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aV == 0 {
		goto B
	}
	b3 = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, 0)
	a = m.M
	aW = b3
C:
	if aW < 0 {
		goto g
	}
	b5 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[118])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aY == 0 {
		goto D
	}
	b7 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, 0)
	a = m.M
	aZ = b7
E:
	if aZ < 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9345(m, u, b9, ca, cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9433(m, u, cc, cd, ce)
	a = m.M
	v = l
e:
	a0 = m.G1
	Fn9343(m, a0+35100, v, a0+2269)
	a = m.M
	t = 0
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		w = t
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		w = t
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		w = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	w = t
	goto d
F:
	bh = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	s = bh
	goto l
G:
	if p == 0 {
		goto b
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
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
h:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bb = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[116])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if Q == q {
		goto F
	}
	bd = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	s = bd
	goto l
j:
	if l2 != 1 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	c = y
	goto h
k:
	I = 0
	a6 = m.G1
	a7 = Fn9435(m, l3, l1+l2<<2, b+88, I, b+60, l2, G, a6+35117, I)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 < I {
		goto G
	}
	if l2 != 0 {
		c = p
		goto h
	}
	if p != 0 {
		c = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 35117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 100125
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, x+99579, b+32)
	a = m.M
	goto b
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto k
n:
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, bW, aN)
	a = m.M
	j = aO
	k = d
	l = i
	n = e
	o = aP
	goto a
f:
	bK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[116])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if aC == 0 {
		goto J
	}
	bM = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, 0)
	a = m.M
	aD = bM
K:
	K = 1165
	if aD < 0 {
		v = K
		goto e
	}
	bO = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[117])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if aF == 0 {
		goto L
	}
	bQ = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, aE, 0)
	a = m.M
	aG = bQ
M:
	if aG < 0 {
		v = K
		goto e
	}
	bS = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[118])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aI == 0 {
		goto N
	}
	bU = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aH, 0)
	a = m.M
	aJ = bU
O:
	if aJ < 0 {
		v = K
		goto e
	}
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		t = aK
		goto m
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	t = aM
	goto m
P:
	bn = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[117])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if Z == 0 {
		goto Q
	}
	bp = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	h = bp
R:
	if h != 0 {
		goto S
	}
	ah = 0
T:
	ai = 0
	j = ai
	k = d
	l = i
	n = ah
	o = ai
	goto a
x:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bi = m.G5
	if s == bi {
		goto f
	}
	bj = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[116])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if W == 0 {
		goto U
	}
	bl = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = bl
V:
	i = 1161
	if d != 0 {
		goto P
	}
	X = i
	goto y
U:
	bm = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = bm
	goto V
Q:
	bq = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	h = bq
	goto R
W:
	by = m.G1
	aj = m.G5
	bz = m.G15
	if f != aj {
		goto X
	}
	aN = by + 53884
	aO = 0
	aP = aj
	aQ = bz
	goto n
S:
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bs = m.G32
	if br != bs {
		goto Y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if aa <= 1073741823 {
		goto Z
	}
	e = h
i:
	bu = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[118])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ag == 0 {
		goto aa
	}
	bw = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	f = bw
ab:
	if f != 0 {
		goto W
	}
	ah = e
	goto T
p:
	if 1073741823 < J {
		e = B
		goto i
	}
	ae = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		e = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = B
	goto i
Y:
	ac = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if ac != 0 {
		goto ac
	}
	ad = 0
	j = h
	k = d
	l = i
	n = ad
	o = ad
	goto a
Z:
	ab = aa + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	J = ab
	B = h
	goto p
ac:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	J = bt
	B = ac
	goto p
aa:
	bx = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	f = bx
	goto ab
X:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = m.G11
	if bA != bB {
		goto ad
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if bC != 1 {
		goto ae
	}
	g = f
c:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bE)+64))
	if ap == 0 {
		goto af
	}
	bF = m.G1
	bG = m.Env.Py_EnterRecursiveCall(m, bF+10430)
	a = m.M
	if bG == 0 {
		goto ag
	}
	j = g
	k = d
	l = i
	n = e
	o = 0
	goto a
q:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = ao
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bD = m.G11
	D = Fn9355(m, bD, b+92, -2147483647)
	a = m.M
	if D != 0 {
		goto ah
	}
	j = 0
	k = d
	l = i
	n = e
	o = f
	goto a
ae:
	C = m.Env.PyDict_Copy(m, f)
	a = m.M
	if C == 0 {
		j = 0
		k = d
		l = i
		n = e
		o = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		g = C
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al == 0 {
		ao = C
		goto q
	}
	g = C
	goto c
ah:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		g = D
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		g = D
		goto c
	}
	ao = D
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
af:
	as = m.Env.PyObject_Call(m, d, e, g)
	a = m.M
	if as != 0 {
		E = as
		goto r
	}
	j = g
	k = d
	l = i
	n = e
	o = 0
	goto a
ag:
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, e, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		E = aq
		goto r
	}
	bH = m.G1
	ar = 0
	bI = m.G19
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ != 0 {
		j = g
		k = d
		l = i
		n = e
		o = ar
		goto a
	}
	aN = bH + 41256
	aO = g
	aP = ar
	aQ = bI
	goto n
J:
	bN = m.Env.PyObject_SetAttr(m, c, aB, int32(0))
	a = m.M
	aD = bN
	goto K
L:
	bR = m.Env.PyObject_SetAttr(m, c, aE, int32(0))
	a = m.M
	aG = bR
	goto M
N:
	bV = m.Env.PyObject_SetAttr(m, c, aH, int32(0))
	a = m.M
	aJ = bV
	goto O
z:
	b0 = m.Env.PyObject_SetAttr(m, c, aR, int32(0))
	a = m.M
	aT = b0
	goto A
g:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9345(m, u, cf, cg, ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9327(m, ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9327(m, cj)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9327(m, ck)
	a = m.M
	v = 1165
	goto e
B:
	b4 = m.Env.PyObject_SetAttr(m, c, aU, int32(0))
	a = m.M
	aW = b4
	goto C
D:
	b8 = m.Env.PyObject_SetAttr(m, c, aX, int32(0))
	a = m.M
	aZ = b8
	goto E
}
func Fn9574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, b, R, bd, w, S, E, T, F, U, G, be, bf, H, V, I int32
	var W, x, bg, bh, bi, J, bj, bk, X, K, L, Y, bl, Z, aa, N int32
	var l, n, bm, bn, bo, bp, ab, bq, o, c, br, bs, ac, bt, ad, bu int32
	var bv, d, ae, bw, bx, by, bz, af, ag, ah, ai, aj, bA, bB, bC, bD int32
	var bE, bF, ak, al, g, bG, am, bH, an, bI, bJ, ao, ap, aq, ar, as int32
	var bK, O, bL, s, at, au, bM, bN, bO, av, f, bP, bQ, P, Q, aw int32
	var ax, ay, az, aA, t, p, aB, aC, h, aD, aE, aF, aG, bR, aH, bS int32
	var aI, bT, bU, i, aJ, aK, aL, aM, aN, aO, aP, aQ, bV, bW, y, aR int32
	var aS, aT, aU, aV, aW, aX, q, j, k, aY, aZ, a0, a1, e, a2, r int32
	var z, a3, a4, A, a5, a6, u, B, bX, bY, bZ, C, a7, a8, D, a9 int32
	var ba, bb, v int32
	var b0 int64
	_, _ = bi, bZ
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	b0 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto l
	}
	S = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 56238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, x+99579, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	bb = m.G1
	Fn9343(m, bb+56200, 1283, bb+2269)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 56238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 20997
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, B+99579, b+32)
	a = m.M
	goto c
F:
	u = l + 2
	goto b
G:
	u = l + 3
	goto b
f:
	bq = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[121])))
	if br == 0 {
		goto n
	}
	bs = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[122])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ad == 0 {
		goto H
	}
	bu = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	d = bu
I:
	ae = 1285
	if d == 0 {
		e = ae
		goto a
	}
	bw = m.G9
	if d == bw {
		goto o
	}
	bx = m.G10
	if d == bx {
		goto o
	}
	by = m.G5
	if d != by {
		goto J
	}
o:
	bz = m.G9
	ah = base.B2i32(d == bz)
K:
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
	if ah != 0 {
		goto n
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[123])))
	bC = m.G37
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	Fn9469(m, bD, bB)
	a = m.M
	e = ae
a:
	a2 = m.G1
	Fn9343(m, a2+56200, e, a2+2269)
	a = m.M
	r = 0
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = r
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		v = r
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		v = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = r
	goto e
r:
	X = (2 - l2) & 3
	if X == 0 {
		N = l2
		goto L
	}
	K = l2
	L = b + 72 + l2<<2
	Y = X
M:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if bl == 0 {
		u = K
		goto b
	}
	Z = K + 1
	aa = Y + -1
	if aa != 0 {
		K = Z
		L = L + 4
		Y = aa
		goto M
	}
	N = Z
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = N
	n = b + 72 + N<<2
N:
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if bm == 0 {
		u = l
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bn != 0 {
		goto O
	}
	u = l + 1
	goto b
C:
	J = 0
	bj = m.G1
	bk = Fn9435(m, l3, S, b+56, J, b+72, l2, w, bj+56238, J)
	a = m.M
	if bk < J {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	be = m.G1
	bf = Fn9435(m, l3, S, b+56, G, b+72, l2, w, be+56238, G)
	a = m.M
	if bf < G {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
D:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto m
O:
	bo = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bo == 0 {
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bp == 0 {
		goto G
	}
	ab = l + 4
	if ab != 2 {
		l = ab
		n = n + 16
		goto N
	}
	goto f
g:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto s
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if j == 0 {
		e = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		e = k
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto a
n:
	bE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bF = m.G14
	if bE != bF {
		goto T
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		g = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	g = o
t:
	bG = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[124])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+76))
	if an == 0 {
		goto U
	}
	bI = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, g)
	a = m.M
	ao = bI
V:
	ap = 0
	if ap <= ao {
		goto W
	}
	q = g
	j = ap
	k = 1286
	goto g
H:
	bv = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	d = bv
	goto I
J:
	af = 0
	ag = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if af <= ag {
		ah = ag
		goto K
	}
	q = d
	j = af
	k = 1285
	goto g
T:
	al = m.Env.PyObject_Str(m, o)
	a = m.M
	if al != 0 {
		g = al
		goto t
	}
	e = 1286
	goto a
U:
	bJ = m.Env.PyObject_SetAttr(m, c, am, g)
	a = m.M
	ao = bJ
	goto V
W:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	as = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[125])))
	O = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[126])))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bK, O, bL)
	a = m.M
	if s == 0 {
		goto X
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		f = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
	f = s
v:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = m.G23
	if bP == bQ {
		goto Y
	}
	aA = b + 60
	t = f
	p = 0
	aB = -2147483648
Z:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	h = Fn9355(m, t, aA, aB)
	a = m.M
	if p == aC {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if h != 0 {
		goto aa
	}
	e = 1287
	goto a
X:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto x
	}
	bM = m.G18
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, au, bN)
	a = m.M
	if bO != 0 {
		goto ab
	}
	e = 1287
	goto a
x:
	av = Fn9362(m, O)
	a = m.M
	if av != 0 {
		f = av
		goto v
	}
	e = 1287
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
Y:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aA = b + 56
	t = P
	p = Q
	aB = 1
	goto Z
aa:
	bR = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[127])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aI == 0 {
		goto ae
	}
	bT = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	i = bT
af:
	aJ = 1287
	if i != 0 {
		goto ag
	}
	q = h
	j = 0
	k = aJ
	goto g
ae:
	bU = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	i = bU
	goto af
ag:
	aK = Fn9461(m, h, i)
	a = m.M
	if aK < 0 {
		q = h
		j = i
		k = aJ
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if aK == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
ah:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bW, b+56, int32(-2147483647), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if y != 0 {
		goto ai
	}
	e = 1288
	goto a
h:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		r = aV
		goto q
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	r = aX
	goto q
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto h
}
func Fn10147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[129])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 90375
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 100125
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+99579, b)
	a = m.M
b:
	bb = m.G1
	Fn9973(m, bb+90327, 308, bb+2323)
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
	Fn9973(m, bc+90327, 309, bc+2323)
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
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[130])))
	P = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[131])))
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[132])))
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
	k = Fn10127(m, c, 1, y)
	a = m.M
	if k == y {
		a2 = y
		a3 = x
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bC = m.G11
	bD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[133])))
	if av == bC {
		goto N
	}
	bE = m.G33
	if av != bE {
		goto O
	}
N:
	bF = Fn10148(m, k, aw)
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
	Fn9935(m, f)
	a = m.M
	Fn9935(m, e)
	a = m.M
	b2 = m.G68
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = Fn10122(m, u, b3)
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
	Fn10123(m, u, r, q, s)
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
	m.Env.PyErr_SetString(m, bo, bm+41105)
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
	bi = Fn10103(m, l3, l1+l2<<2, b+64, N, b+60, l2, K, bh+90375, N)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 90375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 100125
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, C+99579, b+32)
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
	Fn10123(m, u, r, q, s)
	a = m.M
	a9 = m.G1
	Fn9973(m, a9+90327, g, a9+2323)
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
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[134])))
	U = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[135])))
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
	aD = Fn10149(m, h, t)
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
	bJ = m.G18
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
	aC = Fn9980(m, U)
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
	v = Fn10127(m, c, 1, aJ)
	a = m.M
	if v == 0 {
		e = aJ
		f = 0
		g = aI
		goto a
	}
	aK = 0
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[133])))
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
	bS = m.G9
	if j == bS {
		goto x
	}
	bT = m.G10
	if j == bT {
		goto x
	}
	bU = m.G5
	if j != bU {
		goto ae
	}
x:
	bV = m.G9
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
func Fn10157(m *base.Module, l0 int32, l1 int32) int32 {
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
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[134])))
	ap = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[136])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[134])))
	aq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[137])))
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
	Fn9973(m, bQ+44775, ak, bQ+2323)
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
	m.Env.PyErr_SetString(m, cR, cP+58224)
	a = m.M
	cS = m.G5
	Z = cS
	aa = 0
	ab = 440
	goto c
y:
	bB = m.G1
	Fn9973(m, bB+44775, 436, bB+2323)
	a = m.M
	V = 0
	goto b
F:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto K
	}
	b0 = m.G18
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b1)
	a = m.M
	if b2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	aK = Fn9980(m, ap)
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
	b5 = m.G18
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aN, b6)
	a = m.M
	if b7 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aO = Fn9980(m, aq)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[134])))
	ar = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[138])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[134])))
	as = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[139])))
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
	ca = m.G18
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aS, cb)
	a = m.M
	if cc == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aT = Fn9980(m, ar)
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
	cf = m.G18
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aW, cg)
	a = m.M
	if ch == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	aX = Fn9980(m, as)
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
	ci = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[134])))
	at = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[140])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	au = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[141])))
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
	ck = m.G18
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, a0, cl)
	a = m.M
	if cm == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	a1 = Fn9980(m, at)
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
	cp = m.G18
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, a4, cq)
	a = m.M
	if cr == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	a5 = Fn9980(m, au)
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
	ct = m.G32
	if bb == ct {
		goto aa
	}
	cu = m.G5
	if c == cu {
		goto x
	}
	bc = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bc + 56427
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cv
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, bc+20768, e+32)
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
	bo = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[142])))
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
	bf = 20997
al:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = be + bf
	cE = m.G26
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, be+42843, e+16)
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
	cB = m.G26
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+99663, e)
	a = m.M
	goto ab
ak:
	bf = 100125
	goto al
ag:
	cK = m.Env.PyObject_SetAttr(m, f, bo, g)
	a = m.M
	bq = cK
	goto ah
ai:
	cL = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[143])))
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
func Fn10421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, ac, a5, v, ad, J, ae, K, af, a6, a7, L, ag, N, ah int32
	var w, a8, a9, ba, bb, bc, ai, O, P, aj, bd, ak, al, Q, i, j int32
	var be, bf, bg, bh, am, an, x, f, bi, R, bj, o, ao, ap, bk, bl int32
	var bm, aq, g, ar, as, at, bn, au, bo, av, bp, bq, d, S, T, br int32
	var aw, bs, ax, bt, bu, c, p, bv, ay, bw, bx, by, U, bz, bA, az int32
	var bB, bC, aA, bD, y, V, aB, aC, aD, aE, q, bE, aF, W, X, Y int32
	var bF, bG, Z, aG, bH, aa, bI, bJ, aH, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, aI, bS, bT, aJ, bU, bV, bW, bX, bY, bZ, aK, b0, b1, b2, b3 int32
	var b4, z, aL, b5, b6, aM, ab, b7, b8, k, aN, e, aO, aP, aQ, aR int32
	var aS, aT, A, B, C, aU, b9, D, E, l, n, aV, aW, h, F, aX int32
	var aY, r, G, ca, cb, cc, H, aZ, a0, I, a1, a2, a3, s int32
	var cd int64
	var ce, cf, t, u float64
	_, _ = ba, cc
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	cd = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	if l3 == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto p
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 20997
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+99579, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	a3 = m.G1
	Fn10278(m, a3+86123, 291, a3+2424)
	a = m.M
	s = 0
g:
	m.G0 = b + 80
	return s
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 20997
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, G+99579, b+32)
	a = m.M
	goto e
B:
	r = i + 2
	goto d
C:
	r = i + 3
	goto d
h:
	an = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[146])))
	R = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[147])))
	bj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bi, R, bj)
	a = m.M
	if o == 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
	g = o
r:
	ar = m.Env.PyObject_IsInstance(m, x, g)
	a = m.M
	if ar != -1 {
		goto E
	}
	A = g
	B = 0
	C = 292
j:
	Fn10253(m, A)
	a = m.M
	Fn10253(m, B)
	a = m.M
	aU = m.G1
	Fn10278(m, aU+86123, C, aU+2424)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = b9
	E = 0
s:
	if D == 0 {
		h = E
		goto k
	}
	l = D
	n = E
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		h = n
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		h = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		s = h
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		s = h
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		s = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = h
	goto g
t:
	ai = (2 - l2) & 3
	if ai == 0 {
		Q = l2
		goto F
	}
	O = l2
	P = b + 72 + l2<<2
	aj = ai
G:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		r = O
		goto d
	}
	ak = O + 1
	al = aj + -1
	if al != 0 {
		O = ak
		P = P + 4
		aj = al
		goto G
	}
	Q = ak
F:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = Q
	j = b + 72 + Q<<2
H:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if be == 0 {
		r = i
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bf != 0 {
		goto I
	}
	r = i + 1
	goto d
y:
	bb = m.G1
	bc = Fn10378(m, l3, ad, b+56, b+72, l2, v, bb+86133)
	a = m.M
	if bc < 0 {
		goto e
	}
	goto t
p:
	if l2 != 2 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	a6 = m.G1
	a7 = Fn10378(m, l3, ad, b+56, b+72, l2, v, a6+86133)
	a = m.M
	if a7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto q
I:
	bg = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bh == 0 {
		goto C
	}
	am = i + 4
	if am != 2 {
		i = am
		j = j + 16
		goto H
	}
	goto h
u:
	A = 0
	B = aS
	C = aT
	goto j
v:
	aS = 0
	aT = 292
	goto u
D:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto N
	}
	bk = m.G18
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ap, bl)
	a = m.M
	if bm == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aq = Fn10284(m, R)
	a = m.M
	if aq == 0 {
		goto v
	}
	g = aq
	goto r
E:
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
	if ar == 0 {
		goto O
	}
	bn = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[148])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if av == 0 {
		goto P
	}
	bp = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	d = bp
Q:
	S = 0
	T = 293
	if d == S {
		aS = S
		aT = T
		goto u
	}
	br = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[148])))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ax == 0 {
		goto R
	}
	bt = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, x, aw)
	a = m.M
	c = bt
S:
	if c == 0 {
		A = d
		B = S
		C = T
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G34
	if p != bv {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G34
	if ay != bw {
		goto U
	}
	ce = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bx = m.G9
	if base.F64_ne(cf, ce) != 0 {
		goto b
	}
	e = bx
a:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		l = f
		n = e
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		l = f
		n = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	n = e
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aN + 1
	e = k
	goto a
n:
	b8 = m.G10
	k = b8
	goto m
o:
	b7 = m.G9
	if ab == 0 {
		k = b7
		goto m
	}
	goto n
c:
	aM = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aM != 0 {
		e = aM
		goto a
	}
	A = d
	B = c
	C = T
	goto j
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = b5 - b6
	goto o
O:
	b4 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[149])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		D = f
		E = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aL + 1
	D = f
	E = z
	goto s
P:
	bq = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	d = bq
	goto Q
R:
	bu = m.Env.PyObject_GetAttr(m, x, aw)
	a = m.M
	c = bu
	goto S
W:
	bL = m.G14
	if p != bL {
		goto X
	}
	bM = m.G9
	if d == c {
		e = bM
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = m.G14
	if bN != bO {
		goto c
	}
	bP = m.G10
	bQ = m.G9
	bR = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bR != 0 {
		goto Y
	}
	aI = bP
Z:
	e = aI
	goto a
b:
	bK = m.G10
	e = bK
	goto a
T:
	bB = m.G12
	if p != bB {
		goto W
	}
	bC = m.G9
	if d == c {
		e = bC
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G12
	if aA != bD {
		goto aa
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != V {
		goto ab
	}
	q = int32(uint32(y) >> 3)
ac:
	bE = m.G9
	if q == 0 {
		k = bE
		goto m
	}
	if q == 1 {
		goto V
	}
	aF = q<<2 + 8
	W = d + aF
	X = q
	Y = c + aF
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	bG = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bF - bG
	if uint32(X) < 2 {
		ab = Z
		goto o
	}
	aG = -4
	if Z == 0 {
		W = W + aG
		X = X + -1
		Y = Y + aG
		goto ad
	}
	ab = Z
	goto o
U:
	by = m.G12
	if ay != by {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(U) {
		goto ae
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = m.G9
	if base.F64_ne(t, base.F64_convert_i32_s(bz*(1-U&3))) != 0 {
		goto b
	}
	e = bA
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(t)<<1) {
		goto b
	}
	az = U & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(az) {
		goto b
	}
	if base.F64_lt(t, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if az == 0 {
		goto b
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bH = m.G34
	if aA != bH {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aa) {
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bJ = m.G9
	if base.F64_ne(u, base.F64_convert_i32_s(bI*(1-aa&3))) != 0 {
		goto b
	}
	e = bJ
	goto a
ab:
	aB = 3
	aC = y & aB
	if aC != V&aB {
		goto n
	}
	aD = 3
	aE = int32(uint32(y) >> (uint(aD) % 32))
	if base.B2i32(aE-int32(uint32(V)>>(uint(aD)%32)) != 0)&base.B2i32(aC != 1) != 0 {
		goto n
	}
	q = aE
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(u)<<1) {
		goto b
	}
	aH = aa & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aH) {
		goto b
	}
	if base.F64_lt(u, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aH == 0 {
		goto b
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bS = m.G13
	if p != bS {
		goto ai
	}
	bT = m.G9
	if d == c {
		e = bT
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G13
	if aJ != bU {
		goto aj
	}
	bV = Fn10422(m, d, c)
	a = m.M
	e = bV
	goto a
Y:
	aI = bQ
	goto Z
ai:
	bY = m.G36
	if p != bY {
		goto c
	}
	bZ = m.G9
	if d == c {
		e = bZ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = m.G36
	if aK != b0 {
		goto ak
	}
	b1 = Fn10424(m, d, c)
	a = m.M
	e = b1
	goto a
aj:
	bW = m.G36
	if aJ != bW {
		goto c
	}
	bX = Fn10423(m, d, c)
	a = m.M
	e = bX
	goto a
ak:
	b2 = m.G13
	if aK != b2 {
		goto c
	}
	b3 = Fn10425(m, d, c)
	a = m.M
	e = b3
	goto a
}
func Fn10796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 9686
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	bI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aw = n + 4790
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
	bL = m.Env.PyErr_Format(m, bK, n+99579, b)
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
	Fn10624(m, by+9553, 160, by+2289)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 9686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 20997
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, J+99579, b+32)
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
	aB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[152])))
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
	bY = m.G23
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
	k = Fn10622(m, j, x, w, ag)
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
	Fn10624(m, bf+9553, a7, bf+2289)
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
	bB = Fn10751(m, l3, l1+l2<<2, b+64, T, b+80, l2, P, bA+9686, T)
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
	aw = n + 5543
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
	Fn10594(m, e)
	a = m.M
	b0 = m.G38
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = Fn10752(m, l, b1)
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
		bV = Fn10777(m, e, Y)
		a = m.M
		c = bV
		goto C
	}
am:
	bW = Fn10778(m, e, Y)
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
func Fn11252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, O, a7, u, P, D, Q, E, R, a8, a9, F, S, G, T int32
	var v, ba, bb, bc, bd, be, U, H, I, V, bf, W, X, J, k, l int32
	var bg, bh, bi, bj, Y, bk, n, c, bl, bm, Z, bn, aa, bo, bp, i int32
	var bq, br, ab, ac, ad, bs, bt, K, bu, ae, bv, af, bw, bx, d, ag int32
	var by, bz, ah, L, bA, ai, aj, bB, bC, bD, bE, bF, bG, bH, bI, ak int32
	var al, bJ, e, am, an, bK, ao, bL, ap, bM, bN, aq, ar, as, bO, at int32
	var bP, au, bQ, bR, f, av, bS, bT, bU, bV, aw, ax, ay, az, bW, aA int32
	var bX, aB, bY, bZ, g, b0, b1, b2, b3, aC, aD, aE, aF, aG, aH, b4 int32
	var b5, w, aI, aJ, aK, aL, aM, aN, aO, o, p, aP, aQ, x, y, aR int32
	var aS, h, aT, N, aU, q, r, aV, aW, j, z, aX, aY, s, A, b6 int32
	var b7, b8, B, aZ, a0, C, a1, a2, a3, t int32
	var b9, ca, cb, a4, a5 int64
	var cc float64
	_, _ = bc, b8
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	b9 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto k
	}
	P = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 50409
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 20997
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, v+99579, b)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	a3 = m.G1
	Fn10885(m, a3+50393, 2232, a3+2805)
	a = m.M
	t = 0
g:
	m.G0 = b + 80
	return t
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 50409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 20997
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, A+99579, b+32)
	a = m.M
	goto e
C:
	s = k + 2
	goto b
D:
	s = k + 3
	goto b
h:
	bk = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[155])))
	if bl == 0 {
		goto m
	}
	bm = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[156])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if aa == 0 {
		goto E
	}
	bo = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	i = bo
F:
	if i == 0 {
		goto n
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[157])))
	ab = Fn11084(m, i, br)
	a = m.M
	if 0 <= ab {
		goto G
	}
	x = 2233
	y = i
H:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		h = x
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		h = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = x
a:
	aT = m.G1
	Fn10885(m, aT+50393, h, aT+2805)
	a = m.M
	N = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU == N {
		j = N
		goto j
	}
	q = aU
	r = N
o:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		j = r
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		j = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = r
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		t = j
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		t = j
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		t = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = j
	goto g
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto I
	}
	H = l2
	I = b + 72 + l2<<2
	V = U
J:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if bf == 0 {
		s = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto J
	}
	J = W
I:
	if uint32(l2+1) < 3 {
		goto h
	}
	k = J
	l = b + 72 + J<<2
K:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if bg == 0 {
		s = k
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bh != 0 {
		goto L
	}
	s = k + 1
	goto b
z:
	bd = m.G1
	be = Fn11038(m, l3, P, b+56, b+72, l2, u, bd+50409)
	a = m.M
	if be < 0 {
		goto e
	}
	goto p
k:
	if l2 != 2 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto h
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	a8 = m.G1
	a9 = Fn11038(m, l3, P, b+56, b+72, l2, u, a8+50409)
	a = m.M
	if a9 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto l
L:
	bi = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bi == 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bj == 0 {
		goto D
	}
	Y = k + 4
	if Y != 2 {
		k = Y
		l = l + 16
		goto K
	}
	goto h
m:
	bu = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[156])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if af == 0 {
		goto Q
	}
	bw = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = bw
R:
	if d != 0 {
		goto S
	}
	h = 2234
	goto a
E:
	bp = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	i = bp
	goto F
n:
	h = 2233
	goto a
G:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ab != 0 {
		goto m
	}
	bs = m.G37
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	K = 0
	Fn10935(m, bt, K, K, K)
	a = m.M
	goto n
Q:
	bx = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = bx
	goto R
S:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = m.G12
	bz = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[158])))
	if ag != by {
		goto T
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L&1 == 0 {
		goto U
	}
	bA = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = bA
c:
	if e != 0 {
		goto V
	}
	x = 2234
	y = d
	goto H
W:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ai != 0 {
		goto X
	}
	al = ak
Y:
	bJ = m.Env.PyLong_FromLong(m, al+-1)
	a = m.M
	e = bJ
	goto c
T:
	bG = m.G34
	if ag != bG {
		goto Z
	}
	cc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = m.Env.PyFloat_FromDouble(m, base.F64_add(cc, float64(-1)))
	a = m.M
	e = bH
	goto c
U:
	ai = L & 2
	aj = int32(uint32(L) >> 3)
	if aj == 1 {
		goto W
	}
	if aj != 2 {
		goto aa
	}
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	a4 = ca<<30 | cb
	if ai != 0 {
		goto ab
	}
	a5 = a4
ac:
	bB = m.Env.PyLong_FromLongLong(m, a5+-1)
	a = m.M
	e = bB
	goto c
aa:
	bC = m.G12
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+48))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	e = bF
	goto c
ab:
	a5 = 0 - a4
	goto ac
Z:
	bI = m.Env.PyNumber_InPlaceSubtract(m, d, ah)
	a = m.M
	e = bI
	goto c
X:
	al = 0 - ak
	goto Y
V:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[156])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if ap == 0 {
		goto ad
	}
	bM = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, e)
	a = m.M
	aq = bM
ae:
	if 0 <= aq {
		goto af
	}
	o = 2234
	p = e
s:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		h = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		h = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
	goto a
ad:
	bN = m.Env.PyObject_SetAttr(m, c, ao, e)
	a = m.M
	aq = bN
	goto ae
af:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bO = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[156])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if au == 0 {
		goto ag
	}
	bQ = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	f = bQ
ah:
	av = 2235
	if f == 0 {
		h = av
		goto a
	}
	bS = m.G9
	if f == bS {
		goto u
	}
	bT = m.G10
	if f == bT {
		goto u
	}
	bU = m.G5
	if f != bU {
		goto ai
	}
u:
	bV = m.G9
	ax = base.B2i32(f == bV)
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if ax != 0 {
		goto d
	}
	bW = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[159])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aB == 0 {
		goto ak
	}
	bY = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	g = bY
al:
	if g == 0 {
		h = av
		goto a
	}
	b0 = m.G9
	if g == b0 {
		goto w
	}
	b1 = m.G10
	if g == b1 {
		goto w
	}
	b2 = m.G5
	if g != b2 {
		goto am
	}
w:
	b3 = m.G9
	aD = base.B2i32(g == b3)
an:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if aD != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aG + 1
ao:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	w = m.Env.PyObject_VectorcallMethod(m, b5, b+56, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if w != 0 {
		goto ap
	}
	h = 2236
	goto a
ag:
	bR = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	f = bR
	goto ah
ai:
	aw = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto aj
	}
	o = 2235
	p = f
	goto s
d:
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		q = c
		r = aM
		goto o
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	q = c
	r = aO
	goto o
ak:
	bZ = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	g = bZ
	goto al
am:
	aC = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto an
	}
	o = 2235
	p = g
	goto s
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
}
func Fn11436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bj, b, bk, L, N, aa, O, bl, bm, k, x, bn, bo, bp, y int32
	var ab, c, ac, bq, P, br, q, ad, z, bs, bt, bu, ae, af, ag, bv int32
	var bw, bx, ah, d, by, ai, bz, aj, bA, bB, i, ak, al, bC, am, bD int32
	var an, bE, bF, l, ao, ap, bG, bH, Q, R, aq, ar, as, at, n, r int32
	var au, av, bI, bJ, e, aw, ax, ay, az, aA, aB, bK, aC, bL, aD, bM int32
	var bN, f, bO, bP, bQ, bR, aE, aF, A, s, B, C, aG, aH, aI, aJ int32
	var aK, aL, aM, bS, S, bT, t, aN, aO, bU, bV, bW, aP, g, bX, aQ int32
	var bY, aR, bZ, b0, h, D, aS, b1, aT, b2, aU, b3, b4, o, b5, b6 int32
	var T, U, aV, aW, aX, aY, u, aZ, p, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, E, F, G, bc, bd, v, H, be, V, W, I int32
	var b7, X, J, Y, bf, j, K, bg, bh, bi, w int32
	var b8 int64
	_, _ = bp, bu
	Z = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bk = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	if l3 == Z {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 100125
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, z+99579, b)
	a = m.M
b:
	bi = m.G1
	Fn11290(m, bi+81785, 436, bi+2615)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		w = j
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		w = j
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = j
	goto d
n:
	if 1073741823 < X {
		j = J
		goto c
	}
	bf = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf
	if bf != 0 {
		j = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	j = J
	goto c
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	X = b7
	J = W
	Y = I
	goto n
e:
	be = m.G1
	Fn11290(m, be+81785, H, be+2615)
	a = m.M
	V = 0
	if v == V {
		j = V
		goto c
	}
	W = V
	I = v
	goto f
o:
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		v = F
		H = G
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		v = F
		H = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = F
	H = G
	goto e
a:
	bb = m.G1
	Fn11290(m, bb+81785, 438, bb+2615)
	a = m.M
	W = 0
	I = e
	goto f
p:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if aJ == 0 {
		goto F
	}
	aM = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[162])))
	S = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[167])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if t == 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		g = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
	g = t
r:
	bX = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[168])))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aR == 0 {
		goto H
	}
	bZ = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	h = bZ
I:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto J
	}
	if 1073741823 < D {
		goto s
	}
	aS = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	b1 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[169])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aU == 0 {
		goto K
	}
	b3 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	o = b3
L:
	if o != 0 {
		goto M
	}
	E = h
	F = e
	G = 438
	goto o
g:
	aI = m.G1
	Fn11290(m, aI+81785, 437, aI+2615)
	a = m.M
	j = 0
	goto c
h:
	by = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[164])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aj == 0 {
		goto N
	}
	bA = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	i = bA
O:
	ak = 437
	al = 0
	if i != 0 {
		goto P
	}
	A = 0
	s = d
	B = al
	C = ak
t:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if A == 0 {
		v = B
		H = C
		goto e
	}
	E = A
	F = B
	G = C
	goto o
Q:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto R
	}
	bv = m.G18
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, ag, bw)
	a = m.M
	if bx == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ah = Fn11297(m, P)
	a = m.M
	if ah == 0 {
		goto g
	}
	d = ah
	goto h
S:
	if k == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
i:
	ac = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[162])))
	P = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[163])))
	br = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bq, P, br)
	a = m.M
	if q == 0 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		d = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
	d = q
	goto h
l:
	if l2 != 1 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	c = y
	goto i
m:
	O = 0
	bl = m.G1
	bm = Fn11373(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bl+81993, O)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm < O {
		goto S
	}
	if l2 != 0 {
		c = k
		goto i
	}
	if k != 0 {
		c = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 100125
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+99579, b+32)
	a = m.M
	goto b
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto m
N:
	bB = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	i = bB
	goto O
P:
	bC = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[165])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if an == 0 {
		goto V
	}
	bE = m.T0[an].(func(*base.Module, int32, int32) int32)(m, i, am)
	a = m.M
	l = bE
W:
	if l == 0 {
		A = i
		s = d
		B = al
		C = ak
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = m.G23
	if bG == bH {
		goto X
	}
	n = 0
	r = d
	au = b + 68
	av = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	e = Fn11284(m, r, au, av)
	a = m.M
	if n == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if e == 0 {
		goto g
	}
	bK = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[169])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aD == 0 {
		goto Z
	}
	bM = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	f = bM
aa:
	if f == 0 {
		goto a
	}
	bO = m.G9
	if f == bO {
		goto y
	}
	bP = m.G10
	if f == bP {
		goto y
	}
	bQ = m.G5
	if f != bQ {
		goto ab
	}
y:
	bR = m.G9
	aJ = base.B2i32(f == bR)
	goto p
V:
	bF = m.Env.PyObject_GetAttr(m, i, am)
	a = m.M
	l = bF
	goto W
X:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
ad:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	n = R
	r = Q
	au = b + 64
	av = 3
	goto Y
Z:
	bN = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	f = bN
	goto aa
ab:
	aE = 0
	aF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aE <= aF {
		aJ = aF
		goto p
	}
	A = aE
	s = f
	B = e
	C = 438
	goto t
J:
	if 1073741823 < D {
		goto a
	}
	ba = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a8 <= 1073741823 {
		goto ae
	}
	j = e
	goto c
G:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto af
	}
	bU = m.G18
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aO, bV)
	a = m.M
	if bW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aP = Fn11297(m, S)
	a = m.M
	if aP == 0 {
		goto a
	}
	g = aP
	goto r
H:
	b0 = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	h = b0
	goto I
K:
	b4 = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	o = b4
	goto L
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b6 = m.G23
	if b5 == b6 {
		goto ag
	}
	u = h
	aZ = b + 68
	p = 0
	a0 = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	a1 = Fn11284(m, u, aZ, a0)
	a = m.M
	if p == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if a1 != 0 {
		W = a1
		I = e
		goto f
	}
	goto a
ag:
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aV + 1
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + 1
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	u = T
	aZ = b + 64
	p = U
	a0 = 3
	goto ah
ae:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	X = a9
	J = e
	Y = e
	goto n
}
func Fn11496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bg, b, bh, J, K, X, L, bi, bj, n, C, bk, bl, bm, D int32
	var Y, r, Z, E, aa, bn, ab, ac, s, bo, F, bp, bq, br, ad, ae int32
	var bs, af, ag, ah, ai, aj, ak, c, al, am, bt, N, bu, t, an, ao int32
	var bv, bw, bx, ap, h, by, aq, bz, ar, bA, bB, f, G, as, bC, at int32
	var bD, au, bE, bF, av, bG, bH, bI, bJ, aw, ax, ay, az, aA, aB, bK int32
	var O, bL, u, aC, aD, bM, bN, bO, aE, P, aF, i, bP, aG, bQ, aH int32
	var bR, bS, j, H, aI, bT, bU, Q, R, aJ, aK, aL, aM, aN, v, p int32
	var aO, bV, g, aP, aQ, aR, aS, w, x, bW, bX, bY, bZ, y, b0, b1 int32
	var S, T, aT, aU, aV, aW, z, aX, q, aY, k, aZ, a0, a1, a2, a3 int32
	var a4, A, a5, a6, U, a7, V, a8, a9, d, e, ba, l, o, bb, bc int32
	var I, bd, be, B int32
	var b2, bf int64
	_, _, _ = bm, bo, br
	W = 0
	bg = m.G0
	b = bg - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	bh = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	if l3 == W {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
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
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 16918
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 100125
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, F+99579, b)
	a = m.M
b:
	ak = m.G1
	Fn11451(m, ak+16893, 6, ak+1455)
	a = m.M
	B = 0
d:
	m.G0 = b + 64
	return B
c:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		B = l
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		B = l
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		B = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = l
	goto d
a:
	ba = m.G1
	Fn11451(m, ba+16893, e, ba+1455)
	a = m.M
	l = 0
	o = d
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
C:
	am = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[173])))
	N = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[174])))
	bu = *(*int32)(unsafe.Add(a, uint32(N)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bt, N, bu)
	a = m.M
	if t == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		h = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	h = t
n:
	by = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[175])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ar == 0 {
		goto E
	}
	bA = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	f = bA
F:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto G
	}
	if 1073741823 < G {
		goto o
	}
	as = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bC = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[176])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bD)+64))
	if au == 0 {
		goto H
	}
	bE = m.G1
	bF = m.Env.Py_EnterRecursiveCall(m, bE+10430)
	a = m.M
	if bF != 0 {
		goto e
	}
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, f, at, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if av != 0 {
		ay = av
		goto p
	}
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG != 0 {
		goto e
	}
	bH = m.G1
	bI = m.G19
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+41256)
	a = m.M
e:
	V = 11
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		d = c
		e = V
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		d = c
		e = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = V
	goto a
q:
	bs = *(*int32)(unsafe.Add(a, uint32(E)+152))
	af = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if af != 0 {
		c = af
		goto m
	}
	ag = 6
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		d = ah
		e = ag
		goto a
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	d = aj
	e = ag
	goto a
I:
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
f:
	Z = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[171])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[172])))
	if aa < 1 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bn != 16 {
		goto q
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[172]))) = ac
	s = *(*int32)(unsafe.Add(a, uint32(ab+938372+ac<<2)+304))
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(s))) = bf
	bo = m.Env.PyObject_Init(m, s, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
	goto m
j:
	if l2 != 1 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	r = D
	goto f
k:
	L = 0
	bi = m.G1
	bj = Fn11497(m, l3, l1+l2<<2, b+56, L, b+52, l2, J, bi+16918, L)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj < L {
		goto I
	}
	if l2 != 0 {
		r = n
		goto f
	}
	if n != 0 {
		r = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 16918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 100125
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, C+99579, b+32)
	a = m.M
	goto b
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto k
D:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto r
	}
	bv = m.G18
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, ao, bw)
	a = m.M
	if bx != 0 {
		goto L
	}
	d = c
	e = 11
	goto a
r:
	ap = Fn11498(m, N)
	a = m.M
	if ap != 0 {
		h = ap
		goto n
	}
	d = c
	e = 11
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
E:
	bB = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	f = bB
	goto F
g:
	bP = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[177])))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aH == 0 {
		goto M
	}
	bR = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, i, aG)
	a = m.M
	j = bR
N:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto O
	}
	if 1073741823 < H {
		goto s
	}
	aI = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G23
	if bT == bU {
		goto P
	}
	aN = b + 60
	v = j
	p = 0
	aO = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	g = Fn11477(m, v, aN, aO)
	a = m.M
	if p == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	w = 13
	if g == 0 {
		d = c
		e = w
		goto a
	}
	x = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	y = Fn11450(m, x+827752, bW, c, bX, bY, bZ)
	a = m.M
	if y == 0 {
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b1 = m.G23
	if b0 == b1 {
		goto S
	}
	z = g
	aX = b + 60
	q = 0
	aY = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	k = Fn11477(m, z, aX, aY)
	a = m.M
	if q == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if k == 0 {
		d = c
		e = w
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= A {
		l = k
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	if A == 1073741823 {
		l = k
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		l = k
		o = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = k
	o = c
	goto c
G:
	P = 11
	if 1073741823 < G {
		d = c
		e = P
		goto a
	}
	aF = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		d = c
		e = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = c
	e = P
	goto a
p:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	aB = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[173])))
	O = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[181])))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bK, O, bL)
	a = m.M
	if u == 0 {
		goto U
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		i = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
	i = u
	goto g
H:
	aw = 0
	ax = m.Env.PyObject_Call(m, f, at, aw)
	a = m.M
	if ax == aw {
		goto e
	}
	ay = ax
	goto p
U:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto x
	}
	bM = m.G18
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, aD, bN)
	a = m.M
	if bO != 0 {
		goto V
	}
	d = c
	e = 13
	goto a
x:
	aE = Fn11498(m, O)
	a = m.M
	if aE != 0 {
		i = aE
		goto g
	}
	d = c
	e = 13
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
M:
	bS = m.Env.PyObject_GetAttr(m, i, aG)
	a = m.M
	j = bS
	goto N
O:
	U = 13
	if 1073741823 < H {
		d = c
		e = U
		goto a
	}
	a7 = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		d = c
		e = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = c
	e = U
	goto a
P:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
W:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
X:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aN = b + 56
	v = Q
	p = R
	aO = 2
	goto Q
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		d = c
		e = w
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		d = c
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = w
	goto a
S:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aT + 1
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aU {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aU + 1
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	z = S
	aX = b + 56
	q = T
	aY = 2
	goto T
}
