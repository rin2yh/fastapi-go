//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p104"
	"unsafe"
)

func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, bz, b, H, I, J, aa, K, ab, L, ac, N, ad, O, ae, bA int32
	var af, bB, ag, bC, ah, bD, ai, o, aj, bE, ak, bF, al, p, am, bG int32
	var an, bH, ao, q, bI, P, bJ, Q, r, ap, aq, s, ar, as, at, t int32
	var au, R, S, T, U, av, V, aw, bK, ax, bL, ay, W, bM, az, bN int32
	var aA, X, bO, aB, bP, aC, l, bQ, aD, aE, bR, bS, bT, g, h, i int32
	var e, bU, bV, bW, c, aF, aG, aH, aI, u, Y, bX, bY, bZ, aJ, aK int32
	var b0, b1, d, aL, aM, aN, aO, aP, b2, b3, v, aQ, Z, aR, aS, aT int32
	var aU, aV, b4, aW, b5, aX, b6, b7, aY, b8, aZ, b9, a0, ca, cb, a1 int32
	var cc, a2, cd, a3, ce, cf, a4, cg, a5, ch, a6, ci, cj, a7, a8, a9 int32
	var ba, f, bb, j, w, bc, bd, x, be, bf, y, bg, bh, z, bi, bj int32
	var A, bk, bl, bm, B, ck, cl, cm, C, bn, bo, D, bp, bq, E, br int32
	var bs, F, bt, bu, G, bv, bw, bx, n int32
	var by, cn, co, cp int64
	_, _, _ = bQ, bT, cm
	k = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	H = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == k {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	bQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	aD = l + 6388
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 2 {
		goto G
	}
	aE = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, l+122245, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bx = m.G1
	Fn646(m, bx+89765, 146, bx+3939)
	a = m.M
	n = 0
d:
	m.G0 = b + 128
	return n
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27185
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, B+122245, b+32)
	a = m.M
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto I
	}
	bU = m.G1
	bV = m.G6
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.Env.PyErr_SetString(m, bW, bU+50908)
	a = m.M
	f = 153
a:
	bb = m.G1
	Fn646(m, bb+89765, f, bb+3939)
	a = m.M
	j = 0
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		n = j
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		n = j
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		n = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = j
	goto d
o:
	Q = 0
	switch l2 + -2 {
	case 0:
		R = Q
		S = k
		T = Q
		goto w
	case 1:
		as = k
		at = Q
		goto x
	case 2:
		aq = k
		goto y
	case 3:
		goto J
	default:
		goto D
	}
p:
	bA = m.G1
	af = 0
	bB = Fn692(m, l3, l1+l2<<2, b+64, b+96, l2, I, bA+92332, af)
	a = m.M
	if bB < af {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != 0 {
		o = ag
		goto K
	}
	bC = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ah {
		goto L
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ah + 1
L:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	o = ai
K:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		p = aj
		goto M
	}
	bE = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ak {
		goto N
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		q = am
		goto O
	}
	bG = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < an {
		goto P
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = an + 1
P:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	q = ao
O:
	if 1 < uint32(l2) {
		g = p
		h = q
		i = o
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bI == 0 {
		bm = l2
		goto u
	}
	P = l2 + 1
	if P == 2 {
		g = p
		h = q
		i = o
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bJ == 0 {
		bm = P
		goto u
	}
	g = p
	h = q
	i = o
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto t
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if T != 0 {
		W = T
		goto X
	}
	bK = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ax {
		goto Y
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ax + 1
Y:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	W = ay
X:
	if R != 0 {
		X = R
		goto Z
	}
	bM = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < az {
		goto aa
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = az + 1
aa:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	X = aA
Z:
	if S != 0 {
		g = X
		h = S
		i = W
		goto b
	}
	bO = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aB {
		goto ab
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aB + 1
ab:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	g = X
	h = aC
	i = W
	goto b
x:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	R = at
	S = as
	T = t
	goto w
y:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	as = aq
	at = s
	goto x
J:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aq = r
	goto y
E:
	aD = l + 6849
	goto F
G:
	aE = 2
	goto H
I:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
af:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aH = b + 68
	aI = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	if Y != bX {
		goto ag
	}
	aJ = 24
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(u+aJ)))
	if aK == 0 {
		goto z
	}
	b0 = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, aH, -2147483646, 0)
	a = m.M
	d = b0
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aN = 153
	if d == 0 {
		f = aN
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
aj:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	v = m.Env.PyObject_VectorcallMethod(m, b3, b+64, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto n
	}
	Z = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		aS = Z
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR
ak:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if v == 0 {
		f = aN
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	b4 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[6])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+76))
	if aX == 0 {
		goto al
	}
	b6 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, aG)
	a = m.M
	aY = b6
am:
	if 0 <= aY {
		goto an
	}
	f = 154
	goto a
z:
	b1 = m.Env.PyObject_VectorcallDict(m, u, aH, int32(-2147483646), int32(0))
	a = m.M
	d = b1
	goto ai
ag:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if bY&8 == 0 {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	aJ = bZ
	goto ah
al:
	b7 = m.Env.PyObject_SetAttr(m, c, aW, aG)
	a = m.M
	aY = b7
	goto am
an:
	b8 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[7])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if a0 == 0 {
		goto ao
	}
	ca = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, i)
	a = m.M
	a1 = ca
ap:
	if 0 <= a1 {
		goto aq
	}
	f = 155
	goto a
ao:
	cb = m.Env.PyObject_SetAttr(m, c, aZ, i)
	a = m.M
	a1 = cb
	goto ap
aq:
	cc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[8])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if a3 == 0 {
		goto ar
	}
	ce = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, g)
	a = m.M
	a4 = ce
as:
	if 0 <= a4 {
		goto at
	}
	f = 156
	goto a
ar:
	cf = m.Env.PyObject_SetAttr(m, c, a2, g)
	a = m.M
	a4 = cf
	goto as
at:
	cg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[9])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a6 == 0 {
		goto au
	}
	ci = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, h)
	a = m.M
	a7 = ci
av:
	if 0 <= a7 {
		goto aw
	}
	f = 157
	goto a
au:
	cj = m.Env.PyObject_SetAttr(m, c, a5, h)
	a = m.M
	a7 = cj
	goto av
aw:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		j = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	j = ba
	goto v
}
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, z, aZ, A, B, O, C, P, D, Q, E, R, a0, a1, S int32
	var a2, T, a3, U, n, V, a4, W, a5, X, o, a6, F, a7, G, p int32
	var Y, Z, q, aa, H, I, J, ab, K, ac, a8, ad, a9, ae, L, ba int32
	var af, bb, ag, i, bc, ah, ai, bd, be, bf, f, j, bg, aj, k, e int32
	var bh, ak, bi, bj, c, r, bk, bl, bm, bn, al, am, an, ao, bo, ap int32
	var bp, aq, bq, br, d, ar, as, bs, bt, s, at, N, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, g, aE, h, aF, aG, aH, aI, aJ, aK, t int32
	var aL, aM, aN, u, bu, bv, bw, v, aO, aP, w, aQ, aR, x, aS, aT int32
	var y, aU, aV, aW, l int32
	var aX, bx, by int64
	_, _, _ = bc, bf, bw
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6388
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto C
	}
	ai = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, i+122245, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aW = m.G1
	Fn874(m, aW+70719, 266, aW+1234)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+122245, b+32)
	a = m.M
	goto e
b:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto E
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = bi
F:
	r = 272
	if c == 0 {
		g = r
		goto a
	}
	bk = m.G22
	if c == bk {
		goto r
	}
	bl = m.G21
	if c == bl {
		goto r
	}
	bm = m.G5
	if c != bm {
		goto G
	}
r:
	bn = m.G22
	am = base.B2i32(c == bn)
H:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if am == 0 {
		goto i
	}
	bo = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[13])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aq == 0 {
		goto I
	}
	bq = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bq
J:
	ar = 273
	if d == 0 {
		g = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	N = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		av = N
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		g = ar
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		h = az
		goto t
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	h = aB
t:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = h
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		l = h
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto d
l:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto w
	case 1:
		Z = G
		goto x
	case 2:
		goto M
	default:
		goto z
	}
m:
	a0 = m.G1
	a1 = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+71123)
	a = m.M
	if a1 < 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		n = S
		goto N
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto O
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	n = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		o = V
		goto P
	}
	a4 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < W {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
Q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	o = X
P:
	if 1 < uint32(l2) {
		f = n
		j = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		f = n
		j = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a7 == 0 {
		aN = F
		goto q
	}
	f = n
	j = o
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto o
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto X
	}
	a8 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ad {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
X:
	if I != 0 {
		f = L
		j = I
		goto b
	}
	ba = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < af {
		goto Z
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = af + 1
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = L
	j = ag
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = Z
	goto w
M:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	Z = p
	goto x
A:
	ah = i + 6849
	goto B
C:
	ai = 2
	goto D
E:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = bj
	goto F
a:
	aE = m.G1
	Fn874(m, aE+70719, g, aE+1234)
	a = m.M
	h = 0
	goto t
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = r
	goto a
G:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto ac
	}
	am = al
	goto H
I:
	br = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = br
	goto J
}
func Fn1473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, br, b, bs, L, N, X, O, bt, bu, k, E, bv, bw, bx, F int32
	var Y, c, by, Z, bz, aa, bA, G, bB, bC, bD, ab, ac, bE, f, bF int32
	var bG, bH, bI, ad, ae, af, ag, bJ, ah, bK, ai, bL, bM, P, aj, bN int32
	var Q, bO, v, ak, al, bP, bQ, bR, am, g, bS, bT, bU, bV, an, ao int32
	var ap, aq, ar, bW, R, bX, w, as, at, bY, bZ, b0, au, b1, av, b2 int32
	var aw, b3, b4, S, h, b5, ax, b6, ay, b7, b8, e, az, aA, aB, b9 int32
	var aC, ca, aD, cb, cc, i, aE, cd, aF, ce, aG, cf, cg, j, aH, ch int32
	var aI, ci, aJ, cj, ck, l, cl, aK, cm, aL, cn, co, s, cp, cq, T int32
	var U, aM, aN, aO, aP, aQ, x, t, aR, n, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, cr, a4, cs, a5, ct, cu, a6, a7, a8, cv int32
	var a9, cw, ba, cx, cy, V, y, u, z, A, bb, bc, H, I, J, bd int32
	var be, o, p, q, bf, bg, bh, bi, B, C, bj, bk, bl, bm, d, bn int32
	var r, K, bo, bp, bq, D int32
	var cz int64
	_, _ = bx, bD
	W = 0
	br = m.G0
	b = br - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bs = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	if l3 == W {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 44380
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+122245, b)
	a = m.M
b:
	bq = m.G1
	Fn1351(m, bq+44348, 445, bq+4081)
	a = m.M
	D = 0
c:
	m.G0 = b + 96
	return D
m:
	if f != 0 {
		goto H
	}
	d = 447
a:
	bn = m.G1
	Fn1351(m, bn+44348, d, bn+4081)
	a = m.M
	r = 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		D = r
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		D = r
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		D = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = r
	goto c
I:
	bE = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	f = bE
	goto m
J:
	if k == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	by = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[16])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aa == 0 {
		goto I
	}
	bA = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	f = bA
	goto m
k:
	if l2 != 1 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	c = F
	goto e
l:
	O = 0
	bt = m.G1
	bu = Fn1453(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bt+44380, O)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bu < O {
		goto J
	}
	if l2 != 0 {
		c = k
		goto e
	}
	if k != 0 {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 44380
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 122704
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, E+122245, b+32)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto l
H:
	bF = m.G22
	if f == bF {
		goto n
	}
	bG = m.G21
	if f == bG {
		goto n
	}
	bH = m.G5
	if f != bH {
		goto M
	}
n:
	bI = m.G22
	ae = base.B2i32(f == bI)
N:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if ae == 0 {
		goto O
	}
	bJ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[16])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ai == 0 {
		goto P
	}
	bL = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	P = bL
Q:
	if P != 0 {
		r = P
		goto d
	}
	d = 448
	goto a
p:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	d = bl
	goto a
f:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		d = B
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		d = B
		goto a
	}
	bl = B
	bm = C
	goto p
M:
	ad = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto N
	}
	B = 447
	C = f
	goto f
O:
	aj = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[17])))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[18])))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bN, Q, bO)
	a = m.M
	if v == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		g = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	g = v
q:
	bS = m.G22
	if g == bS {
		goto r
	}
	bT = m.G21
	if g == bT {
		goto r
	}
	bU = m.G5
	if g != bU {
		goto S
	}
r:
	bV = m.G22
	ao = base.B2i32(g == bV)
T:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if ao == 0 {
		goto U
	}
	ar = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[17])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[18])))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bW, R, bX)
	a = m.M
	if w == 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		h = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	h = w
t:
	b5 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[20])))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ay == 0 {
		goto W
	}
	b7 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, h, ax)
	a = m.M
	e = b7
X:
	if e != 0 {
		goto Y
	}
	az = 0
	y = 451
	u = h
	z = az
	A = az
g:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if e == 0 {
		o = y
		p = z
		q = A
		goto h
	}
	H = y
	I = z
	J = A
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		o = H
		p = I
		q = J
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		o = H
		p = I
		q = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = H
	p = I
	q = J
h:
	if q == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if p == 0 {
		d = o
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		d = o
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi == 0 {
		bl = o
		bm = p
		goto p
	}
	d = o
	goto a
P:
	bM = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	P = bM
	goto Q
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto v
	}
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, al, bQ)
	a = m.M
	if bR != 0 {
		goto aa
	}
	d = 450
	goto a
v:
	am = Fn1354(m, Q)
	a = m.M
	if am != 0 {
		g = am
		goto q
	}
	d = 450
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
S:
	an = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= an {
		ao = an
		goto T
	}
	B = 450
	C = g
	goto f
U:
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[19])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aw == 0 {
		goto ab
	}
	b3 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	S = b3
ac:
	if S != 0 {
		r = S
		goto d
	}
	d = 458
	goto a
V:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, at, bZ)
	a = m.M
	if b0 != 0 {
		goto ad
	}
	d = 451
	goto a
w:
	au = Fn1354(m, R)
	a = m.M
	if au != 0 {
		h = au
		goto t
	}
	d = 451
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ab:
	b4 = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	S = b4
	goto ac
W:
	b8 = m.Env.PyObject_GetAttr(m, h, ax)
	a = m.M
	e = b8
	goto X
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	b9 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[21])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aD == 0 {
		goto ae
	}
	cb = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	i = cb
af:
	if i != 0 {
		goto ag
	}
	aE = 0
	H = 452
	I = aE
	J = aE
	goto Z
ae:
	cc = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	i = cc
	goto af
ag:
	cd = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[22])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aG == 0 {
		goto ah
	}
	cf = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	j = cf
ai:
	aH = 0
	if j != 0 {
		goto aj
	}
	y = 453
	u = i
	z = aH
	A = 0
	goto g
ah:
	cg = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	j = cg
	goto ai
aj:
	ch = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[23])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aJ == 0 {
		goto ak
	}
	cj = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	l = cj
al:
	if l != 0 {
		goto am
	}
	y = 454
	u = i
	z = aH
	A = j
	goto g
ak:
	ck = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	l = ck
	goto al
am:
	cl = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[24])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aL == 0 {
		goto an
	}
	cn = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	s = cn
ao:
	if s != 0 {
		goto ap
	}
	y = 455
	u = i
	z = l
	A = j
	goto g
an:
	co = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	s = co
	goto ao
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = m.G27
	if cp == cq {
		goto aq
	}
	aQ = b + 64 | 4
	x = e
	t = 0
	aR = -2147483644
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	n = Fn1337(m, x, aQ, aR)
	a = m.M
	if t == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if n != 0 {
		goto as
	}
	d = 451
	goto a
aq:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
at:
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
au:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	aQ = b + 64
	x = T
	t = U
	aR = 5
	goto ar
as:
	cr = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[16])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if a5 == 0 {
		goto av
	}
	ct = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, n)
	a = m.M
	a6 = ct
aw:
	if 0 <= a6 {
		goto ax
	}
	B = 451
	C = n
	goto f
av:
	cu = m.Env.PyObject_SetAttr(m, c, a4, n)
	a = m.M
	a6 = cu
	goto aw
ax:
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
	cv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[16])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if ba == 0 {
		goto ay
	}
	cx = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	V = cx
az:
	if V != 0 {
		r = V
		goto d
	}
	d = 457
	goto a
ay:
	cy = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	V = cy
	goto az
}
func Fn1476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, bA, b, c, bB, bC, N, af, bD, bE, bF, bG, ag, O, bH, ah int32
	var bI, bJ, f, bK, ai, bL, aj, bM, bN, d, ak, al, bO, i, am, bP int32
	var an, bQ, bR, P, bS, bT, bU, bV, Q, q, e, r, s, x, ao, R int32
	var S, T, y, g, ap, aq, ar, as, bW, bX, bY, bZ, at, au, av, aw int32
	var ax, ay, b0, az, b1, aA, b2, b3, U, aB, aC, b4, V, b5, b6, aD int32
	var b7, b8, b9, ca, t, aE, aF, aG, aH, aI, aJ, aK, h, aL, aM, aN int32
	var aO, W, cb, aP, aQ, j, cc, aR, aS, aT, u, cd, aU, aV, k, aW int32
	var aX, aY, D, ce, aZ, l, cf, E, X, a0, a1, a2, a3, z, v, a4 int32
	var a5, a6, w, a7, a8, a9, ba, bb, bc, bd, cg, Y, n, ch, be, Z int32
	var bf, aa, bg, ci, bh, bi, bj, bk, cj, bl, F, bm, bn, ck, cl, ab int32
	var ac, bo, bp, cm, cn, A, o, p, G, bq, br, H, I, bs, bt, B int32
	var J, bu, bv, K, bw, bx, ad, co, by, L, ae int32
	var bz int64
	C = 0
	bA = m.G0
	b = bA - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto I
	case 1:
		goto J
	default:
		ae = C
	}
s:
	m.G0 = b + 32
	return ae
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1364(m, l0)
	a = m.M
	ae = L
	goto s
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	ad = 0
	co = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if co == ad {
		L = ad
		goto e
	}
	by = m.G1
	Fn1480(m)
	a = m.M
	Fn1351(m, by+49894, B, by+4081)
	a = m.M
	L = ad
	goto e
t:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		B = H
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		B = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = H
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	if p == 0 {
		B = o
		goto b
	}
	H = o
	I = p
	goto t
c:
	o = 465
	p = A
	goto a
i:
	A = 0
	goto c
u:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	cb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[25])))
	j = m.Env.X_PyType_Lookup(m, aP, aQ)
	a = m.M
	if j == W {
		goto K
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cc)+136))
	if aR != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		u = j
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
	u = j
x:
	cd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[26])))
	k = m.Env.X_PyType_Lookup(m, aU, aV)
	a = m.M
	if k == 0 {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+136))
	if aX != 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	aZ = aW
	l = k
P:
	cf = m.G27
	if aZ == cf {
		goto Q
	}
	z = l
	v = 0
	a4 = b + 12
	a5 = -2147483648
R:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = Fn1337(m, z, a4, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if v == a6 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	if w == bb {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = cg
S:
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	if n == 0 {
		goto T
	}
	ch = m.G5
	if n != ch {
		goto U
	}
T:
	be = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if be != 0 {
		Y = be
		goto S
	}
	Z = 0
	bh = Z
	bi = Z
	bj = Z
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		bl = w
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bk + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = cj
W:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ae = bl
	goto s
J:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bz
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bz
	if l2 != 0 {
		goto X
	}
	x = 0
	Fn1322(m, x)
	a = m.M
	Fn1322(m, x)
	a = m.M
	Fn1322(m, x)
	a = m.M
	ao = m.G1
	Fn1351(m, ao+49760, 466, ao+4081)
	a = m.M
	Fn1478(m, l1, b+20, b+24, b+28)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	y = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if y == x {
		goto m
	}
	g = Fn1386(m, e, y, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto A
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if g == 0 {
		goto m
	}
	bW = m.G22
	if g == bW {
		goto C
	}
	bX = m.G21
	if g == bX {
		goto C
	}
	bY = m.G5
	if g != bY {
		goto Y
	}
C:
	bZ = m.G22
	U = base.B2i32(g == bZ)
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if U < 0 {
		goto m
	}
	if U != 0 {
		goto aa
	}
	b4 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1376(m, b4, R, S, T)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
m:
	Fn1479(m, l1, q, s, r)
	a = m.M
	A = x
	goto c
I:
	bC = m.G5
	if l2 == bC {
		goto ab
	}
	N = 0
	af = 463
	if l2 == N {
		o = af
		p = N
		goto a
	}
	bD = m.G1
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+36199)
	a = m.M
	o = af
	p = N
	goto a
ab:
	bG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[27])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ah == 0 {
		goto ac
	}
	bI = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, O, ag)
	a = m.M
	f = bI
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		goto ae
	}
	B = 465
	goto b
ac:
	bJ = m.Env.PyObject_GetAttr(m, O, ag)
	a = m.M
	f = bJ
	goto ad
ae:
	bK = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[28])))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aj == 0 {
		goto af
	}
	bM = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	d = bM
ag:
	if d == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto E
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = m.Env.PyDict_Copy(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		goto ah
	}
	H = 465
	I = d
	goto t
af:
	bN = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	d = bN
	goto ag
ah:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bP)+64))
	if an == 0 {
		goto ai
	}
	bQ = m.G1
	bR = m.Env.Py_EnterRecursiveCall(m, bQ+12537)
	a = m.M
	if bR != 0 {
		goto n
	}
	P = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, d, am, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	h = P
	goto u
ai:
	Q = m.Env.PyObject_Call(m, d, am, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	if Q != 0 {
		h = Q
		goto u
	}
	A = d
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = d
	goto c
aj:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS != 0 {
		goto n
	}
	bT = m.G1
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+50997)
	a = m.M
	goto n
d:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		L = aI
		goto e
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	L = aK
	goto e
aa:
	Fn1322(m, R)
	a = m.M
	Fn1322(m, S)
	a = m.M
	Fn1322(m, T)
	a = m.M
	Fn1479(m, l1, q, s, r)
	a = m.M
	goto d
o:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto F
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if t == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
ak:
	b5 = m.G1
	b6 = m.Env.Py_EnterRecursiveCall(m, b5+12537)
	a = m.M
	if b6 != 0 {
		goto G
	}
	aD = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, e, az, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		t = aD
		goto o
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto G
	}
	b8 = m.G1
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+50997)
	a = m.M
G:
	t = 0
	goto o
Y:
	b3 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	U = b3
	goto Z
X:
	if q == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if e == 0 {
		goto d
	}
	b0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[29])))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	if aA != 0 {
		goto ak
	}
	b2 = m.Env.PyObject_Call(m, e, az, int32(0))
	a = m.M
	t = b2
	goto o
K:
	cm = m.G4
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetObject(m, cn, aQ)
	a = m.M
	A = W
	goto c
L:
	aT = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, j, h, aP)
	a = m.M
	if aT == 0 {
		goto i
	}
	u = aT
	goto x
k:
	ab = 0
	ac = 465
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		o = ac
		p = ab
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		o = ac
		p = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = ac
	p = ab
	goto a
M:
	ck = m.G4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetObject(m, cl, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto k
N:
	D = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, k, h, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aZ = ce
	l = D
	goto P
Q:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	z = E
	v = X
	a4 = b + 8
	a5 = 1
	goto R
U:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bf + 1
an:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bg + 1
ao:
	ci = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	bh = n
	bi = aa
	bj = ci
	goto V
}
func Fn3136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, ae, bz, D, af, N, ag, O, ah, bA, bB, P, ai, Q, aj int32
	var E, bC, bD, bE, bF, bG, ak, R, S, al, bH, am, an, T, r, s int32
	var bI, bJ, bK, bL, ao, ap, bM, aq, bN, U, bO, y, ar, as, bP, bQ int32
	var bR, at, i, bS, bT, V, W, au, av, aw, ax, t, ay, z, az, f int32
	var aA, aB, aC, aD, X, bU, Y, aE, bV, bW, aF, c, e, aG, bX, Z int32
	var bY, A, aH, aI, bZ, b0, b1, aJ, g, b2, aK, b3, aL, b4, b5, j int32
	var F, aM, b6, b7, aa, ab, aN, aO, aP, aQ, p, aR, h, aS, b8, q int32
	var aT, d, aU, aV, aW, aX, aY, aZ, a0, a1, b9, a2, a3, ca, cb, cc int32
	var cd, a4, a5, a6, a7, a8, a9, ba, bb, bc, ac, G, bd, be, bf, bg int32
	var bh, ad, k, l, n, o, bi, u, v, w, x, bj, bk, bl, bm, bn int32
	var bo, H, bp, bq, I, br, bs, B, J, ce, cf, cg, K, bt, bu, L int32
	var bv, bw, bx, C int32
	var ch int64
	var ci float64
	_, _ = bE, cg
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	ch = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto r
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto s
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 65411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27185
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, E+122245, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bx = m.G1
	Fn3041(m, bx+65399, 66, bx+1693)
	a = m.M
	C = 0
e:
	m.G0 = b + 96
	return C
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 65411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27185
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, J+122245, b+32)
	a = m.M
	goto c
K:
	B = r + 2
	goto b
L:
	B = r + 3
	goto b
f:
	ap = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33])))
	bO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bN, U, bO)
	a = m.M
	if y == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		i = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
	i = y
t:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = m.G27
	if bS == bT {
		goto N
	}
	t = 0
	ay = -2147483647
	z = i
	az = b + 68
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	f = Fn3071(m, z, az, ay)
	a = m.M
	if t == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if f != 0 {
		goto P
	}
	X = 0
	k = X
	l = 74
	n = X
	o = X
a:
	bi = m.G1
	Fn3041(m, bi+65399, l, bi+1693)
	a = m.M
	u = 0
	v = k
	w = n
	x = o
v:
	if x == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		C = u
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		C = u
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		C = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = u
	goto e
w:
	ak = (2 - l2) & 3
	if ak == 0 {
		T = l2
		goto Q
	}
	R = l2
	S = b + 56 + l2<<2
	al = ak
R:
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if bH == 0 {
		B = R
		goto b
	}
	am = R + 1
	an = al + -1
	if an != 0 {
		R = am
		S = S + 4
		al = an
		goto R
	}
	T = am
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	r = T
	s = b + 56 + T<<2
S:
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if bI == 0 {
		B = r
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bJ != 0 {
		goto T
	}
	B = r + 1
	goto b
H:
	bF = m.G1
	bG = Fn3122(m, l3, af, b+64, b+56, l2, D, bF+65411)
	a = m.M
	if bG < 0 {
		goto c
	}
	goto w
r:
	if l2 != 2 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto f
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	bA = m.G1
	bB = Fn3122(m, l3, af, b+64, b+56, l2, D, bA+65411)
	a = m.M
	if bB < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto s
T:
	bK = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bK == 0 {
		goto K
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bL == 0 {
		goto L
	}
	ao = r + 4
	if ao != 2 {
		r = ao
		s = s + 16
		goto S
	}
	goto f
x:
	ad = 0
	k = ad
	l = 74
	n = ad
	o = ad
	goto a
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto Y
	}
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, as, bQ)
	a = m.M
	if bR == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	at = Fn3053(m, U)
	a = m.M
	if at == 0 {
		goto x
	}
	i = at
	goto t
N:
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
Z:
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	t = W
	ay = 2
	z = V
	az = b + 64
	goto O
P:
	bU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[34])))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		aF = Y
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[34])))
	aF = bW
ab:
	c = aF
	e = 0
n:
	aG = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[32])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[35])))
	bY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bX, Z, bY)
	a = m.M
	if A == 0 {
		goto ac
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		g = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
	g = A
z:
	b2 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[36])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aL == 0 {
		goto ad
	}
	b4 = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, g, aK)
	a = m.M
	j = b4
ae:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto af
	}
	if 1073741823 < F {
		goto A
	}
	aM = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G27
	if b6 == b7 {
		goto ag
	}
	p = j
	aR = -2147483645
	h = 0
	aS = b + 64 | 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	b8 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[37])))
	if q == 0 {
		goto ai
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aT + 1
aj:
	d = m.Env.PyObject_Vectorcall(m, p, aS, aR, q)
	a = m.M
	if h == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if d == 0 {
		goto g
	}
	if e == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	b9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[34])))
	if d == a2 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G24
	if a3 != ca {
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = cb & 1
E:
	if ac != 0 {
		goto D
	}
	G = Fn3137(m, c, d)
	a = m.M
	if G != 0 {
		goto al
	}
	k = c
	l = 81
	n = d
	o = f
	goto a
D:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg <= 1073741823 {
		goto am
	}
	u = bf
	v = c
	w = d
	x = f
	goto v
g:
	k = c
	l = 77
	n = e
	o = f
	goto a
ac:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto an
	}
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aI, b0)
	a = m.M
	if b1 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aJ = Fn3053(m, Z)
	a = m.M
	if aJ == 0 {
		goto g
	}
	g = aJ
	goto z
ad:
	b5 = m.Env.PyObject_GetAttr(m, g, aK)
	a = m.M
	j = b5
	goto ae
F:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto g
ai:
	if h == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	a9 = 77
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		k = c
		l = a9
		n = e
		o = f
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		k = c
		l = a9
		n = e
		o = f
		goto a
	}
	bc = p
	goto F
af:
	a5 = 77
	if 1073741823 < F {
		k = c
		l = a5
		n = e
		o = f
		goto a
	}
	a6 = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 == 0 {
		bc = g
		goto F
	}
	k = c
	l = a5
	n = e
	o = f
	goto a
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	p = aa
	aR = 4
	h = ab
	aS = b + 64
	goto ah
ak:
	cc = m.G25
	if a3 == cc {
		ci = *(*float64)(unsafe.Add(a, uint32(d)+8))
		ac = base.F64_eq(ci, float64(0))
		goto E
	}
	cd = m.Env.PyObject_RichCompare(m, d, a2, int32(2))
	a = m.M
	a4 = Fn3124(m, cd)
	a = m.M
	if 0 <= a4 {
		ac = a4
		goto E
	}
	k = c
	l = 79
	n = d
	o = f
	goto a
al:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		c = G
		e = d
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		c = G
		e = d
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = G
	e = d
	goto n
am:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	u = bh
	v = c
	w = d
	x = f
	goto v
}
func Fn3484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bu, b, af, w, ag, N, ah, O, ai, P, aj, bv, bw, Q, ak int32
	var R, al, S, am, x, bx, by, bz, bA, bB, an, ao, T, U, bC, V int32
	var W, l, n, bD, bE, bF, bG, ap, bH, aq, bI, bJ, d, bK, ar, bL int32
	var bM, c, bN, as, bO, at, bP, bQ, e, bR, bS, bT, bU, au, av, aw int32
	var ax, X, ay, Y, bV, bW, h, az, bX, bY, y, aA, aB, aC, aD, aE int32
	var aF, aG, bZ, b0, p, q, aH, aI, Z, aa, aJ, aK, f, i, z, A int32
	var B, aL, aM, aN, aO, aP, aQ, aR, b1, b2, r, s, aS, aT, ab, ac int32
	var aU, aV, g, j, C, D, E, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, o, bc, bd, ad, be, t, bf, bg, k int32
	var F, bh, bi, G, bj, bk, H, bl, bm, u, I, b3, b4, b5, J, bn int32
	var bo, K, bp, bq, L, br, bs, bt, v int32
	var b6, b7 int64
	_, _ = bz, b5
	ae = 0
	bu = m.G0
	b = bu - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	af = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == ae {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto q
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 22929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, x+122245, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bt = m.G1
	Fn3370(m, bt+22914, 244, bt+3301)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 22929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27185
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, I+122245, b+32)
	a = m.M
	goto c
I:
	u = n + 2
	goto a
J:
	u = n + 3
	goto a
K:
	u = l2 + U
	goto a
f:
	bH = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[40])))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ar == 0 {
		goto L
	}
	bL = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	c = bL
M:
	if c == 0 {
		goto N
	}
	bN = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[41])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if at == 0 {
		goto O
	}
	bP = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	e = bP
P:
	if e != 0 {
		goto Q
	}
	ad = 246
t:
	be = m.G1
	Fn3370(m, be+22914, ad, be+3301)
	a = m.M
R:
	t = 0
u:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		k = t
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		k = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = t
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		v = k
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		v = k
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		v = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	v = k
	goto e
v:
	an = 3
	ao = l2 & an
	if ao == an {
		W = l2
		goto S
	}
	T = b + 80 + l2<<2
	U = 0
T:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if bC == 0 {
		goto K
	}
	V = U + 1
	if ao^V != 3 {
		T = T + 4
		U = V
		goto T
	}
	W = l2 + V
S:
	if uint32(l2) < 3 {
		goto f
	}
	l = b + 80 + W<<2
	n = W
U:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if bD == 0 {
		u = n
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bE != 0 {
		goto V
	}
	u = n + 1
	goto a
F:
	bA = m.G1
	bB = Fn3462(m, l3, ag, b+64, b+80, l2, w, bA+22929)
	a = m.M
	if bB < 0 {
		goto c
	}
	goto v
q:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	bv = m.G1
	bw = Fn3462(m, l3, ag, b+64, b+80, l2, w, bv+22929)
	a = m.M
	if bw < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	goto r
G:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	goto s
V:
	bF = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bF == 0 {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bG == 0 {
		goto J
	}
	ap = n + 4
	if ap != 3 {
		l = l + 16
		n = ap
		goto U
	}
	goto f
L:
	bM = m.Env.PyObject_GetAttr(m, d, aq)
	a = m.M
	c = bM
	goto M
N:
	bd = m.G1
	Fn3370(m, bd+22914, 245, bd+3301)
	a = m.M
	k = 0
	goto j
O:
	bQ = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	e = bQ
	goto P
Q:
	bR = m.G22
	if e == bR {
		goto w
	}
	bS = m.G21
	if e == bS {
		goto w
	}
	bT = m.G5
	if e != bT {
		goto ac
	}
w:
	bU = m.G22
	av = base.B2i32(e == bU)
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if av == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		Y = X
		goto ae
	}
	ay = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	Y = ay
ae:
	bV = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bW = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[42])))
	if h == 0 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
ag:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[43])))
	y = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483647), h)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if y != 0 {
		goto ah
	}
	o = 248
b:
	bc = m.G1
	Fn3370(m, bc+22914, o, bc+3301)
	a = m.M
	goto R
A:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	o = bb
	goto b
af:
	if Y <= 1073741823 {
		goto ai
	}
	o = 248
	goto b
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 <= 1073741823 {
		goto ak
	}
	o = 246
	goto b
ac:
	au = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if au < 0 {
		goto aj
	}
	av = au
	goto ad
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = m.G27
	if bZ == b0 {
		goto am
	}
	f = 0
	i = c
	z = b + 68
	A = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	B = Fn3379(m, i, z, A)
	a = m.M
	if f == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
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
	if B != 0 {
		goto an
	}
	ad = 256
	goto t
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto g
am:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aH + 1
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI + 1
ap:
	Z = 2
	aa = b + 64
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		f = q
		i = p
		z = aa
		A = Z
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		f = q
		i = p
		z = aa
		A = Z
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = q
	i = p
	z = aa
	A = Z
	goto m
an:
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
aq:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G27
	if b1 == b2 {
		goto ar
	}
	g = 0
	j = c
	C = b + 68
	D = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	E = Fn3379(m, j, C, D)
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
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if E != 0 {
		goto as
	}
	ad = 257
	goto t
ar:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aS + 1
at:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
au:
	ab = 2
	ac = b + 64
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		g = s
		j = r
		C = ac
		D = ab
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		g = s
		j = r
		C = ac
		D = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = s
	j = r
	C = ac
	D = ab
	goto o
as:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		t = a2
		goto u
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	t = a4
	goto u
ak:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	a7 = 246
	if a6 == 0 {
		ba = e
		bb = a7
		goto A
	}
	o = a7
	goto b
ai:
	a8 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	a9 = 248
	if a8 != 0 {
		o = a9
		goto b
	}
	ba = d
	bb = a9
	goto A
}
func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, ai, bI, K, aj, W, ak, X, al, bJ, bK, Y, am, Z, an int32
	var L, bL, bM, bN, bO, bP, ao, aa, ab, ap, bQ, aq, ar, ac, o, p int32
	var bR, bS, bT, bU, as, bV, at, u, c, bW, au, bX, bY, d, bZ, b0 int32
	var b1, b2, av, aw, ax, ay, az, aA, aB, b3, b4, aC, b5, b6, h, b7 int32
	var aD, b8, aE, b9, ca, i, aF, ad, aG, aH, aI, aJ, aK, cb, cc, ae int32
	var cd, aL, ce, aM, cf, cg, j, af, aN, aO, N, v, ch, ci, w, aP int32
	var aQ, aR, aS, aT, cj, ck, O, aU, aV, aW, aX, aY, aZ, ag, e, a0 int32
	var cl, a1, cm, a2, cn, co, g, a3, cp, cq, q, a4, cr, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var r, x, y, z, A, bo, bp, B, C, D, E, bq, br, F, G, H int32
	var P, Q, R, bs, bt, k, l, bu, bv, f, bw, ah, bx, s, t, by int32
	var bz, n, S, bA, bB, I, T, cs, ct, cu, U, bC, bD, V, bE, bF int32
	var bG, J int32
	var cv int64
	_, _ = bN, cu
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	cv = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	if l3 == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto c
	}
	if K == 0 {
		goto n
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto o
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 57556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27185
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, L+122245, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bG = m.G1
	Fn3370(m, bG+57540, 518, bG+3301)
	a = m.M
	J = 0
e:
	m.G0 = b + 80
	return J
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 57556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27185
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, T+122245, b+32)
	a = m.M
	goto c
P:
	I = o + 2
	goto b
Q:
	I = o + 3
	goto b
f:
	bV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[46])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if au == 0 {
		goto R
	}
	bX = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	d = bX
S:
	if d != 0 {
		goto T
	}
	f = 533
a:
	bw = m.G1
	Fn3370(m, bw+57540, f, bw+3301)
	a = m.M
	ah = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bx == ah {
		n = ah
		goto k
	}
	s = bx
	t = ah
l:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		n = t
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		n = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = t
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		J = n
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bA {
		J = n
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	if bB != 0 {
		J = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	J = n
	goto e
p:
	ao = (2 - l2) & 3
	if ao == 0 {
		ac = l2
		goto U
	}
	aa = l2
	ab = b + 72 + l2<<2
	ap = ao
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bQ == 0 {
		I = aa
		goto b
	}
	aq = aa + 1
	ar = ap + -1
	if ar != 0 {
		aa = aq
		ab = ab + 4
		ap = ar
		goto V
	}
	ac = aq
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = ac
	p = b + 72 + ac<<2
W:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if bR == 0 {
		I = o
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bS != 0 {
		goto X
	}
	I = o + 1
	goto b
M:
	bO = m.G1
	bP = Fn3462(m, l3, aj, b+56, b+72, l2, K, bO+57556)
	a = m.M
	if bP < 0 {
		goto c
	}
	goto p
n:
	if l2 != 2 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto f
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bJ = m.G1
	bK = Fn3462(m, l3, aj, b+56, b+72, l2, K, bJ+57556)
	a = m.M
	if bK < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
N:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto o
X:
	bT = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bT == 0 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bU == 0 {
		goto Q
	}
	as = o + 4
	if as != 2 {
		o = as
		p = p + 16
		goto W
	}
	goto f
R:
	bY = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	d = bY
	goto S
T:
	bZ = m.G22
	if d == bZ {
		goto q
	}
	b0 = m.G21
	if d == b0 {
		goto q
	}
	b1 = m.G5
	if d != b1 {
		goto ac
	}
q:
	b2 = m.G22
	ax = base.B2i32(d == b2)
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if ax == 0 {
		goto ae
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB < 1073741824 {
		bd = aB
		goto s
	}
	s = c
	t = aA
	goto l
g:
	if k == 0 {
		f = l
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		f = l
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = l
	goto a
t:
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		k = P
		l = R
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		k = P
		l = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	k = P
	l = R
	goto g
h:
	if G == 0 {
		k = F
		l = H
		goto g
	}
	P = F
	Q = G
	R = H
	goto t
m:
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		F = C
		G = D
		H = E
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		F = C
		G = D
		H = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	F = C
	G = D
	H = E
	goto h
i:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if x == 0 {
		F = y
		G = z
		H = A
		goto h
	}
	B = x
	C = y
	D = z
	E = A
	goto m
v:
	bn = 0
	r = bk
	x = bn
	y = bl
	z = bn
	A = bm
	goto i
ac:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if av <= aw {
		ax = aw
		goto ad
	}
	bk = d
	bl = av
	bm = 533
	goto v
w:
	bj = 0
	B = bh
	C = bj
	D = bj
	E = bi
	goto m
x:
	r = c
	x = 0
	y = bf
	z = bg
	A = 537
	goto i
s:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	s = c
	t = be
	goto l
ae:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[47])))
	if b4 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	h = Fn3379(m, b6, b+60, -2147483647)
	a = m.M
	if h == aC {
		goto z
	}
	b7 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[49])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aE == 0 {
		goto af
	}
	b9 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	i = b9
ag:
	aF = 535
	ad = 0
	if i == ad {
		bk = h
		bl = ad
		bm = aF
		goto v
	}
	aG = m.Env.PySequence_Contains(m, i, h)
	a = m.M
	if 0 <= aG {
		goto ah
	}
	r = h
	x = i
	y = ad
	z = 0
	A = aF
	goto i
y:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[49])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto ai
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	j = cf
aj:
	if j != 0 {
		goto ak
	}
	f = 536
	goto a
z:
	f = 535
	goto a
af:
	ca = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	i = ca
	goto ag
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if aG == 0 {
		goto y
	}
	cb = m.G55
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ae = 0
	Fn3418(m, cc, ae, ae, ae)
	a = m.M
	goto z
ai:
	cg = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	j = cg
	goto aj
ak:
	af = m.Env.PyObject_Size(m, j)
	a = m.M
	if af == -1 {
		bh = j
		bi = 536
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
	if N == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 2
D:
	v = m.Env.PyLong_FromSsize_t(m, af)
	a = m.M
	if v == 0 {
		bf = c
		bg = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	w = m.Env.PyObject_VectorcallMethod(m, ci, b+56, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto F
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if w == 0 {
		aT = 0
		bf = aT
		bg = aT
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	O = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto G
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if O == 0 {
		f = 537
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	ag = m.Env.PyLong_FromSsize_t(m, af)
	a = m.M
	if ag == 0 {
		f = 538
		goto a
	}
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		bh = ag
		bi = 538
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	cl = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[49])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a2 == 0 {
		goto am
	}
	cn = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	g = cn
an:
	if g != 0 {
		goto ao
	}
	P = 0
	Q = e
	R = 538
	goto t
am:
	co = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	g = co
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[48])))
	q = Fn3379(m, cq, b+60, -2147483647)
	a = m.M
	if q == 0 {
		B = g
		C = a3
		D = e
		E = 538
		goto m
	}
	a4 = 0
	cr = m.Env.PyObject_SetItem(m, g, q, e)
	a = m.M
	if !(a4 <= cr) {
		r = q
		x = g
		y = a4
		z = e
		A = 538
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto L
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741824 <= bc {
		s = c
		t = bb
		goto l
	}
	bd = bc
	goto s
}
func Fn3565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, ab, bx, x, ac, P, ad, Q, ae, by, bz, R, af, S, ag int32
	var y, bA, bB, bC, bD, bE, ah, T, U, ai, bF, aj, ak, V, k, l int32
	var bG, bH, bI, bJ, al, bK, am, W, c, bL, an, bM, bN, d, ao, bO int32
	var bP, bQ, bR, ap, aq, ar, as, z, at, bS, X, bT, o, au, av, bU int32
	var bV, bW, aw, n, bX, bY, A, ax, ay, az, aA, aB, aC, aD, bZ, Y int32
	var b0, p, aE, aF, b1, b2, b3, aG, f, aH, b4, Z, b5, q, aI, aJ int32
	var b6, b7, b8, aK, g, r, aL, aM, aN, aO, b9, ca, B, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, cb, cc, C, aX, aY, aZ, a0, a1, cd, ce, D int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, E, F, G, s, bd int32
	var be, H, I, J, bf, bg, h, i, bh, bi, bj, bk, e, bl, aa, bm int32
	var t, u, bn, bo, j, K, bp, bq, v, L, cf, cg, ch, N, br, bs int32
	var O, bt, bu, bv, w int32
	var ci int64
	_, _ = bC, ch
	bw = m.G0
	b = bw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	ci = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto l
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto m
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 6773
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27185
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, y+122245, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bv = m.G1
	Fn3370(m, bv+6757, 1018, bv+3301)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 6773
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27185
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, L+122245, b+32)
	a = m.M
	goto d
O:
	v = k + 2
	goto b
P:
	v = k + 3
	goto b
g:
	bK = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[52])))
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if an == 0 {
		goto Q
	}
	bM = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	d = bM
R:
	ao = 1019
	if d == 0 {
		e = ao
		goto a
	}
	bO = m.G22
	if d == bO {
		goto n
	}
	bP = m.G21
	if d == bP {
		goto n
	}
	bQ = m.G5
	if d != bQ {
		goto S
	}
n:
	bR = m.G22
	aq = base.B2i32(d == bR)
T:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		goto U
	}
	if 1073741823 < z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
V:
	at = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[53])))
	X = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[54])))
	bT = *(*int32)(unsafe.Add(a, uint32(X)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, X, bT)
	a = m.M
	if o == 0 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		n = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = au + 1
	n = o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if A != 0 {
		goto X
	}
	e = 1020
a:
	bl = m.G1
	Fn3370(m, bl+6757, e, bl+3301)
	a = m.M
	aa = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bm == aa {
		j = aa
		goto j
	}
	t = aa
	u = bm
s:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		j = t
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		j = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = t
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		w = j
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		w = j
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		w = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = j
	goto f
t:
	ah = (2 - l2) & 3
	if ah == 0 {
		V = l2
		goto Y
	}
	T = l2
	U = b + 56 + l2<<2
	ai = ah
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if bF == 0 {
		v = T
		goto b
	}
	aj = T + 1
	ak = ai + -1
	if ak != 0 {
		T = aj
		U = U + 4
		ai = ak
		goto Z
	}
	V = aj
Y:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = V
	l = b + 56 + V<<2
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if bG == 0 {
		v = k
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bH != 0 {
		goto ab
	}
	v = k + 1
	goto b
L:
	bD = m.G1
	bE = Fn3462(m, l3, ac, b+64, b+56, l2, x, bD+6773)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto t
l:
	if l2 != 2 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto g
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	by = m.G1
	bz = Fn3462(m, l3, ac, b+64, b+56, l2, x, by+6773)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto m
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bI == 0 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bJ == 0 {
		goto P
	}
	al = k + 4
	if al != 2 {
		k = al
		l = l + 16
		goto aa
	}
	goto g
Q:
	bN = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	d = bN
	goto R
u:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	e = bk
	goto a
h:
	if h == 0 {
		e = i
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		e = i
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		e = i
		goto a
	}
	bj = h
	bk = i
	goto u
v:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		h = H
		i = J
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		h = H
		i = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = H
	i = J
	goto h
k:
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if F == 0 {
		h = E
		i = G
		goto h
	}
	H = E
	I = F
	J = G
	goto v
x:
	bc = 0
	E = bc
	F = bc
	G = 1020
	s = c
	goto k
y:
	H = 0
	I = c
	J = 1022
	goto v
z:
	E = 0
	F = c
	G = 1022
	s = f
	goto k
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		e = ao
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	bb = 1019
	if ba != 0 {
		e = bb
		goto a
	}
	bj = d
	bk = bb
	goto u
S:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ap < 0 {
		goto ag
	}
	aq = ap
	goto T
c:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483646), int32(0))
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
	if C != 0 {
		goto ai
	}
	e = 1024
	goto a
B:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto c
U:
	if 1073741823 < z {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
aj:
	aD = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[53])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[56])))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, Y, b0)
	a = m.M
	if p == 0 {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		f = p
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aE + 1
	f = p
C:
	aH = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[53])))
	Z = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[57])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b4, Z, b5)
	a = m.M
	if q == 0 {
		goto al
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		g = q
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aI + 1
	g = q
D:
	r = Fn3481(m, f, g, 0)
	a = m.M
	if r != 0 {
		goto am
	}
	E = g
	F = c
	G = 1022
	s = f
	goto k
W:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto an
	}
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, av, bV)
	a = m.M
	if bW == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aw = Fn3383(m, X)
	a = m.M
	if aw == 0 {
		goto x
	}
	n = aw
	goto p
X:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC == 0 {
		aV = A
		goto B
	}
	goto c
ak:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ao
	}
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aF, b2)
	a = m.M
	if b3 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aG = Fn3383(m, Y)
	a = m.M
	if aG == 0 {
		goto y
	}
	f = aG
	goto C
al:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ap
	}
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b7)
	a = m.M
	if b8 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aK = Fn3383(m, Z)
	a = m.M
	if aK == 0 {
		goto z
	}
	g = aK
	goto D
am:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, ca, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if B == 0 {
		e = 1022
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	aV = B
	goto B
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483645), int32(0))
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto J
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if D == 0 {
		e = 1025
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto K
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		t = a6
		u = c
		goto s
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	t = a8
	u = c
	goto s
}
func Fn3662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, by, b, bz, Z, aa, an, bA, bB, i, J, bC, bD, bE, K, ao int32
	var c, ap, aq, bF, bG, j, ar, as, at, au, L, bH, bI, bJ, av, aw int32
	var ab, d, ax, ay, N, bK, ac, k, bL, az, ad, aA, ae, aB, bM, s int32
	var t, u, bN, aC, bO, aD, bP, bQ, f, x, aE, aF, aG, aH, bR, bS int32
	var bT, bU, e, aI, aJ, aK, bV, bW, aL, O, aM, bX, bY, bZ, b0, P int32
	var af, aN, b1, b2, b3, b4, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, ag, b5, a4, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, Q, l, ch, ci, ah, a5, a6, cj, ck, g, cl, cm int32
	var ai, aj, a7, a8, a9, ba, y, ak, bb, bc, z, bd, be, A, cn, bf int32
	var bg, R, B, C, D, bh, S, T, U, V, bi, bj, n, o, p, W int32
	var bk, bl, E, v, h, w, X, bm, bn, bo, bp, bq, al, F, G, H int32
	var br, bs, q, r, bt, bu, Y, bv, bw, bx, I int32
	var co int64
	_, _ = bE, bJ
	am = 0
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	bz = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	if l3 == am {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 11287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 122704
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, L+122245, b)
	a = m.M
a:
	bx = m.G1
	Fn3370(m, bx+11269, 1759, bx+3301)
	a = m.M
	I = 0
c:
	m.G0 = b + 80
	return I
d:
	if r == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		I = q
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bv {
		I = q
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bw
	if bw != 0 {
		I = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	I = q
	goto c
h:
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		q = F
		r = G
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		q = F
		r = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = F
	r = G
	goto d
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	bq = m.G1
	Fn3370(m, bq+11269, E, bq+3301)
	a = m.M
	al = 0
	if w == al {
		q = al
		r = v
		goto d
	}
	F = al
	G = v
	H = w
	goto h
I:
	ab = 0
	d = Fn3380(m, j, ab, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	if d != 0 {
		goto J
	}
	S = 1760
	T = j
	U = ab
	V = 0
K:
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		n = S
		o = U
		p = V
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		n = S
		o = U
		p = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	n = S
	o = U
	p = V
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		E = n
		v = o
		h = p
		w = d
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bk {
		E = n
		v = o
		h = p
		w = d
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bl
	if bl != 0 {
		E = n
		v = o
		h = p
		w = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = n
	v = o
	h = p
	w = d
	goto b
L:
	if i == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
M:
	aq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bG, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	if j != 0 {
		goto I
	}
	au = 0
	E = 1760
	v = au
	h = at
	w = au
	goto b
r:
	if l2 != 1 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	c = K
	goto l
s:
	bA = m.G1
	bB = Fn3462(m, l3, l1+l2<<2, b+72, b+56, l2, Z, bA+11287)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bB < 0 {
		goto L
	}
	if l2 != 0 {
		c = i
		goto l
	}
	if i != 0 {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 11287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 122704
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, J+122245, b+32)
	a = m.M
	goto a
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	goto s
J:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ac = bK
P:
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	if k == 0 {
		goto Q
	}
	bL = m.G5
	if k != bL {
		goto R
	}
Q:
	az = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if az != 0 {
		ac = az
		goto P
	}
	ad = 0
	s = ad
	t = ad
	u = ad
S:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[49])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto T
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	f = bP
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	x = 0
	if f == x {
		af = x
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH == 0 {
		goto v
	}
	bR = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	e = bR
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aI = 0
	if e == aI {
		af = aI
		goto m
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G28
	if bV != bW {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL <= O {
		goto y
	}
	if O <= aL>>1 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 1
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bX+O<<2))) = e
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	if t == aS {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto p
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	aZ = 0
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		F = a0
		G = aZ
		H = d
		goto h
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	F = a2
	G = aZ
	H = d
	goto h
R:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
X:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
Y:
	bM = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	s = k
	t = ae
	u = bM
	goto S
T:
	bQ = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	f = bQ
	goto U
f:
	Fn3372(m, N, t, s, u)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bh == 0 {
		n = B
		o = C
		p = D
		goto k
	}
	S = B
	T = bh
	U = C
	V = D
	goto K
Z:
	a3 = m.G1
	Fn3370(m, a3+11269, 1762, a3+3301)
	a = m.M
	Fn3371(m, N, b+68, b+64, b+60)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G26
	if ag != b5 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		l = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
	l = d
A:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[62])))
	ah = m.Env.PyUnicode_Concat(m, ci, l)
	a = m.M
	if ah != 0 {
		goto ab
	}
	B = 1764
	C = x
	D = l
	goto f
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
m:
	Fn3355(m, af)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3355(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	b2 = m.G39
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = Fn3369(m, N, b3)
	a = m.M
	if b4 != 0 {
		goto Z
	}
	B = 1762
	C = x
	D = 0
	goto f
v:
	if aF == 0 {
		goto ad
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if bS != 0 {
		bT = Fn3507(m, f, d)
		a = m.M
		e = bT
		goto w
	}
ad:
	bU = Fn3508(m, f, d)
	a = m.M
	e = bU
	goto w
B:
	af = e
	goto m
V:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	P = m.Env.PyObject_VectorcallMethod(m, b0, b+72, int32(-2147483646), int32(0))
	a = m.M
	if P != 0 {
		goto ac
	}
	goto B
y:
	bY = m.Env.PyList_Append(m, c, e)
	a = m.M
	if bY < 0 {
		goto B
	}
	goto e
aa:
	b6 = m.G24
	if ag != b6 {
		goto ae
	}
	b7 = m.G24
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Q = b9
C:
	if Q != 0 {
		l = Q
		goto A
	}
	B = 1764
	C = x
	D = 0
	goto f
ae:
	ca = m.G25
	if ag == ca {
		cb = m.G25
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		Q = cd
		goto C
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[64])))
	cg = m.Env.PyObject_Format(m, d, cf)
	a = m.M
	Q = cg
	goto C
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[65])))
	g = Fn3367(m, ck)
	a = m.M
	if g == 0 {
		goto af
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cm = m.G27
	if cl == cm {
		goto ag
	}
	y = g
	ak = 0
	bb = -2147483647
	bc = b + 76
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	z = Fn3379(m, y, bc, bb)
	a = m.M
	Fn3355(m, ak)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if z != 0 {
		goto ai
	}
af:
	R = 0
q:
	B = 1765
	C = ah
	D = R
	goto f
ai:
	A = 0
	cn = m.G5
	Fn3418(m, z, A, A, cn)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		R = A
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		R = A
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	R = A
	goto q
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a7 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a7 + 1
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a8 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a8 + 1
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	y = ai
	ak = aj
	bb = 2
	bc = b + 72
	goto ah
}
func Fn4374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bz, b, ag, L, N, ah, O, ai, P, aj, bA, bB, ak, bC, al int32
	var bD, am, s, bE, Q, bF, t, an, R, S, ao, u, ap, bG, aq, bH int32
	var ar, n, bI, as, at, bJ, bK, bL, v, bM, e, o, p, T, k, bN int32
	var U, i, bO, au, V, av, W, aw, bP, w, c, d, bQ, ax, bR, ay int32
	var bS, bT, f, az, bU, bV, q, aA, X, aB, aC, aD, aE, x, aF, aG int32
	var aH, aI, aJ, aK, y, aL, bW, z, j, h, bX, aM, bY, bZ, b0, b1 int32
	var b2, Y, aN, Z, aO, b3, aP, aa, aQ, b4, b5, ab, ac, aR, b6, aS int32
	var b7, b8, l, r, aT, A, aU, aV, aW, aX, aY, aZ, B, a0, a1, C int32
	var a2, a3, D, a4, a5, a6, ad, a7, a8, ae, a9, ba, af, bb, bc, bd int32
	var E, be, bf, bg, bh, bi, bj, bk, g, bl, bm, bn, bo, bp, bq, br int32
	var F, b9, ca, cb, G, bs, bt, H, bu, bv, I, bw, bx, by, J int32
	var cc, cd int64
	_, _, _ = bI, bL, cb
	K = 0
	bz = m.G0
	b = bz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ag = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == K {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 92794
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	bI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	as = n + 6388
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto O
	}
	at = 3
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+122245, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	by = m.G1
	Fn4266(m, by+92513, 190, by+1361)
	a = m.M
	J = 0
i:
	m.G0 = b + 112
	return J
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 92794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27185
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+122245, b+32)
	a = m.M
	goto f
C:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(k)+92))
	U = bN
Q:
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	if i == 0 {
		goto R
	}
	bO = m.G5
	if i != bO {
		goto S
	}
R:
	au = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if au != 0 {
		U = au
		goto Q
	}
	V = 0
	w = V
	c = V
	d = V
T:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[68])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto U
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	f = bS
V:
	if f == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	q = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483645), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto j
	}
	X = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aC = X
Y:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if q == 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = w
	if x == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		g = q
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		g = q
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK == 0 {
		bk = q
		goto E
	}
	g = q
a:
	if e == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		J = g
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		J = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = g
	goto i
c:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = bM
	o = v
	goto C
x:
	switch l2 + -2 {
	case 0:
		R = K
		goto F
	case 1:
		goto Z
	default:
		goto L
	}
y:
	bA = m.G1
	bB = Fn4368(m, l3, l1+l2<<2, b+64, b+88, l2, L, bA+92794)
	a = m.M
	if bB < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ak != 0 {
		s = ak
		goto aa
	}
	bC = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < al {
		goto ab
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = al + 1
ab:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	s = am
aa:
	if 1 < uint32(l2) {
		v = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if bE == 0 {
		br = l2
		goto B
	}
	Q = l2 + 1
	if Q == 2 {
		v = s
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+88+Q<<2)))
	if bF == 0 {
		br = Q
		goto B
	}
	v = s
	goto c
z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto y
A:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	goto z
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto A
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	if R != 0 {
		e = u
		o = R
		goto C
	}
	bG = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aq {
		goto ah
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aq + 1
ah:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	v = ar
	goto c
Z:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	R = t
	goto F
M:
	as = n + 6849
	goto N
O:
	at = 2
	goto P
S:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
aj:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ak:
	bP = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	w = i
	c = W
	d = bP
	goto T
U:
	bT = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	f = bT
	goto V
E:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = bk
	goto a
D:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	aL = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bW = m.G4
	z = 192
	if aL == y {
		r = z
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bW)))
	if j == h {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if aM&67108864 == 0 {
		goto al
	}
	bY = Fn4375(m, j, h)
	a = m.M
	ab = bY
G:
	if ab == 0 {
		r = z
		goto d
	}
o:
	ac = m.G1
	Fn4266(m, ac+92513, 192, ac+1361)
	a = m.M
	Fn4376(m, k, b+108, b+100, b+104)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aS == 0 {
		goto am
	}
	b7 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, e, aR)
	a = m.M
	l = b7
an:
	if l != 0 {
		goto ao
	}
	r = 195
d:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = w
	if A == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	a6 = m.G1
	Fn4266(m, a6+92513, r, a6+1361)
	a = m.M
	g = 0
	goto a
X:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB
	goto Y
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = w
	if E == 0 {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if d == 0 {
		g = l
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		g = l
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		g = l
		goto a
	}
	bk = l
	goto E
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+84))
	if -1 < b0 {
		goto e
	}
	if -1 < aM {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if b1&1073741824 == 0 {
		goto e
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if b2&64 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Y == 0 {
		goto ap
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aN < 1 {
		r = z
		goto d
	}
	Z = Y + 16
	aO = aN
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b3 == h {
		goto o
	}
	aP = aO + -1
	if aP == 0 {
		r = z
		goto d
	}
	Z = Z + 4
	aO = aP
	goto aq
e:
	b5 = m.Env.PyErr_GivenExceptionMatches(m, j, h)
	a = m.M
	ab = b5
	goto G
ap:
	aa = j
ar:
	if aa == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aQ != h {
		aa = aQ
		goto ar
	}
	goto o
as:
	b4 = m.G15
	ab = base.B2i32(h == b4)
	goto G
am:
	b8 = m.Env.PyObject_GetAttr(m, e, aR)
	a = m.M
	l = b8
	goto an
}
func Fn4418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bs, b, bt, J, K, Y, bu, bv, n, F, bw, bx, by, G, Z int32
	var L, aa, bz, N, bA, u, ab, H, bB, bC, bD, ac, ad, ae, bE, bF int32
	var bG, af, e, ag, bH, O, bI, v, ah, ai, bJ, bK, bL, aj, g, bM int32
	var bN, P, Q, ak, al, am, an, r, w, ao, ap, x, aq, ar, as, at int32
	var bO, bP, R, S, au, av, aw, ax, ay, y, s, az, o, aA, aB, aC int32
	var aD, aE, aF, bQ, aG, bR, aH, bS, bT, f, aI, aJ, T, bU, bV, t int32
	var aK, U, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT, c, aU, aV, bW int32
	var bX, bY, bZ, aW, aX, aY, aZ, b0, b1, b2, b3, b4, a0, a1, a2, a3 int32
	var a4, b5, a5, b6, a6, b7, b8, d, b9, z, ca, cb, V, cc, cd, ce int32
	var a7, i, cf, cg, ch, ci, cj, W, a8, a9, ck, A, ba, bb, bc, bd int32
	var be, bf, bg, bh, B, C, D, bi, bj, p, q, bk, j, k, bl, bm int32
	var bn, bo, l, I, bp, bq, br, E int32
	var cl int64
	_, _, _ = by, bD, b4
	X = 0
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	bt = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	if l3 == X {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 55456
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+122245, b+16)
	a = m.M
b:
	br = m.G1
	Fn4266(m, br+55425, 743, br+1361)
	a = m.M
	E = 0
f:
	m.G0 = b + 80
	return E
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		E = l
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		E = l
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	E = l
	goto f
c:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if k == 0 {
		l = j
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		l = j
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto e
a:
	bk = m.G1
	Fn4266(m, bk+55425, q, bk+1361)
	a = m.M
	j = 0
	k = p
	goto c
i:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		p = B
		q = D
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		p = B
		q = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = B
	q = D
	goto a
s:
	if a4 == 0 {
		goto t
	}
	b5 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[74])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if a6 == 0 {
		goto K
	}
	b7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	d = b7
L:
	if d != 0 {
		goto M
	}
	p = c
	q = 757
	goto a
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	a2 = m.G1
	Fn4266(m, a2+55425, 756, a2+1361)
	a = m.M
	a3 = 0
	j = a3
	k = a3
	goto c
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = m.G1
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, b1+35994, b)
	a = m.M
	goto u
d:
	aZ = m.G1
	Fn4266(m, aZ+55425, 755, aZ+1361)
	a = m.M
	l = 0
	goto e
j:
	ag = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[71])))
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[73])))
	bI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bH, O, bI)
	a = m.M
	if v == 0 {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		g = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
	g = v
w:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G27
	if bM == bN {
		goto P
	}
	r = 0
	w = g
	ao = b + 76
	ap = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	x = Fn4260(m, w, ao, ap)
	a = m.M
	if r == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if x == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = m.G27
	if bO == bP {
		goto R
	}
	ay = b + 76
	y = e
	s = 0
	az = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	o = Fn4260(m, y, ay, az)
	a = m.M
	if s == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if o == 0 {
		goto d
	}
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[75])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aH == 0 {
		goto T
	}
	bS = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, o, aG)
	a = m.M
	f = bS
U:
	aI = 756
	if f != 0 {
		goto V
	}
	p = 0
	q = aI
	goto a
W:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto X
	}
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ae, bF)
	a = m.M
	if bG == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	af = Fn4269(m, N)
	a = m.M
	if af == 0 {
		goto d
	}
	e = af
	goto j
Y:
	if n == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	aa = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[71])))
	N = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[72])))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bz, N, bA)
	a = m.M
	if u == 0 {
		goto W
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		e = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
	e = u
	goto j
p:
	if l2 != 1 {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	L = G
	goto n
q:
	bu = m.G1
	bv = Fn4368(m, l3, l1+l2<<2, b+72, b+68, l2, J, bu+55456)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bv < 0 {
		goto Y
	}
	if l2 != 0 {
		L = n
		goto n
	}
	if n != 0 {
		L = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 55456
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 122704
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+122245, b+48)
	a = m.M
	goto b
I:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto q
l:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
O:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto ab
	}
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ai, bK)
	a = m.M
	if bL == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aj = Fn4269(m, O)
	a = m.M
	if aj == 0 {
		goto l
	}
	g = aj
	goto w
P:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ac:
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ad:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto A
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	r = Q
	w = P
	ao = b + 72
	ap = 2
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
af:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto B
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ay = b + 72
	y = R
	s = S
	az = 2
	goto S
T:
	bT = m.Env.PyObject_GetAttr(m, o, aG)
	a = m.M
	f = bT
	goto U
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ag:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bV, b+72, int32(-2147483647), T)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto o
	}
	U = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		aM = U
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL
ah:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if t == 0 {
		p = T
		q = aI
		goto a
	}
	h = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if h == 0 {
		B = 0
		C = t
		D = 756
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if aR == 0 {
		goto N
	}
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aS != 0 {
		c = aS
		goto ai
	}
	aT = Fn4414(m)
	a = m.M
	if aT == 0 {
		goto u
	}
	c = aT
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bW = m.G22
	if c == bW {
		goto E
	}
	bX = m.G21
	if c == bX {
		goto E
	}
	bY = m.G5
	if c != bY {
		goto aj
	}
E:
	bZ = m.G22
	a4 = base.B2i32(c == bZ)
	goto s
aj:
	aW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aW {
		a4 = aW
		goto s
	}
	p = c
	q = 757
	goto a
t:
	bf = m.G21
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		j = bf
		k = c
		goto c
	}
	bh = m.G21
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	j = bh
	k = c
	goto c
K:
	b8 = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	d = b8
	goto L
M:
	b9 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[77])))
	ca = m.G5
	if z != ca {
		goto ak
	}
	cb = m.G5
	if d != cb {
		goto g
	}
	A = 1
h:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if A == 0 {
		goto t
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		j = bc
		k = c
		goto c
	}
	be = m.G22
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	j = be
	k = c
	goto c
al:
	ck = m.Env.PyUnicode_Equal(m, d, z)
	a = m.M
	A = base.B2i32(ck != 0)
	goto h
g:
	a7 = 757
	i = m.Env.PyObject_RichCompare(m, d, z, int32(2))
	a = m.M
	if i == 0 {
		B = c
		C = d
		D = a7
		goto i
	}
	cf = m.G22
	if i == cf {
		goto G
	}
	cg = m.G21
	if i == cg {
		goto G
	}
	ch = m.G5
	if i != ch {
		goto am
	}
G:
	ci = m.G22
	W = base.B2i32(i == ci)
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if W < 0 {
		B = c
		C = d
		D = a7
		goto i
	}
	A = W
	goto h
ak:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G25
	if V == cc {
		goto g
	}
	cd = m.G24
	if V != cd {
		goto ao
	}
	if d != z {
		goto g
	}
	A = 1
	goto h
ao:
	ce = m.G26
	if V != ce {
		goto g
	}
	if d != z {
		goto al
	}
	A = 1
	goto h
am:
	cj = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	W = cj
	goto an
}
func Fn4420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bs, b, bt, J, K, Y, bu, bv, n, F, bw, bx, by, G, Z int32
	var L, aa, bz, N, bA, u, ab, H, bB, bC, bD, ac, ad, ae, bE, bF int32
	var bG, af, e, ag, bH, O, bI, v, ah, ai, bJ, bK, bL, aj, g, bM int32
	var bN, P, Q, ak, al, am, an, r, w, ao, ap, x, aq, ar, as, at int32
	var bO, bP, R, S, au, av, aw, ax, ay, y, s, az, o, aA, aB, aC int32
	var aD, aE, aF, bQ, aG, bR, aH, bS, bT, f, aI, aJ, T, bU, bV, t int32
	var aK, U, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT, c, aU, aV, bW int32
	var bX, bY, bZ, aW, aX, aY, aZ, b0, b1, b2, b3, b4, a0, a1, a2, a3 int32
	var a4, b5, a5, b6, a6, b7, b8, d, b9, z, ca, cb, V, cc, cd, ce int32
	var a7, i, cf, cg, ch, ci, cj, W, a8, a9, ck, A, ba, bb, bc, bd int32
	var be, bf, bg, bh, B, C, D, bi, bj, p, q, bk, j, k, bl, bm int32
	var bn, bo, l, I, bp, bq, br, E int32
	var cl int64
	_, _, _ = by, bD, b4
	X = 0
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	bt = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	if l3 == X {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 55400
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+122245, b+16)
	a = m.M
b:
	br = m.G1
	Fn4266(m, br+55369, 778, br+1361)
	a = m.M
	E = 0
f:
	m.G0 = b + 80
	return E
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		E = l
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		E = l
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	E = l
	goto f
c:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if k == 0 {
		l = j
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		l = j
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto e
a:
	bk = m.G1
	Fn4266(m, bk+55369, q, bk+1361)
	a = m.M
	j = 0
	k = p
	goto c
i:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		p = B
		q = D
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		p = B
		q = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = B
	q = D
	goto a
s:
	if a4 == 0 {
		goto t
	}
	b5 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[74])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if a6 == 0 {
		goto K
	}
	b7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	d = b7
L:
	if d != 0 {
		goto M
	}
	p = c
	q = 781
	goto a
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	a2 = m.G1
	Fn4266(m, a2+55369, 780, a2+1361)
	a = m.M
	a3 = 0
	j = a3
	k = a3
	goto c
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = m.G1
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, b1+35994, b)
	a = m.M
	goto u
d:
	aZ = m.G1
	Fn4266(m, aZ+55369, 779, aZ+1361)
	a = m.M
	l = 0
	goto e
j:
	ag = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[71])))
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[73])))
	bI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bH, O, bI)
	a = m.M
	if v == 0 {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		g = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
	g = v
w:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G27
	if bM == bN {
		goto P
	}
	r = 0
	w = g
	ao = b + 76
	ap = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	x = Fn4260(m, w, ao, ap)
	a = m.M
	if r == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if x == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = m.G27
	if bO == bP {
		goto R
	}
	ay = b + 76
	y = e
	s = 0
	az = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	o = Fn4260(m, y, ay, az)
	a = m.M
	if s == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if o == 0 {
		goto d
	}
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[75])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aH == 0 {
		goto T
	}
	bS = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, o, aG)
	a = m.M
	f = bS
U:
	aI = 780
	if f != 0 {
		goto V
	}
	p = 0
	q = aI
	goto a
W:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto X
	}
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ae, bF)
	a = m.M
	if bG == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	af = Fn4269(m, N)
	a = m.M
	if af == 0 {
		goto d
	}
	e = af
	goto j
Y:
	if n == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	aa = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[71])))
	N = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[72])))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bz, N, bA)
	a = m.M
	if u == 0 {
		goto W
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		e = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
	e = u
	goto j
p:
	if l2 != 1 {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	L = G
	goto n
q:
	bu = m.G1
	bv = Fn4368(m, l3, l1+l2<<2, b+72, b+68, l2, J, bu+55400)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bv < 0 {
		goto Y
	}
	if l2 != 0 {
		L = n
		goto n
	}
	if n != 0 {
		L = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 55400
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 122704
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+122245, b+48)
	a = m.M
	goto b
I:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto q
l:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
O:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto ab
	}
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ai, bK)
	a = m.M
	if bL == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aj = Fn4269(m, O)
	a = m.M
	if aj == 0 {
		goto l
	}
	g = aj
	goto w
P:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ac:
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ad:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto A
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	r = Q
	w = P
	ao = b + 72
	ap = 2
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
af:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto B
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ay = b + 72
	y = R
	s = S
	az = 2
	goto S
T:
	bT = m.Env.PyObject_GetAttr(m, o, aG)
	a = m.M
	f = bT
	goto U
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ag:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bV, b+72, int32(-2147483647), T)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto o
	}
	U = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		aM = U
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL
ah:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if t == 0 {
		p = T
		q = aI
		goto a
	}
	h = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if h == 0 {
		B = 0
		C = t
		D = 780
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if aR == 0 {
		goto N
	}
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aS != 0 {
		c = aS
		goto ai
	}
	aT = Fn4414(m)
	a = m.M
	if aT == 0 {
		goto u
	}
	c = aT
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bW = m.G22
	if c == bW {
		goto E
	}
	bX = m.G21
	if c == bX {
		goto E
	}
	bY = m.G5
	if c != bY {
		goto aj
	}
E:
	bZ = m.G22
	a4 = base.B2i32(c == bZ)
	goto s
aj:
	aW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aW {
		a4 = aW
		goto s
	}
	p = c
	q = 781
	goto a
t:
	bf = m.G21
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		j = bf
		k = c
		goto c
	}
	bh = m.G21
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	j = bh
	k = c
	goto c
K:
	b8 = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	d = b8
	goto L
M:
	b9 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[78])))
	ca = m.G5
	if z != ca {
		goto ak
	}
	cb = m.G5
	if d != cb {
		goto g
	}
	A = 1
h:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if A == 0 {
		goto t
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		j = bc
		k = c
		goto c
	}
	be = m.G22
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	j = be
	k = c
	goto c
al:
	ck = m.Env.PyUnicode_Equal(m, d, z)
	a = m.M
	A = base.B2i32(ck != 0)
	goto h
g:
	a7 = 781
	i = m.Env.PyObject_RichCompare(m, d, z, int32(2))
	a = m.M
	if i == 0 {
		B = c
		C = d
		D = a7
		goto i
	}
	cf = m.G22
	if i == cf {
		goto G
	}
	cg = m.G21
	if i == cg {
		goto G
	}
	ch = m.G5
	if i != ch {
		goto am
	}
G:
	ci = m.G22
	W = base.B2i32(i == ci)
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if W < 0 {
		B = c
		C = d
		D = a7
		goto i
	}
	A = W
	goto h
ak:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G25
	if V == cc {
		goto g
	}
	cd = m.G24
	if V != cd {
		goto ao
	}
	if d != z {
		goto g
	}
	A = 1
	goto h
ao:
	ce = m.G26
	if V != ce {
		goto g
	}
	if d != z {
		goto al
	}
	A = 1
	goto h
am:
	cj = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	W = cj
	goto an
}
func Fn5293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, ak, by, z, al, P, am, Q, an, bz, bA, R, ao, S, ap int32
	var A, bB, bC, bD, bE, bF, aq, T, U, ar, bG, as, at, V, j, k int32
	var bH, bI, bJ, bK, au, av, l, aw, bL, bM, f, ax, ay, bN, bO, bP int32
	var bQ, az, aA, aB, aC, aD, bR, W, bS, r, aE, aF, bT, bU, bV, aG int32
	var n, aH, bW, X, bX, s, aI, aJ, bY, bZ, b0, aK, aL, aM, aN, b1 int32
	var b2, h, b3, b4, Y, Z, aO, aP, aQ, aR, t, aS, aa, aT, e, aU int32
	var aV, ab, b5, aW, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, B int32
	var C, ac, u, aX, o, D, aY, aZ, ad, a0, a1, a2, a3, g, a4, ch int32
	var ci, cj, a5, v, a6, a7, ck, cl, w, a8, a9, ba, ae, bb, bc, bd int32
	var E, F, af, be, bf, ag, bg, G, H, I, bh, bi, ah, ai, aj, c int32
	var d, bj, p, q, bk, bl, bm, bn, i, J, bo, bp, K, bq, br, x int32
	var L, cm, cn, co, N, bs, bt, O, bu, bv, bw, y int32
	var cp int64
	_, _ = bD, co
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	cp = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto l
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto m
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 4257
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27185
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, A+122245, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bw = m.G1
	Fn4944(m, bw+4206, 1135, bw+3579)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 4257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27185
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, L+122245, b+32)
	a = m.M
	goto c
J:
	x = j + 2
	goto b
K:
	x = j + 3
	goto b
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	f = m.Env.PyObject_VectorcallMethod(m, bM, b+80, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if f == 0 {
		goto M
	}
	bN = m.G22
	if f == bN {
		goto o
	}
	bO = m.G21
	if f == bO {
		goto o
	}
	bP = m.G5
	if f != bP {
		goto N
	}
o:
	bQ = m.G22
	aC = base.B2i32(f == bQ)
O:
	if aC != 0 {
		goto P
	}
	aD = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[82])))
	W = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[83])))
	bS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bR, W, bS)
	a = m.M
	if r == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		n = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	n = r
p:
	aH = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[82])))
	X = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[83])))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bW, X, bX)
	a = m.M
	if s == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		E = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
	E = s
q:
	F = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if F == 0 {
		af = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = n
	p = F
	q = 0
s:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if q == 0 {
		i = p
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		i = p
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		i = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = p
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		y = i
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		y = i
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = i
	goto e
u:
	aq = (2 - l2) & 3
	if aq == 0 {
		V = l2
		goto S
	}
	T = l2
	U = b + 64 + l2<<2
	ar = aq
T:
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if bG == 0 {
		x = T
		goto b
	}
	as = T + 1
	at = ar + -1
	if at != 0 {
		T = as
		U = U + 4
		ar = at
		goto T
	}
	V = as
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = V
	k = b + 64 + V<<2
U:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if bH == 0 {
		x = j
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bI != 0 {
		goto V
	}
	x = j + 1
	goto b
G:
	bE = m.G1
	bF = Fn5146(m, l3, al, b+80, b+64, l2, z, bE+4257)
	a = m.M
	if bF < 0 {
		goto c
	}
	goto u
l:
	if l2 != 2 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	goto f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bz = m.G1
	bA = Fn5146(m, l3, al, b+80, b+64, l2, z, bz+4257)
	a = m.M
	if bA < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
H:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto m
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bJ == 0 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bK == 0 {
		goto K
	}
	au = j + 4
	if au != 2 {
		j = au
		k = k + 16
		goto U
	}
	goto f
a:
	bj = m.G1
	Fn4944(m, bj+4206, d, bj+3579)
	a = m.M
	p = 0
	q = c
	goto s
M:
	aB = m.G1
	Fn4944(m, aB+4206, 1136, aB+3579)
	a = m.M
	i = 0
	goto g
N:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if az <= aA {
		aC = aA
		goto O
	}
	c = az
	d = 1137
	goto a
v:
	c = 0
	d = 1138
	goto a
j:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = ai
	d = aj
	goto a
w:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		c = H
		d = I
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		c = H
		d = I
		goto a
	}
	ah = G
	ai = H
	aj = I
	goto j
r:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	ag = 0
	bg = 1138
	if af == ag {
		c = ag
		d = bg
		goto a
	}
	G = af
	H = ag
	I = bg
	goto w
y:
	af = 0
	goto r
P:
	aL = 0
	aM = m.Env.PyObject_Size(m, f)
	a = m.M
	if aM != -1 {
		goto aa
	}
	c = aL
	d = 1139
	goto a
Q:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ab
	}
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aF, bU)
	a = m.M
	if bV == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aG = Fn4947(m, W)
	a = m.M
	if aG == 0 {
		goto v
	}
	n = aG
	goto p
R:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ac
	}
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aJ, bZ)
	a = m.M
	if b0 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aK = Fn4947(m, X)
	a = m.M
	if aK != 0 {
		E = aK
		goto q
	}
	goto y
aa:
	if 1 < aM {
		goto ad
	}
	aN = 1140
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[84])))
	h = Fn4925(m, b2)
	a = m.M
	if h == 0 {
		c = aL
		d = aN
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = m.G27
	if b3 == b4 {
		goto ae
	}
	t = h
	aS = b + 84
	aa = 0
	aT = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	e = Fn4931(m, t, aS, aT)
	a = m.M
	Fn4894(m, aa)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if e != 0 {
		goto ag
	}
	c = 0
	d = aN
	goto a
k:
	a4 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = Fn5155(m, b+80, 3, cj+39, a5<<25>>31+int32(uint32(a5)>>2)&7)
	a = m.M
	if v != 0 {
		goto ah
	}
	G = g
	H = e
	I = 1141
	goto w
ad:
	C = 0
	ac = 1142
	u = Fn5141(m, f, C, C)
	a = m.M
	if u == C {
		c = C
		d = ac
		goto a
	}
	aX = 0
	o = Fn5141(m, f, 1, aX)
	a = m.M
	if o == aX {
		goto A
	}
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	p = D
	q = 0
	goto s
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	t = Y
	aS = b + 80
	aa = Z
	aT = 2
	goto af
ag:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G26
	if ab != b5 {
		goto ak
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		g = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aW + 1
	g = e
	goto k
ak:
	b6 = m.G24
	if ab != b6 {
		goto al
	}
	b7 = m.G24
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = b9
C:
	if B != 0 {
		g = B
		goto k
	}
	c = e
	d = 1141
	goto a
al:
	ca = m.G25
	if ab == ca {
		cb = m.G25
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		B = cd
		goto C
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[87])))
	cg = m.Env.PyObject_Format(m, e, cf)
	a = m.M
	B = cg
	goto C
A:
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	ad = 0
	if o == ad {
		c = ad
		d = ac
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		c = ad
		d = ac
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	a2 = 0
	a3 = 1142
	if a1 != 0 {
		c = a2
		d = a3
		goto a
	}
	ah = o
	ai = a2
	aj = a3
	goto j
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	w = Fn4931(m, cl, b+76, -2147483647)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	ba = 1141
	if w == 0 {
		c = e
		d = ba
		goto a
	}
	ae = 0
	Fn4979(m, w, ae, ae, ae)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		c = e
		d = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	bd = 1141
	if bc == 0 {
		ah = w
		ai = e
		aj = bd
		goto j
	}
	c = e
	d = bd
	goto a
}
func Fn5323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, bQ, b, bR, L, ay, ab, az, bS, bT, bU, bV, bW, N, bX, bY int32
	var bZ, ac, aA, ad, b0, b1, aB, b2, q, aC, O, b3, b4, b5, b6, b7 int32
	var e, aD, w, aE, aF, c, ae, P, x, b8, b9, ca, cb, af, j, cc int32
	var aG, cd, ce, cf, aH, aI, aJ, cg, ag, ch, y, aK, aL, ci, cj, ck int32
	var aM, f, cl, aN, cm, aO, cn, co, d, aP, aQ, aR, aS, cp, ah, cq int32
	var z, aT, aU, cr, cs, ct, aV, g, cu, aW, cv, aX, cw, cx, h, aY int32
	var aZ, a0, cy, cz, ai, aj, a1, a2, a3, a4, a5, A, r, a6, a7, s int32
	var a8, a9, ba, bb, cA, cB, ak, al, bc, bd, be, bf, t, bg, k, bh int32
	var cC, l, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, am, bs, bt, bu int32
	var an, bv, u, Q, R, S, bw, bx, ao, ap, aq, ar, as, T, U, V int32
	var W, X, by, bz, B, C, n, D, bA, bB, at, au, av, E, F, Y int32
	var G, bC, bD, bE, bF, v, H, bG, aw, I, J, bH, bI, o, p, bJ int32
	var bK, i, Z, bL, bM, aa, bN, bO, bP, K int32
	var cD int64
	_, _ = bZ, b5
	ax = 0
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	bR = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ax {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 77861
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 122704
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, O+122245, b)
	a = m.M
a:
	bP = m.G1
	Fn4944(m, bP+77810, 1843, bP+3579)
	a = m.M
	K = 0
c:
	m.G0 = b + 80
	return K
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bO
	if bO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		K = i
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		K = i
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	if bM != 0 {
		K = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = i
	goto c
K:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[89])))
	e = Fn4924(m, q, b7)
	a = m.M
	if e != 0 {
		goto L
	}
	aD = 0
	u = q
	Q = aD
	R = aD
	S = 1845
e:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = 0
	ap = Q
	aq = 0
	ar = R
	as = S
M:
	if ap == 0 {
		B = ao
		C = aq
		n = ar
		D = as
		goto f
	}
	T = ao
	U = ap
	V = aq
	W = ar
	X = as
N:
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		B = T
		C = V
		n = W
		D = X
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		B = T
		C = V
		n = W
		D = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	B = T
	C = V
	n = W
	D = X
f:
	if n == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if C == 0 {
		v = B
		H = D
		goto d
	}
	at = B
	au = C
	av = D
p:
	E = at
	F = 0
	Y = au
	G = av
O:
	bC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	if F == 0 {
		v = E
		H = G
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		v = E
		H = G
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		v = E
		H = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = E
	H = G
d:
	bG = m.G1
	Fn4944(m, bG+77810, H, bG+3579)
	a = m.M
	aw = 0
	if e == aw {
		o = v
		p = aw
		goto h
	}
	I = v
	J = aw
r:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		o = I
		p = J
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		o = I
		p = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = I
	p = J
h:
	if o == 0 {
		i = p
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		i = p
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
	goto b
i:
	ad = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[90])))
	aB = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[91])))
	q = Fn4923(m, b1, b+64, aB, b2, aB)
	a = m.M
	if q != 0 {
		goto K
	}
	aC = m.G1
	Fn4944(m, aC+77810, 1845, aC+3579)
	a = m.M
	i = 0
	goto b
m:
	if l2 != 1 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto i
H:
	bU = m.G1
	bV = Fn5146(m, l3, ay, b+64, b+60, l2, L, bU+77861)
	a = m.M
	if bV < 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bW != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 77861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 122704
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, N+122245, b+32)
	a = m.M
	goto a
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bS = m.G1
	bT = Fn5146(m, l3, ay, b+64, b+60, l2, L, bS+77861)
	a = m.M
	if 0 <= bT {
		goto i
	}
	goto n
L:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto R
	}
	an = 1847
t:
	bv = m.G1
	Fn4944(m, bv+77810, an, bv+3579)
	a = m.M
	I = c
	J = 0
	goto r
R:
	ae = 1847
	P = 0
	x = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	af = Fn4932(m, x+808808, P, b8, P, b9, ca, cb)
	a = m.M
	if af == 0 {
		u = c
		Q = 0
		R = P
		S = ae
		goto e
	}
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		u = c
		Q = af
		R = P
		S = ae
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cc))) = af
	aG = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[95])))
	cf = m.Env.PyDict_SetItem(m, c, ce, j)
	a = m.M
	if !(aG <= cf) {
		u = c
		Q = aG
		R = j
		S = ae
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aJ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[82])))
	ag = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[96])))
	ch = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ag, ch)
	a = m.M
	if y == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		f = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	f = y
v:
	cl = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[97])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aO == 0 {
		goto T
	}
	cn = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	d = cn
U:
	if d != 0 {
		goto V
	}
	aP = 0
	T = c
	U = f
	V = aP
	W = aP
	X = 1848
	goto N
S:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto w
	}
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aL, cj)
	a = m.M
	if ck != 0 {
		goto W
	}
	an = 1848
	goto t
w:
	aM = Fn4947(m, ag)
	a = m.M
	if aM != 0 {
		f = aM
		goto v
	}
	an = 1848
	goto t
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
T:
	co = m.Env.PyObject_GetAttr(m, f, aN)
	a = m.M
	d = co
	goto U
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[82])))
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[96])))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ah, cq)
	a = m.M
	if z == 0 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		g = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	g = z
y:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[98])))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aX == 0 {
		goto Y
	}
	cw = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	h = cw
Z:
	aY = 1850
	if h == 0 {
		E = c
		F = g
		Y = d
		G = aY
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = m.G27
	if cy == cz {
		goto aa
	}
	a5 = b + 68
	A = h
	r = 0
	a6 = -2147483648
ab:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = Fn4931(m, A, a5, a6)
	a = m.M
	if r == a7 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if s == 0 {
		at = c
		au = d
		av = aY
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = m.G27
	if cA == cB {
		goto ac
	}
	t = d
	bg = b + 64 | 4
	k = 0
	bh = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	cC = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[99])))
	if l == 0 {
		bs = s
		bt = t
		bu = k
		goto ae
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 1
af:
	bj = m.Env.PyObject_Vectorcall(m, t, bg, bh, l)
	a = m.M
	if k == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if bj != 0 {
		I = c
		J = bj
		goto r
	}
	am = 0
	bs = am
	bt = am
	bu = am
ae:
	ao = c
	ap = bs
	aq = bt
	ar = bu
	as = 1848
	goto M
E:
	at = c
	au = d
	av = 1850
	goto p
X:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ag
	}
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aU, cs)
	a = m.M
	if ct == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aV = Fn4947(m, ah)
	a = m.M
	if aV == 0 {
		goto E
	}
	g = aV
	goto y
Y:
	cx = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	h = cx
	goto Z
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
ai:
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
	a5 = b + 64
	A = ai
	r = aj
	a6 = 1
	goto ab
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bd + 1
ak:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	t = ak
	bg = b + 64
	k = al
	bh = 2
	goto ad
}
func Fn6093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, bw, b, q, bx, by, af, L, bz, bA, bB, bC, ag, N, bD, ah int32
	var bE, bF, g, O, bG, bH, y, ai, D, aj, bI, ak, bJ, bK, bL, P int32
	var E, al, am, an, ao, bM, ap, Q, bN, aq, bO, bP, l, u, bQ, ar int32
	var bR, as, bS, bT, j, at, au, bU, av, bV, aw, bW, bX, R, ax, bY int32
	var bZ, b0, b1, S, ay, F, az, aA, aB, aC, b2, aD, b3, G, aE, aF int32
	var b4, r, aG, b5, aH, T, b6, aI, b7, b8, h, aJ, b9, aK, U, ca int32
	var aL, cb, cc, i, aM, H, cd, ce, aN, cf, aO, cg, ch, ci, cj, v int32
	var aP, aQ, aR, aS, ck, aT, V, cl, aU, cm, cn, n, w, co, aV, cp int32
	var aW, cq, cr, k, aX, aY, cs, aZ, ct, a0, cu, cv, W, a1, cw, cx int32
	var cy, cz, X, a2, I, a3, a4, a5, a6, a7, a8, a9, cA, cB, ba, cC int32
	var bb, cD, cE, cF, bc, cG, z, bd, be, bf, bg, cH, bh, Y, cI, bi int32
	var cJ, cK, o, Z, cL, bj, cM, bk, cN, cO, s, bl, bm, cP, cQ, J int32
	var bn, bo, bp, bq, cR, cS, cT, cU, cV, cW, t, br, bs, bt, aa, ab int32
	var ac, cX, cY, cZ, c0, x, c1, c2, bu, A, B, C, c, d, e, f int32
	var ad, c3, bv, K, ae int32
	p = 0
	bw = m.G0
	b = bw - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto A
	case 1:
		goto B
	default:
		ae = p
	}
f:
	m.G0 = b + 32
	return ae
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6003(m, l0)
	a = m.M
	ae = K
	goto f
a:
	Fn5973(m, e)
	a = m.M
	Fn5973(m, d)
	a = m.M
	ad = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if c3 == ad {
		K = ad
		goto c
	}
	bv = m.G1
	Fn6098(m)
	a = m.M
	Fn5991(m, bv+53670, f, bv+1799)
	a = m.M
	K = ad
	goto c
b:
	c = A
	d = 0
	e = B
	f = C
	goto a
g:
	A = l1
	B = 0
	C = bu
	goto b
B:
	if l2 != 0 {
		goto C
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	Fn6094(m, r, b+8, b+4, b)
	a = m.M
	Fn6076(m, r, b+20, b+16, b+12)
	a = m.M
	b5 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[100])))
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aI == aG {
		goto D
	}
	b7 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, T, aH)
	a = m.M
	h = b7
E:
	aJ = 299
	if h != 0 {
		goto F
	}
	br = aJ
G:
	bs = 0
	bt = br
H:
	aa = 0
	ab = bs
	ac = bt
h:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn6075(m, r, cX, cY, cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5973(m, c0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5973(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5973(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	c = r
	d = aa
	e = ab
	f = ac
	goto a
A:
	by = m.G5
	if l2 == by {
		goto I
	}
	af = 290
	L = 0
	if l2 == L {
		A = l1
		B = L
		C = af
		goto b
	}
	bz = m.G1
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+36199)
	a = m.M
	A = l1
	B = L
	C = af
	goto b
I:
	bC = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[100])))
	N = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ah == 0 {
		goto J
	}
	bE = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, N, ag)
	a = m.M
	g = bE
K:
	O = 293
	if g == 0 {
		bu = O
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = m.G28
	y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bG != bH {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ai <= D {
		goto i
	}
	if D <= ai>>1 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj + 1
M:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D + 1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(bI+D<<2))) = y
d:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bM = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[102])))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aq == 0 {
		goto N
	}
	bO = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, Q, ap)
	a = m.M
	l = bO
O:
	u = 295
	if l == 0 {
		bu = u
		goto g
	}
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[103])))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if as == 0 {
		goto P
	}
	bS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l, ar)
	a = m.M
	j = bS
Q:
	if j == 0 {
		A = l1
		B = l
		C = u
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bU = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[104])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+64))
	if aw == 0 {
		goto R
	}
	bW = m.G1
	bX = m.Env.Py_EnterRecursiveCall(m, bW+12537)
	a = m.M
	if bX == 0 {
		goto S
	}
	c = l1
	d = j
	e = 0
	f = u
	goto a
J:
	bF = m.Env.PyObject_GetAttr(m, N, ag)
	a = m.M
	g = bF
	goto K
L:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	P = 0
	E = m.Env.PyObject_VectorcallMethod(m, bL, b+24, int32(-2147483646), P)
	a = m.M
	if E == P {
		c = l1
		d = P
		e = g
		f = O
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
i:
	ak = 0
	bJ = m.Env.PyList_Append(m, g, y)
	a = m.M
	if ak <= bJ {
		goto d
	}
	c = l1
	d = ak
	e = g
	f = O
	goto a
N:
	bP = m.Env.PyObject_GetAttr(m, Q, ap)
	a = m.M
	l = bP
	goto O
P:
	bT = m.Env.PyObject_GetAttr(m, l, ar)
	a = m.M
	j = bT
	goto Q
l:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	b2 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aD {
		goto T
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aD + 1
T:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	b4 = m.G5
	ae = b4
	goto f
R:
	S = 0
	ay = m.Env.PyObject_Call(m, j, av, S)
	a = m.M
	if ay == S {
		c = l1
		d = j
		e = S
		f = u
		goto a
	}
	F = ay
	goto l
S:
	R = 0
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, j, av, R)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		F = ax
		goto l
	}
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY != 0 {
		c = l1
		d = j
		e = R
		f = u
		goto a
	}
	bZ = m.G1
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+50997)
	a = m.M
	c = l1
	d = j
	e = R
	f = u
	goto a
F:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = m.G28
	if cA != cB {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ba <= cC>>1 {
		goto V
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bb
	cD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+bb<<2)))
	bc = cE
W:
	z = bc
X:
	if z != 0 {
		goto Y
	}
	aa = h
	ab = 0
	ac = aJ
	goto h
C:
	b9 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[100])))
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aL == 0 {
		goto Z
	}
	cb = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, U, aK)
	a = m.M
	i = cb
aa:
	aM = 299
	H = 0
	if i != 0 {
		goto ab
	}
	c = l1
	d = H
	e = 0
	f = aM
	goto a
D:
	b8 = m.Env.PyObject_GetAttr(m, T, aH)
	a = m.M
	h = b8
	goto E
Z:
	cc = m.Env.PyObject_GetAttr(m, U, aK)
	a = m.M
	i = cc
	goto aa
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ce = m.G28
	if cd != ce {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aN <= cf>>1 {
		goto ad
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aO
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+aO<<2)))
	v = ch
o:
	if v == 0 {
		c = l1
		d = H
		e = i
		f = aM
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	ck = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[102])))
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aU == 0 {
		goto ae
	}
	cm = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, V, aT)
	a = m.M
	n = cm
af:
	w = 300
	if n != 0 {
		goto ag
	}
	c = l1
	d = H
	e = 0
	f = w
	goto a
ac:
	cj = Fn6096(m, i)
	a = m.M
	v = cj
	goto o
ad:
	ci = Fn6095(m, i)
	a = m.M
	v = ci
	goto o
ae:
	cn = m.Env.PyObject_GetAttr(m, V, aT)
	a = m.M
	n = cn
	goto af
ag:
	co = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[103])))
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aW == 0 {
		goto ah
	}
	cq = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, n, aV)
	a = m.M
	k = cq
ai:
	if k != 0 {
		goto aj
	}
	c = l1
	d = n
	e = 0
	f = w
	goto a
ah:
	cr = m.Env.PyObject_GetAttr(m, n, aV)
	a = m.M
	k = cr
	goto ai
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	cs = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[104])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+64))
	if a0 == 0 {
		goto ak
	}
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+12537)
	a = m.M
	if cv != 0 {
		c = l1
		d = H
		e = k
		f = w
		goto a
	}
	W = 0
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, k, aZ, W)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		I = a1
		goto s
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		c = l1
		d = W
		e = k
		f = w
		goto a
	}
	cx = m.G1
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+50997)
	a = m.M
	c = l1
	d = W
	e = k
	f = w
	goto a
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		K = a7
		goto c
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	K = a9
	goto c
ak:
	X = 0
	a2 = m.Env.PyObject_Call(m, k, aZ, X)
	a = m.M
	if a2 == X {
		c = l1
		d = X
		e = k
		f = w
		goto a
	}
	I = a2
	goto s
U:
	cG = Fn6096(m, h)
	a = m.M
	z = cG
	goto X
V:
	cF = Fn6095(m, h)
	a = m.M
	bc = cF
	goto W
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cH = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[102])))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bi == 0 {
		goto al
	}
	cJ = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, Y, bh)
	a = m.M
	o = cJ
am:
	Z = 300
	if o == 0 {
		br = Z
		goto G
	}
	cL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[103])))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bk == 0 {
		goto an
	}
	cN = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, o, bj)
	a = m.M
	s = cN
ao:
	if s == 0 {
		bs = o
		bt = Z
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto x
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[104])))
	J = Fn6025(m, s, cQ)
	a = m.M
	if J != 0 {
		goto ap
	}
	aa = s
	ab = 0
	ac = Z
	goto h
al:
	cK = m.Env.PyObject_GetAttr(m, Y, bh)
	a = m.M
	o = cK
	goto am
an:
	cO = m.Env.PyObject_GetAttr(m, o, bj)
	a = m.M
	s = cO
	goto ao
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn6075(m, r, cR, cS, cT)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn6015(m, r, cU, cV, cW)
	a = m.M
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	A = r
	B = t
	C = 297
	goto b
}
func Fn6567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bs, b, bt, U, V, am, bu, bv, l, G, bw, bx, by, H, an int32
	var j, ao, bz, W, bA, x, ap, I, bB, bC, bD, aq, ar, as, bE, bF int32
	var bG, at, g, au, av, bH, bI, r, aw, bJ, ax, bK, ay, bL, bM, s int32
	var bN, bO, X, Y, az, aA, aB, aC, aD, y, t, aE, Z, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, bP, bQ, aa, aN, bR, bS, J, bT, aO, bU, aP int32
	var bV, c, ab, bW, aQ, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var K, aR, aS, h, b8, aT, b9, aU, ca, cb, d, aV, aW, ac, cc, aX int32
	var aY, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, L, co, ad, N int32
	var aZ, f, cp, cq, ae, e, af, cr, a0, a1, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, O, cD, P, ag, a2, i, a3, cE, cF, a4, cG int32
	var cH, cI, Q, a5, ah, ai, aj, a6, R, a7, a8, a9, ba, bb, bc, u int32
	var v, w, bd, be, bf, z, A, B, C, D, bg, bh, E, n, S, o int32
	var bi, bj, bk, bl, bm, ak, p, q, bn, bo, k, T, bp, bq, br, F int32
	var cJ int64
	_, _ = by, bD
	al = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bt = m.G1
	cJ = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == al {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 57060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, I+122245, b)
	a = m.M
a:
	br = m.G1
	Fn6502(m, br+57030, 105, br+1981)
	a = m.M
	F = 0
d:
	m.G0 = b + 96
	return F
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		F = k
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		F = k
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		F = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = k
	goto d
c:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		k = q
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		k = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
	goto b
e:
	if n == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if o == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	bm = m.G1
	Fn6502(m, bm+57030, S, bm+1981)
	a = m.M
	ak = 0
	if E == ak {
		k = ak
		goto b
	}
	p = E
	q = ak
	goto c
i:
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		E = z
		n = A
		S = C
		o = D
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		E = z
		n = A
		S = C
		o = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = z
	n = A
	S = C
	o = D
	goto e
j:
	b8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[109])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aU == 0 {
		goto H
	}
	ca = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, j, aT)
	a = m.M
	d = ca
I:
	aV = 0
	if d != 0 {
		goto J
	}
	aW = 0
	u = aW
	v = aW
	w = aV
f:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bf = 112
	if v == 0 {
		E = c
		n = u
		S = bf
		o = w
		goto e
	}
	z = c
	A = u
	B = v
	C = bf
	D = w
	goto i
k:
	aS = m.G1
	Fn6502(m, aS+57030, 108, aS+1981)
	a = m.M
	k = 0
	goto b
l:
	au = 108
	av = 0
	bH = m.G5
	bI = m.G26
	r = m.Env.PyNumber_Or(m, bI, bH)
	a = m.M
	if r != 0 {
		goto K
	}
	aw = 0
	z = aw
	A = aw
	B = g
	C = au
	D = av
	goto i
L:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto M
	}
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, as, bF)
	a = m.M
	if bG == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	at = Fn6504(m, W)
	a = m.M
	if at == 0 {
		goto k
	}
	g = at
	goto l
N:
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
m:
	ao = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[106])))
	W = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[107])))
	bA = *(*int32)(unsafe.Add(a, uint32(W)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, W, bA)
	a = m.M
	if x == 0 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		g = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
	g = x
	goto l
r:
	if l2 != 1 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	j = H
	goto m
s:
	bu = m.G1
	bv = Fn6548(m, l3, l1+l2<<2, b+64, b+60, l2, U, bu+57060)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bv < 0 {
		goto N
	}
	if l2 != 0 {
		j = l
		goto m
	}
	if l != 0 {
		j = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 57060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 122704
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, G+122245, b+32)
	a = m.M
	goto a
F:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto s
K:
	bJ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[108])))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ay == 0 {
		goto Q
	}
	bL = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, j, ax)
	a = m.M
	s = bL
R:
	if s != 0 {
		goto S
	}
	z = 0
	A = r
	B = g
	C = au
	D = av
	goto i
Q:
	bM = m.Env.PyObject_GetAttr(m, j, ax)
	a = m.M
	s = bM
	goto R
S:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bO = m.G27
	if bN == bO {
		goto T
	}
	aD = b + 68
	y = g
	t = 0
	aE = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	Z = Fn6499(m, y, aD, aE)
	a = m.M
	if t == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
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
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if Z == 0 {
		goto k
	}
	bP = m.G5
	if Z != bP {
		c = Z
		goto o
	}
	bQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[110])))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aN {
		J = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN + 1
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[110])))
	J = bS
V:
	bT = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aO {
		c = J
		goto o
	}
	bU = m.G5
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = aP
	if aP != 0 {
		c = J
		goto o
	}
	bV = m.G5
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	c = J
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G26
	if ab != bW {
		goto W
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		h = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	h = c
	goto j
T:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aD = b + 64
	y = X
	t = Y
	aE = 3
	goto U
W:
	bX = m.G24
	if ab != bX {
		goto Z
	}
	bY = m.G24
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+44))
	b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = b0
y:
	if K != 0 {
		h = K
		goto j
	}
	aR = m.G1
	Fn6502(m, aR+57030, 112, aR+1981)
	a = m.M
	p = c
	q = 0
	goto c
Z:
	b1 = m.G25
	if ab == b1 {
		b2 = m.G25
		b3 = *(*int32)(unsafe.Add(a, uint32(b2)+44))
		b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = b4
		goto y
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[111])))
	b7 = m.Env.PyObject_Format(m, c, b6)
	a = m.M
	K = b7
	goto y
H:
	cb = m.Env.PyObject_GetAttr(m, j, aT)
	a = m.M
	d = cb
	goto I
J:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G26
	if ac != cc {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX <= 1073741823 {
		goto ab
	}
	f = d
p:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	e = Fn6499(m, cq, b+68, -2147483647)
	a = m.M
	if e != 0 {
		goto ac
	}
	u = 0
	v = ae
	w = f
	goto f
z:
	if 1073741823 < ad {
		f = N
		goto p
	}
	aZ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		f = N
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = N
	goto p
aa:
	cd = m.G24
	if ac != cd {
		goto ad
	}
	ce = m.G24
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+44))
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	L = cg
A:
	if L != 0 {
		goto ae
	}
	u = 0
	v = d
	w = aV
	goto f
ab:
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	ad = aY
	N = d
	goto z
ad:
	ch = m.G25
	if ac == ch {
		ci = m.G25
		cj = *(*int32)(unsafe.Add(a, uint32(ci)+44))
		ck = m.T0[cj].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		L = ck
		goto A
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[111])))
	cn = m.Env.PyObject_Format(m, d, cm)
	a = m.M
	L = cn
	goto A
ae:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = co
	N = L
	goto z
ac:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G26
	if af != cr {
		goto af
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a0 <= 1073741823 {
		goto ag
	}
	i = e
q:
	a3 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = 25
	ai = 31
	aj = 7
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = Fn6550(m, b+64, 5, cG+cH+cI+Q, a5<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(a5)>>(uint(Q)%32))&aj|(a4<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(a4)>>(uint(Q)%32))&aj)|(a6<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(a6)>>(uint(Q)%32))&aj))
	a = m.M
	if R != 0 {
		goto ah
	}
	u = i
	v = ae
	w = f
	goto f
B:
	if 1073741823 < ag {
		i = P
		goto q
	}
	a2 = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		i = P
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = P
	goto q
af:
	cs = m.G24
	if af != cs {
		goto ai
	}
	ct = m.G24
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	O = cv
C:
	if O != 0 {
		goto aj
	}
	u = 0
	v = e
	w = f
	goto f
ag:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	P = e
	ag = a1
	goto B
ai:
	cw = m.G25
	if af == cw {
		cx = m.G25
		cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
		cz = m.T0[cy].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		O = cz
		goto C
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[111])))
	cC = m.Env.PyObject_Format(m, e, cB)
	a = m.M
	O = cC
	goto C
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	P = O
	ag = cD
	goto B
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		p = c
		q = R
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		p = c
		q = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = c
	q = R
	goto c
}
func Fn7052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, ae, br, B, af, T, ag, U, ah, bs, bt, V, ai, W, aj int32
	var C, bu, bv, bw, bx, by, ak, X, Y, al, bz, am, an, Z, l, n int32
	var bA, bB, bC, bD, ao, c, ap, aa, o, ab, bE, aq, bF, bG, ar, bH int32
	var bI, d, as, at, au, av, aw, ax, ay, bJ, ac, bK, s, az, aA, bL int32
	var bM, bN, aB, t, aC, bO, ad, bP, u, aD, aE, bQ, bR, bS, aF, D int32
	var f, bT, aG, bU, bV, aH, bW, bX, g, aI, aJ, aK, aL, aM, p, bY int32
	var aN, bZ, b0, aO, b1, b2, q, aP, aQ, aR, aS, v, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, E, F, G, H, w, a4, a5, I, J int32
	var K, L, a6, a7, h, x, N, a8, a9, ba, y, i, j, r, k, bb int32
	var bc, bd, be, bf, bg, e, O, bh, bi, P, bj, bk, z, Q, b3, b4 int32
	var b5, R, bl, bm, S, bn, bo, bp, A int32
	var b6 int64
	_, _ = bw, b5
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	b6 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto m
	}
	af = l1 + l2<<2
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
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 23959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+122245, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bp = m.G1
	Fn6988(m, bp+23927, 126, bp+2097)
	a = m.M
	A = 0
e:
	m.G0 = b + 80
	return A
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 23959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27185
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, Q+122245, b+32)
	a = m.M
	goto c
G:
	z = l + 2
	goto a
H:
	z = l + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o != 0 {
		goto J
	}
	ab = 0
	E = ab
	F = ab
	G = ab
	H = 132
	w = c
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if E == 0 {
		h = F
		x = G
		N = H
		goto h
	}
	I = E
	J = F
	K = G
	L = H
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		h = J
		x = K
		N = L
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		h = J
		x = K
		N = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = J
	x = K
	N = L
h:
	if h == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ba = m.G1
	Fn6988(m, ba+23927, N, ba+2097)
	a = m.M
	y = 0
	if x == y {
		e = y
		goto b
	}
	i = y
	j = y
	r = x
	k = y
j:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if j == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		e = k
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		e = k
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = k
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		A = e
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		A = e
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		A = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	A = e
	goto e
r:
	ak = (2 - l2) & 3
	if ak == 0 {
		Z = l2
		goto L
	}
	X = l2
	Y = b + 56 + l2<<2
	al = ak
M:
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bz == 0 {
		z = X
		goto a
	}
	am = X + 1
	an = al + -1
	if an != 0 {
		X = am
		Y = Y + 4
		al = an
		goto M
	}
	Z = am
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = Z
	n = b + 56 + Z<<2
N:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if bA == 0 {
		z = l
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bB != 0 {
		goto O
	}
	z = l + 1
	goto a
D:
	bx = m.G1
	by = Fn7028(m, l3, af, b+64, b+56, l2, B, bx+23959)
	a = m.M
	if by < 0 {
		goto c
	}
	goto r
m:
	if l2 != 2 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
n:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bs = m.G1
	bt = Fn7028(m, l3, af, b+64, b+56, l2, B, bs+23959)
	a = m.M
	if bt < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto n
O:
	bC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bC == 0 {
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bD == 0 {
		goto H
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto N
	}
	goto f
J:
	bE = m.G26
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto T
	}
	bF = m.G26
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
T:
	bG = m.G26
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	ar = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483644), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if d == 0 {
		aw = m.G1
		Fn6988(m, aw+23927, 132, aw+2097)
		a = m.M
		e = 0
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
U:
	ay = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[119])))
	ac = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[120])))
	bK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, ac, bK)
	a = m.M
	if s == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		t = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	t = s
u:
	aC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[119])))
	ad = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[121])))
	bP = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bO, ad, bP)
	a = m.M
	if u == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		D = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
	D = u
v:
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f != 0 {
		goto X
	}
	E = c
	F = D
	G = d
	H = 133
	w = t
	goto o
w:
	I = c
	J = 0
	K = d
	L = 133
	goto K
V:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto Y
	}
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aA, bM)
	a = m.M
	if bN == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aB = Fn6994(m, ac)
	a = m.M
	if aB == 0 {
		goto w
	}
	t = aB
	goto u
x:
	E = c
	F = 0
	G = d
	H = 133
	w = t
	goto o
W:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto Z
	}
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aE, bR)
	a = m.M
	if bS == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aF = Fn6994(m, ad)
	a = m.M
	if aF == 0 {
		goto x
	}
	D = aF
	goto v
X:
	bT = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aG {
		goto aa
	}
	bU = m.G26
	*(*int32)(unsafe.Add(a, uint32(bU))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	bV = m.G26
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aH = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483644), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if g != 0 {
		goto ab
	}
	a0 = 133
ac:
	a1 = 0
	a2 = a0
ad:
	a3 = m.G1
	Fn6988(m, a3+23927, a2, a3+2097)
	a = m.M
	i = a1
	j = g
	r = d
	k = 0
	goto j
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
ae:
	p = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if p == 0 {
		goto af
	}
	bY = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aN {
		goto ag
	}
	bZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aN + 1
ag:
	b0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	aO = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483644), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if q != 0 {
		goto ah
	}
	a0 = 134
	goto ac
af:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aY = m.G1
	Fn6988(m, aY+23927, 134, aY+2097)
	a = m.M
	aZ = 0
	i = aZ
	j = g
	r = d
	k = aZ
	goto j
ah:
	v = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if v == 0 {
		a1 = q
		a2 = 136
		goto ad
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	i = q
	j = g
	r = d
	k = v
	goto j
}
func Fn8249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, ab, bn, z, ac, K, ad, L, ae, bo, bp, N, af, O, ag int32
	var A, bq, br, bs, bt, bu, ah, P, Q, ai, bv, aj, ak, R, o, p int32
	var bw, bx, by, bz, al, bA, am, g, c, bB, an, bC, bD, f, S, bE int32
	var s, bF, bG, T, bH, bI, bJ, k, bK, bL, bM, bN, bO, U, ao, ap int32
	var aq, bP, t, ar, as, at, au, bQ, bR, d, av, aw, V, ax, ay, bS int32
	var bT, bU, bV, az, bW, W, aA, aB, aC, bX, bY, aD, aE, aF, l, aG int32
	var aH, bZ, b0, aI, b1, b2, b3, e, aJ, X, b4, aK, aL, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, B, cg, Y, C, aM, h, aN, ch int32
	var ci, cj, aO, u, aP, aQ, ck, cl, aR, aS, aT, aU, aV, q, r, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, v, w, a4, a5, a6, a7, a8, a9, i int32
	var j, ba, Z, aa, D, E, bb, bc, n, F, bd, be, G, bf, bg, x int32
	var H, cm, cn, co, I, bh, bi, J, bj, bk, bl, y int32
	var cp int64
	_, _ = bs, co
	bm = m.G0
	b = bm - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	cp = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto o
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto p
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 78953
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27185
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, A+122245, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bl = m.G1
	Fn8000(m, bl+78913, 1284, bl+3548)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 78953
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 27185
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, H+122245, b+32)
	a = m.M
	goto c
J:
	x = o + 2
	goto b
K:
	x = o + 3
	goto b
f:
	bA = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[126])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if an == 0 {
		goto L
	}
	bC = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	f = bC
M:
	S = 1293
	if f != 0 {
		goto N
	}
	i = 0
	j = S
a:
	ba = m.G1
	Fn8000(m, ba+78913, j, ba+3548)
	a = m.M
	Z = i
	aa = 0
O:
	if Z == 0 {
		n = aa
		goto j
	}
	D = Z
	E = aa
P:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		n = E
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		n = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		y = n
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		y = n
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		y = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = n
	goto e
q:
	ah = (2 - l2) & 3
	if ah == 0 {
		R = l2
		goto Q
	}
	P = l2
	Q = b + 56 + l2<<2
	ai = ah
R:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bv == 0 {
		x = P
		goto b
	}
	aj = P + 1
	ak = ai + -1
	if ak != 0 {
		P = aj
		Q = Q + 4
		ai = ak
		goto R
	}
	R = aj
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = R
	p = b + 56 + R<<2
S:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if bw == 0 {
		x = o
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bx != 0 {
		goto T
	}
	x = o + 1
	goto b
G:
	bt = m.G1
	bu = Fn8137(m, l3, ac, b+80, b+56, l2, z, bt+78953)
	a = m.M
	if bu < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bo = m.G1
	bp = Fn8137(m, l3, ac, b+80, b+56, l2, z, bo+78953)
	a = m.M
	if bp < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto p
T:
	by = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if by == 0 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bz == 0 {
		goto K
	}
	al = o + 4
	if al != 2 {
		o = al
		p = p + 16
		goto S
	}
	goto f
L:
	bD = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	f = bD
	goto M
N:
	bE = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[127])))
	bF = m.G5
	if s != bF {
		goto Y
	}
	bG = m.G5
	if f != bG {
		goto g
	}
	t = 1
h:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if t != 0 {
		goto Z
	}
	l = 0
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G9
	b0 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[128])))
	if aH == bZ {
		goto ac
	}
	b1 = m.G33
	if aH != b1 {
		goto ad
	}
ac:
	b2 = Fn8158(m, g, aI)
	a = m.M
	e = b2
ae:
	aJ = 0
	if e != 0 {
		goto af
	}
	q = aJ
	r = 0
s:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if r == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	a0 = 1297
	if q == 0 {
		i = l
		j = a0
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		i = l
		j = a0
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	a3 = 1297
	if a2 == 0 {
		a7 = q
		a8 = l
		a9 = a3
		goto u
	}
	i = l
	j = a3
	goto a
u:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	i = a8
	j = a9
	goto a
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		i = w
		j = S
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	a6 = 1293
	if a5 != 0 {
		i = w
		j = a6
		goto a
	}
	a7 = v
	a8 = w
	a9 = a6
	goto u
ag:
	bP = m.Env.PyUnicode_Equal(m, f, s)
	a = m.M
	t = base.B2i32(bP != 0)
	goto h
g:
	k = m.Env.PyObject_RichCompare(m, f, s, int32(2))
	a = m.M
	if k != 0 {
		goto ah
	}
	v = f
	w = 0
	goto m
Y:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bH = m.G25
	if T == bH {
		goto g
	}
	bI = m.G24
	if T != bI {
		goto ai
	}
	if f != s {
		goto g
	}
	t = 1
	goto h
ai:
	bJ = m.G26
	if T != bJ {
		goto g
	}
	if f != s {
		goto ag
	}
	t = 1
	goto h
ah:
	bK = m.G22
	if k == bK {
		goto v
	}
	bL = m.G21
	if k == bL {
		goto v
	}
	bM = m.G5
	if k != bM {
		goto aj
	}
v:
	bN = m.G22
	U = base.B2i32(k == bN)
ak:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aq = 0
	if U < aq {
		v = f
		w = aq
		goto m
	}
	t = U
	goto h
aj:
	bO = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	U = bO
	goto ak
Z:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
al:
	au = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bR, b+80, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if d == 0 {
		i = 0
		j = S
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		ay = V
		goto am
	}
	ax = V + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = ax
am:
	bS = m.G22
	if d == bS {
		goto y
	}
	bT = m.G21
	if d == bT {
		goto y
	}
	bU = m.G5
	if d != bU {
		goto an
	}
y:
	bV = m.G22
	W = ay
	aA = base.B2i32(d != bV)
ao:
	if 1073741823 < W {
		goto z
	}
	aB = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if aA != 0 {
		l = d
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aD = m.Env.PyObject_VectorcallMethod(m, bY, b+80, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if aD == 0 {
		goto aq
	}
	D = d
	E = aD
	goto P
an:
	az = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if !(0 <= az) {
		v = d
		w = d
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	W = bW
	aA = base.B2i32(az == 0)
	goto ao
aq:
	i = d
	j = 1294
	goto a
ad:
	b3 = m.Env.PyObject_GetItem(m, g, aI)
	a = m.M
	e = b3
	goto ae
af:
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b4 = m.G26
	if X != b4 {
		goto ar
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto as
	}
	h = e
n:
	aN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	cj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = Fn8172(m, b+80, 3, cj+43, aO<<25>>31+int32(uint32(aO)>>2)&7)
	a = m.M
	if u != 0 {
		goto at
	}
	q = h
	r = 0
	goto s
B:
	if 1073741823 < Y {
		h = C
		goto n
	}
	aM = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		h = C
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = C
	goto n
ar:
	b5 = m.G24
	if X != b5 {
		goto au
	}
	b6 = m.G24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+44))
	b8 = m.T0[b7].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = b8
C:
	if B == 0 {
		q = aJ
		r = e
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = cg
	C = B
	goto B
as:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	Y = aL
	C = e
	goto B
au:
	b9 = m.G25
	if X == b9 {
		ca = m.G25
		cb = *(*int32)(unsafe.Add(a, uint32(ca)+44))
		cc = m.T0[cb].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		B = cc
		goto C
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[134])))
	cf = m.Env.PyObject_Format(m, e, ce)
	a = m.M
	B = cf
	goto C
at:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aR = m.Env.PyObject_VectorcallMethod(m, cl, b+68, int32(-2147483645), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if aR != 0 {
		Z = l
		aa = aR
		goto O
	}
	i = l
	j = 1296
	goto a
}
func Fn8278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, ac, bu, D, ad, Q, ae, R, af, bv, bw, S, ag, T, ah int32
	var E, bx, by, bz, bA, bB, ai, U, V, aj, bC, ak, al, W, p, q int32
	var bD, bE, bF, bG, am, s, an, l, ao, ap, bH, bI, aq, ar, as, n int32
	var d, at, i, au, bJ, bK, av, bL, bM, bN, c, aw, ax, ay, az, bO int32
	var X, bP, t, aA, aB, bQ, bR, bS, aC, aD, j, bT, bU, Y, Z, aE int32
	var aF, aG, aH, u, aI, r, aJ, v, aK, aL, aM, aN, bV, bW, k, aO int32
	var aP, aQ, aR, aS, aT, bX, aa, bY, aU, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, F, ca, aV, aW, aX, cb, cc, aY, o, cd, ce, cf int32
	var w, aZ, a0, cg, ch, x, a1, a2, a3, ci, ab, a4, cj, a5, a6, a7 int32
	var G, H, I, a8, a9, ba, bb, bc, e, f, g, h, bd, J, y, z int32
	var A, be, bf, bg, bh, bi, bj, K, bk, bl, L, bm, bn, B, N, ck int32
	var cl, cm, O, bo, bp, P, bq, br, bs, C int32
	var cn int64
	_, _ = bz, cm
	bt = m.G0
	b = bt - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	cn = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto q
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto r
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 80953
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27185
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, E+122245, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	bs = m.G1
	Fn8000(m, bs+80913, 1856, bs+3548)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 80953
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27185
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+122245, b+32)
	a = m.M
	goto c
H:
	B = p + 2
	goto b
I:
	B = p + 3
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
J:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = 0
	ap = 1868
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[138])))
	aq = m.Env.PySequence_Contains(m, s, bI)
	a = m.M
	if ao <= aq {
		goto K
	}
	ar = 0
	e = s
	f = ar
	g = ar
	h = ap
a:
	bd = m.G1
	Fn8000(m, bd+80913, h, bd+3548)
	a = m.M
	J = e
	y = f
	z = g
	A = ao
L:
	if y == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	if z == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		C = A
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		C = A
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = A
	goto e
t:
	ai = (2 - l2) & 3
	if ai == 0 {
		W = l2
		goto M
	}
	U = l2
	V = b + 72 + l2<<2
	aj = ai
N:
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if bC == 0 {
		B = U
		goto b
	}
	ak = U + 1
	al = aj + -1
	if al != 0 {
		U = ak
		V = V + 4
		aj = al
		goto N
	}
	W = ak
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = W
	q = b + 72 + W<<2
O:
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if bD == 0 {
		B = p
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bE != 0 {
		goto P
	}
	B = p + 1
	goto b
E:
	bA = m.G1
	bB = Fn8137(m, l3, ad, b+56, b+72, l2, D, bA+80953)
	a = m.M
	if bB < 0 {
		goto c
	}
	goto t
q:
	if l2 != 2 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	bv = m.G1
	bw = Fn8137(m, l3, ad, b+56, b+72, l2, D, bv+80953)
	a = m.M
	if bw < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto r
P:
	bF = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bF == 0 {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bG == 0 {
		goto I
	}
	am = p + 4
	if am != 2 {
		p = am
		q = q + 16
		goto O
	}
	goto f
K:
	as = 0
	n = as
	d = s
	at = aq
	i = as
U:
	if at != 1 {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G9
	bK = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[138])))
	if au == bJ {
		goto W
	}
	bL = m.G33
	if au != bL {
		goto X
	}
W:
	bM = Fn8158(m, d, av)
	a = m.M
	c = bM
Y:
	if c != 0 {
		goto Z
	}
	e = d
	f = n
	g = i
	h = 1869
	goto a
u:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	e = d
	f = c
	g = bb
	h = bc
	goto a
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		e = d
		f = c
		g = H
		h = I
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		e = d
		f = c
		g = H
		h = I
		goto a
	}
	ba = G
	bb = H
	bc = I
	goto u
k:
	G = l
	H = i
	I = 1870
	goto v
l:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[139])))
	cf = m.G5
	w = m.Env.PyUnicode_Concat(m, ce, o)
	a = m.M
	if w != 0 {
		goto aa
	}
	G = o
	H = cf
	I = 1872
	goto v
ab:
	e = k
	f = c
	g = k
	h = ap
	goto a
m:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G27
	if bT == bU {
		goto ac
	}
	u = j
	aI = -2147483647
	r = 0
	aJ = b + 60
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	v = Fn7993(m, u, aJ, aI)
	a = m.M
	if r == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	k = m.Env.PyObject_VectorcallMethod(m, bW, b+56, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if k != 0 {
		goto ae
	}
	e = d
	f = c
	g = i
	h = 1870
	goto a
V:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
af:
	J = d
	y = n
	z = i
	A = d
	goto L
X:
	bN = m.Env.PyObject_GetItem(m, d, av)
	a = m.M
	c = bN
	goto Y
Z:
	if n == 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + 1
ag:
	az = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[141])))
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[142])))
	bP = *(*int32)(unsafe.Add(a, uint32(X)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, X, bP)
	a = m.M
	if t == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		j = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
	j = t
	goto m
ah:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ai
	}
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aB, bR)
	a = m.M
	if bS == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aC = Fn8003(m, X)
	a = m.M
	if aC != 0 {
		j = aC
		goto m
	}
	goto k
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ak:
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
	u = Y
	aI = 2
	r = Z
	aJ = b + 56
	goto ad
ae:
	if i == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	bX = m.G5
	if k != bX {
		goto al
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G26
	if aa != bY {
		goto am
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		o = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	o = c
	goto l
al:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
an:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[138])))
	aY = m.Env.PySequence_Contains(m, k, cc)
	a = m.M
	if 0 <= aY {
		n = c
		d = k
		at = aY
		i = k
		goto U
	}
	goto ab
am:
	bZ = m.G24
	if aa != bZ {
		goto ao
	}
	b0 = m.G24
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
	b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = b2
B:
	ca = m.G5
	if F != 0 {
		o = F
		goto l
	}
	e = d
	f = c
	g = ca
	h = 1872
	goto a
ao:
	b3 = m.G25
	if aa == b3 {
		b4 = m.G25
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)+44))
		b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		F = b6
		goto B
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[134])))
	b9 = m.Env.PyObject_Format(m, c, b8)
	a = m.M
	F = b9
	goto B
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	cg = m.G6
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	x = Fn7993(m, ch, b+60, -2147483647)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	a3 = 1872
	ci = m.G5
	if x == 0 {
		e = d
		f = c
		g = ci
		h = a3
		goto a
	}
	ab = 0
	Fn8035(m, x, ab, ab, ab)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	cj = m.G5
	if 1073741823 < a4 {
		e = d
		f = c
		g = cj
		h = a3
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	a6 = 1872
	a7 = m.G5
	if a5 != 0 {
		e = d
		f = c
		g = a7
		h = a6
		goto a
	}
	ba = x
	bb = a7
	bc = a6
	goto u
}
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bx, b, ag, x, ah, J, ai, K, aj, L, ak, by, bz, N, al int32
	var O, am, P, an, y, bA, bB, bC, bD, bE, ao, ap, Q, R, bF, S int32
	var T, k, l, bG, bH, bI, bJ, aq, e, ar, bK, U, bL, bM, V, W int32
	var as, at, au, av, n, p, aw, ax, c, ay, az, aA, aB, aC, bN, X int32
	var bO, q, aD, aE, bP, bQ, bR, aF, d, aG, r, aH, bS, bT, s, aI int32
	var aJ, aK, aL, t, aM, aN, Y, aO, aP, aQ, Z, aR, bU, bV, aa, ab int32
	var aS, aT, aU, aV, aW, u, o, aX, bW, bX, f, aY, aZ, a0, a1, a2 int32
	var a3, bY, a4, bZ, a5, b0, b1, g, a6, b2, b3, b4, z, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, h, i, bg, b5, ac, ad, ae, bh, A, B int32
	var bi, bj, j, C, bk, bl, D, bm, bn, E, bo, bp, v, F, b6, b7 int32
	var b8, G, bq, br, H, bs, bt, I, bu, bv, bw, w int32
	var b9, ca int64
	_, _ = bC, b8
	af = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == af {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27185
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, y+122245, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bw = m.G1
	Fn8890(m, bw+106878, 3016, bw+2197)
	a = m.M
	w = 0
e:
	m.G0 = b + 96
	return w
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27185
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, F+122245, b+32)
	a = m.M
	goto c
H:
	v = l + 2
	goto b
I:
	v = l + 3
	goto b
J:
	v = l2 + R
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
K:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G27
	if bL == bM {
		goto L
	}
	n = 0
	p = e
	aw = b + 68
	ax = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c = Fn8876(m, p, aw, ax)
	a = m.M
	if n == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if c == 0 {
		goto N
	}
	aC = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[145])))
	X = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[146])))
	bO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bN, X, bO)
	a = m.M
	if q == 0 {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		d = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	d = q
s:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
P:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		t = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aH = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483645), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s != 0 {
		goto R
	}
	t = 0
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	Y = 0
	aO = 3018
	if t == Y {
		h = Y
		i = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		h = Y
		i = aO
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	Z = 0
	aR = 3018
	if aQ == Z {
		bc = Z
		bd = aR
		be = t
		goto w
	}
	h = Z
	i = aR
a:
	bg = m.G1
	Fn8890(m, bg+106878, i, bg+2197)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = h
	ad = 0
	ae = b5
S:
	if 1073741823 < ae {
		goto x
	}
	bh = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if ac == 0 {
		j = ad
		goto g
	}
	A = ac
	B = ad
T:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		j = B
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		j = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		w = j
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		w = j
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		w = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = j
	goto e
y:
	ao = 3
	ap = l2 & ao
	if ap == ao {
		T = l2
		goto U
	}
	Q = b + 80 + l2<<2
	R = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bF == 0 {
		goto J
	}
	S = R + 1
	if ap^S != 3 {
		Q = Q + 4
		R = S
		goto V
	}
	T = l2 + S
U:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + T<<2
	l = T
W:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if bG == 0 {
		v = l
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bH != 0 {
		goto X
	}
	v = l + 1
	goto b
E:
	bD = m.G1
	bE = Fn8994(m, l3, ah, b+64, b+80, l2, x, bD+107534)
	a = m.M
	if bE < 0 {
		goto c
	}
	goto y
o:
	if l2 != 3 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	by = m.G1
	bz = Fn8994(m, l3, ah, b+64, b+80, l2, x, by+107534)
	a = m.M
	if bz < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto y
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto q
X:
	bI = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bI == 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bJ == 0 {
		goto I
	}
	aq = l + 4
	if aq != 3 {
		k = k + 16
		l = aq
		goto W
	}
	goto f
L:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ae:
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
af:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	n = W
	p = V
	aw = b + 64
	ax = 2
	goto M
m:
	h = 0
	i = 3018
	goto a
N:
	bf = m.G1
	Fn8890(m, bf+106878, 3017, bf+2197)
	a = m.M
	j = 0
	goto g
O:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ag
	}
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aE, bQ)
	a = m.M
	if bR == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aF = Fn8893(m, X)
	a = m.M
	if aF == 0 {
		goto m
	}
	d = aF
	goto s
w:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bc
	i = bd
	goto a
R:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G27
	if bU == bV {
		goto ah
	}
	aW = b + 68
	u = d
	o = 0
	aX = -2147483646
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	f = Fn8876(m, u, aW, aX)
	a = m.M
	if o == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if f == 0 {
		goto m
	}
	bY = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[150])))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if a5 == 0 {
		goto aj
	}
	b0 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, U, a4)
	a = m.M
	g = b0
ak:
	a6 = 3019
	if g == 0 {
		h = f
		i = a6
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[151])))
	b4 = m.Env.PyObject_SetItem(m, f, b3, g)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if b4 < 0 {
		goto al
	}
	if 1073741823 < z {
		goto C
	}
	a7 = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 <= 1073741823 {
		goto am
	}
	A = f
	B = c
	goto T
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
an:
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	aW = b + 64
	u = aa
	o = ab
	aX = 3
	goto ai
aj:
	b1 = m.Env.PyObject_GetAttr(m, U, a4)
	a = m.M
	g = b1
	goto ak
al:
	if 1073741823 < z {
		h = f
		i = a6
		goto a
	}
	ba = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	bb = 3019
	if ba != 0 {
		h = f
		i = bb
		goto a
	}
	bc = f
	bd = bb
	be = g
	goto w
am:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	ac = f
	ad = c
	ae = a9
	goto S
}
func Fn9144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bu, b, y, U, V, bv, bw, bx, by, j, bz, H, l, bA, W, I int32
	var X, J, Y, bB, z, d, e, n, Z, bC, bD, bE, aa, bF, bG, t int32
	var ab, ac, ad, A, ae, af, ag, ah, ai, aj, ak, al, bH, bI, bJ, bK int32
	var am, bL, K, bM, u, an, ao, bN, bO, bP, ap, aq, ar, as, f, at int32
	var bQ, L, bR, v, au, av, bS, bT, bU, aw, g, bV, ax, bW, ay, bX int32
	var bY, q, az, aA, bZ, b0, N, O, aB, aC, aD, aE, w, aF, aG, r int32
	var h, aH, aI, aJ, aK, aL, aM, aN, b1, b2, aO, b3, b4, b5, s, B int32
	var aP, o, aQ, b6, b7, b8, aR, b9, ca, aS, aT, aU, aV, C, aW, aX int32
	var aY, aZ, x, a0, a1, a2, a3, a4, P, cb, p, k, cc, a5, cd, ce int32
	var cf, cg, ch, Q, a6, R, a7, ci, a8, S, a9, cj, ck, T, ba, bb int32
	var D, bc, bd, cl, be, cm, bf, E, bg, bh, bi, bj, cn, bk, co, bl int32
	var cp, cq, bm, F, bn, bo, bp, bq, G, br, bs, i, bt, c int32
	_, _, _, _ = bx, bE, bJ, b8
	bu = m.G0
	b = bu - 64
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	U = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if U != 0 {
		goto E
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 42307
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, V+61685, b)
	a = m.M
	i = 3127
b:
	bt = m.G1
	Fn8890(m, bt+56785, i, bt+2197)
	a = m.M
n:
	c = 0
a:
	m.G0 = b + 64
	return c
E:
	by = m.G5
	if U == by {
		goto F
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(j)+92))
	H = bz
G:
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	if l == 0 {
		goto H
	}
	bA = m.G5
	if l != bA {
		goto I
	}
H:
	W = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if W != 0 {
		H = W
		goto G
	}
	I = 0
	z = I
	d = I
	e = I
J:
	n = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if n != 0 {
		goto K
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 42307
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, Z+61685, b+48)
	a = m.M
L:
	P = *(*int32)(unsafe.Add(a, uint32(j)+88))
	cb = m.G66
	if P == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cb)))
	if p != k {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	D = P
N:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	cl = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < be {
		goto O
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = be + 1
O:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = z
	if E == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	if d == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	cn = m.G5
	if e == 0 {
		c = cn
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	co = m.G5
	if 1073741823 < bk {
		c = co
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	cp = m.G5
	if bl != 0 {
		c = cp
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	cq = m.G5
	c = cq
	goto a
F:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ak != 0 {
		goto P
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 19121
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, al+61685, b+16)
	a = m.M
	i = 3132
	goto b
I:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
R:
	bB = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	z = l
	d = J
	e = bB
	goto J
K:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	t = m.Env.PyObject_VectorcallMethod(m, bG, b+52, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if t == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+92))
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	if A == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		c = t
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		c = t
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = t
	goto a
P:
	bK = m.G5
	if ak == bK {
		goto T
	}
	am = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[145])))
	K = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[146])))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bL, K, bM)
	a = m.M
	if u == 0 {
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		f = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	f = u
p:
	at = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[145])))
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[153])))
	bR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, L, bR)
	a = m.M
	if v == 0 {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		g = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	g = v
q:
	bV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[154])))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ay == 0 {
		goto W
	}
	bX = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	q = bX
X:
	if q == 0 {
		x = g
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G27
	if bZ == b0 {
		goto Y
	}
	w = f
	aF = -2147483646
	aG = b + 56
	r = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	h = Fn8876(m, w, aG, aF)
	a = m.M
	if r == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if h != 0 {
		goto aa
	}
	i = 3133
	goto b
T:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		c = aq
		goto a
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	c = as
	goto a
U:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto v
	}
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, ao, bO)
	a = m.M
	if bP != 0 {
		goto ab
	}
	i = 3133
	goto b
v:
	ap = Fn8893(m, K)
	a = m.M
	if ap != 0 {
		f = ap
		goto p
	}
	i = 3133
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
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
	a4 = m.G1
	Fn8890(m, a4+56785, 3133, a4+2197)
	a = m.M
	goto n
x:
	x = 0
	goto r
V:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ac
	}
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, av, bT)
	a = m.M
	if bU == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aw = Fn8893(m, L)
	a = m.M
	if aw == 0 {
		goto x
	}
	g = aw
	goto q
W:
	bY = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	q = bY
	goto X
Y:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	w = N
	aF = 3
	aG = b + 52
	r = O
	goto Z
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b1 = m.G9
	b2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[155])))
	if aN == b1 {
		goto af
	}
	b3 = m.G33
	if aN != b3 {
		goto ag
	}
af:
	b4 = Fn9022(m, h, aO)
	a = m.M
	s = b4
ah:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto ai
	}
	if 1073741823 < B {
		goto z
	}
	aP = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	o = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if o != 0 {
		goto aj
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 19121
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aQ+61685, b+32)
	a = m.M
ak:
	aV = m.G1
	Fn8890(m, aV+56785, 3134, aV+2197)
	a = m.M
	C = 0
al:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		c = C
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = C
	goto a
ag:
	b5 = m.Env.PyObject_GetItem(m, h, aO)
	a = m.M
	s = b5
	goto ah
ai:
	if 1073741823 < B {
		goto A
	}
	aY = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aZ = m.G1
	Fn8890(m, aZ+56785, 3133, aZ+2197)
	a = m.M
	goto n
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	aS = m.Env.PyObject_VectorcallMethod(m, ca, b+52, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if aS != 0 {
		C = aS
		goto al
	}
	goto ak
c:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = z
	if F == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	G = 3129
	if e == 0 {
		i = G
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		i = G
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		i = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = G
	goto b
M:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if a5&67108864 == 0 {
		goto an
	}
	cd = Fn9088(m, p, k)
	a = m.M
	T = cd
C:
	if T == 0 {
		goto c
	}
D:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = bb
	if ba == bb {
		goto e
	}
	D = ba
	goto N
an:
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	if -1 < cf {
		goto d
	}
	if -1 < a5 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if cg&1073741824 == 0 {
		goto d
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ch&64 == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Q == 0 {
		goto ao
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if a6 < 1 {
		goto c
	}
	R = Q + 16
	a7 = a6
ap:
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if ci == k {
		goto D
	}
	a8 = a7 + -1
	if a8 == 0 {
		goto c
	}
	R = R + 4
	a7 = a8
	goto ap
d:
	ck = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	T = ck
	goto C
ao:
	S = p
aq:
	if S == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if a9 != k {
		S = a9
		goto aq
	}
	goto D
ar:
	cj = m.G15
	T = base.B2i32(k == cj)
	goto C
}
func Fn10986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bl, b, bm, I, J, W, K, bn, bo, l, C, bp, bq, br, D int32
	var X, e, Y, bs, bt, i, bu, bv, f, t, Z, aa, bw, ab, bx, ac int32
	var by, E, bz, bA, bB, ad, ae, bC, j, af, bD, L, bE, u, ag, ah int32
	var bF, bG, bH, ai, n, c, aj, ak, al, am, bI, bJ, bK, bL, an, ao int32
	var ap, aq, ar, as, o, at, bM, au, bN, av, bO, bP, p, bQ, bR, aw int32
	var ax, ay, az, aA, aB, aC, bS, N, bT, v, aD, aE, bU, bV, bW, aF int32
	var g, bX, aG, bY, aH, bZ, b0, q, aI, O, h, aJ, b1, aK, b2, b3 int32
	var b4, aL, b5, b6, b7, aM, b8, b9, ca, aN, cb, cc, cd, ce, P, Q int32
	var aO, aP, aQ, aR, w, aS, s, aT, aU, k, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, x, R, a3, F, a4, a5, a6, S, T, U, G, a7, y, z int32
	var a8, a9, ba, bb, bc, bd, be, A, bf, d, bg, bh, r, H, bi, bj int32
	var bk, B int32
	var cf int64
	_, _ = br, bB
	V = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	bm = m.G1
	cf = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	if l3 == V {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 5208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 122704
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, E+122245, b)
	a = m.M
b:
	bk = m.G1
	Fn10771(m, bk+5178, 1159, bk+2309)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		B = r
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		B = r
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		B = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	B = r
	goto d
a:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		r = d
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		r = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = d
	goto e
c:
	bf = m.G1
	Fn10771(m, bf+5178, A, bf+2309)
	a = m.M
	d = 0
	goto a
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	if y == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	be = m.G1
	Fn10771(m, be+5178, a7, be+2309)
	a = m.M
	d = 0
	goto a
h:
	G = S
	a7 = T
	y = U
	z = 0
	goto n
p:
	S = j
	T = 1166
	U = 0
	goto h
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	a6 = m.G1
	Fn10771(m, a6+5178, a3, a6+2309)
	a = m.M
	d = 0
	goto a
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if as != 0 {
		goto M
	}
	if 1073741823 < o {
		goto t
	}
	at = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bM = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[160])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if av == 0 {
		goto N
	}
	bO = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	p = bO
O:
	if p != 0 {
		goto P
	}
	A = 1167
	goto c
u:
	r = 0
	goto e
Q:
	ar = m.G1
	Fn10771(m, ar+5178, 1163, ar+2309)
	a = m.M
	goto u
R:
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
	aq = m.G1
	Fn10771(m, aq+5178, 1163, aq+2309)
	a = m.M
	goto u
w:
	if j != 0 {
		goto S
	}
	A = 1166
	goto c
T:
	bC = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	j = bC
	goto w
U:
	if l == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	Y = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	i = Fn10755(m, bt, b+64, 1)
	a = m.M
	if i == 0 {
		goto Q
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[158])))
	f = Fn10756(m, i, bv)
	a = m.M
	if f == 0 {
		goto R
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
	if t == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto x
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bw = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[161])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ac == 0 {
		goto T
	}
	by = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	j = by
	goto w
l:
	if l2 != 1 {
		goto L
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	e = D
	goto i
m:
	K = 0
	bn = m.G1
	bo = Fn10889(m, l3, l1+l2<<2, b+64, K, b+60, l2, I, bn+5208, K)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bo < K {
		goto U
	}
	if l2 != 0 {
		e = l
		goto i
	}
	if l != 0 {
		e = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 5208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122704
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+122245, b+32)
	a = m.M
	goto b
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto m
S:
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[162])))
	L = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[163])))
	bE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bD, L, bE)
	a = m.M
	if u == 0 {
		goto X
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		n = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
	n = u
y:
	c = Fn10945(m, j, n)
	a = m.M
	if c != 0 {
		goto Y
	}
	S = j
	T = 1166
	U = n
	goto h
X:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto Z
	}
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ah, bG)
	a = m.M
	if bH == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ai = Fn10774(m, L)
	a = m.M
	if ai == 0 {
		goto p
	}
	n = ai
	goto y
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto z
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto A
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bI = m.G22
	if c == bI {
		goto B
	}
	bJ = m.G21
	if c == bJ {
		goto B
	}
	bK = m.G5
	if c != bK {
		goto aa
	}
B:
	bL = m.G22
	as = base.B2i32(c == bL)
	goto s
aa:
	an = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= an {
		as = an
		goto s
	}
	a3 = 1166
	F = c
	goto q
C:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = R
	goto a
P:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[164])))
	aw = m.Env.PyObject_HasAttrWithError(m, p, bR)
	a = m.M
	if aw != -1 {
		goto ab
	}
	a3 = 1167
	F = p
	goto q
M:
	if 1073741823 < o {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		d = c
		goto a
	}
	R = c
	goto C
N:
	bP = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	p = bP
	goto O
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if aw == 0 {
		goto ac
	}
	az = m.G22
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		d = az
		goto a
	}
	aB = m.G22
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	d = aB
	goto a
ac:
	aC = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[162])))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[165])))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bS, N, bT)
	a = m.M
	if v == 0 {
		goto ad
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		g = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	g = v
E:
	bX = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[160])))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aH == 0 {
		goto ae
	}
	bZ = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	q = bZ
af:
	aI = 1168
	O = 0
	if q == O {
		S = g
		T = aI
		U = O
		goto h
	}
	h = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if h == 0 {
		G = g
		a7 = aI
		y = O
		z = q
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	b1 = m.G28
	aK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aK {
		goto ah
	}
	b2 = m.G28
	*(*int32)(unsafe.Add(a, uint32(b2))) = aK + 1
ah:
	b3 = m.G28
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b3
	b4 = m.G53
	aL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aL {
		goto ai
	}
	b5 = m.G53
	*(*int32)(unsafe.Add(a, uint32(b5))) = aL + 1
ai:
	b6 = m.G53
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b6
	b7 = m.G40
	aM = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aM {
		goto aj
	}
	b8 = m.G40
	*(*int32)(unsafe.Add(a, uint32(b8))) = aM + 1
aj:
	b9 = m.G40
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b9
	ca = m.G9
	aN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aN {
		goto ak
	}
	cb = m.G9
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN + 1
ak:
	cc = m.G9
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ce = m.G27
	if cd == ce {
		goto al
	}
	w = g
	aS = b + 68
	s = 0
	aT = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aU = 0
	k = Fn10758(m, w, aS, aT, aU)
	a = m.M
	if s == aU {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if k != 0 {
		goto an
	}
	A = 1168
	goto c
ad:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto I
	}
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aE, bV)
	a = m.M
	if bW != 0 {
		goto ao
	}
	A = 1168
	goto c
I:
	aF = Fn10774(m, N)
	a = m.M
	if aF != 0 {
		g = aF
		goto E
	}
	A = 1168
	goto c
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ae:
	b0 = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	q = b0
	goto af
al:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aP + 1
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto J
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	w = P
	aS = b + 64
	s = Q
	aT = 3
	goto am
an:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	if x == 1073741823 {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x != 0 {
		d = k
		goto a
	}
	R = k
	goto C
}
func Fn11318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bG, b, bH, Z, aa, ap, ab, bI, bJ, k, I, bK, bL, bM, J int32
	var aq, r, ac, bN, ar, bO, as, bP, K, bQ, bR, bS, at, au, bT, c int32
	var ad, bU, av, bV, bW, bX, aw, bY, bZ, ax, b0, ay, az, aA, aB, l int32
	var aC, aD, b1, b2, ae, af, aE, aF, b3, L, N, x, ag, ah, aG, aH int32
	var aI, j, aJ, aK, aL, aM, y, g, h, d, b4, s, aN, aO, e, aP int32
	var aQ, aR, aS, b5, b6, f, aT, aU, aV, aW, aX, b7, ai, b8, z, aY int32
	var aZ, a0, b9, ca, cb, O, cc, aj, A, a1, a2, a3, cd, ak, ce, B int32
	var a4, a5, cf, cg, ch, a6, i, ci, cj, P, al, a7, a8, a9, ba, bb int32
	var C, bc, bd, be, ck, Q, bf, bg, bh, bi, R, bj, bk, bl, bm, bn int32
	var bo, bp, am, an, S, T, U, V, bq, br, n, o, p, q, W, bs int32
	var bt, D, E, F, G, X, bu, bv, bw, t, u, v, w, bx, by, bz int32
	var bA, bB, bC, Y, bD, bE, bF, H int32
	var cl int64
	_, _, _ = bM, bS, bX
	ao = 0
	bG = m.G0
	b = bG - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	bH = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	if l3 == ao {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 23410
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 122704
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+122245, b+16)
	a = m.M
a:
	bF = m.G1
	Fn11121(m, bF+23383, 444, bF+2982)
	a = m.M
	H = 0
b:
	m.G0 = b + 112
	return H
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if c != 0 {
		goto L
	}
	ad = 0
	D = ad
	E = ad
	F = ad
	G = 445
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
f:
	bw = m.G1
	Fn11121(m, bw+23383, G, bw+2982)
	a = m.M
	t = D
	u = E
	v = 0
	w = F
t:
	if t == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	if u == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	if w == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		H = v
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bD {
		H = v
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bE
	if bE != 0 {
		H = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	H = v
	goto b
M:
	bT = m.Env.PyObject_GetAttr(m, r, ar)
	a = m.M
	c = bT
	goto s
N:
	if k == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	bN = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[167])))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if as == ac {
		goto M
	}
	bP = m.T0[as].(func(*base.Module, int32, int32) int32)(m, r, ar)
	a = m.M
	c = bP
	goto s
q:
	if l2 != 1 {
		goto K
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	r = J
	goto j
r:
	ab = 0
	bI = m.G1
	bJ = Fn11252(m, l3, l1+l2<<2, b+80, ab, b+76, l2, Z, bI+23410, ab)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bJ < ab {
		goto N
	}
	if l2 != 0 {
		r = k
		goto j
	}
	if k != 0 {
		r = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 23410
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 122704
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, I+122245, b+48)
	a = m.M
	goto a
J:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto r
L:
	bU = m.G5
	if c != bU {
		goto Q
	}
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 19817
	bV = m.G4
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, av+122409, b)
	a = m.M
R:
	aG = 0
	aH = 445
S:
	aI = 0
	n = aG
	o = aI
	p = aI
	q = aH
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W == 0 {
		D = n
		E = o
		F = p
		G = q
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bs {
		D = n
		E = o
		F = p
		G = q
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bt
	if bt != 0 {
		D = n
		E = o
		F = p
		G = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	D = n
	E = o
	F = p
	G = q
	goto c
u:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	g = y
	h = y
	d = y
d:
	b4 = Fn11264(m, j, aJ, b+108, b+100, b+104, aK)
	a = m.M
	switch b4 + 1 {
	case 0:
		S = g
		T = h
		U = d
		V = 445
		goto T
	case 1:
		goto U
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if g == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if h == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
V:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	f = m.Env.PyObject_VectorcallMethod(m, b6, b+80, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if f != 0 {
		goto W
	}
	am = d
	an = 446
x:
	S = s
	T = e
	U = am
	V = an
T:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		n = S
		o = T
		p = U
		q = V
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		n = S
		o = T
		p = U
		q = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = S
	o = T
	p = U
	q = V
	goto k
y:
	j = l
	aJ = 0
	aK = aB
	goto u
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G9
	bZ = m.G1
	if aw == bY {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[169])))
	b0 = m.G33
	if aw != b0 {
		goto Y
	}
X:
	ay = m.Env.PyDict_Size(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= 1073741823 {
		goto Z
	}
	x = c
	ag = ay
	ah = 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	if x != 0 {
		j = x
		aJ = ag
		aK = ah
		goto u
	}
	goto R
Y:
	if ax == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aB = 0
	l = m.Env.PyObject_VectorcallMethod(m, ax, b+80, int32(-2147483647), aB)
	a = m.M
	if l != 0 {
		goto ab
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	aG = aC
	aH = 445
	goto S
Z:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az + aA
	x = c
	ag = ay
	ah = aA
	goto z
e:
	x = L
	ag = N
	ah = 0
	goto z
aa:
	b3 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	L = b3
	N = 0
	goto e
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b1 = m.G29
	if aD == b1 {
		goto y
	}
	b2 = m.G28
	if aD == b2 {
		goto y
	}
	ae = m.Env.PyObject_GetIter(m, l)
	a = m.M
	af = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		L = ae
		N = af
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		L = ae
		N = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	L = ae
	N = af
	goto e
n:
	am = f
	an = 448
	goto x
U:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto A
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		t = g
		u = h
		v = bn
		w = d
		goto t
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	t = g
	u = h
	v = bp
	w = d
	goto t
W:
	if d == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aX = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[170])))
	ai = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[171])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ai, b8)
	a = m.M
	if z == 0 {
		goto ac
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if aY < 1073741824 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if f == z {
		g = s
		h = e
		d = f
		goto d
	}
B:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	a3 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[170])))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[172])))
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ak, ce)
	a = m.M
	if B == a2 {
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		i = B
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a4 + 1
	i = B
C:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cj = m.G27
	if ci == cj {
		goto af
	}
	bb = 0
	C = i
	bc = -2147483645
	bd = b + 80 | 4
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	be = 0
	ck = Fn11107(m, C, bd, bc, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == be {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	g = s
	h = e
	d = f
	goto d
F:
	if 1073741823 < aj {
		goto G
	}
	a1 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if f == A {
		g = s
		h = e
		d = f
		goto d
	}
	goto B
ac:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto H
	}
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, a0, ca)
	a = m.M
	if cb != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
ai:
	am = f
	an = 447
	goto x
ad:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	aj = aZ
	A = z
	goto F
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	aj = cc
	A = O
	goto F
H:
	O = Fn11124(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if O != 0 {
		goto aj
	}
	goto ai
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if f == A {
		g = s
		h = e
		d = f
		goto d
	}
	goto B
ae:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ak
	}
	cf = m.G13
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, a5, cg)
	a = m.M
	if ch == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a6 = Fn11124(m, ak)
	a = m.M
	if a6 == 0 {
		goto n
	}
	i = a6
	goto C
af:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + 1
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bb = P
	C = al
	bc = 4
	bd = b + 80
	goto ag
}
