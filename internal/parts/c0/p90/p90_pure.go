//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p89"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 56381
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	bB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto J
	}
	as = q + 6181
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
	bE = m.Env.PyErr_Format(m, bD, q+122397, b)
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
	Fn388(m, br+56362, 2987, br+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 56381
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30144
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, J+122397, b+32)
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
	Fn388(m, ba+56362, A, ba+2351)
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
	bu = Fn524(m, l3, l1+l2<<2, b+64, T, b+80, l2, P, bt+56381, T)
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
	as = q + 7131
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 71028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122975
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, D+122397, b)
	a = m.M
b:
	bu = m.G1
	Fn388(m, bu+71009, 3088, bu+2351)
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
	Fn388(m, br+71009, e, br+2351)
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
	by = Fn524(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, bx+71028, T)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 71028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122975
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, B+122397, b+32)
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
func Fn909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bJ, b, bK, ac, ad, at, ae, bL, bM, o, J, bN, bO, bP, K int32
	var au, f, bQ, s, bR, bS, L, bT, bU, bV, av, aw, af, bW, bX, bY int32
	var bZ, ax, g, b0, b1, b2, b3, b4, ag, ay, az, aA, aB, b5, aC, b6 int32
	var j, b7, b8, c, t, aD, aE, aF, b9, ca, u, v, aG, aH, ah, ai int32
	var aI, aJ, e, N, h, O, aj, cb, cc, p, aK, P, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, cd, ak, ce, w, aU, aV, cf, cg, ch, aW, aX int32
	var ci, al, cj, x, aY, aZ, ck, cl, cm, a0, a1, a2, a3, am, a4, k int32
	var cn, an, a5, Q, co, cp, cq, a6, i, a7, a8, cr, a9, ao, R, cs int32
	var ct, cu, ba, l, bb, cv, cw, bc, cx, cy, ap, bd, be, bf, bg, y int32
	var bh, bi, bj, bk, cz, cA, z, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var d, bu, bv, A, S, T, U, V, bw, bx, W, X, Y, Z, by, bz int32
	var B, C, D, E, F, G, bA, bB, H, aa, bC, aq, ar, bD, q, r int32
	var bE, bF, n, ab, bG, bH, bI, I int32
	var cB int64
	_, _ = bP, bV
	as = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	bK = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == as {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto b
	}
	if ac == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 104321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 122975
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, L+122397, b)
	a = m.M
b:
	bI = m.G1
	Fn388(m, bI+104268, 6508, bI+2351)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		I = n
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bG {
		I = n
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	if bH != 0 {
		I = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = n
	goto e
d:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		n = r
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		n = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto c
j:
	bD = m.G1
	Fn388(m, bD+104268, ar, bD+2351)
	a = m.M
	q = c
	r = 0
	goto d
f:
	bC = m.G1
	Fn388(m, bC+104268, aa, bC+2351)
	a = m.M
	aq = 0
	if H == aq {
		n = aq
		goto c
	}
	q = H
	r = aq
	goto d
k:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		H = E
		aa = G
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		H = E
		aa = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	H = E
	aa = G
	goto f
g:
	if C == 0 {
		H = B
		aa = D
		goto f
	}
	E = B
	F = C
	G = D
	goto k
t:
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		B = W
		C = X
		D = Z
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		B = W
		C = X
		D = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	B = W
	C = X
	D = Z
	goto g
l:
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if U == 0 {
		B = S
		C = T
		D = V
		goto g
	}
	W = S
	X = T
	Y = U
	Z = V
	goto t
v:
	bv = 0
	A = i
	S = ao
	T = bv
	U = bv
	V = a9
	goto l
a:
	bu = m.G1
	Fn388(m, bu+104268, d, bu+2351)
	a = m.M
	n = 0
	goto c
w:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	d = bs
	goto a
m:
	cn = m.G1
	an = 0
	a5 = 6514
	Q = m.Env.PyObject_Repr(m, k)
	a = m.M
	if Q == an {
		E = an
		F = k
		G = a5
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[18])))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cq = m.G17
	if cp == cq {
		i = Q
		goto M
	}
	a6 = Fn797(m, Q, co)
	a = m.M
	if a6 == 0 {
		E = an
		F = k
		G = a5
		goto k
	}
	i = a6
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	cr = m.G1
	a9 = 6514
	ao = 0
	R = m.Env.PyObject_Repr(m, f)
	a = m.M
	if R == ao {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[18])))
	ct = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cu = m.G17
	if ct == cu {
		l = R
		goto N
	}
	ba = Fn797(m, R, cs)
	a = m.M
	if ba == 0 {
		goto v
	}
	l = ba
N:
	bb = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	cx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = 25
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	be = 31
	bf = 2
	bg = 7
	y = Fn551(m, b+64, 4, cx+cy+ap, bd<<(uint(ap)%32)>>(uint(be)%32)+int32(uint32(bd)>>(uint(bf)%32))&bg|(bc<<(uint(ap)%32)>>(uint(be)%32)+int32(uint32(bc)>>(uint(bf)%32))&bg))
	a = m.M
	if y != 0 {
		goto O
	}
	A = i
	S = ao
	T = l
	U = 0
	V = a9
	goto l
P:
	am = 0
	a4 = 6512
	if e == am {
		W = c
		X = am
		Y = h
		Z = a4
		goto t
	}
	A = e
	S = c
	T = am
	U = h
	V = a4
	goto l
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		d = aC
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	a3 = 6510
	if a2 == 0 {
		bs = a3
		bt = j
		goto w
	}
	d = a3
	goto a
R:
	aX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2])))
	al = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[21])))
	cj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ci, al, cj)
	a = m.M
	if x == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		k = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
	k = x
	goto m
h:
	aB = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	aC = 6510
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[23])))
	j = Fn383(m, b6, b+64, 1)
	a = m.M
	if j == 0 {
		d = aC
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[22])))
	c = Fn385(m, j, b8)
	a = m.M
	if c == 0 {
		goto Q
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G43
	if b9 == ca {
		goto U
	}
	e = 0
	N = b + 68
	h = c
	O = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aj = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	p = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	if p == 0 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
V:
	P = m.Env.PyObject_Vectorcall(m, h, N, O, p)
	a = m.M
	if e == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if P != 0 {
		goto W
	}
	ar = 6512
	goto j
B:
	if aA == 0 {
		goto R
	}
	goto h
i:
	ax = 6509
	g = m.Env.PyObject_RichCompare(m, f, s, int32(2))
	a = m.M
	if g == 0 {
		d = ax
		goto a
	}
	b0 = m.G31
	if g == b0 {
		goto C
	}
	b1 = m.G30
	if g == b1 {
		goto C
	}
	b2 = m.G5
	if g != b2 {
		goto X
	}
C:
	b3 = m.G31
	ag = base.B2i32(g == b3)
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto D
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if ag < 0 {
		d = ax
		goto a
	}
	aA = ag
	goto B
Z:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bW = m.G35
	if af == bW {
		goto i
	}
	bX = m.G36
	if af != bX {
		goto aa
	}
	if f == s {
		goto h
	}
	goto i
ab:
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
q:
	bQ = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[17])))
	bR = m.G5
	if s != bR {
		goto Z
	}
	bS = m.G5
	if f != bS {
		goto i
	}
	goto h
r:
	if l2 != 1 {
		goto L
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	f = K
	goto q
s:
	ae = 0
	bL = m.G1
	bM = Fn524(m, l3, l1+l2<<2, b+64, ae, b+52, l2, ac, bL+104321, ae)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bM < ae {
		goto ab
	}
	if l2 != 0 {
		f = o
		goto q
	}
	if o != 0 {
		f = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 104321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 122975
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, J+122397, b+32)
	a = m.M
	goto b
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	goto s
aa:
	bY = m.G17
	if af != bY {
		goto i
	}
	if f == s {
		goto h
	}
	bZ = m.Env.PyUnicode_Equal(m, f, s)
	a = m.M
	aA = base.B2i32(bZ != 0)
	goto B
X:
	b4 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ag = b4
	goto Y
U:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
af:
	ah = 2
	ai = b + 64
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		e = v
		N = ai
		h = u
		O = ah
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		e = v
		N = ai
		h = u
		O = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = v
	N = ai
	h = u
	O = ah
	goto o
W:
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	aT = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[2])))
	ak = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[26])))
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ak, ce)
	a = m.M
	if w == 0 {
		goto ag
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		q = c
		r = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aU + 1
	q = c
	r = w
	goto d
ag:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto F
	}
	cf = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aV, cg)
	a = m.M
	if ch != 0 {
		goto ah
	}
	ar = 6513
	goto j
F:
	aW = Fn410(m, ak)
	a = m.M
	if aW != 0 {
		q = c
		r = aW
		goto d
	}
	ar = 6513
	goto j
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
S:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto G
	}
	ck = m.G11
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aZ, cl)
	a = m.M
	if cm != 0 {
		goto ai
	}
	d = 6514
	goto a
G:
	a0 = Fn410(m, al)
	a = m.M
	if a0 != 0 {
		k = a0
		goto m
	}
	d = 6514
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
O:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	cz = m.G4
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	z = Fn399(m, cA, b+60, -2147483647)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bn = 6514
	if z == 0 {
		d = bn
		goto a
	}
	bo = 0
	Fn401(m, z, bo, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		d = bn
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	br = 6514
	if bq != 0 {
		d = br
		goto a
	}
	bs = br
	bt = z
	goto w
}
func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, K, aJ, s, L, A, N, B, O, aK, aL, C, P, D, Q int32
	var t, aM, aN, aO, aP, aQ, R, E, F, S, aR, T, U, G, h, i int32
	var aS, aT, aU, aV, V, aW, W, aX, j, aY, X, aZ, a0, c, Y, a1 int32
	var H, a2, p, Z, aa, a3, a4, a5, ab, k, ac, ad, u, I, a6, a7 int32
	var a8, ae, af, a9, ba, d, ag, ah, ai, l, aj, ak, al, v, am, an int32
	var ao, ap, aq, e, f, ar, as, at, au, av, aw, ax, J, ay, n, o int32
	var az, aA, g, w, aB, aC, q, x, bb, bc, bd, y, aD, aE, z, aF int32
	var aG, aH, r int32
	var be int64
	_, _ = aO, bd
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	be = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 95080
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+122397, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aH = m.G1
	Fn936(m, aH+94968, 107, aH+740)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 95080
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30144
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, x+122397, b+32)
	a = m.M
	goto b
y:
	q = h + 2
	goto a
z:
	q = h + 3
	goto a
e:
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[29])))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if X == 0 {
		goto A
	}
	aZ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, j, W)
	a = m.M
	c = aZ
B:
	if c == 0 {
		goto f
	}
	Y = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[30])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a1, H, a2)
	a = m.M
	if p == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		k = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	k = p
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[32])))
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[33])))
	if I != a6 {
		goto D
	}
	ae = 24
E:
	af = *(*int32)(unsafe.Add(a, uint32(u+ae)))
	if af == 0 {
		goto o
	}
	a9 = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, ac, -2147483646, 0)
	a = m.M
	d = a9
F:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ai = 0
	if d != 0 {
		goto G
	}
	e = ai
	f = 0
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if f == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if e == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	ax = m.G1
	Fn936(m, ax+94968, 108, ax+740)
	a = m.M
	J = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == J {
		g = J
		goto j
	}
	n = J
	o = ay
k:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		g = n
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		g = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = g
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		r = g
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		r = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = g
	goto d
r:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
I:
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR == 0 {
		q = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto I
	}
	G = T
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = G
	i = b + 56 + G<<2
J:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if aS == 0 {
		q = h
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aT != 0 {
		goto K
	}
	q = h + 1
	goto a
v:
	aP = m.G1
	aQ = Fn1068(m, l3, L, b+64, b+56, l2, s, aP+95080)
	a = m.M
	if aQ < 0 {
		goto b
	}
	goto r
l:
	if l2 != 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aK = m.G1
	aL = Fn1068(m, l3, L, b+64, b+56, l2, s, aK+95080)
	a = m.M
	if aL < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto r
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
K:
	aU = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aU == 0 {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aV == 0 {
		goto z
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto J
	}
	goto e
A:
	a0 = m.Env.PyObject_GetAttr(m, j, W)
	a = m.M
	c = a0
	goto B
s:
	aq = 0
	e = aq
	f = aq
	goto h
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto P
	}
	a3 = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, aa, a4)
	a = m.M
	if a5 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ab = Fn943(m, H)
	a = m.M
	if ab == 0 {
		goto s
	}
	k = ab
	goto n
o:
	ba = m.Env.PyObject_VectorcallDict(m, u, ac, int32(-2147483646), int32(0))
	a = m.M
	d = ba
	goto F
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if a7&8 == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ae = a8
	goto E
G:
	l = m.Env.PySet_New(m, d)
	a = m.M
	if l == 0 {
		e = ai
		f = d
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	al = 0
	v = m.Env.PyObject_RichCompare(m, c, l, al)
	a = m.M
	if v == 0 {
		e = l
		f = al
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		n = v
		o = j
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		n = v
		o = j
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = v
	o = j
	goto k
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
	ci = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 122975
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, E+122397, b)
	a = m.M
c:
	ba = m.G1
	Fn1370(m, ba+105713, 351, ba+2711)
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
	Fn1370(m, a5+105713, h, a5+2711)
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
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[36])))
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
	I = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[39])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[37])))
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
	Fn1370(m, am+105713, 352, am+2711)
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
	X = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[35])))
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
	be = Fn1495(m, l3, l1+l2<<2, b+64, S, b+60, l2, Q, bd+106022, S)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122975
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, C+122397, b+32)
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
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[35])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[40])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[41])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[37])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[38])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[40])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[42])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[40])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[43])))
	p = m.Env.PyUnicode_Join(m, cd, d)
	a = m.M
	if p == 0 {
		r = k
		s = A
		goto b
	}
	aT = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[45])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[46]))) = l0
	v = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[47]))) = v
	D = 0
	if v != 0 {
		goto t
	}
	c = D
	d = 1
a:
	ct = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[46])))
	if be == 0 {
		goto u
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[47])))
	if c^1|base.B2i32(cv == 0) != 0 {
		C = be
		goto v
	}
	W = m.G1
	Fn3247(m, W+28680, d, W+1919)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	if bf == 0 {
		goto c
	}
	C = bf
v:
	cw = m.G1
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[46]))) = 0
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[46])))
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
	m.Env.PyErr_SetString(m, bn, bl+119885)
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
	ad = m.Env.PyImport_AddModuleRef(m, ac+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48]))) = ad
	if ad == 0 {
		c = D
		d = 1
		goto a
	}
	ae = m.G1
	af = m.Env.PyImport_AddModuleRef(m, ae+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[49]))) = af
	if af == 0 {
		c = D
		d = 1
		goto a
	}
	ag = 0
	E = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	bq = m.Env.PyObject_SetAttrString(m, bo, E+104043, bp)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G + 28685
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 60639
	ai = b + 48
	bs = m.Env.PyOS_snprintf(m, ai, int32(200), G+90976, b+ah)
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
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[50]))) = al
	if al == 0 {
		c = ak
		d = 1
		goto a
	}
	am = 0
	an = m.G1
	ao = m.Env.PyBytes_FromStringAndSize(m, an+122975, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[51]))) = ao
	if ao == 0 {
		c = am
		d = 1
		goto a
	}
	I = 0
	ap = m.G1
	aq = m.Env.PyUnicode_FromStringAndSize(m, ap+122975, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52]))) = aq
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
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ar+302256+w))))
	as = bv & 63
	at = 0
	x = m.Env.PyUnicode_DecodeUTF8(m, ar+302432+K, as, at)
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
	ax = m.Env.PyBytes_FromStringAndSize(m, aw+302432+au, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[53]))) = ax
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
	bz = *(*int32)(unsafe.Add(a, uint32(by+913508+O)))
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
	aC = Fn3240(m, 0, aB+690736, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[54]))) = aC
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
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(bx+913508+w+100))) = y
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
	aI = Fn3240(m, aF, aG+690824, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[55]))) = aI
	if aI == aH {
		goto I
	}
	aJ = m.G1
	aK = 0
	aL = Fn3240(m, aK, aJ+690844, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[56]))) = aL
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
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[57])))
	if bL == 0 {
		goto K
	}
	Q = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[59])))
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
	bR = m.Env.PyDict_GetItemString(m, R, bQ+28685)
	a = m.M
	if bR != 0 {
		goto L
	}
	aM = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[46])))
	bT = m.Env.PyDict_SetItemString(m, R, aM+28685, bS)
	a = m.M
	if bT < 0 {
		goto b
	}
L:
	e = m.G1
	S = m.G9
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62]))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))) = e + 913780
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64]))) = e + 913748
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = e + 913740
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	cD = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	aN = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = aN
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[54])))
	aF = bG
	goto j
b:
	bd = 1
	c = bd
	d = bd
	goto a
M:
	T = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[70])))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[71])))
	h = Fn3244(m, bZ, b+48, b0, 2)
	a = m.M
	if h == 0 {
		c = j
		d = 3
		goto a
	}
	aO = 3
	b1 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[69])))
	k = Fn3245(m, h, aP)
	a = m.M
	if k == 0 {
		A = h
		B = aO
		goto d
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[47])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[73])))
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[72])))
	l = Fn3245(m, i, aV)
	a = m.M
	if l == 0 {
		A = i
		B = aU
		goto d
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[47])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[75])))
	cd = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[69])))
	ce = m.Env.PyDict_SetItem(m, f, cc, cd)
	a = m.M
	if ce < a0 {
		o = f
		r = V
		s = a0
		goto e
	}
	a2 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[76])))
	cg = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[77])))
	ch = m.Env.PyDict_SetItem(m, f, cf, cg)
	a = m.M
	if ch < 0 {
		A = f
		B = V
		goto d
	}
	z = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47])))
	co = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[78])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[47])))
	cr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[81])))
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
	m.Env.PyErr_SetString(m, cA, cy+28680)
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
	Fn3437(m, bp+17157, c, bp+976)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[82])))
	L = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[88])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[89])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[84])))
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
	m.Env.PyErr_SetString(m, bw, bu+77816)
	a = m.M
	c = T
	goto a
W:
	U = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	C = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[83])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[85])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[82])))
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[86])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[87])))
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
	cc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 102489
	b8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ay = d + 6181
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
	aA = d + 30144
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, d+122397, b)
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
	Fn4407(m, aE+101986, 146, aE+2539)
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
	aI = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, k, aH+102489)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, f+122397, b+32)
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
	ay = d + 7131
	goto z
A:
	az = 1
	goto B
C:
	aA = d + 122975
	goto D
}
func Fn4685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, a6, b, d, k, l, I, n, J, o, K, p, L, q, N, r int32
	var O, s, P, t, Q, u, R, a7, a8, a9, ba, S, bb, bc, bd, be int32
	var T, bf, bg, bh, bi, U, bj, bk, bl, bm, V, bn, bo, bp, bq, W int32
	var br, bs, bt, bu, X, bv, bw, bx, by, Y, bz, bA, bB, bC, Z, bD int32
	var bE, bF, bG, aa, bH, bI, bJ, v, bK, c, w, ab, ac, x, ad, ae int32
	var af, y, ag, ah, ai, aj, z, ak, al, am, an, ao, A, ap, aq, ar int32
	var as, at, au, B, av, aw, ax, ay, az, aA, aB, C, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, D, aK, E, aL, bL, aM, bM, bN, bO, aN, bP, bQ int32
	var bR, aO, bS, bT, bU, aP, bV, bW, bX, aQ, bY, bZ, b0, aR, b1, b2 int32
	var b3, aS, b4, b5, b6, g, b7, aT, b8, b9, e, ca, aU, aV, cb, cc int32
	var cd, ce, aW, cf, F, h, aX, aY, cg, aZ, a0, i, ch, ci, cj, G int32
	var j, a1, a2, a3, a4, a5 int32
	var f, ck, cl, cm, cn, co, cp int64
	_, _, _ = ca, cd, cj
	H = 0
	a6 = m.G0
	b = a6 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	d = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == H {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 30144
	ca = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aU = e + 6181
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto B
	}
	aV = 9
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, e+122397, b)
	a = m.M
b:
	G = 0
D:
	j = *(*int32)(unsafe.Add(a, uint32(b+112+G)))
	if j == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	a3 = G + 4
	if a3 != 44 {
		G = a3
		goto D
	}
	a4 = m.G1
	Fn4407(m, a4+101986, 161, a4+2539)
	a = m.M
	a5 = 0
E:
	m.G0 = b + 160
	return a5
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 30144
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, i+122397, b+32)
	a = m.M
	goto b
a:
	ce = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aW {
		goto F
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aW + 1
F:
	F = 0
G:
	h = *(*int32)(unsafe.Add(a, uint32(b+112+F)))
	if h == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	cg = m.G5
	aZ = F + 4
	if aZ != 44 {
		F = aZ
		goto G
	}
	a5 = cg
	goto E
e:
	c = 1
	switch l2 + -2 {
	case 0:
		aD = c
		aE = c
		aF = c
		aG = c
		aH = c
		aI = c
		aJ = c
		goto p
	case 1:
		aw = c
		ax = c
		ay = c
		az = c
		aA = c
		aB = c
		goto q
	case 2:
		aq = c
		ar = c
		as = c
		at = c
		au = c
		goto r
	case 3:
		al = c
		am = c
		an = c
		ao = c
		goto s
	case 4:
		ah = c
		ai = c
		aj = c
		goto t
	case 5:
		ae = c
		af = c
		goto u
	case 6:
		ac = c
		goto v
	case 7:
		goto H
	default:
		goto y
	}
f:
	a7 = m.G1
	a8 = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, k, a7+102489)
	a = m.M
	if a8 < 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 != 0 {
		goto I
	}
	ba = m.G61
	S = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < S {
		goto J
	}
	bb = m.G61
	*(*int32)(unsafe.Add(a, uint32(bb))) = S + 1
J:
	bc = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
I:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd != 0 {
		goto K
	}
	be = m.G61
	T = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < T {
		goto L
	}
	bf = m.G61
	*(*int32)(unsafe.Add(a, uint32(bf))) = T + 1
L:
	bg = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
K:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bh != 0 {
		goto M
	}
	bi = m.G61
	U = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < U {
		goto N
	}
	bj = m.G61
	*(*int32)(unsafe.Add(a, uint32(bj))) = U + 1
N:
	bk = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
M:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bl != 0 {
		goto O
	}
	bm = m.G61
	V = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < V {
		goto P
	}
	bn = m.G61
	*(*int32)(unsafe.Add(a, uint32(bn))) = V + 1
P:
	bo = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
O:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bp != 0 {
		goto Q
	}
	bq = m.G61
	W = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < W {
		goto R
	}
	br = m.G61
	*(*int32)(unsafe.Add(a, uint32(br))) = W + 1
R:
	bs = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bt != 0 {
		goto S
	}
	bu = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < X {
		goto T
	}
	bv = m.G61
	*(*int32)(unsafe.Add(a, uint32(bv))) = X + 1
T:
	bw = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bw
S:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bx != 0 {
		goto U
	}
	by = m.G61
	Y = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Y {
		goto V
	}
	bz = m.G61
	*(*int32)(unsafe.Add(a, uint32(bz))) = Y + 1
V:
	bA = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bB != 0 {
		goto W
	}
	bC = m.G61
	Z = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Z {
		goto X
	}
	bD = m.G61
	*(*int32)(unsafe.Add(a, uint32(bD))) = Z + 1
X:
	bE = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
W:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bF != 0 {
		goto Y
	}
	bG = m.G61
	aa = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aa {
		goto Z
	}
	bH = m.G61
	*(*int32)(unsafe.Add(a, uint32(bH))) = aa + 1
Z:
	bI = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bI
Y:
	if 1 < uint32(l2) {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bJ == 0 {
		a0 = l2
		goto o
	}
	v = l2 + 1
	if v == 2 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+112+v<<2)))
	if bK == 0 {
		a0 = v
		goto o
	}
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	goto f
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	goto g
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	goto h
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	goto i
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	goto l
n:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	goto m
x:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	goto n
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aK + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aL + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if aJ == 0 {
		goto al
	}
	bL = m.G61
	aM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aM {
		goto am
	}
	bM = m.G61
	*(*int32)(unsafe.Add(a, uint32(bM))) = aM + 1
am:
	bN = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
al:
	if aI == 0 {
		goto an
	}
	bO = m.G61
	aN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aN {
		goto ao
	}
	bP = m.G61
	*(*int32)(unsafe.Add(a, uint32(bP))) = aN + 1
ao:
	bQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
an:
	if aG == 0 {
		goto ap
	}
	bR = m.G61
	aO = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aO {
		goto aq
	}
	bS = m.G61
	*(*int32)(unsafe.Add(a, uint32(bS))) = aO + 1
aq:
	bT = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bT
ap:
	if aF == 0 {
		goto ar
	}
	bU = m.G61
	aP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aP {
		goto as
	}
	bV = m.G61
	*(*int32)(unsafe.Add(a, uint32(bV))) = aP + 1
as:
	bW = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
ar:
	if aD == 0 {
		goto at
	}
	bX = m.G61
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aQ {
		goto au
	}
	bY = m.G61
	*(*int32)(unsafe.Add(a, uint32(bY))) = aQ + 1
au:
	bZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
at:
	if aE == 0 {
		goto av
	}
	b0 = m.G61
	aR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aR {
		goto aw
	}
	b1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b1))) = aR + 1
aw:
	b2 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
av:
	if aH == 0 {
		goto ax
	}
	b3 = m.G61
	aS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aS {
		goto ay
	}
	b4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b4))) = aS + 1
ay:
	b5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b5
ax:
	b6 = m.G61
	g = *(*int32)(unsafe.Add(a, uint32(b6)))
	if g < 1073741824 {
		goto az
	}
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
w:
	b9 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	aD = ay
	aE = ax
	aF = az
	aG = aA
	aH = aw
	aI = aB
	aJ = 0
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
	aB = 0
	goto q
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	aq = al
	ar = am
	as = an
	at = ao
	au = 0
	goto r
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	al = ah
	am = ai
	an = aj
	ao = 0
	goto s
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	ah = ae
	ai = af
	aj = 0
	goto t
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	ae = ac
	af = 0
	goto u
H:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	ac = 0
	goto v
az:
	aT = m.G61
	*(*int32)(unsafe.Add(a, uint32(aT))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	if g == 1073741823 {
		goto w
	}
	b8 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b8))) = g + 2
	goto w
z:
	aU = e + 7131
	goto A
B:
	aV = 2
	goto C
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
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	cu = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 102489
	b3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aL = e + 6181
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
	aN = e + 30144
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, e+122397, b)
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
	Fn4407(m, aY+98350, 475, aY+2539)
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
	Fn4407(m, bj+98350, f, bj+2539)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[100])))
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
	bz = Fn4667(m, l3, l1+l2<<2, b+64, b+96, l2, F, by+102489)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122975
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, j+122397, b+32)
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
	aL = e + 7131
	goto C
D:
	aM = 1
	goto E
F:
	aN = e + 122975
	goto G
H:
	b8 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[101])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[102])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[103])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[104])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[105])))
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
	b2 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[107])))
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
	bv = Fn6186(m, l3, l1+l2<<2, b+64, 0, b+80, ac, H, bu+48707, ad)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 48707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30144
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, C+122397, b+32)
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
	Fn6074(m, bs+48680, 137, bs+1616)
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
	Fn6074(m, bb+48680, 157, bb+1616)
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
	bP = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[108])))
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[109])))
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
	h = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[110])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 48707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30144
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, x+122397, b)
	a = m.M
	goto e
c:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[108])))
	Q = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[112])))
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
	Fn6074(m, a8+48680, 158, a8+1616)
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
func Fn6540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a4, b, a5, F, G, Q, a6, a7, k, x, a8, a9, ba, y, R int32
	var c, z, l, S, bb, bc, bd, A, be, bf, bg, T, U, V, p, bh int32
	var bi, f, W, X, bj, bk, bl, bm, Y, Z, aa, ab, ac, ad, bn, bo int32
	var g, ae, af, bp, bq, br, bs, ag, ah, ai, aj, n, ak, bt, bu, bv int32
	var al, H, bw, bx, B, am, an, ao, ap, I, aq, ar, by, bz, h, as int32
	var at, bA, bB, bC, bD, au, av, aw, ax, i, ay, bE, bF, bG, az, aA int32
	var aB, bH, bI, t, aC, aD, bJ, bK, C, aE, aF, aG, aH, aI, aJ, J int32
	var aK, bL, bM, bN, bO, q, o, aL, bP, bQ, bR, aM, bS, bT, D, aN int32
	var aO, aP, aQ, K, L, j, aR, aS, aT, N, O, aU, aV, u, v, aW int32
	var aX, d, e, aY, r, s, aZ, a0, E, a1, a2, a3, w int32
	var bU int64
	_, _, _, _, _, _ = ba, bd, bg, bv, bG, bR
	P = 0
	a4 = m.G0
	b = a4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	a5 = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	if l3 == P {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A + 77174
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A + 122975
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, A+122397, b+64)
	a = m.M
c:
	a3 = m.G1
	Fn6319(m, a3+77099, 511, a3+2662)
	a = m.M
	w = 0
d:
	m.G0 = b + 128
	return w
e:
	if r == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		w = s
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		w = s
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		w = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = s
	goto d
a:
	aY = m.G1
	Fn6319(m, aY+77099, e, aY+2662)
	a = m.M
	r = d
	s = 0
	goto e
B:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
C:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	f = m.Env.PyObject_VectorcallMethod(m, bi, b+120, int32(-2147483647), p)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if f != 0 {
		goto D
	}
	d = p
	e = 512
	goto a
E:
	if k == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if l != 0 {
		goto B
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 74599
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, S+76502, b)
	a = m.M
	d = 0
	e = 512
	goto a
j:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	c = y
	goto g
k:
	a6 = m.G1
	a7 = Fn6475(m, l3, l1+l2<<2, b+120, b+116, l2, F, a6+77174)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 < 0 {
		goto E
	}
	if l2 != 0 {
		c = k
		goto g
	}
	if k != 0 {
		c = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x + 77174
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x + 122975
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, x+122397, b+96)
	a = m.M
	goto c
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	goto k
D:
	bj = m.G31
	if f == bj {
		goto m
	}
	bk = m.G30
	if f == bk {
		goto m
	}
	bl = m.G5
	if f != bl {
		goto H
	}
m:
	bm = m.G31
	Z = base.B2i32(f == bm)
I:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if Z == 0 {
		goto J
	}
	j = 0
b:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS <= 1073741823 {
		goto K
	}
	r = j
	s = aR
	goto e
h:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		d = p
		e = u
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		d = p
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = p
	e = u
	goto a
H:
	Y = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto I
	}
	u = 512
	v = f
	goto h
L:
	N = 516
	O = 0
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		d = O
		e = N
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		d = O
		e = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = O
	e = N
	goto a
J:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
M:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bo, b+120, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if g == 0 {
		d = 0
		e = 513
		goto a
	}
	bp = m.G31
	if g == bp {
		goto p
	}
	bq = m.G30
	if g == bq {
		goto p
	}
	br = m.G5
	if g != br {
		goto N
	}
p:
	bs = m.G31
	ah = base.B2i32(g == bs)
O:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if ah == 0 {
		goto P
	}
	n = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if n != 0 {
		goto Q
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 74599
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, ak+76502, b+48)
	a = m.M
	d = 0
	e = 514
	goto a
N:
	ag = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ag {
		ah = ag
		goto O
	}
	u = 513
	v = g
	goto h
i:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	j = K
	goto b
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
R:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bz, b+120, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if h != 0 {
		goto S
	}
	d = 0
	e = 515
	goto a
Q:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
T:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	B = m.Env.PyObject_VectorcallMethod(m, bx, b+120, int32(-2147483647), H)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if B == 0 {
		d = H
		e = 514
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(ao <= 1073741823) {
		j = 0
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	I = 0
	if ap == I {
		K = I
		L = B
		goto i
	}
	j = I
	goto b
S:
	bA = m.G31
	if h == bA {
		goto t
	}
	bB = m.G30
	if h == bB {
		goto t
	}
	bC = m.G5
	if h != bC {
		goto U
	}
t:
	bD = m.G31
	av = base.B2i32(h == bD)
V:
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
	if av == 0 {
		goto W
	}
	i = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if i != 0 {
		goto X
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 74599
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ay+76502, b+32)
	a = m.M
Y:
	d = 0
	e = 516
	goto a
U:
	au = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= au {
		av = au
		goto V
	}
	u = 515
	v = h
	goto h
W:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	bN = m.G6
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	q = Fn6312(m, bO, b+124, -2147483647)
	a = m.M
	if q != 0 {
		goto Z
	}
	d = aK
	e = 518
	goto a
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI <= 1073741823 {
		goto ab
	}
	j = 0
	goto b
X:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
ad:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bI, b+120, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if t == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	C = m.Env.PyObject_VectorcallMethod(m, bK, b+120, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if C != 0 {
		goto aa
	}
	goto Y
ab:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	J = 0
	if aJ == J {
		K = J
		L = C
		goto i
	}
	j = J
	goto b
Z:
	o = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if o != 0 {
		goto ae
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 74599
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, aL+76502, b+16)
	a = m.M
af:
	d = q
	e = 521
	goto a
ag:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		j = q
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		j = q
		goto b
	}
	K = q
	L = D
	goto i
ae:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	D = m.Env.PyObject_VectorcallMethod(m, bT, b+120, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if D != 0 {
		goto ag
	}
	goto af
K:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	r = j
	s = aT
	goto e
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
	bl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	b2 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[121])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 54711
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30144
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, D+122397, b)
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
	Fn8197(m, bj+54690, 28, bj+2042)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 54711
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 30144
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, N+122397, b+32)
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
	bF = m.Env.Py_EnterRecursiveCall(m, bE+19140)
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
	m.Env.PyErr_SetString(m, bJ, bH+55227)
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
	Fn8197(m, a8+54690, z, a8+2042)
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
	bs = Fn8286(m, l3, ag, b+56, b+72, l2, C, br+54711)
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
	bn = Fn8286(m, l3, ag, b+56, b+72, l2, C, bm+54711)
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
	Fn8197(m, aG+54690, 32, aG+2042)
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
func Fn8592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bz, b, af, ag, e, L, bA, r, N, ah, ai, O, bB, bC, aj int32
	var ak, al, P, Q, R, S, am, T, an, U, bD, ao, ap, aq, V, ar int32
	var bE, W, as, at, bF, au, bG, av, bH, aw, s, ax, bI, ay, bJ, az int32
	var t, aA, bK, aB, bL, aC, u, aD, X, Y, aE, bM, aF, aG, Z, i int32
	var j, bN, bO, bP, bQ, aH, aa, aI, bR, aJ, bS, bT, bU, v, bV, aK int32
	var bW, ab, bX, k, l, n, aL, w, ac, aM, bY, aN, aO, f, bZ, x int32
	var b0, b1, b2, b3, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, y, z int32
	var g, A, b4, c, b5, aY, B, aZ, a0, o, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, h, C, bb, bc, D, bd, be, E, bf, bg, F, bh int32
	var bi, bj, bk, p, G, b6, b7, b8, bl, b9, ca, cb, H, bm, bn, I int32
	var bo, bp, J, bq, br, K, bs, bt, bu, bv, bw, q int32
	var bx, cc, cd, ad, by int64
	_, _, _, _ = bZ, b2, b8, cb
	ae = 0
	bz = m.G0
	b = bz - 144
	m.G0 = b
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	af = 1
	if af < l2 {
		goto x
	}
	ag = af
y:
	e = m.Env.PyTuple_FromArray(m, l1+4, ag+-1)
	a = m.M
	if e == 0 {
		q = ae
		goto b
	}
	L = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	cc = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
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
	if l2 == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
z:
	ai = 1
	if l2 < ai {
		goto B
	}
	O = ai
C:
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+87)))
	if bC&4 == 0 {
		goto D
	}
	aj = 2
	ak = l1 + l2<<(uint(aj)%32)
	al = O << (uint(aj) % 32)
	P = b + 80 + al
	Q = 0
E:
	R = Q << 2
	S = *(*int32)(unsafe.Add(a, uint32(l3+16+R)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if am == 0 {
		goto F
	}
	T = P + 4
	an = am
	U = b + 112 + al
G:
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	if bD == S {
		goto H
	}
	ao = 4
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if ap != 0 {
		T = T + ao
		an = ap
		U = U + ao
		goto G
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aq = Fn8593(m, S, b+80, P, b+140)
	a = m.M
	if aq != 1 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(ak+R)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+112+bE<<2))) = V
K:
	at = Q + 1
	if at != r {
		Q = at
		goto E
	}
L:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if au != 0 {
		s = au
		goto M
	}
	bG = m.G30
	av = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < av {
		goto N
	}
	bH = m.G30
	*(*int32)(unsafe.Add(a, uint32(bH))) = av + 1
N:
	aw = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	s = aw
M:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ax != 0 {
		t = ax
		goto O
	}
	bI = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ay {
		goto P
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ay + 1
P:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	t = az
O:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA != 0 {
		u = aA
		goto Q
	}
	bK = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aB {
		goto R
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aB + 1
R:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	u = aC
Q:
	if 0 < l2 {
		k = u
		l = s
		n = t
		goto d
	}
	aD = (1 - l2) & 3
	if aD == 0 {
		Z = l2
		goto S
	}
	X = l2
	Y = b + 112 + l2<<2
	aE = aD
T:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bM == 0 {
		p = X
		goto e
	}
	aF = X + 1
	aG = aE + -1
	if aG != 0 {
		X = aF
		Y = Y + 4
		aE = aG
		goto T
	}
	Z = aF
S:
	if uint32(l2+2) < 3 {
		k = u
		l = s
		n = t
		goto d
	}
	i = Z
	j = b + 112 + Z<<2
U:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if bN == 0 {
		p = i
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bO != 0 {
		goto V
	}
	p = i + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 91586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 122975
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, G+122397, b+32)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if J == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bw = m.G1
	Fn8507(m, bw+91543, 27, bw+2636)
	a = m.M
	q = ae
b:
	m.G0 = b + 144
	return q
x:
	ag = l2
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl + 91586
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, bl+122931, b+64)
	a = m.M
	goto c
X:
	p = i + 2
	goto e
Y:
	p = i + 3
	goto e
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bj {
		q = h
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		q = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = h
	goto b
r:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	h = ba
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if z == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a5 + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	if A == 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a6 + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		h = c
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		h = c
		goto a
	}
	a9 = d
	ba = c
	goto r
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto n
o:
	a1 = m.G1
	Fn8507(m, a1+91543, 27, a1+2636)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		h = 0
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	a4 = 0
	if a3 != 0 {
		h = a4
		goto a
	}
	a9 = o
	ba = a4
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aU + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aV + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + 1
ae:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	g = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	A = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[128])))
	c = m.Env.X_PyObject_GC_New(m, b4)
	a = m.M
	if c == 0 {
		o = d
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	b5 = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5 + 5303
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
af:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(B)
	by = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = by
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	if g == B {
		goto Z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a0 + 1
	goto n
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aP = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aP != 0 {
		d = aP
		goto u
	}
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		o = aQ
		goto o
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	o = aS
	goto o
I:
	if aq != -1 {
		goto W
	}
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 91586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122975
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, x+122397, b)
	a = m.M
	goto f
d:
	aL = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[129])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[130])))
	if aM < 1 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bY != 28 {
		goto v
	}
	aN = m.G1
	aO = aM + -1
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[130]))) = aO
	f = *(*int32)(unsafe.Add(a, uint32(aN+948836+aO<<2)+412))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(f))) = ad
	bZ = m.Env.PyObject_Init(m, f, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	d = f
	goto u
p:
	if l2 < 1 {
		goto ah
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bR = m.G30
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aJ {
		goto aj
	}
	bS = m.G30
	*(*int32)(unsafe.Add(a, uint32(bS))) = aJ + 1
aj:
	bT = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	bU = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(bU)))
	if v < 1073741824 {
		goto ak
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
w:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	bX = m.G30
	k = ab
	l = bX
	n = ab
	goto d
B:
	O = l2
	goto C
D:
	bF = Fn8594(m, l3, b+80, b+112, O, r)
	a = m.M
	if bF < 0 {
		goto c
	}
	goto L
H:
	W = *(*int32)(unsafe.Add(a, uint32(ak+R)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
al:
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	goto K
V:
	bP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bP == 0 {
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bQ == 0 {
		goto Y
	}
	aH = i + 4
	if aH != 1 {
		i = aH
		j = j + 16
		goto U
	}
	k = u
	l = s
	n = t
	goto d
ak:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	if v == 1073741823 {
		goto w
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = v + 2
	goto w
}
func Fn9431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, d, bA, t, T, U, aj, V, ak, W, al, X, am, Y, bB int32
	var bC, an, bD, ao, bE, ap, u, aq, bF, ar, bG, as, v, at, bH, w int32
	var au, x, av, bI, y, aw, z, ax, bJ, A, ay, B, az, bK, aA, bL int32
	var aB, C, aC, bM, aD, bN, aE, D, aF, bO, aG, bP, aH, E, bQ, Z int32
	var bR, aa, F, aI, aJ, G, aK, ab, ac, ad, aL, ae, aM, bS, aN, bT int32
	var aO, aP, bU, aQ, bV, aR, aS, bW, H, aT, bX, I, aU, bY, J, aV int32
	var bZ, e, b0, aW, b1, aX, b2, K, o, b3, aY, aZ, b4, b5, b6, f int32
	var g, h, i, j, k, l, n, a0, L, af, ag, a1, b7, a2, a3, N int32
	var b8, b9, a4, a5, a6, a7, c, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, ca, p, cb, cc, cd, ce, cf, O, bi, bj, q, bk, bl, bm, bn int32
	var bo, bp, r, ah, P, bq, br, bs, bt, Q, cg, ch, ci, R, ai, S int32
	var bu, bv, bw, bx, by int32
	var s, cj, ck, cl, cm, cn int64
	_, _, _, _ = b3, b6, b8, ci
	bz = m.G0
	b = bz - 160
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	d = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	cj = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == 0 {
		goto g
	}
	t = 0
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < t {
		R = t
		goto c
	}
	if T == 0 {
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
		goto k
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 10549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	b3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	aY = o + 6181
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto v
	}
	aZ = 4
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, o+122397, b)
	a = m.M
	R = 0
c:
	ai = R
x:
	S = *(*int32)(unsafe.Add(a, uint32(b+112+ai)))
	if S == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
d:
	bw = ai + 4
	if bw != 40 {
		ai = bw
		goto x
	}
	bx = m.G1
	Fn8947(m, bx+10515, 1386, bx+918)
	a = m.M
	by = 0
y:
	m.G0 = b + 160
	return by
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 10549
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 30144
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Q+122397, b+32)
	a = m.M
	R = t
	goto c
a:
	a0 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[138])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[139])))
	if a1 < 1 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b7 != 168 {
		goto m
	}
	a2 = m.G1
	a3 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[139]))) = a3
	N = *(*int32)(unsafe.Add(a, uint32(a2+952004+a3<<2)+uint32(_consts[140])))
	base.MemoryFill(m, N, int32(0), int32(168))
	b8 = m.Env.PyObject_Init(m, N, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, N)
	a = m.M
	c = N
z:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ag
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a8 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8 + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = af
	a9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a9 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a9 + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ba + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = h
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bb + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = j
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bd + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bf + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + 1
J:
	ca = m.G2
	p = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[142])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	O = Fn9271(m, cb, ca+5630, cc, c, cd, ce, cf)
	a = m.M
	if O == 0 {
		q = c
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		r = O
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj == 0 {
		bo = O
		bp = c
		goto n
	}
	r = O
b:
	ah = 0
K:
	P = *(*int32)(unsafe.Add(a, uint32(b+112+ah)))
	if P == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	bs = ah + 4
	if bs != 40 {
		ah = bs
		goto K
	}
	by = r
	goto y
g:
	aa = 0
	switch l2 + -2 {
	case 0:
		ab = aa
		ac = aa
		goto o
	case 1:
		aJ = aa
		goto p
	case 2:
		goto L
	default:
		goto s
	}
h:
	Y = 0
	bB = m.G1
	bC = Fn9245(m, l3, l1+l2<<2, b+64, Y, b+112, l2, T, bB+10549, Y)
	a = m.M
	if bC < Y {
		R = t
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an != 0 {
		u = an
		goto M
	}
	bD = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ao {
		goto N
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ao + 1
N:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	u = ap
M:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aq != 0 {
		v = aq
		goto O
	}
	bF = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ar {
		goto P
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ar + 1
P:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	v = as
O:
	at = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if at != 0 {
		x = at
		goto Q
	}
	bH = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[137])))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	x = w
Q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		z = av
		goto S
	}
	bI = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[137])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	z = y
S:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ax != 0 {
		B = ax
		goto U
	}
	bJ = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[137])))
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ay + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	B = A
U:
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if az != 0 {
		C = az
		goto W
	}
	bK = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aA {
		goto X
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aA + 1
X:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	C = aB
W:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aC != 0 {
		D = aC
		goto Y
	}
	bM = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aD {
		goto Z
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aD + 1
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	D = aE
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF != 0 {
		E = aF
		goto aa
	}
	bO = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aG {
		goto ab
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aG + 1
ab:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	E = aH
aa:
	if 1 < uint32(l2) {
		f = E
		g = u
		h = v
		i = x
		j = z
		k = B
		l = C
		n = D
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bQ == 0 {
		bt = l2
		goto l
	}
	Z = l2 + 1
	if Z == 2 {
		f = E
		g = u
		h = v
		i = x
		j = z
		k = B
		l = C
		n = D
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+112+Z<<2)))
	if bR == 0 {
		bt = Z
		goto l
	}
	f = E
	g = u
	h = v
	i = x
	j = z
	k = B
	l = C
	n = D
	goto a
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	goto h
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	goto i
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	goto j
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto k
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	if ab != 0 {
		aP = ab
		goto ai
	}
	bS = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aN {
		goto aj
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aN + 1
aj:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = aO
ai:
	if ac != 0 {
		aS = ac
		goto ak
	}
	bU = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aQ {
		goto al
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aQ + 1
al:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	aS = aR
ak:
	bW = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[137])))
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	bX = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[137])))
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	bY = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[137])))
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	bZ = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if e < 1073741824 {
		goto ap
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
aq:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
q:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	f = K
	g = aP
	h = aS
	i = H
	j = I
	k = J
	l = K
	n = K
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	ab = G
	ac = aJ
	goto o
L:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	aJ = F
	goto p
at:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	if 1073741821 < e {
		goto q
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = e + 3
	goto q
ap:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	if e != 1073741823 {
		goto at
	}
	goto aq
t:
	aY = o + 7131
	goto u
v:
	aZ = 2
	goto w
n:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	r = bo
	goto b
e:
	bk = m.G1
	Fn8947(m, bk+10515, 1386, bk+918)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		r = 0
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	bn = 0
	if bm != 0 {
		r = bn
		goto b
	}
	bo = bn
	bp = q
	goto n
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+152))
	a4 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if a4 != 0 {
		c = a4
		goto z
	}
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		q = a5
		goto e
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	q = a7
	goto e
}
func Fn10251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bd, c, be, J, K, Z, bf, bg, l, w, bh, bi, bj, x, aa int32
	var f, bk, ab, bl, ac, bm, y, bn, bo, bp, ad, ae, bq, d, p, br int32
	var af, bs, ag, bt, bu, b, q, bv, ah, bw, bx, L, ai, by, aj, ak int32
	var bz, al, am, bA, r, N, an, O, ao, ap, aq, ar, s, as, P, Q int32
	var R, bB, bC, S, at, bD, bE, bF, bG, bH, au, bI, bJ, T, av, bK int32
	var z, U, A, bL, bM, V, aw, bN, B, ax, bO, bP, bQ, ay, bR, bS int32
	var bT, bU, i, bV, bW, bX, bY, bZ, C, az, aA, b0, b1, t, aB, D int32
	var j, b2, b3, b4, b5, b6, E, aC, aD, k, e, aE, aF, aG, aH, aI int32
	var b7, b8, F, b9, ca, u, aJ, aK, aL, n, cb, cc, cd, aM, aN, aO int32
	var G, W, ce, cf, cg, aP, aQ, ch, ci, h, aR, aS, aT, aU, aV, cj int32
	var ck, H, aW, X, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var g, a9, v, ba, bb, bc, I int32
	var cl int64
	var cm, cn, o float64
	_, _ = bj, bp
	Y = 0
	bd = m.G0
	c = bd - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	be = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cl
	if l3 == Y {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 74359
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 122975
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+122397, c)
	a = m.M
e:
	bc = m.G1
	Fn10022(m, bc+74249, 462, bc+1667)
	a = m.M
	I = 0
j:
	m.G0 = c + 80
	return I
o:
	p = 463
	if d == 0 {
		g = p
		goto b
	}
	br = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[147])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ag == 0 {
		goto C
	}
	bt = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, f, af)
	a = m.M
	b = bt
D:
	if b == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G35
	if q != bv {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = m.G35
	if ah != bw {
		goto F
	}
	cm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ge(cm, cn) == 0 {
		goto c
	}
	e = 1
a:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	if e == 0 {
		goto G
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aI
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b8
	F = 464
	b9 = m.G25
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	u = Fn10021(m, ca, c+68, -2147483647)
	a = m.M
	if u == aI {
		g = F
		goto b
	}
	aJ = 0
	Fn10055(m, u, aJ, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		g = F
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		g = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = F
b:
	a9 = m.G1
	Fn10022(m, a9+74249, g, a9+1667)
	a = m.M
	v = 0
r:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		I = v
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		I = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = v
	goto j
H:
	bq = m.Env.PyObject_GetAttr(m, f, ab)
	a = m.M
	d = bq
	goto o
I:
	if l == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
h:
	bk = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[149])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ac == 0 {
		goto H
	}
	bm = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	d = bm
	goto o
m:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		f = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
	f = x
	goto h
n:
	bf = m.G1
	bg = Fn10194(m, l3, l1+l2<<2, c+64, c+60, l2, J, bf+74359)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bg < 0 {
		goto I
	}
	if l2 != 0 {
		f = l
		goto h
	}
	if l != 0 {
		f = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 74359
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 122975
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, w+122397, c+32)
	a = m.M
	goto e
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	goto n
C:
	bu = m.Env.PyObject_GetAttr(m, f, af)
	a = m.M
	b = bu
	goto D
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if b == 0 {
		g = p
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a7 {
		g = p
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	if a8 != 0 {
		g = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = p
	goto b
d:
	if k < 0 {
		goto g
	}
	e = k
	goto a
t:
	j = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if j == 0 {
		goto g
	}
	b2 = m.G31
	if j == b2 {
		goto u
	}
	b3 = m.G30
	if j == b3 {
		goto u
	}
	b4 = m.G5
	if j != b4 {
		goto K
	}
u:
	b5 = m.G31
	E = base.B2i32(j == b5)
L:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		k = E
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		k = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = E
	goto d
i:
	e = int32(uint32(D^-1) >> 31)
	goto a
k:
	if t != 0 {
		goto M
	}
	e = 1
	goto a
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = b0 - b1
	goto k
f:
	i = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if i == 0 {
		goto g
	}
	bV = m.G31
	if i == bV {
		goto v
	}
	bW = m.G30
	if i == bW {
		goto v
	}
	bX = m.G5
	if i != bX {
		goto O
	}
v:
	bY = m.G31
	C = base.B2i32(i == bY)
P:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		k = C
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		k = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = C
	goto d
Q:
	bQ = m.G38
	if q != bQ {
		goto f
	}
	if d != b {
		goto R
	}
	e = 1
	goto a
S:
	bO = m.G38
	if av != bO {
		goto f
	}
	bP = Fn10252(m, d, b)
	a = m.M
	e = bP
	goto a
c:
	e = 0
	goto a
E:
	bz = m.G36
	if q != bz {
		goto T
	}
	al = 1
	if d == b {
		e = al
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = m.G36
	if am != bA {
		goto U
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != N {
		goto V
	}
	s = int32(uint32(r) >> 3)
W:
	if s == 0 {
		e = al
		goto a
	}
	if s == 1 {
		goto N
	}
	as = s<<2 + 8
	P = s
	Q = d + as
	R = b + as
X:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	S = bB - bC
	if uint32(P) < 2 {
		t = S
		goto k
	}
	at = -4
	if S == 0 {
		P = P + -1
		Q = Q + at
		R = R + at
		goto X
	}
	t = S
	goto k
F:
	bx = m.G36
	if ah != bx {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(L) {
		goto Y
	}
	ai = 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ge(o, base.F64_convert_i32_s(by*(ai-L&3))) == 0 {
		goto c
	}
	e = ai
	goto a
Y:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto Z
	}
	if base.F64_ge(o, float64(0)) == 0 {
		goto c
	}
	e = 1
	goto a
Z:
	aj = L & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto aa
	}
	ak = 1
	if uint32(ak) < uint32(aj) {
		e = ak
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto t
aa:
	if aj == 0 {
		goto c
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto t
	}
	e = 1
	goto a
T:
	bF = m.G17
	if q != bF {
		goto ab
	}
	if d != b {
		goto ac
	}
	e = 1
	goto a
U:
	bD = m.G35
	if am != bD {
		goto f
	}
	bE = Fn10236(m, d, b)
	a = m.M
	k = bE
	goto d
V:
	an = 3
	O = r & an
	ao = N & an
	if !(uint32(O) <= uint32(ao)) {
		D = -1
		goto i
	}
	if !(uint32(ao) <= uint32(O)) {
		D = 1
		goto i
	}
	ap = 3
	aq = int32(uint32(r) >> (uint(ap) % 32))
	ar = (aq - int32(uint32(N)>>(uint(ap)%32))) * (1 - O)
	if ar != 0 {
		D = ar
		goto i
	}
	s = aq
	goto W
ab:
	bJ = m.G37
	if q != bJ {
		goto Q
	}
	T = 1
	if d == b {
		e = T
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = m.G37
	if av != bK {
		goto S
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z < U {
		goto ad
	}
	A = U
ae:
	if A != 0 {
		goto af
	}
	if z == 0 {
		goto c
	}
	e = T
	goto a
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = m.G17
	if bG != bH {
		goto f
	}
	au = m.Env.PyUnicode_Compare(m, d, b)
	a = m.M
	if au != -1 {
		goto ag
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		goto g
	}
ag:
	e = int32(uint32(au^-1) >> 31)
	goto a
af:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	V = bL - bM
	if A < 2 {
		B = V
		goto w
	}
	if V != 0 {
		B = V
		goto w
	}
	aw = 16
	bN = m.Env.Memcmp(m, d+aw, b+aw, A)
	a = m.M
	B = bN
w:
	if B != 0 {
		goto ah
	}
	ax = z - U
ai:
	if -1 < ax {
		e = T
		goto a
	}
	goto c
ad:
	A = z
	goto ae
ah:
	ax = B
	goto ai
R:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = m.G38
	if ay == bR {
		bS = Fn10253(m, d, b)
		a = m.M
		e = bS
		goto a
	}
	bT = m.G37
	if ay != bT {
		goto f
	}
	bU = Fn10254(m, d, b)
	a = m.M
	e = bU
	goto a
O:
	bZ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	C = bZ
	goto P
M:
	if r&2 != 0 {
		goto aj
	}
	aB = t
ak:
	D = aB
	goto i
aj:
	aB = 0 - t
	goto ak
K:
	b6 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	E = b6
	goto L
G:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		cb = m.G1
		cc = m.G6
		cd = *(*int32)(unsafe.Add(a, uint32(cc)))
		m.Env.PyErr_SetString(m, cd, cb+54429)
		a = m.M
		g = 465
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	aN = c + 68
	aO = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[150])))
	W = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[151])))
	if W != ce {
		goto am
	}
	aP = 24
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(G+aP)))
	if aQ == 0 {
		goto x
	}
	ch = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, aN, -2147483646, 0)
	a = m.M
	h = ch
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	aT = 465
	if h == 0 {
		g = aT
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
ap:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aV
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	H = m.Env.PyObject_VectorcallMethod(m, ck, c+64, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto l
	}
	X = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		aY = X
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX
aq:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if H == 0 {
		g = aT
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		v = a2
		goto r
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	v = a4
	goto r
x:
	ci = m.Env.PyObject_VectorcallDict(m, G, aN, int32(-2147483646), int32(0))
	a = m.M
	h = ci
	goto ao
am:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(W)+85)))
	if cf&8 == 0 {
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)+28))
	aP = cg
	goto an
}
func Fn11043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, U, br, V, J, K, W, L, X, bs, bt, Y, w, Z, N int32
	var bu, x, bv, bw, bx, y, aa, ab, z, ac, O, P, ad, A, ae, d int32
	var by, af, c, bz, ag, bA, p, bB, ah, ai, aj, bC, bD, bE, B, ak int32
	var al, am, bF, q, an, ao, bG, ap, bH, C, bI, bJ, bK, aq, r, bL int32
	var bM, i, ar, as, bN, bO, Q, R, at, au, av, aw, h, j, ax, ay int32
	var bP, bQ, bR, o, az, D, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var bS, aK, bT, aL, bU, bV, e, aM, aN, aO, bW, bX, E, aP, S, aQ int32
	var aR, aS, aT, aU, bY, aV, bZ, aW, b0, b1, s, aX, aY, b2, b3, aZ int32
	var b4, a0, b5, b6, f, a1, a2, b7, b8, F, a3, T, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, u, bc, bd, be, k, n, l, bf, bg, bh, bi, G int32
	var bj, bk, g, bl, t, H, bm, bn, I, bo, bp, v int32
	var b9 int64
	_, _, _ = bx, bB, bE
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	b9 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto g
	}
	if J == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 111673
	bB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ah = p + 6181
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto I
	}
	ai = 2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto K
	}
	aj = p + 30144
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, p+122397, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	am = m.G1
	Fn10781(m, am+111164, 877, am+884)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
q:
	if q != 0 {
		goto M
	}
	g = 878
a:
	bl = m.G1
	Fn10781(m, bl+111164, g, bl+884)
	a = m.M
	t = 0
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		v = t
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		v = t
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	v = t
	goto e
N:
	bF = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	q = bF
	goto q
f:
	by = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[155])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ag == 0 {
		goto N
	}
	bA = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	q = bA
	goto q
n:
	switch l2 + -1 {
	case 0:
		O = 0
		goto s
	case 1:
		goto O
	default:
		goto F
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
o:
	bs = m.G1
	bt = Fn10947(m, l3, l1+l2<<2, b+64, b+56, l2, J, bs+111673)
	a = m.M
	if bt < 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y != 0 {
		N = Y
		goto P
	}
	w = *(*int32)(unsafe.Add(a, uint32(V)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	N = w
P:
	if l2 != 0 {
		d = N
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu != 0 {
		d = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122975
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, x+122397, b+32)
	a = m.M
	goto g
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	goto o
E:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto p
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if O != 0 {
		d = O
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	d = A
	goto f
O:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	O = z
	goto s
G:
	ah = p + 7131
	goto H
I:
	ai = 1
	goto J
K:
	aj = p + 122975
	goto L
M:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bG = m.G5
	if q == bG {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
W:
	bH = m.G1
	C = m.Env.PyObject_Repr(m, c)
	a = m.M
	if C == 0 {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[156])))
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bK = m.G17
	if bJ == bK {
		r = C
		goto X
	}
	aq = Fn10985(m, C, bI)
	a = m.M
	if aq == 0 {
		goto u
	}
	r = aq
X:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[157])))
	i = m.Env.PyUnicode_Concat(m, bM, r)
	a = m.M
	if i != 0 {
		goto Y
	}
	k = r
	n = d
	l = 0
c:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if k == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	G = 879
	if l == 0 {
		g = G
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		g = G
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		g = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = G
	goto a
u:
	be = 0
	k = be
	n = d
	l = be
	goto c
Z:
	u = 0
	if h == u {
		k = u
		n = j
		l = i
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		k = u
		n = j
		l = i
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		k = u
		n = j
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = u
	n = j
	l = i
	goto c
b:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		t = a9
		goto r
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	t = bb
	goto r
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = m.G43
	if bN == bO {
		goto aa
	}
	h = 0
	j = d
	ax = b + 64 | 4
	ay = -2147483646
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bP = m.G71
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[158])))
	if o == 0 {
		goto Z
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = az + 1
ac:
	D = m.Env.PyObject_Vectorcall(m, j, ax, ay, o)
	a = m.M
	if h == 0 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if D != 0 {
		goto ad
	}
	g = 879
	goto a
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ae:
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
af:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	h = R
	j = Q
	ax = b + 64
	ay = 3
	goto ab
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	bS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[155])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aL == 0 {
		goto ag
	}
	bU = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	e = bU
ah:
	aM = 880
	if e == 0 {
		g = aM
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
ai:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	E = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto l
	}
	S = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		aR = S
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ
aj:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if E == 0 {
		g = aM
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	bY = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[160])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aW == 0 {
		goto ak
	}
	b0 = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	s = b0
al:
	if s != 0 {
		goto am
	}
	g = 881
	goto a
ag:
	bV = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	e = bV
	goto ah
ak:
	b1 = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	s = b1
	goto al
am:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	b2 = m.G5
	if s == b2 {
		goto b
	}
	b3 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[160])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if a0 == 0 {
		goto an
	}
	b5 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	f = b5
ao:
	a1 = 882
	if f == 0 {
		g = a1
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	F = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto m
	}
	T = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		a5 = T
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4
aq:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if F == 0 {
		g = a1
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
an:
	b6 = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	f = b6
	goto ao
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
	bC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	cr = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[163])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 57415
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30144
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, x+122397, b)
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
	Fn11698(m, bA+57401, 1093, bA+1643)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 57415
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30144
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, J+122397, b+32)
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
	bP = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[164])))
	W = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[165])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[166])))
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
	Fn11698(m, bq+57401, h, bq+1643)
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
	bJ = Fn11866(m, l3, ai, b+80, S, b+64, l2, w, bI+57415, S)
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
	bE = Fn11866(m, l3, ai, b+80, P, b+64, l2, w, bD+57415, P)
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
	Fn11698(m, bp+57401, 1094, bp+1643)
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
	cg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[164])))
	ac = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[165])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[167])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[167])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[170])))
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
	Fn11698(m, bo+57401, 1098, bo+1643)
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
func Fn11970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, ae, by, x, af, L, ag, N, ah, O, bz, bA, P, ai, Q int32
	var aj, y, bB, bC, bD, R, bE, bF, ak, S, T, al, bG, am, an, U int32
	var k, l, bH, bI, bJ, bK, ao, ap, aq, ar, bL, V, bM, q, as, at int32
	var bN, bO, bP, au, d, bQ, av, bR, aw, bS, bT, e, ax, ay, bU, bV int32
	var W, X, az, aA, aB, aC, r, n, aD, aE, aF, j, aG, aH, aI, aJ int32
	var bW, aK, z, bX, bY, bZ, aL, c, b0, aM, Y, A, b1, b2, b3, aN int32
	var f, Z, b4, b5, b6, aO, b7, b8, aP, aQ, aR, aS, aT, s, B, C int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, b9, ca, t, a2, a3, D, aa, a4 int32
	var a5, a6, cb, ab, cc, u, a7, a8, cd, ce, cf, a9, ba, g, cg, E int32
	var bb, bc, bd, be, bf, bg, h, bh, F, ac, bi, bj, bk, bl, ad, o int32
	var p, bm, bn, i, G, bo, bp, H, bq, br, v, I, ch, ci, cj, J int32
	var bs, bt, K, bu, bv, bw, w int32
	var ck int64
	_, _ = bD, cj
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ae = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	ck = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 57568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+122397, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bw = m.G1
	Fn11698(m, bw+57554, 1101, bw+1643)
	a = m.M
	w = 0
e:
	m.G0 = b + 112
	return w
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 57568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30144
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+122397, b+32)
	a = m.M
	goto c
H:
	v = k + 2
	goto b
I:
	v = k + 3
	goto b
f:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[164])))
	V = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[165])))
	bM = *(*int32)(unsafe.Add(a, uint32(V)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bL, V, bM)
	a = m.M
	if q == 0 {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		d = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	d = q
q:
	bQ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[166])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aw == 0 {
		goto K
	}
	bS = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	e = bS
L:
	if e != 0 {
		goto M
	}
	F = d
	ac = 0
	bi = 1102
N:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bl = m.G1
	Fn11698(m, bl+57554, bi, bl+1643)
	a = m.M
	ad = 0
	if ac == ad {
		i = ad
		goto g
	}
	o = ad
	p = ac
i:
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		i = o
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		i = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		w = i
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		w = i
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		w = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = i
	goto e
s:
	ak = (2 - l2) & 3
	if ak == 0 {
		U = l2
		goto O
	}
	S = l2
	T = b + 64 + l2<<2
	al = ak
P:
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if bG == 0 {
		v = S
		goto b
	}
	am = S + 1
	an = al + -1
	if an != 0 {
		S = am
		T = T + 4
		al = an
		goto P
	}
	U = am
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = U
	l = b + 64 + U<<2
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if bH == 0 {
		v = k
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bI != 0 {
		goto R
	}
	v = k + 1
	goto b
E:
	R = 0
	bE = m.G1
	bF = Fn11866(m, l3, af, b+80, R, b+64, l2, x, bE+57568, R)
	a = m.M
	if bF < R {
		goto c
	}
	goto s
o:
	if l2 != 2 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto f
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = 0
	bz = m.G1
	bA = Fn11866(m, l3, af, b+80, O, b+64, l2, x, bz+57568, O)
	a = m.M
	if bA < O {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	goto p
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bJ == 0 {
		goto H
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bK == 0 {
		goto I
	}
	ao = k + 4
	if ao != 2 {
		k = ao
		l = l + 16
		goto Q
	}
	goto f
k:
	o = 0
	p = j
	goto i
a:
	bh = m.G1
	Fn11698(m, bh+57554, h, bh+1643)
	a = m.M
	goto k
l:
	cg = m.Env.PyObject_DelItem(m, g, ar)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if cg < 0 {
		goto W
	}
	if 1073741823 < E {
		goto t
	}
	bb = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		o = bc
		p = j
		goto i
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	o = be
	p = j
	goto i
m:
	ba = m.G1
	Fn11698(m, ba+57554, 1102, ba+1643)
	a = m.M
	i = 0
	goto g
J:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto X
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, at, bO)
	a = m.M
	if bP == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	au = Fn11701(m, V)
	a = m.M
	if au == 0 {
		goto m
	}
	d = au
	goto q
K:
	bT = m.Env.PyObject_GetAttr(m, d, av)
	a = m.M
	e = bT
	goto L
M:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G43
	if bU == bV {
		goto Y
	}
	r = e
	n = 0
	aD = b + 84
	aE = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aF = 0
	j = Fn11686(m, r, aD, aE, aF)
	a = m.M
	if n == aF {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if j == 0 {
		goto m
	}
	if j == aq {
		goto aa
	}
	bW = m.G1
	aK = 1104
	z = m.Env.PyObject_Repr(m, aq)
	a = m.M
	if z == 0 {
		h = aK
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[167])))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bZ = m.G17
	if bY == bZ {
		c = z
		goto ab
	}
	aL = Fn11876(m, z, bX)
	a = m.M
	if aL == 0 {
		h = aK
		goto a
	}
	c = aL
ab:
	b0 = m.G1
	aM = 1105
	Y = 0
	A = m.Env.PyObject_Repr(m, j)
	a = m.M
	if A == Y {
		B = Y
		C = aM
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[167])))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3 = m.G17
	if b2 == b3 {
		f = A
		goto ac
	}
	aN = Fn11876(m, A, b1)
	a = m.M
	if aN == 0 {
		B = Y
		C = aM
		goto w
	}
	f = aN
ac:
	Z = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = 25
	aR = 31
	aS = 2
	aT = 7
	s = Fn11903(m, b+80, 5, b7+b8+47, aP<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aP)>>(uint(aS)%32))&aT|(aO<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aO)>>(uint(aS)%32))&aT))
	a = m.M
	if s != 0 {
		goto ad
	}
	B = f
	C = 1104
w:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if B != 0 {
		F = B
		ac = j
		bi = C
		goto N
	}
	aW = m.G1
	Fn11698(m, aW+57554, C, aW+1643)
	a = m.M
	goto k
Y:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
af:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	r = W
	n = X
	aD = b + 80
	aE = 2
	goto Z
aa:
	a6 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[164])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[165])))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ab, cc)
	a = m.M
	if u == 0 {
		goto ag
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		g = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a7 + 1
	g = u
	goto l
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	b9 = m.G6
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	t = Fn11686(m, ca, b+76, -2147483647, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	D = 1104
	if t == 0 {
		h = D
		goto a
	}
	aa = 0
	Fn11732(m, t, aa, aa, aa)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		h = D
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		h = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = D
	goto a
ag:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto C
	}
	cd = m.G11
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, a8, ce)
	a = m.M
	if cf != 0 {
		goto ah
	}
	h = 1106
	goto a
C:
	a9 = Fn11701(m, ab)
	a = m.M
	if a9 != 0 {
		g = a9
		goto l
	}
	h = 1106
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
W:
	if 1073741823 < E {
		goto D
	}
	bf = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bg = m.G1
	Fn11698(m, bg+57554, 1106, bg+1643)
	a = m.M
	goto k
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
	T = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[174])))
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
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[174]))) = l0
	s = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[175]))) = s
	z = 0
	if s != 0 {
		goto q
	}
	b = z
	c = 1
a:
	cr = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[174])))
	if bb == 0 {
		goto r
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[175])))
	if b^1|base.B2i32(ct == 0) != 0 {
		y = bb
		goto s
	}
	R = m.G1
	Fn11985(m, R+29147, c, R+1983)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[174])))
	if bc == 0 {
		goto c
	}
	y = bc
s:
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[174]))) = 0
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[174])))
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
	m.Env.PyErr_SetString(m, bk, bi+119968)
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
	Y = m.Env.PyImport_AddModuleRef(m, X+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[176]))) = Y
	if Y == 0 {
		b = z
		c = 1
		goto a
	}
	Z = m.G1
	aa = m.Env.PyImport_AddModuleRef(m, Z+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[177]))) = aa
	if aa == 0 {
		b = z
		c = 1
		goto a
	}
	ab = 0
	A = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176])))
	bn = m.Env.PyObject_SetAttrString(m, bl, A+104043, bm)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + 29152
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C + 60639
	ad = d + 48
	bp = m.Env.PyOS_snprintf(m, ad, int32(200), C+90976, d+ac)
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
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[178]))) = ag
	if ag == 0 {
		b = af
		c = 1
		goto a
	}
	ah = 0
	ai = m.G1
	aj = m.Env.PyBytes_FromStringAndSize(m, ai+122975, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[179]))) = aj
	if aj == 0 {
		b = ah
		c = 1
		goto a
	}
	E = 0
	ak = m.G1
	al = m.Env.PyUnicode_FromStringAndSize(m, ak+122975, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[180]))) = al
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
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am+552672+t))))
	an = bs & 31
	ao = 0
	u = m.Env.PyUnicode_DecodeUTF8(m, am+552864+G, an, ao)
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
	as = m.Env.PyBytes_FromStringAndSize(m, ar+552864+ap, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[181]))) = as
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv+976772+J)))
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
	ax = Fn11978(m, 0, aw+849808, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[182]))) = ax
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
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[182])))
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
	*(*int32)(unsafe.Add(a, uint32(bu+976772+t+100))) = v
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
	aD = Fn11978(m, aA, aB+849896, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[183]))) = aD
	if aD == aC {
		goto F
	}
	aE = m.G1
	aF = 0
	aG = Fn11978(m, aF, aE+849916, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[184]))) = aG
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
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[185])))
	if bI == 0 {
		goto H
	}
	L = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[174])))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[186])))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[187])))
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
	bO = m.Env.PyDict_GetItemString(m, N, bN+29152)
	a = m.M
	if bO != 0 {
		goto I
	}
	aH = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[174])))
	bQ = m.Env.PyDict_SetItemString(m, N, aH+29152, bP)
	a = m.M
	if bQ < 0 {
		goto b
	}
I:
	e = m.G1
	O = m.G9
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188]))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189]))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190]))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191]))) = e + 977056
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192]))) = e + 977024
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193]))) = e + 977004
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bR
	aI = 1
	aJ = m.Env.PyTuple_FromArray(m, d+48, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195]))) = aJ
	if aJ != 0 {
		goto J
	}
	b = 1
	c = aI
	goto a
E:
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[182])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[196])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[175])))
	bY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[196])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[197])))
	o = Fn11982(m, b1, n, n, n, n)
	a = m.M
	if o == 0 {
		b = i
		c = 4
		goto a
	}
	aO = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[175])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[197])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[199])))
	aR = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[200])))
	j = Fn11982(m, b6, d+48, aR, b7, aR)
	a = m.M
	if j == 0 {
		b = 1
		c = 6
		goto a
	}
	aS = 6
	b8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[198])))
	p = Fn11983(m, j, aT)
	a = m.M
	if p == 0 {
		h = j
		f = aS
		g = n
		goto d
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[175])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[175])))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[201])))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[195])))
	cf = m.Env.PyDict_SetItem(m, cc, cd, ce)
	a = m.M
	if !(0 <= cf) {
		b = 1
		c = 9
		goto a
	}
	x = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[175])))
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[194])))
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
	co = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[175])))
	cp = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[204])))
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
	m.Env.PyErr_SetString(m, cy, cw+29147)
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
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	cf = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 35626
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	bZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	aP = q + 6181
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
	b2 = m.Env.PyErr_Format(m, b1, q+122397, b)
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
	Fn12445(m, bo+35583, 273, bo+854)
	a = m.M
	bp = 0
x:
	m.G0 = b + 160
	return bp
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 35626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 30144
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, N+122397, b+32)
	a = m.M
	O = v
	goto c
a:
	aR = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[212])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[213])))
	if aS < 1 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if b3 != 64 {
		goto l
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[213]))) = aU
	d = *(*int32)(unsafe.Add(a, uint32(aT+979556+aU<<2)+2596))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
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
	bt = Fn12564(m, l3, l1+l2<<2, b+64, U, b+112, l2, Q, bs+35626, U)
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
	y = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[211])))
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
	G = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[211])))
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
	aP = q + 7131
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
	Fn12445(m, bb+35583, 273, bb+854)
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
	bv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	b6 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	bE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	at = o + 6181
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
	bH = m.Env.PyErr_Format(m, bG, o+122397, b)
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
	Fn12914(m, bs+110905, 135, bs+2184)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+122397, b+32)
	a = m.M
	goto f
b:
	av = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[224])))
	ab = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[225])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[226])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[226])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[227])))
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
	Fn12914(m, ba+110905, 154, ba+2184)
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
	bx = Fn12956(m, l3, l1+l2<<2, b+80, T, b+64, l2, O, bw+111019, T)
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
	v = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[222])))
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
	x = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[223])))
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
	B = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[222])))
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
	C = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[223])))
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
	at = o + 7131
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
	l = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[228])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[229])))
	ae = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[230])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[231])))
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
	Fn13446(m, b4+50941, ad, b4+2762)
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
	Fn13446(m, bO+50941, l, bO+2762)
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
	bC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[232])))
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
	Fn13446(m, bx+50941, 89, bx+2762)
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[233])))
	if cz == 0 {
		goto C
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[230])))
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
	cr = m.Env.PyErr_Format(m, cq, co+122481, b)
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
	a4 = 30144
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3 + a4
	cs = m.G25
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, a3+59132, b+16)
	a = m.M
	aw = a2
	ax = ak
	goto h
ak:
	a4 = 122975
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
	cI = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[229])))
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[234])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[235])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[232])))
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
	bY = 30144
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX + bY
	cS = m.G25
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, bX+59132, b+32)
	a = m.M
	n = 0
	o = bW
	p = av
	q = j
	goto b
as:
	bY = 122975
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 66154
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, ab+76502, b)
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
	Fn13806(m, bm+38910, 115, bm+2690)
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
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[236])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[237])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[238])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK + 91684
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, aK+76502, b+16)
	a = m.M
	u = 0
d:
	Fn13761(m, u)
	a = m.M
	a6 = m.G1
	Fn13806(m, a6+38910, 116, a6+2690)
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
	bO = m.Env.Py_EnterRecursiveCall(m, bN+19140)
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
	m.Env.PyErr_SetString(m, bS, bQ+55227)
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
	aX = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[239])))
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
	bX = m.Env.Py_EnterRecursiveCall(m, bW+19140)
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
	m.Env.PyErr_SetString(m, b1, bZ+55227)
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
