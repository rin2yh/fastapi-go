//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p91"
	"unsafe"
)

func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bs, b, ag, P, Q, ah, R, ai, S, aj, T, bt, bu, ak, bv int32
	var al, bw, am, y, bx, U, by, z, an, V, W, ao, X, ap, bz, aq int32
	var bA, ar, q, bB, as, at, bC, bD, bE, o, e, au, d, av, bF, Y int32
	var bG, r, aw, ax, bH, bI, bJ, ay, f, bK, bL, p, i, az, aA, aB int32
	var aC, bM, bN, aD, bO, Z, bP, aE, aF, j, s, t, aG, aH, g, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, bQ, bR, aR, c, aS, aT, bS, bT int32
	var bU, bV, aU, aa, ab, aV, aW, aX, aY, aZ, a0, bW, k, a1, bX, bY int32
	var a2, a3, a4, a5, a6, u, v, w, l, a7, a8, a9, A, B, C, ba int32
	var ac, ad, D, bZ, E, ae, af, F, bb, n, h, bc, bd, G, be, bf int32
	var H, bg, bh, I, bi, bj, bk, J, b0, b1, b2, K, bl, bm, L, bn int32
	var bo, N, bp, bq, br, x int32
	var b3, b4 int64
	_, _, _ = bB, bE, b2
	O = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == O {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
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
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 56803
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30434
	bB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto J
	}
	as = q + 6331
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto L
	}
	at = 3
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, q+123345, b)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	br = m.G1
	Fn388(m, br+56784, 2987, br+2422)
	a = m.M
	x = 0
d:
	m.G0 = b + 96
	return x
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 56803
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30434
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, J+123345, b+32)
	a = m.M
	goto f
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
N:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	av = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3])))
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, Y, bG)
	a = m.M
	if r == 0 {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		f = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	f = r
s:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G43
	if bK != bL {
		goto P
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
R:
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
	bM = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bN = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[4])))
	if aD == 0 {
		goto S
	}
	aF = b + 64
	j = aD
	s = p
	t = i
	aG = 2
T:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aH + 1
U:
	g = m.Env.PyObject_Vectorcall(m, s, aF, aG, j)
	a = m.M
	if t == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if g == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aR = 0
	c = m.Env.PyObject_VectorcallMethod(m, bR, b+64, int32(-2147483645), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if c != 0 {
		goto W
	}
	A = 2994
	B = g
	C = aR
k:
	ba = m.G1
	Fn388(m, ba+56784, A, ba+2422)
	a = m.M
	ac = 0
	ad = B
	D = C
X:
	if D != 0 {
		goto Y
	}
	n = ad
	h = ac
e:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		x = h
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		x = h
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = h
	goto d
n:
	switch l2 + -2 {
	case 0:
		V = O
		goto z
	case 1:
		goto Z
	default:
		goto I
	}
o:
	T = 0
	bt = m.G1
	bu = Fn524(m, l3, l1+l2<<2, b+64, T, b+80, l2, P, bt+56803, T)
	a = m.M
	if bu < T {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak != 0 {
		y = ak
		goto aa
	}
	bv = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < al {
		goto ab
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = al + 1
ab:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	y = am
aa:
	if 1 < uint32(l2) {
		o = y
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bx == 0 {
		bk = l2
		goto r
	}
	U = l2 + 1
	if U == 2 {
		o = y
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+80+U<<2)))
	if by == 0 {
		bk = U
		goto r
	}
	o = y
	goto a
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	goto o
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto p
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto q
z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if V != 0 {
		o = V
		goto a
	}
	bz = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aq {
		goto ah
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aq + 1
ah:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	o = ar
	goto a
Z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	V = z
	goto z
J:
	as = q + 7301
	goto K
L:
	at = 2
	goto M
A:
	if 1073741823 < ae {
		n = E
		h = F
		goto e
	}
	bb = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bb
	if bb != 0 {
		n = E
		h = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	n = E
	h = F
	goto e
j:
	A = 2993
	B = e
	C = 0
	goto k
O:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto aj
	}
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ax, bI)
	a = m.M
	if bJ == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ay = Fn410(m, Y)
	a = m.M
	if ay == 0 {
		goto j
	}
	f = ay
	goto s
B:
	A = a9
	B = g
	C = c
	goto k
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	A = v
	B = w
	C = u
	goto k
D:
	if aX == 0 {
		goto ak
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY <= 1073741823 {
		goto al
	}
	n = g
	h = c
	goto e
am:
	u = 0
	v = 2993
	w = e
	l = f
	goto b
S:
	aa = 0
	ab = 2993
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV <= 1073741823 {
		goto an
	}
	u = aa
	v = ab
	w = e
	l = p
	goto b
P:
	bO = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4])))
	if aE == Z {
		goto am
	}
	aF = b + 68
	j = aE
	s = f
	t = Z
	aG = -2147483647
	goto T
W:
	bS = m.G31
	if c == bS {
		goto E
	}
	bT = m.G30
	if c == bT {
		goto E
	}
	bU = m.G5
	if c != bU {
		goto ao
	}
E:
	bV = m.G31
	aX = base.B2i32(c == bV)
	goto D
ao:
	aU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aU {
		aX = aU
		goto D
	}
	a9 = 2995
	goto B
an:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		u = aa
		v = ab
		w = e
		l = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = aa
	v = ab
	w = e
	l = p
	goto b
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bW = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[6])))
	if k == 0 {
		goto aq
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
ar:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[7])))
	a2 = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), k)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if a2 == 0 {
		goto as
	}
	ac = a2
	ad = g
	D = c
	goto X
al:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	E = g
	ae = aZ
	af = c
	F = c
	goto A
aq:
	u = c
	v = 2997
	w = g
	l = d
	goto b
as:
	a9 = 2997
	goto B
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ad
	ae = bZ
	af = D
	F = ac
	goto A
}
func Fn733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bv, b, bw, R, S, ab, T, bx, by, k, B, bz, bA, bB, C int32
	var ac, c, bC, ad, bD, ae, bE, D, bF, bG, bH, af, ag, bI, d, ah int32
	var bJ, bK, bL, bM, ai, aj, ak, al, am, bN, E, bO, h, an, ao, bP int32
	var bQ, bR, ap, aq, ar, bS, bT, bU, as, at, au, av, f, bV, aw, bW int32
	var ax, bX, bY, i, bZ, ay, b0, az, b1, b2, l, b3, aA, b4, aB, b5 int32
	var b6, o, b7, b8, U, V, aC, aD, aE, aF, aG, t, p, aH, b9, ca int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, g, cb, aT, cc, aU int32
	var cd, ce, j, W, cf, aV, cg, aW, ch, ci, n, cj, aX, ck, aY, cl int32
	var cm, q, F, aZ, a0, X, a1, G, H, I, J, a2, a3, u, v, w int32
	var K, L, N, a4, a5, x, y, O, P, a6, a7, cn, co, Y, Z, a8 int32
	var a9, ba, bb, bc, z, r, bd, cp, cq, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, e, br, s, Q, bs, bt, bu, A int32
	var cr int64
	_, _ = bB, bH
	aa = 0
	bv = m.G0
	b = bv - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	bw = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == aa {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 71480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 123923
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, D+123345, b)
	a = m.M
b:
	bu = m.G1
	Fn388(m, bu+71461, 3088, bu+2422)
	a = m.M
	A = 0
c:
	m.G0 = b + 96
	return A
l:
	ah = 3090
	if d == 0 {
		e = ah
		goto a
	}
	bJ = m.G31
	if d == bJ {
		goto m
	}
	bK = m.G30
	if d == bK {
		goto m
	}
	bL = m.G5
	if d != bL {
		goto H
	}
m:
	bM = m.G31
	aj = base.B2i32(d == bM)
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2])))
	E = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	bO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bN, E, bO)
	a = m.M
	if aj == 0 {
		goto J
	}
	if h == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		g = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
	g = h
o:
	cb = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[11])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aU == 0 {
		goto L
	}
	cd = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	j = cd
M:
	W = 0
	if j == W {
		F = W
		goto p
	}
	cf = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[12])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aW == 0 {
		goto N
	}
	ch = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	n = ch
O:
	if n == 0 {
		F = W
		goto p
	}
	cj = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[13])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aY == 0 {
		goto P
	}
	cl = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	q = cl
Q:
	if q != 0 {
		goto R
	}
	F = n
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	X = 0
	a1 = 3091
	if j == X {
		u = X
		v = a1
		w = F
		goto d
	}
	G = j
	H = X
	I = a1
	J = F
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		u = H
		v = I
		w = J
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		u = H
		v = I
		w = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	u = H
	v = I
	w = J
d:
	if w == 0 {
		x = u
		y = v
		goto e
	}
	K = u
	L = v
	N = w
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		x = K
		y = L
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a5
	if a5 != 0 {
		x = K
		y = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	x = K
	y = L
e:
	if x == 0 {
		e = y
		goto a
	}
	O = x
	P = y
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		e = P
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a7
	if a7 == 0 {
		bp = O
		bq = P
		goto r
	}
	e = P
a:
	br = m.G1
	Fn388(m, br+71461, e, br+2422)
	a = m.M
	s = 0
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		A = s
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		A = s
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		A = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	A = s
	goto c
V:
	bI = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	d = bI
	goto l
W:
	if k == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
f:
	bC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[9])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ae == 0 {
		goto V
	}
	bE = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	d = bE
	goto l
j:
	if l2 != 1 {
		goto G
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	c = C
	goto f
k:
	T = 0
	bx = m.G1
	by = Fn524(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, bx+71480, T)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if by < T {
		goto W
	}
	if l2 != 0 {
		c = k
		goto f
	}
	if k != 0 {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 71480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 123923
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, B+123345, b+32)
	a = m.M
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto k
r:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	e = bq
	goto a
R:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = m.G43
	if cn == co {
		goto Z
	}
	bc = b + 64 | 4
	z = g
	r = 0
	bd = -2147483644
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	be = Fn399(m, z, bc, bd)
	a = m.M
	if r == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto u
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto w
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if be != 0 {
		s = be
		goto s
	}
	e = 3091
	goto a
h:
	bV = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[11])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ax == 0 {
		goto ab
	}
	bX = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	i = bX
ac:
	if i != 0 {
		goto ad
	}
	O = f
	P = 3093
	goto U
ae:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		e = ah
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 3090
	if au != 0 {
		e = av
		goto a
	}
	bp = d
	bq = av
	goto r
H:
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ai < 0 {
		goto ae
	}
	aj = ai
	goto I
J:
	if h == 0 {
		goto af
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		f = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
	f = h
	goto h
K:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto x
	}
	bP = m.G11
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, ao, bQ)
	a = m.M
	if bR != 0 {
		goto ag
	}
	e = 3091
	goto a
x:
	ap = Fn410(m, E)
	a = m.M
	if ap != 0 {
		g = ap
		goto o
	}
	e = 3091
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
af:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bS = m.G11
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ar, bT)
	a = m.M
	if bU != 0 {
		goto ah
	}
	e = 3093
	goto a
y:
	as = Fn410(m, E)
	a = m.M
	if as != 0 {
		f = as
		goto h
	}
	e = 3093
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ab:
	bY = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	i = bY
	goto ac
ad:
	bZ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[12])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if az == 0 {
		goto ai
	}
	b1 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	l = b1
aj:
	if l != 0 {
		goto ak
	}
	K = f
	L = 3093
	N = i
	goto T
ai:
	b2 = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	l = b2
	goto aj
ak:
	b3 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[13])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aB == 0 {
		goto al
	}
	b5 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	o = b5
am:
	if o != 0 {
		goto an
	}
	G = l
	H = f
	I = 3093
	J = i
	goto S
al:
	b6 = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	o = b6
	goto am
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = m.G43
	if b7 == b8 {
		goto ao
	}
	aG = b + 64 | 4
	t = f
	p = 0
	aH = -2147483644
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	aI = Fn399(m, t, aG, aH)
	a = m.M
	if p == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if aI != 0 {
		s = aI
		goto s
	}
	e = 3093
	goto a
ao:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ar:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aG = b + 64
	t = U
	p = V
	aH = 5
	goto ap
L:
	ce = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	j = ce
	goto M
N:
	ci = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	n = ci
	goto O
P:
	cm = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	q = cm
	goto Q
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8 + 1
as:
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
at:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	bc = b + 64
	z = Y
	r = Z
	bd = 5
	goto aa
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, J, bk, x, ab, K, ac, L, ad, N, ae, O, af, P, bl int32
	var bm, Q, ag, R, ah, S, ai, T, aj, y, bn, bo, bp, U, bq, br int32
	var ak, al, V, am, W, bs, an, ao, X, o, p, bt, bu, bv, bw, ap int32
	var aq, c, ar, bx, by, bz, as, bA, Y, bB, r, at, au, bC, bD, bE int32
	var av, e, bF, bG, q, f, aw, ax, ay, az, bH, bI, aA, bJ, Z, bK int32
	var aB, s, g, t, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, bL, h, aO, bM, bN, aP, aQ, aR, aS, aT, aa, aU, aV, i, j int32
	var k, aW, aX, l, n, aY, u, z, aZ, a0, A, a1, a2, B, a3, a4 int32
	var C, a5, a6, D, a7, a8, v, E, bO, bP, bQ, F, a9, ba, G, bb int32
	var bc, H, bd, be, I, bf, bg, bh, w int32
	var bi, bR, bS int64
	_, _ = bp, bQ
	bj = m.G0
	b = bj - 112
	m.G0 = b
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	J = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	bR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto o
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 93499
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+123345, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bh = m.G1
	Fn388(m, bh+93457, 4546, bh+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 112
	return w
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 93499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30434
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, E+123345, b+32)
	a = m.M
	goto d
F:
	v = p + 2
	goto b
G:
	v = p + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
H:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	as = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	bB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Y, bB)
	a = m.M
	if r == 0 {
		goto I
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		e = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	e = r
s:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G43
	if bF != bG {
		goto J
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
K:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
L:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bH = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bI = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	if aA == 0 {
		goto M
	}
	s = q
	g = aA
	t = f
	aC = b + 64
	aD = 2
N:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
O:
	d = m.Env.PyObject_Vectorcall(m, s, aC, aD, g)
	a = m.M
	if t == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if d != 0 {
		goto P
	}
	l = 4566
	n = c
a:
	aY = m.G1
	Fn388(m, aY+93457, l, aY+2422)
	a = m.M
	u = 0
	z = n
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		w = u
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		w = u
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = u
	goto f
x:
	ak = 0
	al = (ak - l2) & 3
	if al == ak {
		X = l2
		goto R
	}
	V = b + 96 + l2<<2
	am = al
	W = l2
S:
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if bs == 0 {
		v = W
		goto b
	}
	an = W + 1
	ao = am + -1
	if ao != 0 {
		V = V + 4
		am = ao
		W = an
		goto S
	}
	X = an
R:
	if uint32(l2+-1) < 3 {
		goto g
	}
	o = b + 96 + X<<2
	p = X
T:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if bt == 0 {
		v = p
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bu != 0 {
		goto U
	}
	v = p + 1
	goto b
C:
	U = 0
	bq = m.G1
	br = Fn524(m, l3, ab, b+64, U, b+96, l2, x, bq+93499, U)
	a = m.M
	if br < U {
		goto d
	}
	goto x
o:
	if l2 != 4 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	goto g
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	P = 0
	bl = m.G1
	bm = Fn524(m, l3, ab, b+64, P, b+96, l2, x, bl+93499, P)
	a = m.M
	if bm < P {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto x
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto p
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto q
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto r
U:
	bv = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bv == 0 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bw == 0 {
		goto G
	}
	ap = 4
	aq = p + ap
	if aq != ap {
		o = o + 16
		p = aq
		goto T
	}
	goto g
I:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto y
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, au, bD)
	a = m.M
	if bE != 0 {
		goto ad
	}
	l = 4566
	n = c
	goto a
y:
	av = Fn410(m, Y)
	a = m.M
	if av != 0 {
		e = av
		goto s
	}
	l = 4566
	n = c
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
c:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		l = j
		n = k
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
ae:
	i = e
	j = 4566
	k = c
	goto c
af:
	i = d
	j = 4567
	k = d
	goto c
M:
	aa = 4566
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU <= 1073741823 {
		goto ag
	}
	i = q
	j = aa
	k = c
	goto c
J:
	bJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	if aB == Z {
		goto ae
	}
	s = e
	g = aB
	t = Z
	aC = b + 68
	aD = -2147483647
	goto N
P:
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
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bL = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[6])))
	if h == 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 1
ai:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[19])))
	aP = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483645), h)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if aP != 0 {
		u = aP
		z = d
		goto Q
	}
	l = 4567
	n = d
	goto a
ag:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		i = q
		j = aa
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = aa
	k = c
	goto c
}
func Fn1543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bb, b, bc, Q, R, V, S, bd, be, q, C, bf, bg, bh, D int32
	var W, c, T, d, bi, X, bj, Y, bk, E, bl, bm, bn, Z, aa, bo int32
	var u, ab, ac, bp, bq, ad, br, ae, bs, bt, l, y, bu, F, bv, bw int32
	var bx, af, v, ag, ah, by, bz, i, ai, aj, ak, G, al, bA, bB, am int32
	var an, ao, bC, ap, bD, aq, bE, bF, e, ar, bG, bH, bI, bJ, as, at int32
	var au, av, aw, ax, H, bK, I, ay, bL, bM, bN, az, bO, aA, bP, bQ int32
	var w, aB, aC, bR, bS, aD, bT, aE, bU, bV, n, z, bW, J, bX, bY int32
	var bZ, aF, x, aG, aH, b0, b1, j, aI, aJ, aK, K, aL, b2, b3, aM int32
	var aN, b4, aO, b5, aP, b6, b7, o, A, b8, L, b9, ca, cb, aQ, k int32
	var aR, aS, cc, cd, p, aT, ce, cf, aU, cg, ch, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, N, r, s, f, g, h, a5, O, a6, a7, t int32
	var P, a8, a9, ba, B int32
	var ci int64
	_, _ = bh, bn
	U = 0
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	bc = m.G1
	ci = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == U {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 123923
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, E+123345, b)
	a = m.M
c:
	ba = m.G1
	Fn1370(m, ba+106320, 351, ba+2819)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		B = t
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		B = t
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a9
	if a9 != 0 {
		B = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = t
	goto d
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		t = O
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		t = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = O
	goto e
a:
	Fn1339(m, g)
	a = m.M
	Fn1339(m, f)
	a = m.M
	a5 = m.G1
	Fn1370(m, a5+106320, h, a5+2819)
	a = m.M
	O = 0
	goto l
b:
	f = r
	g = 0
	h = s
	goto a
f:
	r = 0
	s = N
	goto b
g:
	bC = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[22])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aq == 0 {
		goto I
	}
	bE = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	e = bE
J:
	ar = 355
	if e == 0 {
		N = ar
		goto f
	}
	bG = m.G31
	if e == bG {
		goto m
	}
	bH = m.G30
	if e == bH {
		goto m
	}
	bI = m.G5
	if e != bI {
		goto K
	}
m:
	bJ = m.G31
	au = base.B2i32(e == bJ)
L:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if au == 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[25])))
	if ax <= H {
		goto p
	}
	if H <= ax>>1 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H + 1
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bL+H<<2))) = I
o:
	bN = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[23])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aA == 0 {
		goto N
	}
	bP = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	w = bP
O:
	if w != 0 {
		goto P
	}
	r = 0
	s = 357
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto g
Q:
	am = m.G1
	Fn1370(m, am+106320, 352, am+2819)
	a = m.M
	t = T
	goto e
r:
	if u != 0 {
		goto R
	}
	r = 0
	s = 353
	goto b
S:
	bo = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	u = bo
	goto r
T:
	if q == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
i:
	T = 0
	d = m.Env.PyList_New(m, T)
	a = m.M
	if d == T {
		goto Q
	}
	bi = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[21])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Y == 0 {
		goto S
	}
	bk = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	u = bk
	goto r
j:
	if l2 != 1 {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto i
k:
	S = 0
	bd = m.G1
	be = Fn1495(m, l3, l1+l2<<2, b+64, S, b+60, l2, Q, bd+106629, S)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if be < S {
		goto T
	}
	if l2 != 0 {
		c = q
		goto i
	}
	if q != 0 {
		c = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 123923
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, C+123345, b+32)
	a = m.M
	goto c
G:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto k
R:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bp = m.G5
	if u == bp {
		goto g
	}
	bq = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[21])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ae == 0 {
		goto W
	}
	bs = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	l = bs
X:
	y = 354
	if l == 0 {
		N = y
		goto f
	}
	bu = m.G1
	F = m.Env.PyObject_Repr(m, l)
	a = m.M
	if F != 0 {
		goto Y
	}
	f = 0
	g = l
	h = y
	goto a
W:
	bt = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	l = bt
	goto X
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[26])))
	bw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bx = m.G17
	if bw == bx {
		v = F
		goto t
	}
	af = Fn1496(m, F, bv)
	a = m.M
	if af != 0 {
		v = af
		goto t
	}
	f = 0
	g = l
	h = y
	goto a
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[27])))
	i = m.Env.PyUnicode_Concat(m, bz, v)
	a = m.M
	if i == 0 {
		r = v
		s = y
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak <= G {
		goto w
	}
	if G <= ak>>1 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bA+G<<2))) = i
	goto q
w:
	bB = m.Env.PyList_Append(m, d, i)
	a = m.M
	if bB != -1 {
		goto q
	}
	f = 0
	g = i
	h = y
	goto a
I:
	bF = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	e = bF
	goto J
K:
	as = 0
	at = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if at < as {
		f = as
		g = e
		h = ar
		goto a
	}
	au = at
	goto L
p:
	bM = m.Env.PyList_Append(m, d, I)
	a = m.M
	if bM != -1 {
		goto o
	}
	r = 0
	s = 356
	goto b
N:
	bQ = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	w = bQ
	goto O
P:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	bR = m.G5
	if w == bR {
		goto h
	}
	bS = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[23])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aE == 0 {
		goto aa
	}
	bU = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	n = bU
ab:
	z = 358
	if n == 0 {
		N = z
		goto f
	}
	bW = m.G1
	J = m.Env.PyObject_Repr(m, n)
	a = m.M
	if J != 0 {
		goto ac
	}
	f = 0
	g = n
	h = z
	goto a
h:
	b4 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[24])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aP == 0 {
		goto ad
	}
	b6 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	o = b6
ae:
	A = 359
	if o == 0 {
		N = A
		goto f
	}
	b8 = m.G1
	L = m.Env.PyObject_Repr(m, o)
	a = m.M
	if L != 0 {
		goto af
	}
	f = 0
	g = o
	h = A
	goto a
aa:
	bV = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	n = bV
	goto ab
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[26])))
	bY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = m.G17
	if bY == bZ {
		x = J
		goto y
	}
	aF = Fn1496(m, J, bX)
	a = m.M
	if aF != 0 {
		x = aF
		goto y
	}
	f = 0
	g = n
	h = z
	goto a
y:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[28])))
	j = m.Env.PyUnicode_Concat(m, b1, x)
	a = m.M
	if j == 0 {
		r = x
		s = z
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= K {
		goto B
	}
	if K <= aK>>1 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b2+K<<2))) = j
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto h
B:
	b3 = m.Env.PyList_Append(m, d, j)
	a = m.M
	if b3 != -1 {
		goto ah
	}
	f = 0
	g = j
	h = z
	goto a
ad:
	b7 = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	o = b7
	goto ae
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[26])))
	ca = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cb = m.G17
	if ca == cb {
		k = L
		goto C
	}
	aQ = Fn1496(m, L, b9)
	a = m.M
	if aQ != 0 {
		k = aQ
		goto C
	}
	f = 0
	g = o
	h = A
	goto a
C:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[29])))
	p = m.Env.PyUnicode_Join(m, cd, d)
	a = m.M
	if p == 0 {
		r = k
		s = A
		goto b
	}
	aT = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	cg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aW = 25
	aX = 31
	aY = 2
	aZ = 7
	a0 = Fn1544(m, b+64, 4, cg+ch+12, aV<<(uint(aW)%32)>>(uint(aX)%32)+int32(uint32(aV)>>(uint(aY)%32))&aZ|(aU<<(uint(aW)%32)>>(uint(aX)%32)+int32(uint32(aU)>>(uint(aY)%32))&aZ))
	a = m.M
	if a0 == 0 {
		f = k
		g = p
		h = A
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	O = a0
	goto l
}
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, bT, b, c, bU, bV, al, bW, bX, bY, bZ, R, am, b0, b1, F int32
	var an, b2, S, b3, v, ao, ap, b4, b5, b6, aq, f, b7, ar, b8, as int32
	var b9, ca, d, G, at, au, av, cb, aw, T, cc, ax, cd, ce, g, ay int32
	var cf, az, cg, aA, ch, ci, h, aB, aC, cj, aD, U, ck, aE, cl, cm int32
	var j, aF, cn, co, V, W, aG, aH, aI, aJ, q, k, aK, aL, cp, cq int32
	var l, aM, w, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var cr, X, H, a0, a1, Y, Z, aa, a2, a3, i, e, I, J, cs, a4 int32
	var ab, ct, a5, cu, cv, n, cw, cx, ac, ad, a6, a7, a8, a9, ba, r int32
	var bb, o, cy, p, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var x, bo, bp, bq, br, bs, ae, af, ag, ah, s, t, bt, bu, bv, bw int32
	var bx, by, K, bz, bA, ai, aj, bB, bC, bD, bE, L, N, O, P, Q int32
	var y, z, A, B, C, D, E, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, u, cz, bR, cA, bS int32
	ak = 0
	bT = m.G0
	b = bT - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bU {
	case 0:
		goto I
	case 1:
		goto J
	default:
		bS = ak
	}
K:
	m.G0 = b + 32
	return bS
q:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bS = cA
	goto K
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto q
b:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cz == 0 {
		goto a
	}
	Fn2880(m, 0)
	a = m.M
	bR = m.G1
	Fn2373(m, bR+46223, u, bR+2299)
	a = m.M
	goto a
r:
	if B == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
d:
	if y == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if E == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	if C == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	if D == 0 {
		u = A
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		u = A
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		u = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = A
	goto b
c:
	y = 0
	z = L
	A = N
	B = F
	C = O
	D = P
	E = Q
	goto r
s:
	L = bB
	N = bC
	O = bD
	P = bE
	Q = 0
	goto c
i:
	aj = 0
	bB = aj
	bC = ai
	bD = aj
	bE = aj
	goto s
t:
	ai = 558
	goto i
L:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd
	if K == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
j:
	if t == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bv = 0
	if s == bv {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	by = 0
	y = ae
	z = by
	A = af
	B = ag
	C = ah
	D = bv
	E = by
	goto r
m:
	cs = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[37])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a5 == 0 {
		goto M
	}
	cu = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, ab, a4)
	a = m.M
	n = cu
N:
	if n != 0 {
		goto O
	}
	ae = i
	af = 561
	ag = e
	ah = 0
	s = I
	t = J
	goto j
J:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
	if l2 != 0 {
		goto P
	}
	ae = 0
	af = 558
	ag = aa
	ah = a2
	s = Y
	t = Z
	goto j
I:
	bV = m.G5
	if l2 == bV {
		goto Q
	}
	al = 553
	if l2 == 0 {
		u = al
		goto b
	}
	bW = m.G1
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+78268)
	a = m.M
	u = al
	goto b
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		F = R
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	F = b1
R:
	an = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[32])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[33])))
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b2, S, b3)
	a = m.M
	if v == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		f = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
	f = v
u:
	b7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[34])))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if as == 0 {
		goto T
	}
	b9 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	d = b9
U:
	G = 558
	if d != 0 {
		goto V
	}
	at = 0
	bB = f
	bC = G
	bD = at
	bE = at
	goto s
S:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto W
	}
	b4 = m.G11
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ap, b5)
	a = m.M
	if b6 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aq = Fn2376(m, S)
	a = m.M
	if aq == 0 {
		goto t
	}
	f = aq
	goto u
T:
	ca = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	d = ca
	goto U
V:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	cb = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if ax == 0 {
		goto X
	}
	cd = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, T, aw)
	a = m.M
	g = cd
Y:
	ay = 0
	if g != 0 {
		goto Z
	}
	aF = 0
aa:
	L = 0
	N = 559
	O = d
	P = aF
	Q = ay
	goto c
X:
	ce = m.Env.PyObject_GetAttr(m, T, aw)
	a = m.M
	g = ce
	goto Y
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G43
	if cn == co {
		goto ac
	}
	q = d
	k = 0
	aK = b | 4
	aL = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	cq = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[38])))
	if l == 0 {
		L = j
		N = G
		O = q
		P = h
		Q = k
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
ae:
	w = m.Env.PyObject_Vectorcall(m, q, aK, aL, l)
	a = m.M
	if k == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if w == 0 {
		ai = G
		goto i
	}
	aX = Fn2879(m, l0, w, b+28)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if aX == 1 {
		goto af
	}
	if aX != 0 {
		ai = G
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	i = cr
	e = F
	I = X
	J = X
	goto m
Z:
	cf = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[36])))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aA == 0 {
		goto ag
	}
	ch = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, g, az)
	a = m.M
	h = ch
ah:
	if h != 0 {
		goto ai
	}
	L = g
	N = 559
	O = d
	P = 0
	Q = ay
	goto c
ag:
	ci = m.Env.PyObject_GetAttr(m, g, az)
	a = m.M
	h = ci
	goto ah
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cj = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[37])))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aE == 0 {
		goto aj
	}
	cl = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, U, aD)
	a = m.M
	j = cl
ak:
	if j != 0 {
		goto ab
	}
	aF = h
	goto aa
aj:
	cm = m.Env.PyObject_GetAttr(m, U, aD)
	a = m.M
	j = cm
	goto ak
ac:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aG + 1
al:
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
am:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	q = V
	k = W
	aK = b
	aL = 3
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a3 {
		i = l2
		e = aa
		I = Y
		J = Z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a3 + 1
	i = l2
	e = aa
	I = Y
	J = Z
	goto m
M:
	cv = m.Env.PyObject_GetAttr(m, ab, a4)
	a = m.M
	n = cv
	goto N
O:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G43
	if cw == cx {
		goto an
	}
	ba = b + 4
	r = e
	bb = -2147483647
	o = I
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	cy = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[38])))
	if p == 0 {
		bo = i
		bp = r
		bq = n
		br = o
		bs = J
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc + 1
aq:
	bd = m.Env.PyObject_Vectorcall(m, r, ba, bb, p)
	a = m.M
	if o == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if bd != 0 {
		goto L
	}
	x = 0
	bo = x
	bp = x
	bq = x
	br = x
	bs = x
ap:
	ae = bo
	af = 557
	ag = bp
	ah = bq
	s = br
	t = bs
	goto j
an:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a7 + 1
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	ba = b
	r = ac
	bb = 2
	o = ad
	goto ao
}
func Fn3239(m *base.Module, l0 int32) int32 {
	a := m.M
	var bj, b, bk, Y, bl, bm, bn, Z, aa, v, D, ab, ac, ad, ae, af int32
	var ag, E, bo, bp, bq, br, F, ah, G, ai, bs, aj, H, bt, ak, bu int32
	var al, am, an, ao, I, ap, aq, J, w, K, L, ar, bv, as, at, x int32
	var bw, y, bx, au, av, aw, ax, N, ay, O, by, bz, bA, az, bB, aA int32
	var p, aB, aC, aD, aE, bC, bD, P, bE, bF, bG, aF, aG, aH, aI, aJ int32
	var aK, aL, bH, bI, bJ, bK, bL, Q, bM, bN, bO, bP, R, bQ, bR, aM int32
	var bS, bT, e, S, bU, aN, bV, bW, j, bX, T, bY, bZ, b0, h, aO int32
	var b1, aP, k, b2, b3, b4, aQ, aR, aS, aT, U, b5, b6, b7, i, aU int32
	var b8, aV, l, b9, ca, cb, aW, aX, aY, aZ, f, a0, V, a1, cc, cd int32
	var ce, a2, cf, cg, ch, z, ci, cj, ck, cl, g, cm, q, a3, cn, co int32
	var cp, a4, a5, n, a6, cq, cr, cs, a7, a8, A, B, o, r, s, a9 int32
	var ba, t, u, bb, bc, bd, c, d, ct, be, cu, cv, W, bf, C, cw int32
	var bg, bh, cx, cy, cz, cA, cB, cC, bi, X int32
	var cD int64
	_, _ = bs, cm
	bj = m.G0
	b = bj - 256
	m.G0 = b
	bk = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[39])))
	if Y == 0 {
		goto q
	}
	if Y != l0 {
		goto r
	}
	X = 0
h:
	m.G0 = b + 256
	return X
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + 1
s:
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[39]))) = l0
	v = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[40]))) = v
	D = 0
	if v != 0 {
		goto t
	}
	c = D
	d = 1
a:
	ct = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[39])))
	if be == 0 {
		goto u
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[40])))
	if c^1|base.B2i32(cv == 0) != 0 {
		C = be
		goto v
	}
	W = m.G1
	Fn3247(m, W+28970, d, W+1990)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	if bf == 0 {
		goto c
	}
	C = bf
v:
	cw = m.G1
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[39]))) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
c:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[39])))
	if cC != 0 {
		goto w
	}
	bi = -1
x:
	X = bi
	goto h
r:
	bl = m.G1
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+120672)
	a = m.M
	X = -1
	goto h
t:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ab + 1
y:
	ac = m.G1
	ad = m.Env.PyImport_AddModuleRef(m, ac+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[41]))) = ad
	if ad == 0 {
		c = D
		d = 1
		goto a
	}
	ae = m.G1
	af = m.Env.PyImport_AddModuleRef(m, ae+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[42]))) = af
	if af == 0 {
		c = D
		d = 1
		goto a
	}
	ag = 0
	E = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	bq = m.Env.PyObject_SetAttrString(m, bo, E+104650, bp)
	a = m.M
	if !(ag <= bq) {
		c = ag
		d = 1
		goto a
	}
	br = m.G7
	F = *(*int32)(unsafe.Add(a, uint32(br)))
	if F&-65536 == 51314688 {
		goto z
	}
	ah = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(F) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(F)>>(uint(ah)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G + 28975
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 61061
	ai = b + 48
	bs = m.Env.PyOS_snprintf(m, ai, int32(200), G+91543, b+ah)
	a = m.M
	aj = 1
	H = 0
	bt = m.Env.PyErr_WarnEx(m, H, ai, aj)
	a = m.M
	if bt < H {
		c = H
		d = aj
		goto a
	}
z:
	ak = 0
	bu = m.G1
	al = m.Env.PyTuple_New(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[43]))) = al
	if al == 0 {
		c = ak
		d = 1
		goto a
	}
	am = 0
	an = m.G1
	ao = m.Env.PyBytes_FromStringAndSize(m, an+123923, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44]))) = ao
	if ao == 0 {
		c = am
		d = 1
		goto a
	}
	I = 0
	ap = m.G1
	aq = m.Env.PyUnicode_FromStringAndSize(m, ap+123923, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[45]))) = aq
	if aq == I {
		c = I
		d = 1
		goto a
	}
	J = 0
	w = J
	K = J
	L = J
A:
	ar = m.G1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ar+303216+w))))
	as = bv & 63
	at = 0
	x = m.Env.PyUnicode_DecodeUTF8(m, ar+303392+K, as, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	if x == at {
		y = x
		goto i
	}
	if uint32(L) < 9 {
		y = x
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	y = bw
i:
	if y != 0 {
		goto B
	}
	c = 0
	d = 1
	goto a
C:
	aw = m.G1
	ax = m.Env.PyBytes_FromStringAndSize(m, aw+303392+au, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[46]))) = ax
	N = 0
	ay = 1
	if ax == N {
		c = N
		d = ay
		goto a
	}
	O = 100
D:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by+925412+O)))
	bA = m.Env.PyObject_Hash(m, bz)
	a = m.M
	if bA == -1 {
		c = N
		d = ay
		goto a
	}
	az = O + 4
	if az != 280 {
		O = az
		goto D
	}
	bB = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	aA = 1
	p = m.Env.PyTuple_Pack(m, aA, b)
	a = m.M
	if p == 0 {
		goto E
	}
	aB = m.G1
	aC = Fn3240(m, 0, aB+700064, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[47]))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		P = aC
		goto F
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[47])))
	P = bD
F:
	if P != 0 {
		aF = P
		goto j
	}
E:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto H
	}
	c = 1
	d = aA
	goto a
B:
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(bx+925412+w+100))) = y
	au = K + as
	av = L + 1
	if av != 44 {
		w = w + 4
		K = au
		L = av
		goto A
	}
	goto C
j:
	aG = m.G1
	aH = 0
	aI = Fn3240(m, aF, aG+700152, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[48]))) = aI
	if aI == aH {
		goto I
	}
	aJ = m.G1
	aK = 0
	aL = Fn3240(m, aK, aJ+700172, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[49]))) = aL
	if aL != 0 {
		goto J
	}
I:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH != 0 {
		goto b
	}
J:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		goto b
	}
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ != 0 {
		goto b
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[50])))
	if bL == 0 {
		goto K
	}
	Q = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[39])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[51])))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[52])))
	bP = m.Env.PyObject_SetAttr(m, bM, bN, bO)
	a = m.M
	if bP < 0 {
		goto b
	}
K:
	R = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if R == 0 {
		goto b
	}
	bQ = m.G1
	bR = m.Env.PyDict_GetItemString(m, R, bQ+28975)
	a = m.M
	if bR != 0 {
		goto L
	}
	aM = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[39])))
	bT = m.Env.PyDict_SetItemString(m, R, aM+28975, bS)
	a = m.M
	if bT < 0 {
		goto b
	}
L:
	e = m.G1
	S = m.G9
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = e + 925684
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = e + 925652
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = e + 925644
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	cD = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	aN = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = aN
	if aN == 0 {
		goto b
	}
	bV = Fn3241(m)
	a = m.M
	if bV < 0 {
		goto b
	}
	bW = Fn3242(m)
	a = m.M
	if bW < 0 {
		goto b
	}
	j = 1
	bX = Fn3243(m)
	a = m.M
	if 0 <= bX {
		goto M
	}
	c = j
	d = 1
	goto a
H:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[47])))
	aF = bG
	goto j
b:
	bd = 1
	c = bd
	d = bd
	goto a
M:
	T = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[63])))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[64])))
	h = Fn3244(m, bZ, b+48, b0, 2)
	a = m.M
	if h == 0 {
		c = j
		d = 3
		goto a
	}
	aO = 3
	b1 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[62])))
	k = Fn3245(m, h, aP)
	a = m.M
	if k == 0 {
		A = h
		B = aO
		goto d
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[40])))
	b4 = m.Env.PyDict_SetItem(m, b3, aP, k)
	a = m.M
	if b4 < 0 {
		o = h
		r = aO
		s = k
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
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
	U = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	i = Fn3244(m, b6, b+48, b7, 1)
	a = m.M
	if i != 0 {
		goto N
	}
	c = 1
	d = 4
	goto a
f:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		c = j
		d = t
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		c = j
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = j
	d = t
	goto a
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if s == 0 {
		c = j
		d = r
		goto a
	}
	t = r
	u = s
	goto f
d:
	o = A
	r = B
	s = 0
	goto e
N:
	aU = 4
	b8 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[65])))
	l = Fn3245(m, i, aV)
	a = m.M
	if l == 0 {
		A = i
		B = aU
		goto d
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[40])))
	cb = m.Env.PyDict_SetItem(m, ca, aV, l)
	a = m.M
	if cb < 0 {
		o = i
		r = aU
		s = l
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c = 1
		d = 7
		goto a
	}
	a0 = 0
	V = 7
	a1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[68])))
	cd = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[62])))
	ce = m.Env.PyDict_SetItem(m, f, cc, cd)
	a = m.M
	if ce < a0 {
		o = f
		r = V
		s = a0
		goto e
	}
	a2 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[69])))
	cg = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[70])))
	ch = m.Env.PyDict_SetItem(m, f, cf, cg)
	a = m.M
	if ch < 0 {
		A = f
		B = V
		goto d
	}
	z = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71])))
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	g = Fn3246(m, ci, cj, ck, cl)
	a = m.M
	if g == 0 {
		A = f
		B = V
		goto d
	}
	cm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	a3 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[40])))
	co = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[71])))
	cp = m.Env.PyDict_SetItem(m, cn, co, g)
	a = m.M
	if !(0 <= cp) {
		t = 7
		u = g
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		goto b
	}
	a6 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[40])))
	cr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[74])))
	cs = m.Env.PyDict_SetItem(m, cq, cr, n)
	a = m.M
	if !(0 <= cs) {
		t = 1
		u = n
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
u:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx != 0 {
		goto c
	}
	cy = m.G1
	cz = m.G3
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+28970)
	a = m.M
	goto c
w:
	bi = 0
	goto x
}
func Fn3691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, br, b, j, bs, bt, T, bu, bv, bw, U, bx, C, by, p, V int32
	var W, bz, bA, bB, X, Y, Z, f, bC, aa, bD, ab, bE, bF, g, ac int32
	var ad, bG, bH, D, E, ae, af, ag, ah, k, q, ai, aj, bI, ak, al int32
	var am, an, ao, F, ap, aq, ar, bJ, G, bK, r, as, at, bL, bM, bN int32
	var au, d, av, bO, H, bP, s, aw, ax, bQ, bR, bS, ay, h, bT, az int32
	var bU, aA, bV, bW, l, aB, aC, bX, bY, I, J, aD, aE, aF, aG, n int32
	var t, aH, aI, u, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, bZ, y int32
	var aT, aU, K, aV, b0, L, b1, v, aW, aX, b2, b3, b4, aY, i, b5 int32
	var b6, N, O, aZ, a0, a1, a2, w, a3, o, a4, a5, e, a6, a7, a8 int32
	var a9, P, ba, b7, b8, x, bb, Q, bc, bd, be, bf, bg, bh, z, bi int32
	var bj, R, bk, bl, bm, A, B, bn, bo, c, b9, bp, ca, bq int32
	var cb, cc int64
	S = 0
	br = m.G0
	b = br - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bs {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
		bq = S
	}
K:
	m.G0 = b + 32
	return bq
c:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = ca
	goto K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3450(m, l0)
	a = m.M
	goto c
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 == 0 {
		goto b
	}
	bp = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, bp+17327, c, bp+1025)
	a = m.M
	goto b
l:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		c = B
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	c = B
	goto a
m:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bm = 640
	if R == 0 {
		c = bm
		goto a
	}
	A = R
	B = bm
	goto l
o:
	R = 0
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	aV = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[75])))
	L = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[81])))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b0, L, b1)
	a = m.M
	if v == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		i = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
	i = v
p:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b6 = m.G43
	if b5 == b6 {
		goto M
	}
	w = i
	a3 = b + 4
	o = 0
	a4 = -2147483648
N:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = Fn3427(m, w, a3, a4)
	a = m.M
	if o == a5 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	P = 642
	if e == 0 {
		c = P
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
O:
	cc = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cc
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	x = m.Env.PyObject_VectorcallMethod(m, b8, b, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto f
	}
	Q = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		bd = Q
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc
P:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if x == 0 {
		c = P
		goto a
	}
	bf = Fn3655(m, l0, x, b+28)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if bf == 1 {
		goto Q
	}
	if bf != 0 {
		c = P
		goto a
	}
	goto b
g:
	bC = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[77])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ab == 0 {
		goto R
	}
	bE = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, aa)
	a = m.M
	g = bE
S:
	if g != 0 {
		goto T
	}
	A = f
	B = 638
	goto l
J:
	if l2 != 0 {
		goto U
	}
	c = 642
	goto a
I:
	if l2 != 0 {
		goto V
	}
	c = 639
	goto a
H:
	bt = m.G5
	if l2 == bt {
		goto W
	}
	T = 614
	if l2 == 0 {
		c = T
		goto a
	}
	bu = m.G1
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+78268)
	a = m.M
	c = T
	goto a
W:
	U = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[75])))
	C = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	by = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bx, C, by)
	a = m.M
	if p == 0 {
		goto X
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		f = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
	f = p
	goto g
X:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto s
	}
	bz = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, W, bA)
	a = m.M
	if bB != 0 {
		goto Y
	}
	c = 638
	goto a
s:
	X = Fn3440(m, C)
	a = m.M
	if X != 0 {
		f = X
		goto g
	}
	c = 638
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
V:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Y {
		K = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y + 1
	K = l2
	goto d
U:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
R:
	bF = m.Env.PyObject_GetAttr(m, f, aa)
	a = m.M
	g = bF
	goto S
T:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = m.G43
	if bG == bH {
		goto aa
	}
	k = 0
	q = g
	ai = b + 4
	aj = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	bI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	ak = Fn3427(m, q, ai, aj)
	a = m.M
	if k == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if ak != 0 {
		goto ac
	}
	c = 638
	goto a
aa:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
ad:
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
ae:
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
	k = E
	q = D
	ai = b
	aj = 2
	goto ab
ac:
	F = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ak
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	ar = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[75])))
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[78])))
	bK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, G, bK)
	a = m.M
	if r == 0 {
		goto af
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		d = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	d = r
x:
	av = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[75])))
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[79])))
	bP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, H, bP)
	a = m.M
	if s == 0 {
		goto ag
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		h = s
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	h = s
y:
	bT = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[80])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aA == 0 {
		goto ah
	}
	bV = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, h, az)
	a = m.M
	l = bV
ai:
	if l == 0 {
		R = h
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G43
	if bX == bY {
		goto aj
	}
	n = 0
	t = d
	aH = b | 4
	aI = -2147483645
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	cb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(cb, int64(32))
	u = Fn3427(m, t, aH, aI)
	a = m.M
	if n == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	aP = 639
	if u == 0 {
		c = aP
		goto a
	}
	aQ = Fn3655(m, l0, u, b+28)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if aQ == 1 {
		goto al
	}
	if aQ != 0 {
		c = aP
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = bZ
	goto d
af:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto D
	}
	bL = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, at, bM)
	a = m.M
	if bN != 0 {
		goto am
	}
	c = 639
	goto a
D:
	au = Fn3440(m, G)
	a = m.M
	if au != 0 {
		d = au
		goto x
	}
	c = 639
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ag:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto an
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ax, bR)
	a = m.M
	if bS == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ay = Fn3440(m, H)
	a = m.M
	if ay == 0 {
		goto o
	}
	h = ay
	goto y
ah:
	bW = m.Env.PyObject_GetAttr(m, h, az)
	a = m.M
	l = bW
	goto ai
aj:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aD + 1
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aE + 1
ap:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto E
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	n = J
	t = I
	aH = b
	aI = 4
	goto ak
al:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
L:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto F
	}
	b2 = m.G11
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aX, b3)
	a = m.M
	if b4 != 0 {
		goto aq
	}
	c = 642
	goto a
F:
	aY = Fn3440(m, L)
	a = m.M
	if aY != 0 {
		i = aY
		goto p
	}
	c = 642
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
M:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ + 1
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
as:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	w = N
	a3 = b
	o = O
	a4 = 1
	goto N
Q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn4337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, S, bl, v, T, H, U, I, V, bm, bn, J, W, K, X int32
	var w, bo, bp, bq, br, bs, Y, L, N, Z, bt, aa, ab, O, k, l int32
	var bu, bv, bw, bx, ac, h, j, by, bz, ad, bA, P, bB, p, ae, af int32
	var bC, bD, bE, ag, d, bF, ah, bG, ai, bH, bI, f, x, aj, bJ, bK int32
	var Q, R, ak, al, am, an, q, ao, n, ap, e, aq, ar, as, at, bL int32
	var bM, bN, bO, au, av, aw, ax, ay, az, aA, bP, bQ, aB, bR, bS, r int32
	var aC, aD, aE, aF, bT, bU, aG, aH, bV, bW, aI, bX, bY, s, aJ, aK int32
	var aL, aM, bZ, aN, b0, aO, b1, b2, o, aP, aQ, b3, aR, b4, aS, aT int32
	var b5, b6, aU, aV, aW, aX, b7, aY, aZ, b8, b9, g, ca, a0, cb, a1 int32
	var cc, cd, a2, a3, a4, a5, a6, a7, y, z, a8, a9, A, B, c, ba int32
	var i, C, bb, bc, D, bd, be, t, E, ce, cf, cg, F, bf, bg, G int32
	var bh, bi, bj, u int32
	var ch int64
	_, _ = bq, cg
	bk = m.G0
	b = bk - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	ch = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto l
	}
	T = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 24834
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+123345, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bj = m.G1
	Fn3995(m, bj+24724, 691, bj+2329)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 24834
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30434
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, E+123345, b+32)
	a = m.M
	goto c
D:
	t = k + 2
	goto b
E:
	t = k + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+87)))
	if bz&1 != 0 {
		goto n
	}
	ad = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[85])))
	P = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[86])))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bA, P, bB)
	a = m.M
	if p == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		d = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	d = p
o:
	bF = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[87])))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ai == 0 {
		goto G
	}
	bH = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	f = bH
H:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto I
	}
	if 1073741823 < x {
		goto p
	}
	aj = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bK = m.G43
	if bJ == bK {
		goto J
	}
	q = f
	ao = b + 60
	n = 0
	ap = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	e = Fn3987(m, q, ao, ap)
	a = m.M
	if n == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if e != 0 {
		goto L
	}
	c = 693
a:
	ba = m.G1
	Fn3995(m, ba+24724, c, ba+2329)
	a = m.M
	i = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		u = i
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		u = i
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		u = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = i
	goto e
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto M
	}
	L = l2
	N = b + 72 + l2<<2
	Z = Y
N:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if bt == 0 {
		t = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto N
	}
	O = aa
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = O
	l = b + 72 + O<<2
O:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if bu == 0 {
		t = k
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bv != 0 {
		goto P
	}
	t = k + 1
	goto b
A:
	br = m.G1
	bs = Fn4207(m, l3, T, b+56, b+72, l2, v, br+24834)
	a = m.M
	if bs < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bm = m.G1
	bn = Fn4207(m, l3, T, b+56, b+72, l2, v, bm+24834)
	a = m.M
	if bn < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto m
P:
	bw = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bw == 0 {
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bx == 0 {
		goto E
	}
	ac = k + 4
	if ac != 2 {
		k = ac
		l = l + 16
		goto O
	}
	goto f
h:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = A
	goto a
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		c = y
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		c = y
		goto a
	}
	A = y
	B = z
	goto h
n:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[88])))
	aG = Fn4284(m, j, bU)
	a = m.M
	if 0 <= aG {
		goto U
	}
	c = 695
	goto a
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto t
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, af, bD)
	a = m.M
	if bE != 0 {
		goto V
	}
	c = 693
	goto a
t:
	ag = Fn3998(m, P)
	a = m.M
	if ag != 0 {
		d = ag
		goto o
	}
	c = 693
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
G:
	bI = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	f = bI
	goto H
u:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ax != 0 {
		goto n
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
	aB = 694
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	r = Fn3987(m, bS, b+60, -2147483647)
	a = m.M
	if r == aA {
		c = aB
		goto a
	}
	aC = 0
	Fn4028(m, r, aC, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		c = aB
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	aF = 694
	if aE == 0 {
		A = aF
		B = r
		goto h
	}
	c = aF
	goto a
I:
	if x <= 1073741823 {
		goto W
	}
	c = 693
	goto a
J:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
X:
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Y:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	q = Q
	ao = b + 56
	n = R
	ap = 2
	goto K
L:
	bL = m.G31
	if e == bL {
		goto x
	}
	bM = m.G30
	if e == bM {
		goto x
	}
	bN = m.G5
	if e != bN {
		goto Z
	}
x:
	bO = m.G31
	ax = base.B2i32(e == bO)
	goto u
Z:
	au = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= au {
		ax = au
		goto u
	}
	y = 693
	z = e
	goto s
W:
	av = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 693
	if av != 0 {
		c = aw
		goto a
	}
	A = aw
	B = d
	goto h
U:
	if aG == 0 {
		goto aa
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	aI = 696
	bX = m.G25
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	s = Fn3987(m, bY, b+60, -2147483647)
	a = m.M
	if s == aH {
		c = aI
		goto a
	}
	aJ = 0
	Fn4028(m, s, aJ, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		c = aI
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	aM = 696
	if aL == 0 {
		A = aM
		B = s
		goto h
	}
	c = aM
	goto a
aa:
	bZ = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[91])))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aO == 0 {
		goto ab
	}
	b1 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, h, aN)
	a = m.M
	o = b1
ac:
	if o != 0 {
		goto ad
	}
	c = 698
	goto a
ab:
	b2 = m.Env.PyObject_GetAttr(m, h, aN)
	a = m.M
	o = b2
	goto ac
ad:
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
	b3 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o != b3 {
		goto ae
	}
	b4 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[92])))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if aT == 0 {
		goto af
	}
	b5 = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, h, aS, j)
	a = m.M
	aU = b5
ag:
	if 0 <= aU {
		goto ah
	}
	c = 699
	goto a
ae:
	b7 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[93])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if aZ == 0 {
		goto ai
	}
	b8 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, h, aY)
	a = m.M
	g = b8
aj:
	if g != 0 {
		goto ak
	}
	c = 702
	goto a
af:
	b6 = m.Env.PyObject_SetAttr(m, h, aS, j)
	a = m.M
	aU = b6
	goto ag
ah:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		i = aV
		goto g
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	i = aX
	goto g
ai:
	b9 = m.Env.PyObject_GetAttr(m, h, aY)
	a = m.M
	g = b9
	goto aj
ak:
	ca = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[94])))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if a1 == 0 {
		goto al
	}
	cc = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, g, a0, j)
	a = m.M
	a2 = cc
am:
	if 0 <= a2 {
		goto an
	}
	y = 702
	z = g
	goto s
al:
	cd = m.Env.PyObject_SetAttr(m, g, a0, j)
	a = m.M
	a2 = cd
	goto am
an:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		i = a5
		goto g
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	i = a7
	goto g
}
func Fn4684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aG, b, c, k, l, F, n, G, o, H, p, I, q, J, r int32
	var K, s, L, t, N, u, O, aH, aI, aJ, aK, P, aL, aM, aN, aO int32
	var Q, aP, aQ, aR, aS, R, aT, aU, aV, aW, S, aX, aY, aZ, a0, T int32
	var a1, a2, a3, a4, U, a5, a6, a7, a8, V, a9, ba, bb, bc, W, bd int32
	var be, bf, bg, X, bh, bi, bj, bk, Y, bl, bm, bn, f, bo, bp, bq int32
	var v, Z, w, aa, x, ab, y, ac, z, ad, A, ae, B, af, g, ag int32
	var ah, C, ai, br, aj, bs, ak, bt, bu, bv, bw, al, bx, by, bz, bA int32
	var am, bB, bC, bD, bE, an, bF, bG, bH, bI, ao, bJ, bK, bL, bM, ap int32
	var bN, bO, bP, bQ, aq, bR, bS, bT, bU, ar, bV, bW, bX, bY, as, bZ int32
	var b0, b1, b2, at, b3, b4, b5, au, b6, D, h, av, aw, b7, ax, d int32
	var b8, ay, az, aA, b9, ca, cb, E, i, aB, aC, aD, aE, aF int32
	var e, cc, cd, ce, cf, cg, ch int64
	_, _, _ = bq, b8, cb
	j = 0
	aG = m.G0
	b = aG - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	c = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == j {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 103078
	b8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ay = d + 6331
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 1 {
		goto A
	}
	az = 9
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	if l2 < 1 {
		goto C
	}
	aA = d + 30434
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, d+123345, b)
	a = m.M
b:
	E = 0
E:
	i = *(*int32)(unsafe.Add(a, uint32(b+112+E)))
	if i == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	aD = E + 4
	if aD != 44 {
		E = aD
		goto E
	}
	aE = m.G1
	Fn4407(m, aE+102575, 146, aE+2647)
	a = m.M
	aF = 0
F:
	m.G0 = b + 160
	return aF
a:
	b5 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < au {
		goto G
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = au + 1
G:
	D = 0
H:
	h = *(*int32)(unsafe.Add(a, uint32(b+112+D)))
	if h == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	b7 = m.G5
	ax = D + 4
	if ax != 44 {
		D = ax
		goto H
	}
	aF = b7
	goto F
e:
	switch l2 + -1 {
	case 0:
		ah = j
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
		goto u
	case 7:
		goto v
	case 8:
		goto I
	default:
		goto x
	}
f:
	aH = m.G1
	aI = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, k, aH+103078)
	a = m.M
	if aI < 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aJ != 0 {
		goto J
	}
	aK = m.G61
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto K
	}
	aL = m.G61
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
K:
	aM = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
J:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN != 0 {
		goto L
	}
	aO = m.G61
	Q = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Q {
		goto M
	}
	aP = m.G61
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q + 1
M:
	aQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
L:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aR != 0 {
		goto N
	}
	aS = m.G61
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < R {
		goto O
	}
	aT = m.G61
	*(*int32)(unsafe.Add(a, uint32(aT))) = R + 1
O:
	aU = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
N:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aV != 0 {
		goto P
	}
	aW = m.G61
	S = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < S {
		goto Q
	}
	aX = m.G61
	*(*int32)(unsafe.Add(a, uint32(aX))) = S + 1
Q:
	aY = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aZ != 0 {
		goto R
	}
	a0 = m.G61
	T = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < T {
		goto S
	}
	a1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(a1))) = T + 1
S:
	a2 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a3 != 0 {
		goto T
	}
	a4 = m.G61
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < U {
		goto U
	}
	a5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(a5))) = U + 1
U:
	a6 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a7 != 0 {
		goto V
	}
	a8 = m.G61
	V = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < V {
		goto W
	}
	a9 = m.G61
	*(*int32)(unsafe.Add(a, uint32(a9))) = V + 1
W:
	ba = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ba
V:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bb != 0 {
		goto X
	}
	bc = m.G61
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < W {
		goto Y
	}
	bd = m.G61
	*(*int32)(unsafe.Add(a, uint32(bd))) = W + 1
Y:
	be = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
X:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bf != 0 {
		goto Z
	}
	bg = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < X {
		goto aa
	}
	bh = m.G61
	*(*int32)(unsafe.Add(a, uint32(bh))) = X + 1
aa:
	bi = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bj != 0 {
		goto ab
	}
	bk = m.G61
	Y = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Y {
		goto ac
	}
	bl = m.G61
	*(*int32)(unsafe.Add(a, uint32(bl))) = Y + 1
ac:
	bm = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
ab:
	if l2 != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 123923
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, f+123345, b+32)
	a = m.M
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	goto f
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	goto g
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	goto h
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	goto i
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	goto l
n:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	goto m
w:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = F + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	goto n
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		aj = ah
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ai + 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aj = br
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	if aj != 0 {
		goto an
	}
	bs = m.G61
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto ao
	}
	bt = m.G61
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
ao:
	bu = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
an:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bv != 0 {
		goto ap
	}
	bw = m.G61
	al = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < al {
		goto aq
	}
	bx = m.G61
	*(*int32)(unsafe.Add(a, uint32(bx))) = al + 1
aq:
	by = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bz != 0 {
		goto ar
	}
	bA = m.G61
	am = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < am {
		goto as
	}
	bB = m.G61
	*(*int32)(unsafe.Add(a, uint32(bB))) = am + 1
as:
	bC = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bC
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bD != 0 {
		goto at
	}
	bE = m.G61
	an = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < an {
		goto au
	}
	bF = m.G61
	*(*int32)(unsafe.Add(a, uint32(bF))) = an + 1
au:
	bG = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bG
at:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bH != 0 {
		goto av
	}
	bI = m.G61
	ao = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ao {
		goto aw
	}
	bJ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ao + 1
aw:
	bK = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
av:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bL != 0 {
		goto ax
	}
	bM = m.G61
	ap = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ap {
		goto ay
	}
	bN = m.G61
	*(*int32)(unsafe.Add(a, uint32(bN))) = ap + 1
ay:
	bO = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bP != 0 {
		goto az
	}
	bQ = m.G61
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aq {
		goto aA
	}
	bR = m.G61
	*(*int32)(unsafe.Add(a, uint32(bR))) = aq + 1
aA:
	bS = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
az:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bT != 0 {
		goto aB
	}
	bU = m.G61
	ar = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ar {
		goto aC
	}
	bV = m.G61
	*(*int32)(unsafe.Add(a, uint32(bV))) = ar + 1
aC:
	bW = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bW
aB:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bX != 0 {
		goto aD
	}
	bY = m.G61
	as = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < as {
		goto aE
	}
	bZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bZ))) = as + 1
aE:
	b0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b1 != 0 {
		goto a
	}
	b2 = m.G61
	at = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < at {
		goto aF
	}
	b3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b3))) = at + 1
aF:
	b4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b4
	goto a
p:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	ah = g
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	goto q
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	goto r
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	goto s
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	goto t
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	goto u
I:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	goto v
y:
	ay = d + 7301
	goto z
A:
	az = 1
	goto B
C:
	aA = d + 123923
	goto D
}
func Fn4739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, i, bx, F, G, V, H, W, I, X, J, Y, by, bz, Z int32
	var bA, aa, bB, ab, K, ac, bC, ad, bD, ae, L, af, bE, ag, bF, ah int32
	var N, ai, bG, aj, bH, ak, O, al, bI, am, bJ, an, P, bK, j, bL int32
	var bM, bN, k, ao, ap, d, l, aq, ar, n, as, at, au, o, av, Q int32
	var R, S, T, aw, bO, ax, bP, ay, az, bQ, aA, bR, aB, aC, bS, aD int32
	var bT, aE, aF, bU, aG, bV, bW, bX, aH, bY, aI, bZ, p, q, r, s int32
	var t, b0, aJ, c, b1, aK, b2, e, b3, aL, aM, aN, b4, b5, b6, u int32
	var aO, aP, v, aQ, aR, w, aS, aT, x, aU, aV, y, aW, aX, aY, b7 int32
	var aZ, a0, b8, a1, b9, a2, ca, cb, a3, cc, a4, cd, a5, ce, cf, a6 int32
	var cg, a7, ch, a8, ci, cj, a9, ck, ba, cl, bb, cm, cn, bc, co, bd int32
	var cp, be, cq, cr, cs, ct, bf, bg, bh, bi, f, bj, g, z, bk, bl int32
	var A, bm, bn, B, bo, bp, C, bq, br, D, bs, bt, E, bu, bv, h int32
	var U, cu, cv, cw int64
	_, _, _ = bN, b3, b6
	bw = m.G0
	b = bw - 128
	m.G0 = b
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	i = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	cu = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 103078
	b3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aL = e + 6331
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 1 {
		goto D
	}
	aM = 4
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if l2 < 1 {
		goto F
	}
	aN = e + 30434
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, e+123345, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aY = m.G1
	Fn4407(m, aY+98939, 475, aY+2647)
	a = m.M
	h = 0
c:
	m.G0 = b + 128
	return h
u:
	a0 = 0
	if a0 <= aZ {
		goto H
	}
	f = 484
a:
	bj = m.G1
	Fn4407(m, bj+98939, f, bj+2647)
	a = m.M
	g = a0
v:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		h = g
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		h = g
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		h = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	h = g
	goto c
I:
	b7 = m.Env.PyObject_SetAttr(m, c, aJ, p)
	a = m.M
	aZ = b7
	goto u
o:
	b0 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[105])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if aK == 0 {
		goto I
	}
	b2 = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, p)
	a = m.M
	aZ = b2
	goto u
p:
	d = 0
	switch l2 + -1 {
	case 0:
		Q = d
		R = d
		S = d
		goto w
	case 1:
		at = d
		au = d
		goto x
	case 2:
		ar = d
		goto y
	case 3:
		goto J
	default:
		goto A
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
q:
	by = m.G1
	bz = Fn4667(m, l3, l1+l2<<2, b+64, b+96, l2, F, by+103078)
	a = m.M
	if bz < 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	bA = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aa {
		goto L
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aa + 1
L:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	K = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		L = ac
		goto M
	}
	bC = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ad {
		goto N
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		N = af
		goto O
	}
	bE = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ag {
		goto P
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ag + 1
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai != 0 {
		O = ai
		goto Q
	}
	bG = m.G30
	aj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aj {
		goto R
	}
	bH = m.G30
	*(*int32)(unsafe.Add(a, uint32(bH))) = aj + 1
R:
	ak = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	O = ak
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if al != 0 {
		P = al
		goto S
	}
	bI = m.G31
	am = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < am {
		goto T
	}
	bJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(bJ))) = am + 1
T:
	an = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	P = an
S:
	if l2 != 0 {
		p = K
		q = L
		r = N
		s = O
		t = P
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bK != 0 {
		p = K
		q = L
		r = N
		s = O
		t = P
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, j+123345, b+32)
	a = m.M
	goto d
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto q
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto r
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto s
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto t
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	if Q != 0 {
		az = Q
		goto Z
	}
	bO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ax {
		goto aa
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ax + 1
aa:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	az = ay
Z:
	if R != 0 {
		aC = R
		goto ab
	}
	bQ = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aA {
		goto ac
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aA + 1
ac:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = aB
ab:
	if S != 0 {
		aF = S
		goto ad
	}
	bS = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aD {
		goto ae
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aD + 1
ae:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	aF = aE
ad:
	bU = m.G30
	aG = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aG {
		goto af
	}
	bV = m.G30
	*(*int32)(unsafe.Add(a, uint32(bV))) = aG + 1
af:
	bW = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = m.G31
	aH = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aH {
		goto ag
	}
	bY = m.G31
	*(*int32)(unsafe.Add(a, uint32(bY))) = aH + 1
ag:
	aI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	bZ = m.G30
	p = az
	q = aC
	r = aF
	s = bZ
	t = aI
	goto o
x:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	Q = o
	R = at
	S = au
	goto w
y:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	at = n
	au = ar
	goto x
J:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	ar = l
	goto y
B:
	aL = e + 7301
	goto C
D:
	aM = 1
	goto E
F:
	aN = e + 123923
	goto G
H:
	b8 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[106])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if a2 == 0 {
		goto ak
	}
	ca = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, q)
	a = m.M
	a3 = ca
al:
	if 0 <= a3 {
		goto am
	}
	f = 485
	goto a
ak:
	cb = m.Env.PyObject_SetAttr(m, c, a1, q)
	a = m.M
	a3 = cb
	goto al
am:
	cc = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[107])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if a5 == 0 {
		goto an
	}
	ce = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, r)
	a = m.M
	a6 = ce
ao:
	if 0 <= a6 {
		goto ap
	}
	f = 486
	goto a
an:
	cf = m.Env.PyObject_SetAttr(m, c, a4, r)
	a = m.M
	a6 = cf
	goto ao
ap:
	cg = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[108])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a8 == 0 {
		goto aq
	}
	ci = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, s)
	a = m.M
	a9 = ci
ar:
	if 0 <= a9 {
		goto as
	}
	f = 487
	goto a
aq:
	cj = m.Env.PyObject_SetAttr(m, c, a7, s)
	a = m.M
	a9 = cj
	goto ar
as:
	ck = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[109])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if bb == 0 {
		goto at
	}
	cm = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, t)
	a = m.M
	bc = cm
au:
	if 0 <= bc {
		goto av
	}
	f = 488
	goto a
at:
	cn = m.Env.PyObject_SetAttr(m, c, ba, t)
	a = m.M
	bc = cn
	goto au
av:
	co = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[110])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if be == 0 {
		goto aw
	}
	cq = m.G5
	cr = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, cq)
	a = m.M
	bf = cr
ax:
	if 0 <= bf {
		goto ay
	}
	f = 490
	goto a
aw:
	cs = m.G5
	ct = m.Env.PyObject_SetAttr(m, c, bd, cs)
	a = m.M
	bf = ct
	goto ax
ay:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		g = bg
		goto v
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	g = bi
	goto v
}
func Fn5296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bs, b, r, U, V, aj, W, ak, X, al, bt, am, bu, an, bv int32
	var s, ao, j, ap, bw, t, aq, k, ar, bx, u, as, l, at, by, v int32
	var au, n, bz, Y, bA, Z, bB, aa, av, ab, aw, ac, ax, bC, w, ay int32
	var bD, x, az, bE, y, aA, bF, z, aB, A, bG, bH, bI, f, g, h int32
	var i, aC, B, ad, ae, af, aD, bJ, aE, aF, d, bK, bL, aG, aH, aI int32
	var aJ, c, aK, aL, aM, aN, aO, aP, aQ, bM, o, bN, bO, bP, bQ, bR int32
	var C, aR, aS, p, aT, aU, aV, aW, aX, aY, e, D, aZ, a0, E, a1 int32
	var a2, F, a3, a4, G, a5, a6, H, a7, a8, I, a9, ba, J, bb, bc int32
	var ag, K, bS, bT, bU, L, bd, be, N, bf, bg, O, bh, bi, P, bj int32
	var bk, Q, bl, bm, R, bn, bo, S, bp, bq, br, q int32
	var ah, bV, bW, bX, bY, T int64
	_, _, _ = bI, bK, bU
	ai = 0
	bs = m.G0
	b = bs - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	r = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == ai {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 47716
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30434
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, A+123345, b)
	a = m.M
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	br = m.G1
	Fn5024(m, br+47682, 332, br+2224)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 47716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30434
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, K+123345, b+32)
	a = m.M
	goto e
a:
	aC = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[116])))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[117])))
	if aD < 1 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bJ != 36 {
		goto x
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[117]))) = aF
	d = *(*int32)(unsafe.Add(a, uint32(aE+936884+aF<<2)+2260))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(d))) = T
	bK = m.Env.PyObject_Init(m, d, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
I:
	bM = m.G2
	o = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	C = Fn5250(m, bN, bM+3175, bO, c, bP, bQ, bR)
	a = m.M
	if C == 0 {
		p = c
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		e = C
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS == 0 {
		aX = C
		aY = c
		goto y
	}
	e = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if J == 0 {
		q = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		q = e
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = e
	goto c
t:
	if l2 != 3 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	bC = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[115])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	bD = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[115])))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	bE = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[115])))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	bF = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[115])))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	f = w
	g = x
	h = y
	i = z
	goto a
u:
	bt = m.G1
	am = 0
	bu = Fn5240(m, l3, l1+l2<<2, b+64, b+96, l2, U, bt+47716, am)
	a = m.M
	if bu < am {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		j = an
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[115])))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	j = s
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap != 0 {
		k = ap
		goto S
	}
	bw = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[115])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	k = t
S:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar != 0 {
		l = ar
		goto U
	}
	bx = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[115])))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	l = u
U:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at != 0 {
		n = at
		goto W
	}
	by = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[115])))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	n = v
W:
	if 2 < uint32(l2) {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bz != 0 {
		goto Y
	}
	ag = l2
	goto l
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto v
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto w
Y:
	Y = l2 + 1
	if Y == 3 {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bA == 0 {
		ag = Y
		goto l
	}
	Z = l2 + 2
	if Z == 3 {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bB == 0 {
		ag = Z
		goto l
	}
	f = j
	g = k
	h = l
	i = n
	goto a
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = aX
	goto d
m:
	aT = m.G1
	Fn5024(m, aT+47682, 332, aT+2224)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		e = 0
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	aW = 0
	if aV != 0 {
		e = aW
		goto d
	}
	aX = aW
	aY = p
	goto y
x:
	bL = *(*int32)(unsafe.Add(a, uint32(B)+152))
	aG = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto B
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		p = aH
		goto m
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	p = aJ
	goto m
}
func Fn6206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bt, b, W, X, f, Y, H, I, Z, J, aa, ab, ac, bu, ad int32
	var bv, ae, bw, af, bx, ag, v, ah, K, L, ai, by, aj, ak, N, i int32
	var j, bz, bA, bB, bC, al, O, am, P, an, bD, ao, bE, ap, w, aq int32
	var ar, c, bF, Q, bG, o, as, x, bH, bI, bJ, at, bK, bL, bM, au int32
	var d, bN, bO, R, S, av, aw, ax, ay, p, az, k, aA, aB, q, aC int32
	var aD, aE, aF, aG, aH, bP, T, bQ, r, aI, aJ, bR, bS, bT, aK, e int32
	var bU, bV, U, V, aL, aM, aN, aO, s, l, aP, aQ, aR, g, aS, aT int32
	var aU, aV, bW, h, aW, bX, bY, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, y, a9, ba, bb, n, z, bc, bd, A, be, bf, B, bg int32
	var bh, bi, bj, t, C, bZ, b0, b1, D, bk, bl, E, bm, bn, F, bo int32
	var bp, bq, br, bs, u int32
	var b2, b3 int64
	_, _ = bJ, b1
	G = 0
	bt = m.G0
	b = bt - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = 2
	if W < l2 {
		goto B
	}
	X = W
C:
	f = m.Env.PyTuple_FromArray(m, l1+8, X+-2)
	a = m.M
	if f == 0 {
		u = G
		goto b
	}
	Y = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto r
	}
	if H == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
D:
	ab = 2
	if l2 < ab {
		goto H
	}
	ac = ab
I:
	bu = m.G1
	ad = 0
	bv = Fn6186(m, l3, l1+l2<<2, b+64, 0, b+80, ac, H, bu+49061, ad)
	a = m.M
	if bv < ad {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae != 0 {
		v = ae
		goto J
	}
	bw = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < af {
		goto K
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = af + 1
K:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	v = ag
J:
	if 1 < l2 {
		w = v
		goto c
	}
	ah = (2 - l2) & 3
	if ah == 0 {
		N = l2
		goto L
	}
	K = b + 80 + l2<<2
	L = l2
	ai = ah
M:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if by == 0 {
		t = L
		goto d
	}
	aj = L + 1
	ak = ai + -1
	if ak != 0 {
		K = K + 4
		L = aj
		ai = ak
		goto M
	}
	N = aj
L:
	if uint32(l2+1) < 3 {
		w = v
		goto c
	}
	i = b + 80 + N<<2
	j = N
N:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if bz == 0 {
		t = j
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bA != 0 {
		goto O
	}
	t = j + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 49061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, C+123345, b+32)
	a = m.M
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bs = m.G1
	Fn6074(m, bs+49034, 137, bs+1687)
	a = m.M
	u = G
b:
	m.G0 = b + 96
	return u
B:
	X = l2
	goto C
P:
	t = j + 2
	goto d
Q:
	t = j + 3
	goto d
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= bi {
		u = n
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		u = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = n
	goto b
m:
	bb = m.G1
	Fn6074(m, bb+49034, 157, bb+1687)
	a = m.M
	n = 0
	goto f
n:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = m.G43
	if bN == bO {
		goto R
	}
	p = d
	az = b + 68
	k = 0
	aA = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aB = 0
	q = Fn6067(m, p, az, aA, aB)
	a = m.M
	if k == aB {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
T:
	aH = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[125])))
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[126])))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bP, T, bQ)
	a = m.M
	if r == 0 {
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		e = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aI + 1
	e = r
u:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G43
	if bU == bV {
		goto V
	}
	s = e
	l = 0
	aP = b + 68
	aQ = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aR = 0
	g = Fn6067(m, s, aP, aQ, aR)
	a = m.M
	if l == aR {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bW = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[127])))
	if h == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aW + 1
Y:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[128])))
	aX = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), h)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aX == 0 {
		goto g
	}
	y = aX
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		n = y
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		n = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = y
	goto f
aa:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto ab
	}
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, at, bL)
	a = m.M
	if bM == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	au = Fn6077(m, Q)
	a = m.M
	if au == 0 {
		goto m
	}
	d = au
	goto n
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 49061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30434
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, x+123345, b)
	a = m.M
	goto e
c:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[125])))
	Q = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[129])))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bF, Q, bG)
	a = m.M
	if o == 0 {
		goto aa
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		d = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	d = o
	goto n
q:
	if l2 < 2 {
		goto ac
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	bD = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ao {
		goto af
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ao + 1
af:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	w = ap
	goto c
H:
	ac = l2
	goto I
O:
	bB = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bB == 0 {
		goto P
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bC == 0 {
		goto Q
	}
	al = j + 4
	if al != 2 {
		i = i + 16
		j = al
		goto N
	}
	w = v
	goto c
R:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = av + 1
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	p = R
	az = b + 64
	k = S
	aA = 3
	goto S
g:
	a8 = m.G1
	Fn6074(m, a8+49034, 158, a8+1687)
	a = m.M
	y = 0
	goto Z
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
U:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ai
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aJ, bS)
	a = m.M
	if bT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aK = Fn6077(m, T)
	a = m.M
	if aK == 0 {
		goto a
	}
	e = aK
	goto u
V:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aL + 1
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	s = U
	l = V
	aP = b + 64
	aQ = 3
	goto W
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn8285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, af, bl, C, ag, Q, ah, R, ai, bm, bn, S, aj, T, ak int32
	var D, bo, bp, bq, br, bs, al, U, V, am, bt, an, ao, W, p, q int32
	var bu, bv, bw, bx, ap, r, X, d, j, by, Y, k, bz, aq, Z, ar int32
	var aa, as, bA, v, e, f, bB, bC, at, au, av, g, bD, aw, bE, bF int32
	var ax, bG, bH, bI, bJ, ay, az, s, aA, aB, w, aC, bK, aD, bL, bM int32
	var aE, aF, bN, bO, bP, aG, c, aH, t, E, aI, aJ, bQ, bR, bS, bT int32
	var bU, bV, u, ab, aK, aL, l, x, F, aM, aN, aO, bW, aP, bX, bY int32
	var aQ, aR, ac, aS, aT, ad, aU, aV, G, ae, aW, aX, n, o, H, aY int32
	var aZ, I, a0, a1, a2, a3, a4, a5, y, z, J, a6, a7, a8, h, i int32
	var a9, ba, K, bb, bc, L, bd, be, A, N, bZ, b0, b1, O, bf, bg int32
	var P, bh, bi, bj, B int32
	var b2 int64
	_, _ = bq, b1
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	b2 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	if l3 == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto q
	}
	ag = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 55133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30434
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, D+123345, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bj = m.G1
	Fn8197(m, bj+55112, 28, bj+2113)
	a = m.M
	B = 0
d:
	m.G0 = b + 112
	return B
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 55133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 30434
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, N+123345, b+32)
	a = m.M
	goto b
D:
	A = p + 2
	goto a
E:
	A = p + 3
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(j)+92))
	Y = by
F:
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	if k == 0 {
		goto G
	}
	bz = m.G5
	if k != bz {
		goto H
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aq != 0 {
		Y = aq
		goto F
	}
	Z = 0
	v = Z
	e = Z
	f = Z
I:
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bC = m.G21
	if bB != bC {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		g = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	g = r
s:
	bD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+64))
	if aw == 0 {
		goto K
	}
	bE = m.G1
	bF = m.Env.Py_EnterRecursiveCall(m, bE+19374)
	a = m.M
	if bF != 0 {
		goto j
	}
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, X, g, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		s = ax
		goto t
	}
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG != 0 {
		goto j
	}
	bH = m.G1
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+55649)
	a = m.M
j:
	aE = g
L:
	Fn8179(m, aE)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	bN = m.G70
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn8288(m, j, bO)
	a = m.M
	if bP != 0 {
		goto M
	}
	Fn8287(m, j, e, v, f)
	a = m.M
	l = 32
k:
	x = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == x {
		y = x
		z = l
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		y = x
		z = l
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		y = x
		z = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = x
	z = l
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	a8 = m.G1
	Fn8197(m, a8+55112, z, a8+2113)
	a = m.M
	h = y
	i = 0
g:
	if h == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		B = i
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		B = i
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		B = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = i
	goto d
u:
	al = (2 - l2) & 3
	if al == 0 {
		W = l2
		goto N
	}
	U = l2
	V = b + 72 + l2<<2
	am = al
O:
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if bt == 0 {
		A = U
		goto a
	}
	an = U + 1
	ao = am + -1
	if ao != 0 {
		U = an
		V = V + 4
		am = ao
		goto O
	}
	W = an
N:
	if uint32(l2+1) < 3 {
		goto e
	}
	p = W
	q = b + 72 + W<<2
P:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if bu == 0 {
		A = p
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bv != 0 {
		goto Q
	}
	A = p + 1
	goto a
A:
	br = m.G1
	bs = Fn8286(m, l3, ag, b+56, b+72, l2, C, br+55133)
	a = m.M
	if bs < 0 {
		goto b
	}
	goto u
q:
	if l2 != 2 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto e
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	bm = m.G1
	bn = Fn8286(m, l3, ag, b+56, b+72, l2, C, bm+55133)
	a = m.M
	if bn < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto r
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bw == 0 {
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bx == 0 {
		goto E
	}
	ap = p + 4
	if ap != 2 {
		p = ap
		q = q + 16
		goto P
	}
	goto e
H:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
V:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
W:
	bA = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	v = k
	e = aa
	f = bA
	goto I
h:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = v
	if I == aY {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		h = n
		i = o
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		h = n
		i = o
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		h = n
		i = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = n
	i = o
	goto g
J:
	au = 0
	av = m.Env.PySequence_Tuple(m, r)
	a = m.M
	if av == au {
		aE = au
		goto L
	}
	g = av
	goto s
t:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w != 0 {
		goto X
	}
	Fn8287(m, j, e, v, f)
	a = m.M
	y = s
	z = 36
	goto f
K:
	ay = 0
	az = m.Env.PyObject_Call(m, X, g, ay)
	a = m.M
	if az == ay {
		goto j
	}
	s = az
	goto t
X:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aC + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	bK = m.G30
	aD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aD {
		goto Z
	}
	bL = m.G30
	*(*int32)(unsafe.Add(a, uint32(bL))) = aD + 1
Z:
	bM = m.G30
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bM
	n = s
	o = w
	H = b + 108
	goto h
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	bW = m.G31
	aP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aP {
		goto ac
	}
	bX = m.G31
	*(*int32)(unsafe.Add(a, uint32(bX))) = aP + 1
ac:
	bY = m.G31
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bY
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	ae = b + 80
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		n = G
		o = t
		H = ae
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		n = G
		o = t
		H = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = G
	o = t
	H = ae
	goto h
M:
	aG = m.G1
	Fn8197(m, aG+55112, 32, aG+2113)
	a = m.M
	Fn8289(m, j, b+108, b+56, b+104)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
ad:
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if t != 0 {
		goto aa
	}
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Fn8290(m, E, b+88, b+84, b+80)
	a = m.M
	Fn8289(m, E, b+100, b+96, b+92)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8287(m, E, bQ, bR, bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8225(m, E, bT, bU, bV)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	Fn8287(m, j, e, v, f)
	a = m.M
	ab = 34
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		l = ab
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		l = ab
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = ab
	goto k
}
func Fn9363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, R, bn, S, H, I, T, J, U, K, bo, bp, V, u, W int32
	var L, bq, v, br, bs, bt, w, X, Y, x, Z, N, O, aa, y, ab int32
	var d, c, ac, ad, bu, bv, e, ae, af, p, bw, ag, ah, ai, bx, by int32
	var bz, z, aj, ak, al, bA, bB, bC, bD, am, an, ao, ap, aq, bE, ar int32
	var A, bF, bG, bH, as, q, bI, bJ, k, at, au, bK, bL, P, Q, av int32
	var aw, ax, ay, l, f, az, aA, bM, bN, bO, o, aB, B, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, bP, bQ, g, aO, aP, bR, bS int32
	var bT, bU, aQ, s, aR, aS, n, h, i, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, bV, bW, C, a6, a7, a8, a9, ba, bb, bc int32
	var D, E, bd, be, bf, bg, j, bh, r, F, bi, bj, G, bk, bl, t int32
	var bX int64
	_, _, _ = bt, bw, bz
	bm = m.G0
	b = bm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	bX = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto g
	}
	if H == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 112280
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	ag = p + 6331
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto L
	}
	ah = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto N
	}
	ai = p + 30434
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, p+123345, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	al = m.G1
	Fn8947(m, al+112066, 761, al+967)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		t = r
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		t = r
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = r
	goto e
a:
	bh = m.G1
	Fn8947(m, bh+112066, j, bh+967)
	a = m.M
	r = 0
	goto i
P:
	bA = m.G31
	if e == bA {
		goto p
	}
	bB = m.G30
	if e == bB {
		goto p
	}
	bC = m.G5
	if e != bC {
		goto Q
	}
p:
	bD = m.G31
	an = base.B2i32(e == bD)
R:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if an != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
S:
	bE = m.G1
	ar = 0
	A = m.Env.PyObject_Repr(m, c)
	a = m.M
	if A != 0 {
		goto T
	}
	n = d
	h = 0
	i = ar
b:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if i == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aX = 763
	if h == 0 {
		j = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		j = aX
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	a0 = 763
	if aZ != 0 {
		j = a0
		goto a
	}
	bf = h
	bg = a0
U:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	j = bg
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
V:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if e != 0 {
		goto P
	}
	j = 762
	goto a
m:
	switch l2 + -1 {
	case 0:
		N = 0
		goto t
	case 1:
		goto W
	default:
		goto I
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
n:
	K = 0
	bo = m.G1
	bp = Fn9245(m, l3, l1+l2<<2, b+64, K, b+56, l2, H, bo+112280, K)
	a = m.M
	if bp < K {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		L = V
		goto X
	}
	u = *(*int32)(unsafe.Add(a, uint32(S)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	L = u
X:
	if l2 != 0 {
		d = L
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bq != 0 {
		d = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 112280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+123345, b+32)
	a = m.M
	goto g
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	goto n
H:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < T {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto o
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	if N != 0 {
		d = N
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	d = y
	goto f
W:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	N = x
	goto t
J:
	ag = p + 7301
	goto K
L:
	ah = 1
	goto M
N:
	ai = p + 123923
	goto O
u:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		j = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		j = E
		goto a
	}
	bf = D
	bg = E
	goto U
Q:
	am = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= am {
		an = am
		goto R
	}
	D = e
	E = 762
	goto u
c:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		r = ba
		goto i
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	r = bc
	goto i
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if a1 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
ae:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if C != 0 {
		goto af
	}
	j = 765
	goto a
T:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[135])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bH = m.G17
	if bG == bH {
		q = A
		goto y
	}
	as = Fn9299(m, A, bF)
	a = m.M
	if as != 0 {
		q = as
		goto y
	}
	n = d
	h = 0
	i = ar
	goto b
y:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[136])))
	k = m.Env.PyUnicode_Concat(m, bJ, q)
	a = m.M
	if k == 0 {
		n = d
		h = 0
		i = q
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G43
	if bK == bL {
		goto ag
	}
	l = d
	f = 0
	az = b + 64 | 4
	aA = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bM = m.G71
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[137])))
	if o == 0 {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
aj:
	B = m.Env.PyObject_Vectorcall(m, l, az, aA, o)
	a = m.M
	if f == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if B != 0 {
		goto ak
	}
	j = 763
	goto a
ag:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
al:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
am:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	l = P
	f = Q
	az = b + 64
	aA = 3
	goto ah
ai:
	s = 0
	if f == s {
		n = l
		h = k
		i = s
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		n = l
		h = k
		i = s
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		n = l
		h = k
		i = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = l
	h = k
	i = s
	goto b
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto E
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
an:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if g == 0 {
		j = 764
		goto a
	}
	bR = m.G31
	if g == bR {
		goto G
	}
	bS = m.G30
	if g == bS {
		goto G
	}
	bT = m.G5
	if g != bT {
		goto ao
	}
G:
	bU = m.G31
	a1 = base.B2i32(g == bU)
	goto v
ao:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aQ {
		a1 = aQ
		goto v
	}
	D = g
	E = 764
	goto u
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
}
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bs, b, s, U, V, ak, W, al, X, am, Y, bt, bu, an, bv int32
	var t, ao, j, ap, bw, u, aq, k, ar, bx, v, as, l, at, by, w int32
	var au, n, bz, Z, bA, aa, bB, ab, av, ac, aw, ad, ax, bC, x, ay int32
	var bD, y, az, bE, z, aA, bF, A, aB, B, bG, bH, bI, f, g, h int32
	var i, aC, C, ae, af, ag, aD, bJ, aE, aF, d, bK, bL, aG, aH, aI int32
	var aJ, c, aK, aL, aM, aN, aO, aP, aQ, bM, o, bN, bO, bP, bQ, bR int32
	var D, aR, aS, p, aT, aU, aV, aW, aX, aY, e, E, aZ, a0, F, a1 int32
	var a2, G, a3, a4, H, a5, a6, I, a7, a8, J, a9, ba, K, bb, bc int32
	var ah, L, bS, bT, bU, N, bd, be, O, bf, bg, P, bh, bi, Q, bj int32
	var bk, R, bl, bm, S, bn, bo, T, bp, bq, br, q int32
	var ai, bV, bW, bX, bY, r int64
	_, _, _ = bI, bK, bU
	aj = 0
	bs = m.G0
	b = bs - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	s = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == aj {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 47716
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30434
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+123345, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if T == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	br = m.G1
	Fn8947(m, br+47636, 934, br+967)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 47716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30434
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, L+123345, b+32)
	a = m.M
	goto e
a:
	aC = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[145])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[146])))
	if aD < 1 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bJ != 40 {
		goto x
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[146]))) = aF
	d = *(*int32)(unsafe.Add(a, uint32(aE+963908+aF<<2)+uint32(_consts[152])))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	bK = m.Env.PyObject_Init(m, d, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
I:
	bM = m.G2
	o = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	D = Fn9271(m, bN, bM+5614, bO, c, bP, bQ, bR)
	a = m.M
	if D == 0 {
		p = c
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		e = D
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS == 0 {
		aX = D
		aY = c
		goto y
	}
	e = D
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		q = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		q = e
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	q = e
	goto c
t:
	if l2 != 3 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[144])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	bD = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[144])))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	bE = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[144])))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	bF = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[144])))
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	f = x
	g = y
	h = z
	i = A
	goto a
u:
	Y = 0
	bt = m.G1
	bu = Fn9245(m, l3, l1+l2<<2, b+64, Y, b+96, l2, U, bt+47716, Y)
	a = m.M
	if bu < Y {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		j = an
		goto Q
	}
	bv = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[144])))
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	j = t
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap != 0 {
		k = ap
		goto S
	}
	bw = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[144])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	k = u
S:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar != 0 {
		l = ar
		goto U
	}
	bx = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[144])))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	l = v
U:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at != 0 {
		n = at
		goto W
	}
	by = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[144])))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	n = w
W:
	if 2 < uint32(l2) {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bz != 0 {
		goto Y
	}
	ah = l2
	goto l
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto v
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto w
Y:
	Z = l2 + 1
	if Z == 3 {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bA == 0 {
		ah = Z
		goto l
	}
	aa = l2 + 2
	if aa == 3 {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+96+aa<<2)))
	if bB == 0 {
		ah = aa
		goto l
	}
	f = j
	g = k
	h = l
	i = n
	goto a
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = aX
	goto d
m:
	aT = m.G1
	Fn8947(m, aT+47636, 934, aT+967)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		e = 0
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	aW = 0
	if aV != 0 {
		e = aW
		goto d
	}
	aX = aW
	aY = p
	goto y
x:
	bL = *(*int32)(unsafe.Add(a, uint32(C)+152))
	aG = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto B
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		p = aH
		goto m
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	p = aJ
	goto m
}
func Fn11658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a7, c, a8, x, y, E, z, a9, ba, o, s, bb, bc, bd, t int32
	var F, b, be, G, bf, H, bg, u, bh, bi, bj, I, J, bk, e, bl int32
	var bm, bn, bo, K, L, N, O, P, bp, Q, R, bq, br, bs, bt, S int32
	var T, U, bu, V, W, bv, bw, f, X, bx, by, bz, bA, Y, Z, aa int32
	var ab, bB, ac, bC, ad, bD, bE, g, bF, bG, bH, bI, ae, af, ag, ah int32
	var ai, aj, bJ, ak, bK, al, bL, bM, h, bN, bO, bP, bQ, am, an, ao int32
	var ap, aq, ar, bR, bS, v, as, at, au, av, bT, aw, bU, ax, bV, bW int32
	var i, ay, bX, bY, bZ, b0, az, aA, aB, aC, b1, aD, b2, aE, b3, b4 int32
	var j, b5, b6, b7, b8, aF, aG, aH, aI, b9, aJ, ca, aK, cb, cc, cd int32
	var ce, aL, cf, aM, cg, aN, ch, ci, k, aO, aP, aQ, cj, ck, w, aR int32
	var A, aS, aT, aU, aV, aW, aX, aY, B, aZ, l, n, a0, a1, d, a2 int32
	var C, a3, p, q, a4, a5, a6, r int32
	var cl int64
	_, _ = bd, bj
	D = 0
	a7 = m.G0
	c = a7 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	a8 = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cl
	if l3 == D {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 56272
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 123923
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+123345, c)
	a = m.M
b:
	a6 = m.G1
	Fn11527(m, a6+56071, 309, a6+1262)
	a = m.M
	r = 0
e:
	m.G0 = c + 64
	return r
l:
	if e != 0 {
		goto D
	}
	d = 325
a:
	a2 = m.G1
	Fn11527(m, a2+56071, d, a2+1262)
	a = m.M
	C = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if a3 == C {
		r = C
		goto e
	}
	p = a3
	q = C
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		r = q
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		r = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = q
	goto e
E:
	bk = m.Env.PyObject_GetAttr(m, b, G)
	a = m.M
	e = bk
	goto l
F:
	if o == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	be = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[154])))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if H == 0 {
		goto E
	}
	bg = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	e = bg
	goto l
j:
	if l2 != 1 {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	b = t
	goto g
k:
	z = 0
	a9 = m.G1
	ba = Fn11628(m, l3, l1+l2<<2, c+56, z, c+52, l2, x, a9+56272, z)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ba < z {
		goto F
	}
	if l2 != 0 {
		b = o
		goto g
	}
	if o != 0 {
		b = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s + 56272
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s + 123923
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+123345, c+32)
	a = m.M
	goto b
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	goto k
D:
	bl = m.G31
	if e == bl {
		goto m
	}
	bm = m.G30
	if e == bm {
		goto m
	}
	bn = m.G5
	if e != bn {
		goto I
	}
m:
	bo = m.G31
	L = base.B2i32(e == bo)
J:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L != 0 {
		goto K
	}
	bp = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[157])))
	R = *(*int32)(unsafe.Add(a, uint32(P)+76))
	if R == 0 {
		goto L
	}
	bq = m.G31
	br = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, b, Q, bq)
	a = m.M
	S = br
M:
	if 0 <= S {
		goto N
	}
	d = 326
	goto a
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		d = n
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	goto a
I:
	K = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= K {
		L = K
		goto J
	}
	l = e
	n = 325
	goto c
h:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = B + 1
	p = b
	q = aZ
	goto f
K:
	bu = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[155])))
	W = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if W == 0 {
		goto O
	}
	bv = m.T0[W].(func(*base.Module, int32, int32) int32)(m, b, V)
	a = m.M
	f = bv
P:
	X = 328
	if f == 0 {
		d = X
		goto a
	}
	bx = m.G31
	if f == bx {
		goto o
	}
	by = m.G30
	if f == by {
		goto o
	}
	bz = m.G5
	if f != bz {
		goto Q
	}
o:
	bA = m.G31
	Z = base.B2i32(f == bA)
R:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if Z == 0 {
		goto q
	}
	bB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[158])))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ad == 0 {
		goto S
	}
	bD = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	g = bD
T:
	if g == 0 {
		d = X
		goto a
	}
	bF = m.G31
	if g == bF {
		goto r
	}
	bG = m.G30
	if g == bG {
		goto r
	}
	bH = m.G5
	if g != bH {
		goto U
	}
r:
	bI = m.G31
	af = base.B2i32(g == bI)
V:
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
	if af != 0 {
		goto q
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj < 1073741824 {
		B = aj
		goto h
	}
	p = b
	q = ai
	goto f
L:
	bs = m.G31
	bt = m.Env.PyObject_SetAttr(m, b, Q, bs)
	a = m.M
	S = bt
	goto M
N:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U < 1073741824 {
		B = U
		goto h
	}
	p = b
	q = T
	goto f
O:
	bw = m.Env.PyObject_GetAttr(m, b, V)
	a = m.M
	f = bw
	goto P
Q:
	Y = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto R
	}
	l = f
	n = 328
	goto c
q:
	bJ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[156])))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if al == 0 {
		goto W
	}
	bL = m.T0[al].(func(*base.Module, int32, int32) int32)(m, b, ak)
	a = m.M
	h = bL
X:
	if h != 0 {
		goto Y
	}
	d = 330
	goto a
S:
	bE = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	g = bE
	goto T
U:
	ae = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ae {
		af = ae
		goto V
	}
	l = g
	n = 328
	goto c
W:
	bM = m.Env.PyObject_GetAttr(m, b, ak)
	a = m.M
	h = bM
	goto X
Y:
	bN = m.G31
	if h == bN {
		goto t
	}
	bO = m.G30
	if h == bO {
		goto t
	}
	bP = m.G5
	if h != bP {
		goto Z
	}
t:
	bQ = m.G31
	an = base.B2i32(h == bQ)
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if an != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
ab:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ar
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	v = m.Env.PyObject_VectorcallMethod(m, bS, c+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	if v != 0 {
		goto ac
	}
	d = 331
	goto a
Z:
	am = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= am {
		an = am
		goto aa
	}
	l = h
	n = 330
	goto c
d:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741824 <= aY {
		p = b
		q = aX
		goto f
	}
	B = aY
	goto h
ac:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bT = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[160])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ax == 0 {
		goto ad
	}
	bV = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, b, aw)
	a = m.M
	i = bV
ae:
	ay = 332
	if i == 0 {
		d = ay
		goto a
	}
	bX = m.G31
	if i == bX {
		goto x
	}
	bY = m.G30
	if i == bY {
		goto x
	}
	bZ = m.G5
	if i != bZ {
		goto af
	}
x:
	b0 = m.G31
	aA = base.B2i32(i == b0)
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aA == 0 {
		goto d
	}
	b1 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[161])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aE == 0 {
		goto ah
	}
	b3 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	j = b3
ai:
	if j == 0 {
		d = ay
		goto a
	}
	b5 = m.G31
	if j == b5 {
		goto z
	}
	b6 = m.G30
	if j == b6 {
		goto z
	}
	b7 = m.G5
	if j != b7 {
		goto aj
	}
z:
	b8 = m.G31
	aG = base.B2i32(j == b8)
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if aG != 0 {
		goto d
	}
	b9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[161])))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aK == 0 {
		goto al
	}
	cb = m.G31
	cc = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, b, aJ, cb)
	a = m.M
	aL = cc
am:
	if 0 <= aL {
		goto an
	}
	d = 333
	goto a
ad:
	bW = m.Env.PyObject_GetAttr(m, b, aw)
	a = m.M
	i = bW
	goto ae
af:
	az = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= az {
		aA = az
		goto ag
	}
	l = i
	n = 332
	goto c
ah:
	b4 = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	j = b4
	goto ai
aj:
	aF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aF {
		aG = aF
		goto ak
	}
	l = j
	n = 332
	goto c
al:
	cd = m.G31
	ce = m.Env.PyObject_SetAttr(m, b, aJ, cd)
	a = m.M
	aL = ce
	goto am
an:
	cf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[160])))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aN == 0 {
		goto ao
	}
	ch = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	k = ch
ap:
	aO = 334
	if k == 0 {
		d = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
aq:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aQ
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	w = m.Env.PyObject_VectorcallMethod(m, ck, c+56, int32(-2147483647), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto i
	}
	A = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		aT = A
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS
ar:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if w == 0 {
		d = aO
		goto a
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
ao:
	ci = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	k = ci
	goto ap
}
func Fn11940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, Z, bs, G, H, aa, I, bt, bu, ab, bv, ac, bw, ad, J int32
	var bx, u, by, bz, bA, v, ae, af, K, ag, bB, ah, bC, ai, L, aj int32
	var N, bD, O, bE, l, ak, w, bF, bG, bH, x, al, am, an, ao, bI int32
	var bJ, bK, ap, f, bL, aq, bM, ar, bN, bO, g, as, at, bP, bQ, P int32
	var Q, au, av, aw, ax, j, n, ay, az, aA, e, aB, aC, aD, aE, aF int32
	var bR, bS, bT, bU, aG, aH, aI, aJ, bV, aK, R, bW, aL, bX, bY, d int32
	var aM, S, bZ, aN, aO, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var y, T, z, U, aP, i, cb, cc, o, aQ, aR, aS, cd, ce, p, aT int32
	var aU, aV, V, aW, aX, aY, aZ, cf, W, cg, q, a0, a1, ch, ci, cj int32
	var a2, a3, a4, a5, a6, a7, h, ck, cl, X, Y, a8, a9, ba, bb, k int32
	var bc, r, bd, be, bf, bg, bh, bi, bj, A, B, bk, bl, C, D, c int32
	var bm, s, E, bn, bo, F, bp, bq, t int32
	var cm int64
	_, _ = bA, bH
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	cm = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 88244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 123923
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, w+123345, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	an = m.G1
	Fn11698(m, an+88192, 642, an+1714)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = s
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		t = s
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = s
	goto c
a:
	bm = m.G1
	Fn11698(m, bm+88192, c, bm+1714)
	a = m.M
	s = 0
	goto p
g:
	bL = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[167])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ar == 0 {
		goto F
	}
	bN = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	g = bN
G:
	if g != 0 {
		goto H
	}
	A = 690
	B = f
I:
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		c = A
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		c = A
		goto a
	}
	C = A
	D = B
h:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = C
	goto a
J:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto q
	}
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ao, bJ)
	a = m.M
	if bK != 0 {
		goto K
	}
	c = 690
	goto a
i:
	aj = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[165])))
	O = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[166])))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bD, O, bE)
	a = m.M
	if l == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		f = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	f = l
	goto g
n:
	if l2 != 1 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bB = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ah {
		goto M
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ah + 1
M:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	L = ai
	goto i
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	I = 0
	bt = m.G1
	bu = Fn11866(m, l3, l1+l2<<2, b+64, I, b+56, l2, G, bt+88244, I)
	a = m.M
	if bu < I {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab != 0 {
		J = ab
		goto N
	}
	bv = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ac {
		goto O
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ac + 1
O:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	J = ad
N:
	if l2 != 0 {
		L = J
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bx != 0 {
		L = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 88244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 123923
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, u+123345, b+32)
	a = m.M
	goto d
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	goto o
q:
	ap = Fn11701(m, O)
	a = m.M
	if ap != 0 {
		f = ap
		goto g
	}
	c = 690
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
F:
	bO = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	g = bO
	goto G
H:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = m.G43
	if bP == bQ {
		goto Q
	}
	j = 0
	n = g
	ay = b + 68
	az = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aA = 0
	e = Fn11686(m, n, ay, az, aA)
	a = m.M
	if j == aA {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	aF = 690
	if e == 0 {
		c = aF
		goto a
	}
	bR = m.G31
	if e == bR {
		goto t
	}
	bS = m.G30
	if e == bS {
		goto t
	}
	bT = m.G5
	if e != bT {
		goto S
	}
t:
	bU = m.G31
	aH = base.B2i32(e == bU)
T:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aH == 0 {
		goto U
	}
	bV = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[169])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aL == 0 {
		goto V
	}
	bX = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, R, aK)
	a = m.M
	d = bX
W:
	aM = 692
	if d == 0 {
		c = aM
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = m.G17
	if S != bZ {
		goto X
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN <= 1073741823 {
		goto Y
	}
	i = d
k:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[170])))
	o = m.Env.PyUnicode_Concat(m, cc, i)
	a = m.M
	if o != 0 {
		goto Z
	}
	A = 692
	B = i
	goto I
Q:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	j = Q
	n = P
	ay = b + 64
	az = 2
	goto R
l:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = m.G43
	if ck == cl {
		goto ac
	}
	k = 0
	bc = b + 68
	r = h
	bd = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	be = 0
	bf = Fn11686(m, r, bc, bd, be)
	a = m.M
	if k == be {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if bf != 0 {
		s = bf
		goto p
	}
	c = 695
	goto a
ae:
	if 1073741823 < T {
		c = aM
		goto a
	}
	a6 = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	a7 = 692
	if a6 != 0 {
		c = a7
		goto a
	}
	C = a7
	D = d
	goto h
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		c = aF
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	a5 = 690
	if a4 == 0 {
		C = a5
		D = e
		goto h
	}
	c = a5
	goto a
S:
	aG = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aG < 0 {
		goto af
	}
	aH = aG
	goto T
U:
	aZ = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[165])))
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[168])))
	cg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cf, W, cg)
	a = m.M
	if q == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		h = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 + 1
	h = q
	goto l
V:
	bY = m.Env.PyObject_GetAttr(m, R, aK)
	a = m.M
	d = bY
	goto W
x:
	if 1073741823 < U {
		i = z
		goto k
	}
	aP = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		i = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = z
	goto k
X:
	b0 = m.G36
	if S != b0 {
		goto ah
	}
	b1 = m.G36
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
	b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	y = b3
y:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 0 {
		goto ae
	}
	z = y
	U = T
	goto x
Y:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	z = d
	U = aO
	goto x
ah:
	b4 = m.G35
	if S == b4 {
		b5 = m.G35
		b6 = *(*int32)(unsafe.Add(a, uint32(b5)+44))
		b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		y = b7
		goto y
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[171])))
	ca = m.Env.PyObject_Format(m, d, b9)
	a = m.M
	y = ca
	goto y
Z:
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
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	p = Fn11686(m, ce, b+68, -2147483647, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aV = 691
	if p == 0 {
		c = aV
		goto a
	}
	V = 0
	Fn11732(m, p, V, V, V)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		c = aV
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	aY = 691
	if aX == 0 {
		C = aY
		D = p
		goto h
	}
	c = aY
	goto a
ag:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto B
	}
	ch = m.G11
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, a1, ci)
	a = m.M
	if cj != 0 {
		goto ai
	}
	c = 695
	goto a
B:
	a2 = Fn11701(m, W)
	a = m.M
	if a2 != 0 {
		h = a2
		goto l
	}
	c = 695
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ac:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a9 + 1
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	k = Y
	bc = b + 64
	r = X
	bd = 3
	goto ad
}
func Fn11958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a1, b, a2, q, N, C, O, D, a3, a4, E, a5, a6, a7, r int32
	var a8, a9, ba, F, P, g, j, Q, bb, bc, bd, s, be, bf, bg, R int32
	var S, bh, bi, d, T, U, t, bj, bk, bl, bm, V, W, X, Y, h int32
	var Z, bn, bo, bp, aa, bq, ab, br, bs, u, ac, ad, ae, af, ag, ah int32
	var bt, bu, bv, bw, i, ai, bx, by, bz, aj, bA, ak, bB, bC, v, al int32
	var am, an, ao, ap, bD, G, bE, n, aq, ar, bF, bG, bH, as, at, au int32
	var f, bI, av, bJ, aw, bK, bL, e, w, ax, bM, bN, bO, bP, bQ, bR int32
	var H, I, ay, az, aA, aB, aC, o, k, aD, aE, x, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, J, aO, aP, bS, bT, bU, bV, K, aQ, aR, y int32
	var aS, z, bW, bX, bY, bZ, aT, aU, c, aV, l, A, aW, aX, B, aY int32
	var aZ, a0, p int32
	var b0, b1 int64
	_, _, _, _, _, _, _, _ = ba, bd, bg, bp, bv, bz, bV, bZ
	L = 0
	a1 = m.G0
	b = a1 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	a2 = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	if l3 == L {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s + 60211
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + 123923
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, s+123345, b+96)
	a = m.M
b:
	a0 = m.G1
	Fn11698(m, a0+60190, 1003, a0+1714)
	a = m.M
	p = 0
d:
	m.G0 = b + 176
	return p
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if B == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if A == 0 {
		p = l
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		p = l
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = l
	goto d
a:
	aV = m.G1
	Fn11698(m, aV+60190, c, aV+1714)
	a = m.M
	l = 0
	goto e
A:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
B:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = S
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	d = m.Env.PyObject_VectorcallMethod(m, bi, b+160, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	t = 1004
	if d == 0 {
		c = t
		goto a
	}
	bj = m.G31
	if d == bj {
		goto l
	}
	bk = m.G30
	if d == bk {
		goto l
	}
	bl = m.G5
	if d != bl {
		goto C
	}
l:
	bm = m.G31
	W = base.B2i32(d == bm)
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if W != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h != 0 {
		goto E
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 39301
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, Z+76954, b+16)
	a = m.M
	c = 1005
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j != 0 {
		goto A
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 39301
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, Q+76954, b)
	a = m.M
	c = 1004
	goto a
i:
	if l2 != 1 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	goto f
x:
	E = 0
	a5 = m.G1
	a6 = Fn11866(m, l3, N, b+160, E, b+156, l2, q, a5+60211, E)
	a = m.M
	if a6 < E {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a7 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r + 60211
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r + 123923
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+123345, b+128)
	a = m.M
	goto b
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	D = 0
	a3 = m.G1
	a4 = Fn11866(m, l3, N, b+160, D, b+156, l2, q, a3+60211, D)
	a = m.M
	if D <= a4 {
		goto f
	}
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	bW = m.G1
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, bW+76954, b+32)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		c = y
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = y
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bS = m.G1
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, bS+76954, b+80)
	a = m.M
	K = 1008
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		c = K
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = K
	goto a
H:
	J = 1008
	if 1073741823 < w {
		c = J
		goto a
	}
	aO = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = J
	goto a
c:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		l = aL
		goto e
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	l = aN
	goto e
g:
	bI = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[175])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aw == 0 {
		goto I
	}
	bK = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	e = bK
J:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto H
	}
	if 1073741823 < w {
		goto p
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bN != 0 {
		goto K
	}
	aP = bM + 39301
	goto o
L:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		c = t
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = t
	goto a
C:
	V = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if V < 0 {
		goto L
	}
	W = V
	goto D
E:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
M:
	bq = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ab == 0 {
		y = 1005
		aS = bq + 60253
		z = h
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	u = m.Env.PyObject_VectorcallMethod(m, bs, b+160, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if u == 0 {
		c = 1005
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ag == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 57754
		bt = m.G15
		bu = *(*int32)(unsafe.Add(a, uint32(bt)))
		bv = m.Env.PyErr_Format(m, bu, ah+76954, b+48)
		a = m.M
		c = 1006
		goto a
	}
	bw = m.G5
	if ag == bw {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if i == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 39301
		bx = m.G15
		by = *(*int32)(unsafe.Add(a, uint32(bx)))
		bz = m.Env.PyErr_Format(m, by, ai+76954, b+64)
		a = m.M
		c = 1007
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
N:
	bA = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ak == 0 {
		y = 1007
		aS = bA + 59852
		z = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	v = m.Env.PyObject_VectorcallMethod(m, bC, b+160, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if v == 0 {
		c = 1007
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	ap = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[165])))
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[176])))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bD, G, bE)
	a = m.M
	if n == 0 {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		f = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	f = n
	goto g
O:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto u
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ar, bG)
	a = m.M
	if bH != 0 {
		goto P
	}
	c = 1008
	goto a
u:
	as = Fn11701(m, G)
	a = m.M
	if as != 0 {
		f = as
		goto g
	}
	c = 1008
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
I:
	bL = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	e = bL
	goto J
K:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bP == 0 {
		aP = bO + 57754
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G43
	if bQ == bR {
		goto Q
	}
	aC = b + 164
	o = e
	k = 0
	aD = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k
	b1 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(b1, int64(32))
	aE = 0
	x = Fn11686(m, o, aC, aD, aE)
	a = m.M
	if k == aE {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if x != 0 {
		goto S
	}
	c = 1008
	goto a
Q:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
T:
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
U:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aC = b + 160
	o = H
	k = I
	aD = 3
	goto R
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
}
func Fn11969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ah, bC, w, ai, N, aj, O, ak, P, bD, bE, Q, al, R int32
	var am, x, bF, bG, bH, S, bI, bJ, an, T, U, ao, bK, ap, aq, V int32
	var l, n, bL, bM, bN, bO, ar, as, at, au, bP, W, bQ, p, av, aw int32
	var bR, bS, bT, ax, f, bU, ay, bV, az, bW, bX, g, aA, aB, bY, bZ int32
	var X, Y, aC, aD, aE, aF, q, o, aG, aH, aI, c, aJ, aK, aL, aM int32
	var b0, b1, aN, y, b2, b3, b4, aO, d, b5, aP, Z, z, b6, b7, b8 int32
	var aQ, i, aa, b9, ca, cb, aR, cc, cd, aS, aT, aU, aV, aW, r, A int32
	var B, aX, aY, C, D, E, aZ, a0, a1, a2, a3, a4, a5, ce, cf, s int32
	var a6, a7, a8, ab, a9, ba, bb, bc, bd, be, bf, cg, ac, ch, t, bg int32
	var bh, ci, cj, ck, bi, j, cl, F, bj, bk, bl, ad, bm, bn, bo, cm int32
	var bp, h, e, bq, ae, cn, af, G, ag, br, k, H, bs, bt, I, bu int32
	var bv, u, J, co, cp, cq, K, bw, bx, L, by, bz, bA, v int32
	var cr int64
	_, _ = bH, cq
	bB = m.G0
	b = bB - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	cr = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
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
	ai = l1 + l2<<2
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 57837
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30434
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, x+123345, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bA = m.G1
	Fn11698(m, bA+57823, 1093, bA+1714)
	a = m.M
	v = 0
f:
	m.G0 = b + 112
	return v
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 57837
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30434
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, J+123345, b+32)
	a = m.M
	goto d
F:
	u = l + 2
	goto b
G:
	u = l + 3
	goto b
g:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[165])))
	W = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[179])))
	bQ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bP, W, bQ)
	a = m.M
	if p == 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		f = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	f = p
o:
	bU = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[180])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if az == 0 {
		goto I
	}
	bW = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, ay)
	a = m.M
	g = bW
J:
	if g != 0 {
		goto K
	}
	C = 1094
	D = f
	E = 0
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		h = C
		e = E
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 == 0 {
		bc = C
		bd = D
		be = E
		goto p
	}
	h = C
	e = E
a:
	bq = m.G1
	Fn11698(m, bq+57823, h, bq+1714)
	a = m.M
	if e == 0 {
		goto q
	}
	ae = e
M:
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = cn
	G = 0
	ag = ae
N:
	if 1073741823 < af {
		k = G
		goto h
	}
	br = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = br
	if br != 0 {
		k = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = G
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		v = k
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		v = k
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		v = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	v = k
	goto f
r:
	an = (2 - l2) & 3
	if an == 0 {
		V = l2
		goto O
	}
	T = l2
	U = b + 64 + l2<<2
	ao = an
P:
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if bK == 0 {
		u = T
		goto b
	}
	ap = T + 1
	aq = ao + -1
	if aq != 0 {
		T = ap
		U = U + 4
		ao = aq
		goto P
	}
	V = ap
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = V
	n = b + 64 + V<<2
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if bL == 0 {
		u = l
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bM != 0 {
		goto R
	}
	u = l + 1
	goto b
C:
	S = 0
	bI = m.G1
	bJ = Fn11866(m, l3, ai, b+80, S, b+64, l2, w, bI+57837, S)
	a = m.M
	if bJ < S {
		goto d
	}
	goto r
m:
	if l2 != 2 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = 0
	bD = m.G1
	bE = Fn11866(m, l3, ai, b+80, P, b+64, l2, w, bD+57837, P)
	a = m.M
	if bE < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	goto n
R:
	bN = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bN == 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bO == 0 {
		goto G
	}
	ar = l + 4
	if ar != 2 {
		l = ar
		n = n + 16
		goto Q
	}
	goto g
q:
	k = 0
	goto h
k:
	bp = m.G1
	Fn11698(m, bp+57823, 1094, bp+1714)
	a = m.M
	goto q
H:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto W
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aw, bS)
	a = m.M
	if bT == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ax = Fn11701(m, W)
	a = m.M
	if ax == 0 {
		goto k
	}
	f = ax
	goto o
I:
	bX = m.Env.PyObject_GetAttr(m, f, ay)
	a = m.M
	g = bX
	goto J
X:
	bf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[165])))
	ac = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[179])))
	ch = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ac, ch)
	a = m.M
	if t == 0 {
		goto Y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		j = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bg + 1
	j = t
s:
	cl = m.Env.PyObject_SetItem(m, j, au, at)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if cl < 0 {
		goto Z
	}
	if 1073741823 < F {
		goto t
	}
	bj = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bk = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		k = bk
		goto h
	}
	ad = m.G5
	bm = bl + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm
	af = bm
	G = ad
	ag = ad
	goto N
p:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	h = bc
	e = be
	goto a
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	ce = m.G6
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	s = Fn11686(m, cf, b+76, -2147483647, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	a8 = 1096
	if s == 0 {
		h = a8
		e = c
		goto a
	}
	ab = 0
	Fn11732(m, s, ab, ab, ab)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		h = a8
		e = c
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	bb = 1096
	if ba != 0 {
		h = bb
		e = c
		goto a
	}
	bc = bb
	bd = s
	be = c
	goto p
K:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G43
	if bY == bZ {
		goto ab
	}
	q = g
	o = 0
	aG = b + 84
	aH = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	aI = 0
	c = Fn11686(m, q, aG, aH, aI)
	a = m.M
	if o == aI {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if c == 0 {
		goto k
	}
	b0 = m.G5
	if c == b0 {
		goto X
	}
	b1 = m.G1
	aN = 1096
	y = m.Env.PyObject_Repr(m, at)
	a = m.M
	if y == 0 {
		h = aN
		e = c
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[171])))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b4 = m.G17
	if b3 == b4 {
		d = y
		goto ad
	}
	aO = Fn11876(m, y, b2)
	a = m.M
	if aO == 0 {
		h = aN
		e = c
		goto a
	}
	d = aO
ad:
	b5 = m.G1
	aP = 1097
	Z = 0
	z = m.Env.PyObject_Repr(m, c)
	a = m.M
	if z == Z {
		A = aP
		B = Z
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[171])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b8 = m.G17
	if b7 == b8 {
		i = z
		goto ae
	}
	aQ = Fn11876(m, z, b6)
	a = m.M
	if aQ == 0 {
		A = aP
		B = Z
		goto z
	}
	i = aQ
ae:
	aa = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = 25
	aU = 31
	aV = 2
	aW = 7
	r = Fn11903(m, b+80, 5, cc+cd+62, aS<<(uint(aT)%32)>>(uint(aU)%32)+int32(uint32(aS)>>(uint(aV)%32))&aW|(aR<<(uint(aT)%32)>>(uint(aU)%32)+int32(uint32(aR)>>(uint(aV)%32))&aW))
	a = m.M
	if r != 0 {
		goto aa
	}
	A = 1096
	B = i
z:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if B == 0 {
		h = A
		e = c
		goto a
	}
	C = A
	D = B
	E = c
	goto L
ab:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	q = X
	o = Y
	aG = b + 80
	aH = 2
	goto ac
c:
	bo = m.G1
	Fn11698(m, bo+57823, 1098, bo+1714)
	a = m.M
	cm = m.G5
	ae = cm
	goto M
Y:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto ah
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, bh, cj)
	a = m.M
	if ck == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	bi = Fn11701(m, ac)
	a = m.M
	if bi == 0 {
		goto c
	}
	j = bi
	goto s
Z:
	if 1073741823 < F {
		goto c
	}
	bn = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
}
func Fn11977(m *base.Module, l0 int32) int32 {
	a := m.M
	var bg, d, bh, T, bi, bj, bk, U, V, s, z, W, X, Y, Z, aa int32
	var ab, A, bl, bm, bn, bo, B, ac, C, ad, bp, ae, D, bq, af, br int32
	var ag, ah, ai, aj, E, ak, al, F, t, G, H, am, bs, an, ao, u int32
	var bt, v, bu, ap, aq, ar, as, I, at, J, bv, bw, bx, au, by, av int32
	var r, aw, ax, ay, az, bz, bA, K, bB, bC, bD, aA, aB, aC, aD, aE int32
	var aF, aG, bE, bF, bG, bH, bI, L, bJ, bK, bL, bM, N, bN, bO, aH int32
	var bP, bQ, e, O, bR, aI, aJ, bS, bT, i, bU, bV, bW, w, l, aK int32
	var aL, bX, bY, bZ, aM, aN, n, b0, b1, o, aO, b2, b3, b4, aP, aQ int32
	var P, b5, b6, aR, b7, j, aS, b8, aT, p, b9, ca, cb, aU, aV, aW int32
	var aX, Q, cc, cd, ce, cf, x, cg, ch, ci, cj, k, ck, aY, aZ, cl int32
	var cm, cn, a0, a1, q, a2, a3, co, cp, cq, a4, a5, h, f, g, a6 int32
	var a7, a8, a9, ba, b, c, cr, bb, cs, ct, R, bc, y, cu, bd, be int32
	var cv, cw, cx, cy, cz, cA, bf, S int32
	_, _ = bp, ck
	bg = m.G0
	d = bg - 256
	m.G0 = d
	bh = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[184])))
	if T == 0 {
		goto n
	}
	if T != l0 {
		goto o
	}
	S = 0
e:
	m.G0 = d + 256
	return S
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
p:
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[184]))) = l0
	s = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[185]))) = s
	z = 0
	if s != 0 {
		goto q
	}
	b = z
	c = 1
a:
	cr = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[184])))
	if bb == 0 {
		goto r
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[185])))
	if b^1|base.B2i32(ct == 0) != 0 {
		y = bb
		goto s
	}
	R = m.G1
	Fn11985(m, R+29437, c, R+2054)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184])))
	if bc == 0 {
		goto c
	}
	y = bc
s:
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[184]))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[184])))
	if cA != 0 {
		goto t
	}
	bf = -1
u:
	S = bf
	goto e
o:
	bi = m.G1
	bj = m.G6
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+120755)
	a = m.M
	S = -1
	goto e
q:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
v:
	X = m.G1
	Y = m.Env.PyImport_AddModuleRef(m, X+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[186]))) = Y
	if Y == 0 {
		b = z
		c = 1
		goto a
	}
	Z = m.G1
	aa = m.Env.PyImport_AddModuleRef(m, Z+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[187]))) = aa
	if aa == 0 {
		b = z
		c = 1
		goto a
	}
	ab = 0
	A = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[186])))
	bn = m.Env.PyObject_SetAttrString(m, bl, A+104650, bm)
	a = m.M
	if !(ab <= bn) {
		b = ab
		c = 1
		goto a
	}
	bo = m.G7
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	if B&-65536 == 51314688 {
		goto w
	}
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(B) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(B)>>(uint(ac)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + 29442
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C + 61061
	ad = d + 48
	bp = m.Env.PyOS_snprintf(m, ad, int32(200), C+91543, d+ac)
	a = m.M
	ae = 1
	D = 0
	bq = m.Env.PyErr_WarnEx(m, D, ad, ae)
	a = m.M
	if bq < D {
		b = D
		c = ae
		goto a
	}
w:
	af = 0
	br = m.G1
	ag = m.Env.PyTuple_New(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[188]))) = ag
	if ag == 0 {
		b = af
		c = 1
		goto a
	}
	ah = 0
	ai = m.G1
	aj = m.Env.PyBytes_FromStringAndSize(m, ai+123923, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[189]))) = aj
	if aj == 0 {
		b = ah
		c = 1
		goto a
	}
	E = 0
	ak = m.G1
	al = m.Env.PyUnicode_FromStringAndSize(m, ak+123923, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[190]))) = al
	if al == E {
		b = E
		c = 1
		goto a
	}
	F = 0
	t = F
	G = F
	H = F
x:
	am = m.G1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am+553632+t))))
	an = bs & 31
	ao = 0
	u = m.Env.PyUnicode_DecodeUTF8(m, am+553824+G, an, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	if u == ao {
		v = u
		goto f
	}
	if uint32(H) < 8 {
		v = u
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(d)+48))
	v = bt
f:
	if v != 0 {
		goto y
	}
	b = 0
	c = 1
	goto a
z:
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+553824+ap, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[191]))) = as
	I = 0
	at = 1
	if as == I {
		b = I
		c = at
		goto a
	}
	J = 100
A:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv+988676+J)))
	bx = m.Env.PyObject_Hash(m, bw)
	a = m.M
	if bx == -1 {
		b = I
		c = at
		goto a
	}
	au = J + 4
	if au != 292 {
		J = au
		goto A
	}
	by = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	av = 1
	r = m.Env.PyTuple_Pack(m, av, d)
	a = m.M
	if r == 0 {
		goto B
	}
	aw = m.G1
	ax = Fn11978(m, 0, aw+859136, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[192]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		K = ax
		goto C
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[192])))
	K = bA
C:
	if K != 0 {
		aA = K
		goto g
	}
B:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto E
	}
	b = 1
	c = av
	goto a
y:
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(bu+988676+t+100))) = v
	ap = G + an
	aq = H + 1
	if aq != 47 {
		t = t + 4
		G = ap
		H = aq
		goto x
	}
	goto z
g:
	aB = m.G1
	aC = 0
	aD = Fn11978(m, aA, aB+859224, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[193]))) = aD
	if aD == aC {
		goto F
	}
	aE = m.G1
	aF = 0
	aG = Fn11978(m, aF, aE+859244, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[194]))) = aG
	if aG != 0 {
		goto G
	}
F:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE != 0 {
		goto b
	}
G:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF != 0 {
		goto b
	}
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG != 0 {
		goto b
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[195])))
	if bI == 0 {
		goto H
	}
	L = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[184])))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[196])))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[197])))
	bM = m.Env.PyObject_SetAttr(m, bJ, bK, bL)
	a = m.M
	if bM < 0 {
		goto b
	}
H:
	N = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if N == 0 {
		goto b
	}
	bN = m.G1
	bO = m.Env.PyDict_GetItemString(m, N, bN+29442)
	a = m.M
	if bO != 0 {
		goto I
	}
	aH = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[184])))
	bQ = m.Env.PyDict_SetItemString(m, N, aH+29442, bP)
	a = m.M
	if bQ < 0 {
		goto b
	}
I:
	e = m.G1
	O = m.G9
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198]))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199]))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200]))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201]))) = e + 988960
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202]))) = e + 988928
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203]))) = e + 988908
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bR
	aI = 1
	aJ = m.Env.PyTuple_FromArray(m, d+48, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205]))) = aJ
	if aJ != 0 {
		goto J
	}
	b = 1
	c = aI
	goto a
E:
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[192])))
	aA = bD
	goto g
b:
	ba = 1
	b = ba
	c = ba
	goto a
J:
	bS = Fn11979(m)
	a = m.M
	if bS < 0 {
		goto b
	}
	bT = Fn11980(m)
	a = m.M
	if bT < 0 {
		goto b
	}
	i = 1
	bU = Fn11981(m)
	a = m.M
	if !(0 <= bU) {
		b = i
		c = 1
		goto a
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[206])))
	w = 0
	l = Fn11982(m, bW, w, w, w, w)
	a = m.M
	if l == 0 {
		b = i
		c = 3
		goto a
	}
	aK = 0
	aL = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[185])))
	bY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[206])))
	bZ = m.Env.PyDict_SetItem(m, bX, bY, l)
	a = m.M
	if aK <= bZ {
		goto K
	}
	h = l
	f = 3
	g = aK
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if g == 0 {
		b = i
		c = f
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		b = i
		c = f
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		b = i
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = i
	c = f
	goto a
K:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = 0
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[207])))
	o = Fn11982(m, b1, n, n, n, n)
	a = m.M
	if o == 0 {
		b = i
		c = 4
		goto a
	}
	aO = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[185])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[207])))
	b4 = m.Env.PyDict_SetItem(m, b2, b3, o)
	a = m.M
	if !(0 <= b4) {
		h = o
		f = 4
		g = n
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	P = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[209])))
	aR = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[210])))
	j = Fn11982(m, b6, d+48, aR, b7, aR)
	a = m.M
	if j == 0 {
		b = 1
		c = 6
		goto a
	}
	aS = 6
	b8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[208])))
	p = Fn11983(m, j, aT)
	a = m.M
	if p == 0 {
		h = j
		f = aS
		g = n
		goto d
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[185])))
	cb = m.Env.PyDict_SetItem(m, ca, aT, p)
	a = m.M
	if !(0 <= cb) {
		h = j
		f = aS
		g = p
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	Q = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[185])))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[211])))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[205])))
	cf = m.Env.PyDict_SetItem(m, cc, cd, ce)
	a = m.M
	if !(0 <= cf) {
		b = 1
		c = 9
		goto a
	}
	x = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[185])))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	k = Fn11984(m, cg, ch, ci, cj)
	a = m.M
	if k == 0 {
		b = 1
		c = 12
		goto a
	}
	ck = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	aY = 0
	aZ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[185])))
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[204])))
	cn = m.Env.PyDict_SetItem(m, cl, cm, k)
	a = m.M
	if !(aY <= cn) {
		h = k
		f = 12
		g = aY
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto b
	}
	a2 = 0
	a3 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[185])))
	cp = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[214])))
	cq = m.Env.PyDict_SetItem(m, co, cp, q)
	a = m.M
	if !(a2 <= cq) {
		h = q
		f = 1
		g = a2
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
r:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		goto c
	}
	cw = m.G1
	cx = m.G3
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.Env.PyErr_SetString(m, cy, cw+29437)
	a = m.M
	goto c
t:
	bf = 0
	goto u
}
func Fn12615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, f, br, v, Q, R, ae, S, af, T, ag, U, bs, bt, ah int32
	var bu, ai, bv, aj, w, ak, bw, al, bx, am, x, an, by, y, ao, z int32
	var ap, bz, aq, bA, ar, A, as, bB, at, bC, au, B, av, bD, aw, bE int32
	var ax, C, ay, bF, az, bG, aA, D, aB, bH, aC, bI, aD, E, bJ, V int32
	var bK, F, aE, W, X, aF, Y, aG, bL, aH, bM, aI, aJ, bN, aK, bO int32
	var bP, bQ, G, aL, bR, g, bS, aM, bT, aN, bU, bV, bW, H, bX, aO int32
	var bY, Z, I, q, bZ, aP, aQ, b0, b1, b2, h, i, j, k, l, n int32
	var o, p, aR, J, aa, ab, aS, b3, aT, aU, d, b4, b5, aV, aW, aX int32
	var aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, b6, r, b7, b8 int32
	var b9, ca, cb, K, a9, ba, s, bb, bc, bd, be, bf, bg, t, ac, L int32
	var bh, bi, bj, bk, N, cc, cd, ce, O, ad, P, bl, bm, bn, bo, bp int32
	var u, cf, cg, ch, ci, cj, e int64
	_, _, _, _ = bZ, b2, b4, ce
	bq = m.G0
	b = bq - 160
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	f = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	cf = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	if l3 == 0 {
		goto g
	}
	v = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < v {
		O = v
		goto c
	}
	if Q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 35959
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30434
	bZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	aP = q + 6331
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if l2 < 2 {
		goto u
	}
	aQ = 3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, q+123345, b)
	a = m.M
	O = 0
c:
	ad = O
w:
	P = *(*int32)(unsafe.Add(a, uint32(b+112+ad)))
	if P == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
d:
	bn = ad + 4
	if bn != 40 {
		ad = bn
		goto w
	}
	bo = m.G1
	Fn12445(m, bo+35916, 273, bo+903)
	a = m.M
	bp = 0
x:
	m.G0 = b + 160
	return bp
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 35959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 30434
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, N+123345, b+32)
	a = m.M
	O = v
	goto c
a:
	aR = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[222])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[223])))
	if aS < 1 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if b3 != 64 {
		goto l
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[223]))) = aU
	d = *(*int32)(unsafe.Add(a, uint32(aT+991460+aU<<2)+2596))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	b4 = m.Env.PyObject_Init(m, d, J)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0 + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a2 + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a7 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a8 + 1
I:
	b6 = m.G2
	r = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[225])))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[226])))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[227])))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[228])))
	K = Fn12597(m, b7, b6+7695, b8, c, b9, ca, cb)
	a = m.M
	if K == 0 {
		s = c
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		t = K
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba == 0 {
		bf = K
		bg = c
		goto m
	}
	t = K
b:
	ac = 0
J:
	L = *(*int32)(unsafe.Add(a, uint32(b+112+ac)))
	if L == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	bj = ac + 4
	if bj != 40 {
		ac = bj
		goto J
	}
	bp = t
	goto x
g:
	switch l2 + -2 {
	case 0:
		W = 0
		goto n
	case 1:
		goto K
	default:
		goto r
	}
h:
	U = 0
	bs = m.G1
	bt = Fn12564(m, l3, l1+l2<<2, b+64, U, b+112, l2, Q, bs+35959, U)
	a = m.M
	if bt < U {
		O = v
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah != 0 {
		w = ah
		goto L
	}
	bu = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ai {
		goto M
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ai + 1
M:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	w = aj
L:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ak != 0 {
		x = ak
		goto N
	}
	bw = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < al {
		goto O
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = al + 1
O:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	x = am
N:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an != 0 {
		z = an
		goto P
	}
	by = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[221])))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ao + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	z = y
P:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		A = ap
		goto R
	}
	bz = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aq {
		goto S
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aq + 1
S:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	A = ar
R:
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if as != 0 {
		B = as
		goto T
	}
	bB = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < at {
		goto U
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = at + 1
U:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	B = au
T:
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if av != 0 {
		C = av
		goto V
	}
	bD = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aw {
		goto W
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aw + 1
W:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	C = ax
V:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ay != 0 {
		D = ay
		goto X
	}
	bF = m.G31
	az = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < az {
		goto Y
	}
	bG = m.G31
	*(*int32)(unsafe.Add(a, uint32(bG))) = az + 1
Y:
	aA = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
	D = aA
X:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB != 0 {
		E = aB
		goto Z
	}
	bH = m.G31
	aC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aC {
		goto aa
	}
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(bI))) = aC + 1
aa:
	aD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	E = aD
Z:
	if 1 < uint32(l2) {
		h = C
		i = w
		j = z
		k = E
		l = x
		n = A
		o = B
		p = D
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bJ == 0 {
		bk = l2
		goto k
	}
	V = l2 + 1
	if V == 2 {
		h = C
		i = w
		j = z
		k = E
		l = x
		n = A
		o = B
		p = D
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+112+V<<2)))
	if bK == 0 {
		bk = V
		goto k
	}
	h = C
	i = w
	j = z
	k = E
	l = x
	n = A
	o = B
	p = D
	goto a
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	goto h
j:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	goto i
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	goto j
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	if W != 0 {
		aJ = W
		goto ag
	}
	bL = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aH {
		goto ah
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aH + 1
ah:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = aI
ag:
	bN = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aK {
		goto ai
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aK + 1
ai:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	bQ = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[221])))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	bR = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	if g < 1073741824 {
		goto ak
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
al:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
o:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bV
	bW = m.G31
	H = *(*int32)(unsafe.Add(a, uint32(bW)))
	if H < 1073741824 {
		goto am
	}
	bX = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bX
p:
	Z = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	I = m.G5
	h = I
	i = aJ
	j = G
	k = Z
	l = I
	n = I
	o = I
	p = Z
	goto a
K:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	W = F
	goto n
ao:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	if 1073741821 < g {
		goto o
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = g + 3
	goto o
ak:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	if g != 1073741823 {
		goto ao
	}
	goto al
am:
	aO = m.G31
	*(*int32)(unsafe.Add(a, uint32(aO))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	if H == 1073741823 {
		goto p
	}
	bY = m.G31
	*(*int32)(unsafe.Add(a, uint32(bY))) = H + 2
	goto p
s:
	aP = q + 7301
	goto t
u:
	aQ = 2
	goto v
m:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	t = bf
	goto b
e:
	bb = m.G1
	Fn12445(m, bb+35916, 273, bb+903)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		t = 0
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	be = 0
	if bd != 0 {
		t = be
		goto b
	}
	bf = be
	bg = s
	goto m
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+152))
	aV = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, J, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto y
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		s = aW
		goto e
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	s = aY
	goto e
}
func Fn12978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, b, N, bv, O, P, ae, Q, af, R, ag, S, ah, T, bw, bx int32
	var ai, by, v, aj, w, ak, bz, x, al, y, bA, U, bB, V, z, am int32
	var an, A, ao, W, X, Y, ap, Z, aq, bC, B, ar, aa, bD, C, as int32
	var o, bE, at, au, bF, bG, bH, p, q, av, bI, n, bJ, ab, bK, r int32
	var aw, ax, bL, bM, bN, ay, c, bO, az, bP, aA, bQ, bR, d, bS, aB int32
	var bT, aC, bU, bV, g, bW, aD, bX, aE, bY, bZ, e, aF, aG, b0, b1 int32
	var ac, ad, aH, aI, aJ, aK, h, f, aL, aM, b2, l, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, s, aZ, a0, a1, i, k, j, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, t, D, bb, bc, E, bd, be, F int32
	var bf, bg, G, bh, bi, bj, H, b3, b4, b5, I, bk, bl, J, bm, bn int32
	var K, bo, bp, L, bq, br, bs, u int32
	var bt, b6, b7 int64
	_, _, _ = bE, bH, b5
	bu = m.G0
	b = bu - 112
	m.G0 = b
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	N = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	b6 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 111626
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	bE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	at = o + 6331
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	if l2 < 2 {
		goto K
	}
	au = 4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, o+123345, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bs = m.G1
	Fn12914(m, bs+111512, 135, bs+2255)
	a = m.M
	u = 0
e:
	m.G0 = b + 112
	return u
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 111626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+123345, b+32)
	a = m.M
	goto f
b:
	av = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[234])))
	ab = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[235])))
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, ab, bK)
	a = m.M
	if r == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		c = r
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	c = r
v:
	bO = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[236])))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aA == 0 {
		goto N
	}
	bQ = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, n, az)
	a = m.M
	d = bQ
O:
	if d == 0 {
		goto w
	}
	bS = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[236])))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aC == 0 {
		goto P
	}
	bU = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, n, aB)
	a = m.M
	g = bU
Q:
	if g == 0 {
		goto w
	}
	bW = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[237])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aE == 0 {
		goto R
	}
	bY = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, g, aD)
	a = m.M
	e = bY
S:
	if e != 0 {
		goto T
	}
	i = g
	k = c
	j = 0
c:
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
	if d == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	ba = m.G1
	Fn12914(m, ba+111512, 154, ba+2255)
	a = m.M
	t = 0
U:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		u = t
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		u = t
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		u = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	u = t
	goto e
p:
	V = 0
	switch l2 + -2 {
	case 0:
		W = V
		X = V
		goto y
	case 1:
		an = V
		goto z
	case 2:
		goto V
	default:
		goto H
	}
q:
	T = 0
	bw = m.G1
	bx = Fn12956(m, l3, l1+l2<<2, b+80, T, b+64, l2, O, bw+111626, T)
	a = m.M
	if bx < T {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		w = ai
		goto W
	}
	by = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[232])))
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = v
W:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak != 0 {
		y = ak
		goto Y
	}
	bz = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[233])))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	y = x
Y:
	if 1 < uint32(l2) {
		p = w
		q = y
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bA == 0 {
		bj = l2
		goto u
	}
	U = l2 + 1
	if U == 2 {
		p = w
		q = y
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+64+U<<2)))
	if bB == 0 {
		bj = U
		goto u
	}
	p = w
	q = y
	goto b
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto q
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto s
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto t
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	if W != 0 {
		aa = W
		goto ag
	}
	bC = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[232])))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aa = B
ag:
	if X != 0 {
		p = aa
		q = X
		goto b
	}
	bD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[233])))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	p = aa
	q = C
	goto b
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	W = A
	X = an
	goto y
V:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	an = z
	goto z
I:
	at = o + 7301
	goto J
K:
	au = 2
	goto L
M:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto al
	}
	bL = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, ax, bM)
	a = m.M
	if bN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	ay = Fn12913(m, ab)
	a = m.M
	if ay == 0 {
		goto a
	}
	c = ay
	goto v
N:
	bR = m.Env.PyObject_GetAttr(m, n, az)
	a = m.M
	d = bR
	goto O
w:
	a1 = 0
	i = a1
	k = c
	j = a1
	goto c
P:
	bV = m.Env.PyObject_GetAttr(m, n, aB)
	a = m.M
	g = bV
	goto Q
R:
	bZ = m.Env.PyObject_GetAttr(m, g, aD)
	a = m.M
	e = bZ
	goto S
T:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G43
	if b0 == b1 {
		goto am
	}
	h = c
	f = 0
	aL = b + 80 | 4
	aM = -2147483644
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b2 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[238])))
	if l == 0 {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aN + 1
ap:
	aO = m.Env.PyObject_Vectorcall(m, h, aL, aM, l)
	a = m.M
	if f == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if aO == 0 {
		goto a
	}
	t = aO
	goto U
am:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto F
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	h = ac
	f = ad
	aL = b + 80
	aM = 5
	goto an
ao:
	s = 0
	if f == s {
		i = s
		k = h
		j = e
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		i = s
		k = h
		j = e
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		i = s
		k = h
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = s
	k = h
	j = e
	goto c
}
func Fn13512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b9, b, aD, ca, ae, cb, w, aE, aF, cc, cd, ce, aG, h, cf, aH int32
	var cg, aI, ch, ci, i, af, aJ, aK, cj, ck, ag, ah, aL, aM, aN, aO int32
	var aP, v, x, aQ, ai, c, aR, aS, aT, aU, aV, cl, cm, aW, aX, P int32
	var aY, cn, aZ, aj, a0, a1, y, co, cp, cq, cr, ak, a2, a3, a4, cs int32
	var ct, cu, Q, a5, al, a6, a7, am, a8, z, A, a9, ba, e, bb, bc int32
	var cv, an, j, B, bd, cw, cx, be, bf, bg, bh, bi, d, f, cy, cz int32
	var cA, cB, k, cC, bj, cD, bk, cE, cF, r, bl, bm, bn, bo, bp, bq int32
	var R, C, cG, cH, br, bs, bt, cI, ao, cJ, D, bu, bv, cK, cL, cM int32
	var bw, bx, g, cN, cO, S, E, by, bz, bA, bB, cP, bC, ap, cQ, bD int32
	var F, s, bE, G, bF, bG, bH, bI, bJ, bK, bL, bM, bN, l, bO, aq int32
	var ar, as, at, au, T, bP, bQ, U, V, W, X, Y, bR, bS, bT, bU int32
	var bV, bW, av, cR, bX, bY, cS, cT, cU, aw, ax, bZ, H, ay, az, aA int32
	var aB, b0, b1, n, o, p, q, Z, aa, ab, ac, b2, b3, I, ad, J int32
	var b4, aC, K, L, N, b5, b6, t, u, b7, b8, O int32
	_, _, _ = cr, cu, cU
	b9 = m.G0
	b = b9 - 64
	m.G0 = b
	aD = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[239])))
	ae = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[240])))
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ae, cb)
	a = m.M
	if w == 0 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		h = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
	h = w
m:
	cf = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[241])))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aI == 0 {
		goto K
	}
	ch = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, h, aH)
	a = m.M
	i = ch
L:
	if i != 0 {
		goto M
	}
	af = 0
	U = h
	V = af
	W = 89
	X = af
	Y = af
N:
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		n = V
		o = W
		p = X
		q = Y
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		n = V
		o = W
		p = X
		q = Y
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = V
	o = W
	p = X
	q = Y
b:
	if q == 0 {
		I = n
		ad = o
		J = p
		goto e
	}
	Z = n
	aa = o
	ab = p
	ac = q
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		I = Z
		ad = aa
		J = ab
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		I = Z
		ad = aa
		J = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	I = Z
	ad = aa
	J = ab
e:
	b4 = m.G1
	Fn13446(m, b4+51363, ad, b4+2870)
	a = m.M
	aC = 0
	if J == aC {
		t = I
		u = aC
		goto f
	}
	K = I
	L = J
	N = aC
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		t = K
		u = N
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		t = K
		u = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = K
	u = N
f:
	if t == 0 {
		O = u
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		O = u
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		O = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	O = u
c:
	m.G0 = b + 64
	return O
g:
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	n = ay
	o = az
	p = aA
	q = aB
	goto b
h:
	bZ = 0
	H = c
	ay = bZ
	az = aw
	aA = ax
	aB = bZ
	goto g
p:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bW = 89
	av = 0
	cR = Fn13510(m)
	a = m.M
	if cR == av {
		goto P
	}
	n = 0
	o = bW
	p = av
	q = j
	goto b
r:
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	if aq == 0 {
		n = ar
		o = as
		p = at
		q = au
		goto b
	}
	U = aq
	V = ar
	W = as
	X = at
	Y = au
	goto N
a:
	bO = m.G1
	Fn13446(m, bO+51363, l, bO+2870)
	a = m.M
	K = d
	L = f
	N = 0
	goto n
i:
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cO = m.G43
	if cN != cO {
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
R:
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bz + 1
S:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	cP = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[242])))
	if bC == 0 {
		goto T
	}
	F = E
	s = bC
	bE = b + 52
	G = S
	bF = 2
U:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bG + 1
V:
	bH = m.Env.PyObject_Vectorcall(m, G, bE, bF, s)
	a = m.M
	if F == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto v
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if bH != 0 {
		K = d
		L = f
		N = bH
		goto n
	}
	l = 91
	goto a
k:
	bx = m.G1
	Fn13446(m, bx+51363, 89, bx+2870)
	a = m.M
	O = 0
	goto c
J:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto W
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aF, cd)
	a = m.M
	if ce == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aG = Fn13448(m, ae)
	a = m.M
	if aG == 0 {
		goto k
	}
	h = aG
	goto m
K:
	ci = m.Env.PyObject_GetAttr(m, h, aH)
	a = m.M
	i = ci
	goto L
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ck = m.G43
	if cj == ck {
		goto X
	}
	aP = b + 56
	v = 0
	x = i
	aQ = -2147483648
Y:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = Fn13443(m, x, aP, aQ, ai)
	a = m.M
	if v == ai {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if c == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G21
	if aV == cl {
		goto Z
	}
	cm = m.G20
	if aV != cm {
		goto aa
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW != 2 {
		y = aW
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		aZ = aX
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = cn
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a0 <= 1073741823 {
		a7 = a0
		am = aj
		a8 = P
		goto z
	}
	z = aj
	A = P
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		d = z
		f = A
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba == 0 {
		bg = c
		bh = z
		bi = A
		goto B
	}
	d = z
	f = A
d:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[243])))
	if cz == 0 {
		goto C
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[240])))
	k = Fn13436(m, cB)
	a = m.M
	if k != 0 {
		goto ac
	}
	l = 90
	goto a
X:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL + 1
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto D
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aP = b + 52
	v = ah
	x = ag
	aQ = 1
	goto Y
B:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	d = bh
	f = bi
	goto d
af:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	j = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto ag
	}
	bT = 0
	goto p
F:
	aw = 89
	ax = 0
	goto h
aa:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto af
	}
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(am))) = a7 + 1
	z = am
	A = a8
	goto A
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5 + 1
ai:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= a6 {
		z = al
		A = Q
		goto A
	}
	a7 = a6
	am = al
	a8 = Q
	goto z
y:
	if y < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	co = m.G1
	cp = m.G25
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, co+123429, b)
	a = m.M
	goto F
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 == 2 {
		goto ah
	}
	y = a1
	goto y
aj:
	ak = 0
	a2 = 89
	if y < ak {
		aw = a2
		ax = ak
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	a3 = m.G1
	if y != 0 {
		goto ak
	}
	a4 = 30434
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3 + a4
	cs = m.G25
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, a3+59554, b+16)
	a = m.M
	aw = a2
	ax = ak
	goto h
ak:
	a4 = 123923
	goto al
ag:
	B = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if B == 0 {
		bT = 1
		goto p
	}
	bd = 0
	cw = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cx = Fn13509(m, cw)
	a = m.M
	if !(bd <= cx) {
		aq = e
		ar = 0
		as = 89
		at = bd
		au = j
		T = B
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(be <= 1073741823) {
		d = B
		f = j
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		d = B
		f = j
		goto d
	}
	bg = e
	bh = B
	bi = j
	goto B
C:
	bt = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[239])))
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[244])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ao, cJ)
	a = m.M
	if D == 0 {
		goto am
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		g = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu + 1
	g = D
	goto i
ac:
	cC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[245])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bk == 0 {
		goto an
	}
	cE = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, k, bj)
	a = m.M
	r = cE
ao:
	if r != 0 {
		goto ap
	}
	H = k
	ay = d
	az = 90
	aA = f
	aB = 0
	goto g
an:
	cF = m.Env.PyObject_GetAttr(m, k, bj)
	a = m.M
	r = cF
	goto ao
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bn = 0
	bo = Fn13513(m, d, r)
	a = m.M
	if !(bn <= bo) {
		aq = 0
		ar = d
		as = 90
		at = f
		au = bn
		T = r
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto H
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if bo != 0 {
		goto C
	}
	R = 90
	C = m.Env.PyObject_Repr(m, d)
	a = m.M
	if C == 0 {
		l = R
		goto a
	}
	cG = m.G23
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	Fn13514(m, cH, C)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		l = R
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		l = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	l = R
	goto a
am:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto I
	}
	cK = m.G11
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, bv, cL)
	a = m.M
	if cM != 0 {
		goto aq
	}
	l = 91
	goto a
I:
	bw = Fn13448(m, ao)
	a = m.M
	if bw != 0 {
		g = bw
		goto i
	}
	l = 91
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ar:
	Z = d
	aa = 91
	ab = f
	ac = g
	goto O
T:
	H = E
	ay = d
	az = 91
	aA = f
	aB = S
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	cQ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[242])))
	if bD == ap {
		goto ar
	}
	F = ap
	s = bD
	bE = b + 56
	G = g
	bF = -2147483647
	goto U
P:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bT
	bX = m.G1
	if j != 0 {
		goto as
	}
	bY = 30434
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX + bY
	cS = m.G25
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, bX+59554, b+32)
	a = m.M
	n = 0
	o = bW
	p = av
	q = j
	goto b
as:
	bY = 123923
	goto at
}
func Fn14092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var br, b, B, X, bs, bt, bu, Y, Z, w, aa, C, N, h, ab, bv int32
	var bw, bx, ac, i, by, bz, f, ad, ae, af, bA, ag, ah, k, bB, ai int32
	var aj, ak, c, bC, al, am, l, an, ao, ap, D, bD, n, aq, bE, E int32
	var O, ar, as, at, au, x, s, av, aw, ax, y, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, z, bF, P, o, bG, aH, Q, aI, R, aJ, bH, F int32
	var p, q, bI, aK, bJ, bK, bL, e, S, bM, aL, bN, bO, aM, bP, bQ int32
	var bR, bS, aN, G, aO, aP, aQ, H, T, aR, aS, aT, aU, aV, aW, bT int32
	var aX, bU, aY, bV, bW, bX, aZ, bY, bZ, b0, b1, t, a0, a1, a2, a3 int32
	var b2, b3, a4, a5, b4, b5, u, a6, U, V, v, A, g, a7, a8, a9 int32
	var ba, b6, b7, b8, b9, ca, W, bb, bc, cb, I, J, bd, be, bf, d int32
	var K, bg, bh, L, bi, bj, bk, bl, bm, j, bn, bo, bp, bq, r int32
	_, _ = bx, bL
	br = m.G0
	b = br - 48
	m.G0 = b
	if l2 == 0 {
		goto n
	}
	B = 0
	X = m.Env.PyDict_Size(m, l2)
	a = m.M
	if X < B {
		r = B
		goto b
	}
	if X == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+87)))
	if bt&4 != 0 {
		goto E
	}
	bu = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if bu == 0 {
		r = B
		goto b
	}
E:
	Y = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if Y == 0 {
		r = B
		goto b
	}
	w = Y
F:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + 1
G:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if h != 0 {
		goto H
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 66589
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, ab+76954, b)
	a = m.M
	d = C
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	if d == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bm = m.G1
	Fn13806(m, bm+39264, 115, bm+2798)
	a = m.M
	j = 0
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
o:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		r = j
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		r = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = j
b:
	m.G0 = b + 48
	return r
n:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z != 0 {
		w = Z
		goto F
	}
	r = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
I:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	f = m.Env.PyObject_VectorcallMethod(m, bz, b+24, int32(-2147483647), i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	if f == af {
		d = i
		goto a
	}
	bA = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[247])))
	k = m.Env.X_PyType_Lookup(m, ag, ah)
	a = m.M
	if k == 0 {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bB)+136))
	if ai != 0 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		c = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	c = k
q:
	bC = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[248])))
	l = m.Env.X_PyType_Lookup(m, al, am)
	a = m.M
	if l == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+136))
	if ao != 0 {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = l
	aq = an
O:
	bE = m.G43
	if aq == bE {
		goto P
	}
	x = n
	s = 0
	av = b + 28
	aw = -2147483648
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	y = Fn13804(m, x, av, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if s == ax {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	if y == aC {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(z)+92))
	P = bF
R:
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	if o == 0 {
		goto S
	}
	bG = m.G5
	if o != bG {
		goto T
	}
S:
	aH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aH != 0 {
		P = aH
		goto R
	}
	Q = 0
	F = Q
	p = Q
	q = Q
U:
	bI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if bI != 0 {
		goto V
	}
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK + 92251
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, aK+76954, b+16)
	a = m.M
	u = 0
d:
	Fn13761(m, u)
	a = m.M
	a6 = m.G1
	Fn13806(m, a6+39264, 116, a6+2798)
	a = m.M
	Fn14074(m, z, b+40, b+44, b+36)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	A = m.Env.PyTuple_FromArray(m, b+24, int32(3))
	a = m.M
	if A == 0 {
		J = v
		goto j
	}
	g = Fn13843(m, c, A, 0)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto v
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if g == 0 {
		J = v
		goto j
	}
	b6 = m.G31
	if g == b6 {
		goto w
	}
	b7 = m.G30
	if g == b7 {
		goto w
	}
	b8 = m.G5
	if g != b8 {
		goto W
	}
w:
	b9 = m.G31
	W = base.B2i32(g == b9)
X:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if W < 0 {
		J = v
		goto j
	}
	if W != 0 {
		goto Y
	}
	cb = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13834(m, cb, U, V, v)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	J = I
j:
	Fn14086(m, z, p, F, q)
	a = m.M
	d = J
	goto a
J:
	b4 = m.G4
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.Env.PyErr_SetObject(m, b5, ah)
	a = m.M
	d = i
	goto a
K:
	ak = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, k, f, ag)
	a = m.M
	if ak == 0 {
		d = i
		goto a
	}
	c = ak
	goto q
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		d = i
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = i
	goto a
L:
	b2 = m.G4
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	m.Env.PyErr_SetObject(m, b3, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto i
M:
	D = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l, f, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if D == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n = D
	aq = bD
	goto O
P:
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
Z:
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	x = E
	s = O
	av = b + 24
	aw = 1
	goto Q
T:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
ab:
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
ac:
	bH = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	F = o
	p = R
	q = bH
	goto U
V:
	e = m.Env.PyDict_Copy(m, w)
	a = m.M
	if e == 0 {
		u = 0
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bM)+64))
	if aL == 0 {
		goto ad
	}
	bN = m.G1
	bO = m.Env.Py_EnterRecursiveCall(m, bN+19374)
	a = m.M
	if bO != 0 {
		u = e
		goto d
	}
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, S, l1, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		G = aM
		goto z
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		u = e
		goto d
	}
	bQ = m.G1
	bR = m.G12
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+55649)
	a = m.M
	u = e
	goto d
z:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+92))
	H = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = F
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	if H == T {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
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
	if q == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bT = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[249])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(bU)+64))
	if aY != 0 {
		goto ae
	}
	bV = m.Env.PyObject_Call(m, c, aX, int32(0))
	a = m.M
	t = bV
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if t != 0 {
		goto af
	}
	d = 0
	goto a
ad:
	aN = m.Env.PyObject_Call(m, S, l1, e)
	a = m.M
	if aN == 0 {
		u = e
		goto d
	}
	G = aN
	goto z
ae:
	bW = m.G1
	bX = m.Env.Py_EnterRecursiveCall(m, bW+19374)
	a = m.M
	if bX != 0 {
		goto D
	}
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		t = aZ
		goto B
	}
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY != 0 {
		goto D
	}
	bZ = m.G1
	b0 = m.G12
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+55649)
	a = m.M
D:
	t = 0
	goto B
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		j = G
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		j = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = G
	goto c
Y:
	Fn13761(m, U)
	a = m.M
	Fn13761(m, V)
	a = m.M
	Fn13761(m, v)
	a = m.M
	Fn14086(m, z, p, F, q)
	a = m.M
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		j = bd
		goto c
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	j = bf
	goto c
W:
	ca = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	W = ca
	goto X
}
