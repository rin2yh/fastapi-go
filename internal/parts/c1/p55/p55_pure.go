//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p54"
	"unsafe"
)

func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, K, bx, L, N, Y, O, Z, P, by, bz, aa, bA, ab, bB int32
	var ac, u, ad, bC, ae, bD, af, v, bE, Q, bF, R, ag, S, ah, bG int32
	var w, bH, ai, bI, T, x, bJ, bK, bL, y, z, U, aj, e, c, bM int32
	var ak, bN, al, bO, bP, d, am, bQ, bR, bS, bT, an, ao, ap, aq, bU int32
	var ar, bV, as, bW, bX, r, at, au, av, bY, aw, bZ, ax, b0, b1, l int32
	var V, ay, b2, az, b3, aA, b4, b5, f, aB, aC, b6, aD, b7, aE, b8 int32
	var b9, g, ca, cb, W, X, aF, aG, aH, aI, n, h, aJ, aK, cc, q int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, A int32
	var a0, a1, i, j, k, o, a2, a3, a4, a5, a6, a7, a8, a9, p, ba int32
	var s, bb, bc, B, bd, be, C, bf, bg, D, bh, bi, E, bj, bk, bl int32
	var F, cd, ce, cf, G, bm, bn, H, bo, bp, I, bq, br, J, bs, bt int32
	var bu, t int32
	var bv, cg, ch int64
	_, _ = bL, cf
	bw = m.G0
	b = bw - 112
	m.G0 = b
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	K = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	cg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	if l3 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 56287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29282
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, x+107209, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bu = m.G1
	Fn277(m, bu+56274, 1093, bu+2009)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 56287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29282
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, F+107209, b+32)
	a = m.M
	goto f
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
H:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = U
j:
	bM = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[3])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if al == 0 {
		goto I
	}
	bO = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	d = bO
J:
	am = 1096
	if d == 0 {
		p = am
		goto a
	}
	bQ = m.G26
	if d == bQ {
		goto t
	}
	bR = m.G14
	if d == bR {
		goto t
	}
	bS = m.G5
	if d != bS {
		goto K
	}
t:
	bT = m.G26
	ao = base.B2i32(d == bT)
L:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if ao == 0 {
		goto M
	}
	bU = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[3])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if as == 0 {
		goto N
	}
	bW = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	r = bW
O:
	if r != 0 {
		goto P
	}
	p = 1097
a:
	ba = m.G1
	Fn277(m, ba+56274, p, ba+2009)
	a = m.M
	s = 0
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = s
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		t = s
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		t = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = s
	goto d
p:
	if l2 != 2 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	bG = m.G14
	w = *(*int32)(unsafe.Add(a, uint32(bG)))
	if w < 1073741824 {
		goto T
	}
	bH = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
w:
	T = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	y = T
	z = T
	goto e
q:
	P = 0
	by = m.G1
	bz = Fn411(m, l3, l1+l2<<2, b+80, P, b+64, l2, L, by+56287, P)
	a = m.M
	if bz < P {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa != 0 {
		u = aa
		goto U
	}
	bA = m.G14
	ab = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ab {
		goto V
	}
	bB = m.G14
	*(*int32)(unsafe.Add(a, uint32(bB))) = ab + 1
V:
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	u = ac
U:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad != 0 {
		v = ad
		goto W
	}
	bC = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ae {
		goto X
	}
	bD = m.G14
	*(*int32)(unsafe.Add(a, uint32(bD))) = ae + 1
X:
	af = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	v = af
W:
	if 1 < uint32(l2) {
		y = u
		z = v
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bE == 0 {
		bl = l2
		goto s
	}
	Q = l2 + 1
	if Q == 2 {
		y = u
		z = v
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+64+Q<<2)))
	if bF == 0 {
		bl = Q
		goto s
	}
	y = u
	z = v
	goto e
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto q
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	goto r
T:
	ai = m.G14
	*(*int32)(unsafe.Add(a, uint32(ai))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if w == 1073741823 {
		goto w
	}
	bI = m.G14
	*(*int32)(unsafe.Add(a, uint32(bI))) = w + 2
	goto w
x:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	p = a8
	goto a
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if k == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		p = i
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		p = i
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		p = i
		goto a
	}
	a8 = i
	a9 = j
	goto x
aa:
	A = 1098
	if h == 0 {
		i = A
		j = f
		k = g
		o = n
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		i = A
		j = f
		k = g
		o = n
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		i = A
		j = f
		k = g
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = A
	j = f
	k = g
	o = n
	goto b
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		p = am
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	aZ = 1096
	if aY == 0 {
		a8 = aZ
		a9 = d
		goto x
	}
	p = aZ
	goto a
M:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
ac:
	bY = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[4])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ax == 0 {
		goto ad
	}
	b0 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = b0
ae:
	V = 1099
	if l != 0 {
		goto af
	}
	ay = 0
	i = V
	j = ay
	k = ay
	o = e
	goto b
I:
	bP = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	d = bP
	goto J
K:
	an = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if an < 0 {
		goto ab
	}
	ao = an
	goto L
N:
	bX = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	r = bX
	goto O
P:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		c = r
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		c = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = r
	goto j
ad:
	b1 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = b1
	goto ae
af:
	b2 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[5])))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aA == 0 {
		goto ag
	}
	b4 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l, az)
	a = m.M
	f = b4
ah:
	if f != 0 {
		goto ai
	}
	i = V
	j = 0
	k = l
	o = e
	goto b
ag:
	b5 = m.Env.PyObject_GetAttr(m, l, az)
	a = m.M
	f = b5
	goto ah
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	b6 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[6])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aE == 0 {
		goto aj
	}
	b8 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	g = b8
ak:
	if g != 0 {
		goto al
	}
	i = V
	j = f
	k = 0
	o = e
	goto b
aj:
	b9 = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	g = b9
	goto ak
al:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cb = m.G32
	if ca == cb {
		goto am
	}
	n = e
	h = 0
	aJ = b + 80 | 4
	aK = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cc = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[7])))
	if q == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
ao:
	aM = m.Env.PyObject_Vectorcall(m, n, aJ, aK, q)
	a = m.M
	if h == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if aM != 0 {
		s = aM
		goto Q
	}
	p = 1098
	goto a
am:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aG + 1
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	n = W
	h = X
	aJ = b + 80
	aK = 2
	goto an
}
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, iR, b, iS, b0, b1, c6, b2, iT, iU, S, a8, iV, iW, iX, a9 int32
	var c7, k, ba, c8, c9, da, iY, b3, iZ, az, db, bb, i0, i1, i2, dc int32
	var dd, de, i3, i4, i5, df, b4, dg, E, i6, i7, bc, bd, dh, di, dj int32
	var dk, dl, aj, aA, dm, dn, c, do, dp, dq, dr, ds, b5, be, b6, F int32
	var i8, b7, T, i9, dt, b8, du, b9, dv, ja, U, l, o, dw, dx, jb int32
	var ca, jc, aB, dy, dz, jd, je, jf, dA, cb, dB, G, jg, jh, bf, bg int32
	var dC, dD, dE, dF, ak, aC, dG, dH, h, dI, dJ, bh, dK, dL, dM, ji int32
	var jj, dN, dO, bi, dP, jk, dQ, bj, dR, dS, aD, jl, jm, jn, jo, cc int32
	var dT, dU, jp, jq, jr, aE, dV, aF, dW, aG, aH, dX, p, dY, dZ, cd int32
	var js, ce, H, aI, d0, d1, d2, jt, d3, d4, ju, jv, jw, jx, jy, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, I, J, aJ, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, n, bk, eo, ep, eq, er, bl, es, et, bm, eu int32
	var ev, K, cf, ew, al, ex, am, ey, w, d, ez, jz, cg, jA, aK, eA int32
	var eB, jB, jC, jD, eC, ch, V, jE, eD, jF, eE, jG, jH, e, eF, eG int32
	var jI, jJ, jK, jL, eH, jM, eI, ci, eJ, cj, ck, eK, eL, cl, eM, jN int32
	var aL, eN, cm, cn, eO, jO, eP, co, an, jP, jQ, jR, bn, cp, eQ, cq int32
	var eR, jS, eS, cr, eT, jT, eU, aM, cs, jU, bo, eV, eW, eX, jV, jW int32
	var bp, eY, eZ, e0, e1, e2, e3, bq, e4, W, jX, ct, X, jY, e5, cu int32
	var e6, cv, e7, jZ, ao, x, y, e8, e9, j0, cw, j1, aN, fa, fb, j2 int32
	var j3, j4, cx, cy, cz, L, j5, j6, br, bs, fc, fd, fe, ff, ap, aO int32
	var fg, fh, i, fi, fj, bt, fk, fl, fm, j7, j8, fn, fo, bu, fp, j9 int32
	var fq, bv, fr, fs, aP, ka, kb, kc, kd, cA, ft, fu, ke, kf, kg, cB int32
	var aQ, fv, aR, fw, cC, cD, fx, fy, fz, q, fA, fB, cE, kh, cF, N int32
	var aS, fC, fD, fE, fF, ki, fG, fH, kj, kk, kl, km, kn, fI, fJ, Y int32
	var Z, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bw, fT, fU, fV, bx, fW int32
	var fX, fY, by, fZ, f0, f1, bz, f2, f3, f4, f5, f6, f7, f8, r, s int32
	var bA, f9, ga, gb, gc, gd, ge, bB, gf, gg, O, cG, gh, aq, gi, ar int32
	var gj, z, f, gk, ko, cH, kp, aT, gl, gm, kq, kr, ks, gn, A, kt int32
	var gp, ku, gq, kv, kw, g, gr, gs, gt, kx, ky, kz, kA, gu, kB, gv int32
	var cI, gw, cJ, cK, gx, gy, cL, gz, kC, aU, gA, cM, cN, gB, kD, gC int32
	var cO, as, kE, kF, kG, bC, cP, gD, cQ, gE, kH, gF, cR, gG, kI, gH int32
	var aV, cS, kJ, bD, gI, gJ, kK, kL, bE, gK, gL, gM, gN, gO, gP, aa int32
	var bF, kM, cT, kN, aW, gQ, gR, kO, kP, kQ, gS, B, kR, gT, kS, gU int32
	var kT, kU, t, gV, gW, kV, at, gX, kW, kX, cU, P, gY, gZ, g0, g1 int32
	var kY, kZ, g2, k0, k1, k2, k3, k4, k5, cV, cW, g3, g4, g5, g6, aX int32
	var au, g7, g8, aY, g9, ha, hb, hc, hd, he, aZ, hf, hg, hh, av, cX int32
	var cY, hi, hj, hk, ab, ac, ad, ae, hl, bG, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, a0, a1, a2, a3, hw, bH, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, j, u, k6, hG, k7, hH, k8, k9, C, hI, bI, hJ, la int32
	var hK, hL, a4, lb, lc, hM, hN, hO, hP, af, hQ, ld, a5, le, lf, lg int32
	var lh, li, D, hR, hS, hT, hU, lj, lk, cZ, ll, lm, ln, a6, hV, hW int32
	var hX, hY, hZ, lo, lp, c0, v, h0, h1, h2, lq, lr, ls, lt, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, lu, ic, lv, lw, id, ie, lx, ly, ig int32
	var bJ, ih, lz, ii, lA, lB, lC, c1, bK, ij, ik, bL, il, im, lD, c2 int32
	var in, Q, R, io, bM, bN, bO, aw, c3, ax, ay, bP, ip, iq, bQ, ir int32
	var is, bR, it, iu, bS, iv, iw, bT, ix, iy, bU, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, c4, bV, bW, bX, bY, iI, iJ, ag, ah, ai, iK, iL int32
	var iM, iN, bZ, iO, iP, a7 int32
	var lE, iQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iX, i2, jo, jr, jw, jW, kd, kg, kl, kL, k3, lb, lp
	c5 = 0
	iR = m.G0
	b = iR - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	iS = m.G1
	lE = *(*int64)(unsafe.Add(a, uint32(iS)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lE
	if l3 == c5 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto d
	}
	if b0 == 0 {
		goto ax
	}
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb + 107829
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, bb+107209, b+112)
	a = m.M
d:
	dg = m.G1
	Fn780(m, dg+4673, 1842, dg+2244)
	a = m.M
	a7 = 0
m:
	m.G0 = b + 208
	return a7
n:
	if ah == 0 {
		goto r
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iK {
		goto r
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iL
	if iL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		goto s
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iN
	if iN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bZ == 0 {
		a7 = ag
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iO {
		a7 = ag
		goto m
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iP
	if iP != 0 {
		a7 = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	a7 = ag
	goto m
az:
	iI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iI {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iJ
	if iJ != 0 {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ag = bW
	ah = bX
	ai = bY
	goto n
t:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bP == 0 {
		goto u
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ip {
		goto u
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iq
	if iq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bQ == 0 {
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ir {
		goto v
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = is
	if is != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bR == 0 {
		goto w
	}
	it = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < it {
		goto w
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iu
	if iu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bS == 0 {
		goto x
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iv {
		goto x
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iw
	if iw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bT == 0 {
		goto y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ix {
		goto y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iy
	if iy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
y:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bU == 0 {
		goto z
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iz {
		goto z
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA
	if iA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iB {
		goto A
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iC
	if iC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if ax == 0 {
		goto B
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iD {
		goto B
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE
	if iE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if aw == 0 {
		goto C
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iF {
		goto C
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iG
	if iG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	iH = m.G1
	Fn780(m, iH+4673, c3, iH+2244)
	a = m.M
	c4 = 0
	if bM == c4 {
		ag = c4
		ah = bN
		ai = bO
		goto n
	}
	bV = bM
	bW = c4
	bX = bN
	bY = bO
	goto az
bu:
	b6 = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	b7 = i8
bv:
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	if T == 0 {
		goto bw
	}
	i9 = m.G5
	if T != i9 {
		goto bx
	}
bw:
	dt = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dt != 0 {
		b7 = dt
		goto bv
	}
	b8 = 0
	U = b8
	l = b8
	o = b8
by:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[9])))
	ca = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[10])))
	jc = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jb, ca, jc)
	a = m.M
	if aB == dw {
		goto bz
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dy + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aB
	G = aB
bB:
	jg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jh = m.G32
	if jg == jh {
		goto bC
	}
	ak = 0
	aC = G
	dG = b6
	dH = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	h = Fn772(m, aC, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	if ak == 0 {
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto D
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto aA
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	if h == 0 {
		n = bh
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ji = m.G13
	if dM == ji {
		goto bE
	}
	jj = m.G11
	if dM != jj {
		goto bF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dN != 2 {
		aD = dN
		goto aB
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dP {
		dQ = dO
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dP + 1
	jk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dQ = jk
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	aG = bi
	aH = bj
aC:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if dX <= 1073741823 {
		goto bI
	}
	I = aG
	J = aH
	aJ = b + 196
o:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eh
	if l == eh {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if U == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto F
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	if o == 0 {
		j = I
		u = J
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		j = I
		u = J
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		j = I
		u = J
		goto e
	}
	hE = I
	hF = J
bJ:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = hE
	u = hF
e:
	k6 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[11])))
	k7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if hH == 0 {
		goto bK
	}
	k8 = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, j, hG)
	a = m.M
	C = k8
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	if C != 0 {
		goto bM
	}
	Q = 0
	R = 1858
c:
	io = 0
	bM = c
	bN = j
	bO = u
	aw = Q
	c3 = R
	ax = io
	ay = io
	goto t
G:
	be = 0
	bM = be
	bN = be
	bO = k
	aw = b5
	c3 = 1848
	ax = be
	ay = be
	goto t
aE:
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i7 = m.G32
	if i6 == i7 {
		goto bN
	}
	dl = b + 204
	aj = 0
	aA = E
	dm = -2147483648
bO:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	c = Fn772(m, aA, dl, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	if aj == dn {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dr {
		goto aF
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ds
	if ds != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if c != 0 {
		goto bu
	}
	b5 = dq
	goto G
bP:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aG
	}
	i3 = m.G20
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, de, i4)
	a = m.M
	if i5 != 0 {
		goto bQ
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	b5 = df
	goto G
bR:
	if S == 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
I:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ba
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c8 + 1
bS:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c9
	da = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[9])))
	b3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[12])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, b3, iZ)
	a = m.M
	if az == c9 {
		goto bP
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	E = az
	goto aE
ax:
	if l2 != 1 {
		goto bt
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c7 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	k = a9
	goto I
ay:
	b2 = 0
	iT = m.G1
	iU = Fn927(m, l3, l1+l2<<2, b+200, b2, b+172, l2, b0, iT+4700, b2)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if iU < b2 {
		goto bR
	}
	if l2 != 0 {
		k = S
		goto I
	}
	if S != 0 {
		k = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8 + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8 + 107829
	iV = m.G16
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, a8+107209, b+144)
	a = m.M
	goto d
bs:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	goto ay
aG:
	b4 = Fn783(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	if b4 != 0 {
		E = b4
		goto aE
	}
	b5 = 0
	goto G
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bN:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dh + 1
bW:
	di = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < di {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = di + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	dl = b + 200
	aj = bc
	aA = bd
	dm = 1
	goto bO
bx:
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < du {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = du + 1
bY:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dv {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dv + 1
bZ:
	ja = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	l = b9
	o = ja
	goto by
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bk == 0 {
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eo {
		goto J
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ep
	if ep != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
J:
	if n == 0 {
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eq {
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bl == 0 {
		goto L
	}
	es = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < es {
		goto L
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = et
	if et != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bm == 0 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(F)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	if K != 0 {
		goto b0
	}
	ew = 0
	w = ew
	d = ew
N:
	ez = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[9])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[13])))
	jA = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cg, jA)
	a = m.M
	if aK == 0 {
		goto b1
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eA + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	V = aK
b3:
	jE = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[14])))
	jF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if eE == 0 {
		goto b4
	}
	jG = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, V, eD)
	a = m.M
	e = jG
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	if e == 0 {
		goto aI
	}
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		goto aJ
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if d == e {
		bo = 1
		goto O
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+84))
	if -1 < jJ {
		goto P
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if jK&64 == 0 {
		goto P
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jL)+84))
	if -1 < eH {
		goto aK
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jM&64 == 0 {
		goto aK
	}
	eI = 1
	if d == e {
		aL = eI
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ci == 0 {
		goto b6
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if 1 <= eJ {
		goto b7
	}
	eN = 0
b8:
	bo = eN
O:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aL
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eX
	if K == eX {
		goto aM
	}
	jV = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if jV == w {
		goto aM
	}
	jW = m.Env.PyException_SetTraceback(m, K, w)
	a = m.M
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = K
	if bp == 0 {
		goto Q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eY {
		goto Q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eZ
	if eZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
Q:
	if d == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if w == 0 {
		goto S
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto S
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	if bo != 0 {
		goto b9
	}
	ht = bq
	hu = 1850
ca:
	hv = 0
	a0 = ht
	a1 = hu
	a2 = hv
	a3 = hv
p:
	hw = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = U
	if bH == 0 {
		goto T
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hx {
		goto T
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hy
	if hy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hz {
		goto U
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hA
	if hA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	hB = 0
	if o == hB {
		goto V
	}
	hC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hC {
		goto V
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hD
	if hD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	bM = c
	bN = hB
	bO = k
	aw = a0
	c3 = a1
	ax = a2
	ay = a3
	goto t
bz:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto aN
	}
	jd = m.G20
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dz, je)
	a = m.M
	if jf != 0 {
		goto cb
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	n = dA
	goto a
aN:
	cb = Fn783(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	dB = 0
	if cb == dB {
		n = dB
		goto a
	}
	G = cb
	goto bB
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bC:
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC + 1
cc:
	dD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dD + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bg
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		goto aO
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aO:
	ak = bf
	aC = bg
	dG = b + 200
	dH = 2
	goto bD
aP:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	I = ea
	J = eb
	aJ = ed
	goto o
bI:
	d8 = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d8
	d9 = b + 196
	if d8 != 0 {
		I = aG
		J = aH
		aJ = d9
		goto o
	}
	ea = aG
	eb = aH
	ec = h
	ed = d9
	goto aP
bF:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p == 0 {
		n = bh
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto aQ
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aQ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cd
	js = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(js)+112))
	H = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if H == cd {
		d0 = cd
		goto ce
	}
	aI = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	if aI != 0 {
		goto cf
	}
	d0 = 1
ce:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto aR
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jt = Fn1035(m)
	a = m.M
	if jt != 0 {
		n = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
	d3 = m.G1
	if H != 0 {
		goto cg
	}
	d4 = 29282
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3 + d4
	ju = m.G34
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, d3+56032, b+96)
	a = m.M
	n = H
	goto a
ci:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aE
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV + 1
cj:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	dW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dW {
		aG = aE
		aH = aF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW + 1
	aG = aE
	aH = aF
	goto aC
aB:
	if aD < 3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	jl = m.G1
	jm = m.G34
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, jl+107293, b+64)
	a = m.M
	n = bh
	goto a
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dS == 2 {
		goto ci
	}
	aD = dS
	goto aB
ck:
	cc = 0
	if aD < cc {
		n = cc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	dT = m.G1
	if aD == 1 {
		goto cl
	}
	dU = 29282
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dT + dU
	jp = m.G34
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, dT+56032, b+80)
	a = m.M
	n = cc
	goto a
cl:
	dU = 107829
	goto cm
cf:
	jx = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	jy = Fn1038(m, jx, 2)
	a = m.M
	if jy < 0 {
		n = H
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if d5 <= 1073741823 {
		goto cn
	}
	I = H
	J = aI
	aJ = b + 184
	goto o
cg:
	d4 = 107829
	goto ch
cn:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	d7 = b + 184
	if d6 == 0 {
		ea = H
		eb = aI
		ec = p
		ed = d7
		goto aP
	}
	I = H
	J = aI
	aJ = d7
	goto o
b0:
	al = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = al
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ex + 1
co:
	am = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am
	if am == 0 {
		w = 0
		d = al
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ey {
		w = am
		d = al
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ey + 1
	w = am
	d = al
	goto N
aS:
	ht = hs
	hu = 1851
	goto ca
aI:
	hs = 0
	goto aS
b1:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aT
	}
	jB = m.G20
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, eB, jC)
	a = m.M
	if jD != 0 {
		goto cp
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	hs = eC
	goto aS
aT:
	ch = Fn783(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ch
	if ch == 0 {
		goto aI
	}
	V = ch
	goto b3
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
b4:
	jH = m.Env.PyObject_GetAttr(m, V, eD)
	a = m.M
	e = jH
	goto b5
P:
	jU = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	bo = jU
	goto O
aK:
	if eH&67108864 == 0 {
		goto P
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= cm {
		goto cq
	}
	cs = 0
aU:
	bo = cs
	goto O
g:
	eN = aL
	goto b8
b6:
	cl = d
cr:
	if cl == 0 {
		goto cs
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if eM != e {
		cl = eM
		goto cr
	}
	aL = eI
	goto g
b7:
	cj = ci + 16
	ck = eJ + -1
ct:
	eK = *(*int32)(unsafe.Add(a, uint32(cj)))
	eL = base.B2i32(eK == e)
	if eK == e {
		aL = eL
		goto g
	}
	if ck != 0 {
		cj = cj + 4
		ck = ck + -1
		goto ct
	}
	aL = eL
	goto g
cs:
	jN = m.G23
	aL = base.B2i32(e == jN)
	goto g
cq:
	cn = e + 16
	eO = cm
cu:
	jO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d == jO {
		goto cv
	}
	eP = eO + -1
	if eP != 0 {
		cn = cn + 4
		eO = eP
		goto cu
	}
	co = 0
cw:
	an = *(*int32)(unsafe.Add(a, uint32(e+16+co<<2)))
	jP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto h
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if jR&64 == 0 {
		goto h
	}
	bn = 1
	if d == an {
		aM = bn
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cp == 0 {
		goto cx
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if eQ < 1 {
		goto h
	}
	cq = cp + 16
	eR = eQ
cy:
	jS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if jS == an {
		aM = bn
		goto i
	}
	eS = eR + -1
	if eS == 0 {
		goto h
	}
	cq = cq + 4
	eR = eS
	goto cy
cv:
	cs = 1
	goto aU
i:
	cs = aM
	goto aU
cz:
	aM = 0
	goto i
h:
	eU = co + 1
	if eU != cm {
		co = eU
		goto cw
	}
	goto cz
cx:
	cr = d
cA:
	if cr == 0 {
		goto cB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eT != an {
		cr = eT
		goto cA
	}
	aM = bn
	goto i
cB:
	jT = m.G23
	if an == jT {
		aM = bn
		goto i
	}
	goto h
b9:
	e4 = m.G1
	Fn780(m, e4+4673, 1850, e4+2244)
	a = m.M
	Fn941(m, F, b+192, b+188, b+196)
	a = m.M
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ct = jX
cC:
	X = *(*int32)(unsafe.Add(a, uint32(ct)))
	if X == 0 {
		goto cD
	}
	jY = m.G5
	if X != jY {
		goto cE
	}
cD:
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if e5 != 0 {
		ct = e5
		goto cC
	}
	cu = 0
	ao = cu
	x = cu
	y = cu
cF:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e8
	e9 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[9])))
	cw = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[15])))
	j1 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j0, cw, j1)
	a = m.M
	if aN == e8 {
		goto cG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fa + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	L = aN
cI:
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j6 = m.G32
	if j5 == j6 {
		goto cJ
	}
	ap = 0
	aO = L
	fg = -2147483647
	fh = b6
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	i = Fn772(m, aO, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	if ap == 0 {
		goto W
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fi {
		goto W
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fj
	if fj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bt
	fk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fk {
		goto aV
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fl
	if fl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	if i == 0 {
		cB = bt
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j7 = m.G13
	if fm == j7 {
		goto cL
	}
	j8 = m.G11
	if fm != j8 {
		goto cM
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fn != 2 {
		aP = fn
		goto aW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		fq = fo
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fp + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = j9
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fr + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	cC = bu
	cD = bv
aX:
	fx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fx {
		goto aY
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fy
	if fy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Y = cC
	Z = cD
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fK {
		goto aZ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fL
	if fL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fM
	if x == fM {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if ao == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	if y == 0 {
		goto ab
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fR {
		goto ab
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fS
	if fS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bw == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fV
	bx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bx == fV {
		goto ad
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fY
	by = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if by == fY {
		goto ae
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ae:
	f1 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = U
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f2
	if bz == f2 {
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		goto af
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
af:
	if l == 0 {
		goto ag
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if o == 0 {
		j = Y
		u = Z
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f7 {
		j = Y
		u = Z
		goto e
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f8
	if f8 == 0 {
		hE = Y
		hF = Z
		goto bJ
	}
	j = Y
	u = Z
	goto e
cE:
	e6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e6 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e6 + 1
cP:
	cv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e7 + 1
cQ:
	jZ = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	ao = X
	x = cv
	y = jZ
	goto cF
b:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bA == 0 {
		goto ah
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f9 {
		goto ah
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ga
	if ga != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	if r == 0 {
		goto ai
	}
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if s == 0 {
		goto aj
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto aj
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bB == 0 {
		goto ak
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gf {
		goto ak
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gg
	if gg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ak:
	O = *(*int32)(unsafe.Add(a, uint32(W)+88))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	if O != 0 {
		goto cR
	}
	gh = 0
	z = gh
	f = gh
al:
	gk = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[9])))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[13])))
	kp = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cH, kp)
	a = m.M
	if aT == 0 {
		goto cS
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		A = aT
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gl + 1
	A = aT
a0:
	kt = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[14])))
	ku = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if gq == 0 {
		goto cT
	}
	kv = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, A, gp)
	a = m.M
	g = kv
cU:
	if g != 0 {
		goto cV
	}
	gr = 0
	ab = gr
	ac = 1854
	ad = gr
	ae = A
am:
	hl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ao
	if bG == 0 {
		goto an
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hm {
		goto an
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hn
	if hn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
an:
	if x == 0 {
		goto ao
	}
	ho = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ho {
		goto ao
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hp
	if hp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	if y == 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hq {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hr
	if hr != 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	a0 = ab
	a1 = ac
	a2 = ad
	a3 = ae
	goto p
cG:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto a1
	}
	j2 = m.G20
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, fb, j3)
	a = m.M
	if j4 != 0 {
		goto cW
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
	r = cx
	s = cx
	goto b
a1:
	cy = Fn783(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = 0
	if cy == cz {
		r = cz
		s = cz
		goto b
	}
	L = cy
	goto cI
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cJ:
	br = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fc {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fc + 1
cX:
	fd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fd {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fd + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bs
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto a2
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a2:
	ap = br
	aO = bs
	fg = 2
	fh = b + 200
	goto cK
cM:
	fz = 0
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == fz {
		r = bt
		s = fz
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto a3
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	if fB != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	kh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(kh)+112))
	N = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if N == cE {
		fC = cE
		goto cZ
	}
	aS = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aS
	if aS != 0 {
		goto c0
	}
	fC = 1
cZ:
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto a4
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	fF = 0
	ki = Fn1035(m)
	a = m.M
	if ki != 0 {
		r = N
		s = fF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	fG = m.G1
	if N != 0 {
		goto c1
	}
	fH = 29282
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG + fH
	kj = m.G34
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_Format(m, kk, fG+56032, b+48)
	a = m.M
	r = N
	s = fF
	goto b
c3:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	fv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fv {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv + 1
c4:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		cC = aQ
		cD = aR
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fw + 1
	cC = aQ
	cD = aR
	goto aX
X:
	r = cB
	s = 0
	goto b
aW:
	if aP < 3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ka = m.G1
	kb = m.G34
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, ka+107293, b+16)
	a = m.M
	r = bt
	s = 0
	goto b
cL:
	fs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fs == 2 {
		goto c3
	}
	aP = fs
	goto aW
c5:
	cA = 0
	if aP < cA {
		cB = cA
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	ft = m.G1
	if aP == 1 {
		goto c6
	}
	fu = 29282
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft + fu
	ke = m.G34
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, ft+56032, b+32)
	a = m.M
	cB = cA
	goto X
c6:
	fu = 107829
	goto c7
c0:
	km = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	kn = Fn1038(m, km, 2)
	a = m.M
	if 0 <= kn {
		goto c8
	}
	r = N
	s = q
	goto b
c1:
	fH = 107829
	goto c2
c8:
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		Y = N
		Z = aS
		goto Y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fJ
	if fJ != 0 {
		Y = N
		Z = aS
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = N
	Z = aS
	goto Y
cR:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gi + 1
c9:
	ar = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	if ar == 0 {
		z = 0
		f = aq
		goto al
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		z = ar
		f = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gj + 1
	z = ar
	f = aq
	goto al
a5:
	ab = hi
	ac = hj
	ad = hk
	ae = 0
	goto am
ap:
	hi = cX
	hj = cY
	hk = 0
	goto a5
a6:
	cX = 0
	cY = 1854
	goto ap
cS:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto da
	}
	kq = m.G20
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, gm, kr)
	a = m.M
	if ks == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	gn = Fn783(m, cH)
	a = m.M
	if gn == 0 {
		goto a6
	}
	A = gn
	goto a0
cT:
	kw = m.Env.PyObject_GetAttr(m, A, gp)
	a = m.M
	g = kw
	goto cU
cV:
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto a7
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gt
	if gt != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	if f == g {
		bD = 1
		goto aq
	}
	kx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+84))
	if -1 < ky {
		goto ar
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if kz&64 == 0 {
		goto ar
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kA)+84))
	if -1 < gu {
		goto a8
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kB&64 == 0 {
		goto a8
	}
	gv = 1
	if f == g {
		aU = gv
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cI == 0 {
		goto db
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if 1 <= gw {
		goto dc
	}
	gA = 0
dd:
	bD = gA
aq:
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a9:
	if O == 0 {
		goto ba
	}
	kK = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if kK == z {
		goto ba
	}
	kL = m.Env.PyException_SetTraceback(m, O, z)
	a = m.M
ba:
	bE = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = O
	if bE == 0 {
		goto as
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gK {
		goto as
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gL
	if gL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
as:
	if f == 0 {
		goto at
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gM {
		goto at
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gN
	if gN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if z == 0 {
		goto au
	}
	gO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gO {
		goto au
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gP
	if gP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	if bD != 0 {
		goto de
	}
	cX = aa
	cY = 1853
	goto ap
ar:
	kJ = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	bD = kJ
	goto aq
a8:
	if gu&67108864 == 0 {
		goto ar
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= cM {
		goto df
	}
	cS = 0
bb:
	bD = cS
	goto aq
j:
	gA = aU
	goto dd
db:
	cL = f
dg:
	if cL == 0 {
		goto dh
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if gz != g {
		cL = gz
		goto dg
	}
	aU = gv
	goto j
dc:
	cJ = cI + 16
	cK = gw + -1
di:
	gx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gy = base.B2i32(gx == g)
	if gx == g {
		aU = gy
		goto j
	}
	if cK != 0 {
		cJ = cJ + 4
		cK = cK + -1
		goto di
	}
	aU = gy
	goto j
dh:
	kC = m.G23
	aU = base.B2i32(g == kC)
	goto j
df:
	cN = g + 16
	gB = cM
dj:
	kD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if f == kD {
		goto dk
	}
	gC = gB + -1
	if gC != 0 {
		cN = cN + 4
		gB = gC
		goto dj
	}
	cO = 0
dl:
	as = *(*int32)(unsafe.Add(a, uint32(g+16+cO<<2)))
	kE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+84))
	if -1 < kF {
		goto k
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if kG&64 == 0 {
		goto k
	}
	bC = 1
	if f == as {
		aV = bC
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cP == 0 {
		goto dm
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if gD < 1 {
		goto k
	}
	cQ = cP + 16
	gE = gD
dn:
	kH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if kH == as {
		aV = bC
		goto l
	}
	gF = gE + -1
	if gF == 0 {
		goto k
	}
	cQ = cQ + 4
	gE = gF
	goto dn
dk:
	cS = 1
	goto bb
l:
	cS = aV
	goto bb
do:
	aV = 0
	goto l
k:
	gH = cO + 1
	if gH != cM {
		cO = gH
		goto dl
	}
	goto do
dm:
	cR = f
dp:
	if cR == 0 {
		goto dq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if gG != as {
		cR = gG
		goto dp
	}
	aV = bC
	goto l
dq:
	kI = m.G23
	if as == kI {
		aV = bC
		goto l
	}
	goto k
de:
	bF = m.G1
	Fn780(m, bF+4673, 1853, bF+2244)
	a = m.M
	Fn941(m, W, b+176, b+184, b+180)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[9])))
	cT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[13])))
	kN = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kM, cT, kN)
	a = m.M
	if aW == 0 {
		goto dr
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gQ {
		B = aW
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gQ + 1
	B = aW
bc:
	kR = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[14])))
	kS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if gU == 0 {
		goto ds
	}
	kT = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, B, gT)
	a = m.M
	t = kT
dt:
	if t != 0 {
		goto du
	}
	hi = aa
	hj = 1855
	hk = B
	goto a5
f:
	cX = av
	cY = 1855
	goto ap
dr:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto dv
	}
	kO = m.G20
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, gR, kP)
	a = m.M
	if kQ == 0 {
		av = aa
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	gS = Fn783(m, cT)
	a = m.M
	if gS == 0 {
		av = aa
		goto f
	}
	B = gS
	goto bc
ds:
	kU = m.Env.PyObject_GetAttr(m, B, gT)
	a = m.M
	t = kU
	goto dt
du:
	gV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gV {
		goto bd
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gW
	if gW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bd:
	kV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[16])))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gX {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gX + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = at
	cU = 0
	P = m.Env.PyObject_VectorcallMethod(m, kX, b+200, int32(-2147483646), cU)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gY {
		goto be
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gZ
	if gZ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
be:
	g0 = 1856
	if P == 0 {
		ab = t
		ac = g0
		ad = 0
		ae = cU
		goto am
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kY = m.G33
	if g1 == kY {
		goto dx
	}
	kZ = m.G5
	if P != kZ {
		g2 = m.G1
		k0 = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k0
		k1 = m.G16
		k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
		k3 = m.Env.PyErr_Format(m, k2, g2+29047, b)
		a = m.M
		ab = t
		ac = g0
		ad = P
		ae = cU
		goto am
	}
dx:
	k4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k5 = m.G32
	if k4 == k5 {
		goto dy
	}
	aX = t
	au = 0
	g7 = -2147483647
	g8 = b6
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = au
	aY = Fn772(m, aX, g8, g7)
	a = m.M
	if au == 0 {
		goto av
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	hb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hb {
		goto bf
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hc
	if hc != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	hd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hd {
		goto bg
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = he
	if he != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bg:
	aZ = 0
	if aY == aZ {
		av = aZ
		goto f
	}
	hf = 0
	Fn815(m, aY, hf, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hg {
		av = aZ
		goto f
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hh
	if hh != 0 {
		av = aZ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	av = aZ
	goto f
dy:
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < g3 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = g3 + 1
dA:
	g4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < g4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = g4 + 1
dB:
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g5 {
		goto bh
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g6
	if g6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bh:
	aX = cV
	au = cW
	g7 = 2
	g8 = b + 200
	goto dz
bK:
	k9 = m.Env.PyObject_GetAttr(m, j, hG)
	a = m.M
	C = k9
	goto bL
bM:
	hI = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[18])))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[19])))
	if hJ < 1 {
		goto bi
	}
	la = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if la != 16 {
		goto bi
	}
	hK = m.G1
	hL = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[19]))) = hL
	a4 = *(*int32)(unsafe.Add(a, uint32(hK+914564+hL<<2)+uint32(_consts[20])))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(a4))) = iQ
	lb = m.Env.PyObject_Init(m, a4, bI)
	a = m.M
	m.Env.PyObject_GC_Track(m, a4)
	a = m.M
	af = a4
dC:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	hQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hQ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hQ + 1
dD:
	ld = m.G2
	a5 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[21])))
	lf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[22])))
	lg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[23])))
	lh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[24])))
	li = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[25])))
	D = Fn939(m, le, ld+321, lf, af, lg, lh, li)
	a = m.M
	if D == 0 {
		a6 = af
		goto aw
	}
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto bj
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	hT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hT {
		goto bk
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hU
	if hU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bk:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+60)))
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(lk)
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cZ
	if lj != cZ {
		ll = m.G1
		lm = m.G34
		ln = *(*int32)(unsafe.Add(a, uint32(lm)))
		m.Env.PyErr_SetString(m, ln, ll+58629)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
		Q = cZ
		R = 1857
		goto c
	}
	lo = m.G5
	lp = Fn796(m, D, lo, b+200)
	a = m.M
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(c0)
	v = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	h0 = 1857
	if v == c0 {
		Q = c0
		R = h0
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h1 {
		goto bl
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h2
	if h2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lq = m.G26
	if v == lq {
		goto bm
	}
	lr = m.G14
	if v == lr {
		goto bm
	}
	ls = m.G5
	if v != ls {
		goto dE
	}
bm:
	lt = m.G26
	h5 = base.B2i32(v == lt)
dF:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h6 {
		goto bn
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h7
	if h7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bn:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h8
	if h5 == h8 {
		goto bo
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[26])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[27])))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(lu)+76))
	if ic == 0 {
		goto dG
	}
	lv = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, c, ib, ia)
	a = m.M
	id = lv
dH:
	ie = 0
	if ie <= id {
		goto bo
	}
	Q = ie
	R = 1859
	goto c
aw:
	hV = 1857
	hW = m.G1
	Fn780(m, hW+33771, hV, hW+2244)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hX {
		goto bp
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hY
	if hY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bp:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hZ
	Q = hZ
	R = hV
	goto c
bi:
	lc = *(*int32)(unsafe.Add(a, uint32(bI)+152))
	hM = m.T0[lc].(func(*base.Module, int32, int32) int32)(m, bI, 0)
	a = m.M
	if hM != 0 {
		af = hM
		goto dC
	}
	hN = m.G5
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < hO {
		a6 = hN
		goto aw
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = hO + 1
	a6 = hP
	goto aw
dE:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if h4 < h3 {
		Q = h3
		R = h0
		goto c
	}
	h5 = h4
	goto dF
bo:
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ly = m.G11
	if lx != ly {
		goto dI
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ig <= bJ {
		goto bq
	}
	if bJ <= ig>>1 {
		goto bq
	}
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ih {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ih + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ + 1
	lz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lz+bJ<<2))) = j
q:
	bL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bL
	if bL != 0 {
		goto dK
	}
	Q = 0
	R = 1861
	goto c
dG:
	lw = m.Env.PyObject_SetAttr(m, c, ib, ia)
	a = m.M
	id = lw
	goto dH
br:
	Q = in
	R = 1860
	goto c
dI:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	c1 = 0
	bK = m.Env.PyObject_VectorcallMethod(m, lC, b+200, int32(-2147483646), c1)
	a = m.M
	if bK == c1 {
		in = c1
		goto br
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ij {
		goto q
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ik
	if ik != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto q
bq:
	ii = 0
	lA = m.Env.PyList_Append(m, c, j)
	a = m.M
	if ii <= lA {
		goto q
	}
	in = ii
	goto br
dK:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = c
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		c2 = bL
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = im + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c2 = lD
dM:
	*(*int32)(unsafe.Add(a, uint32(c2)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	bV = c
	bW = c2
	bX = j
	bY = u
	goto az
}
func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, g4, c, g5, bn, bo, bU, g6, g7, af, aW, g8, g9, ha, aX, bV int32
	var b, bW, d, bX, aY, hb, hc, hd, bY, bZ, b0, bp, he, hf, aZ, b1 int32
	var b2, b3, b4, bq, e, hg, b5, hh, b6, hi, hj, v, hk, b7, hl, b8 int32
	var hm, hn, ag, a0, a1, b9, ca, cb, am, cc, cd, ce, cf, cg, ch, ho int32
	var ci, hp, cj, hq, hr, q, hs, ck, ht, cl, hu, hv, D, cm, cn, co int32
	var cp, hw, hx, hy, hz, i, cq, cr, cs, ct, cu, hA, cv, hB, hC, hD int32
	var hE, aB, br, cw, cx, hF, cy, hG, hH, hI, hJ, hK, cz, hL, cA, hM int32
	var aC, cB, hN, cC, aD, cD, cE, cF, hO, w, a2, cG, hP, hQ, x, cH int32
	var bs, cI, cJ, cK, cL, hR, hS, hT, hU, cM, cN, hV, cO, hW, cP, hX int32
	var hY, r, hZ, cQ, h0, cR, h1, h2, E, cS, a3, cT, cU, cV, cW, h3 int32
	var h4, h5, h6, j, cX, cY, cZ, c0, c1, h7, c2, h8, h9, ia, ib, aE int32
	var bt, c3, c4, ic, c5, id, ie, ig, ih, ii, c6, ij, c7, ik, aF, c8 int32
	var il, c9, a4, da, db, dc, im, bu, in, aG, dd, de, io, ip, iq, df int32
	var y, dg, dh, ir, is, aH, di, dj, it, iu, bv, bw, dk, dl, dm, dn int32
	var do, aI, an, dp, U, dq, dr, ds, dt, du, dv, iv, bx, iw, dw, ix int32
	var iy, iz, iA, z, dx, dy, dz, a5, dA, iB, iC, iD, dB, iE, dC, iF int32
	var iG, s, iH, dD, iI, dE, iJ, iK, F, dF, dG, dH, dI, iL, iM, iN int32
	var iO, G, dJ, dK, dL, dM, iP, dN, iQ, dO, iR, iS, ah, dP, dQ, dR int32
	var dS, dT, dU, iT, dV, dW, dX, dY, iU, a6, dZ, iV, d0, t, d1, a7 int32
	var iW, iX, A, d2, by, d3, d4, d5, iY, iZ, i0, i1, d6, d7, d8, d9 int32
	var i2, i3, H, ea, eb, ec, a8, ed, i4, i5, ee, ef, eg, eh, ei, ej int32
	var i6, ek, i7, i8, i9, aJ, el, em, ja, en, jb, eo, jc, jd, B, je int32
	var ep, jf, eq, jg, jh, ai, a9, ba, er, es, et, ao, eu, ev, ew, ex int32
	var ey, ez, ji, eA, jj, eB, jk, jl, u, jm, eC, jn, eD, jo, jp, I int32
	var eE, eF, eG, eH, jq, jr, js, jt, k, eI, eJ, eK, eL, eM, ju, eN int32
	var jv, jw, jx, jy, aK, bz, eO, eP, jz, eQ, jA, jB, jC, jD, jE, eR int32
	var jF, eS, jG, aL, eT, jH, eU, aM, eV, eW, eX, jI, bA, jJ, aN, eY int32
	var eZ, jK, jL, jM, e0, J, jN, e1, jO, e2, jP, jQ, K, e3, e4, jR int32
	var jS, bB, bC, e5, e6, e7, e8, aO, e9, ap, fa, fb, fc, fd, fe, ff int32
	var fg, fh, bb, jT, bc, fi, jU, jV, jW, fj, jX, fk, jY, jZ, n, fl int32
	var j0, j1, aq, bD, fm, fn, fo, j2, j3, j4, j5, j6, j7, j8, j9, fp int32
	var fq, ka, ar, V, fr, fs, kb, ft, kc, fu, kd, ke, fv, fw, fx, fy int32
	var fz, bE, kf, kg, bd, fA, fB, fC, fD, fE, bF, kh, ki, o, fF, fG int32
	var kj, kk, kl, km, fH, fI, kn, ko, C, kp, fJ, kq, fK, kr, ks, L int32
	var fL, fM, kt, ku, bG, bH, fN, fO, fP, fQ, bI, fR, aP, fS, as, fT int32
	var fU, fV, be, fW, fX, bJ, fY, fZ, f0, f1, f2, f3, kv, f4, kw, kx int32
	var ky, aQ, f5, f6, f7, bf, kz, bg, f8, kA, kB, kC, f9, kD, ga, kE int32
	var kF, p, gb, kG, kH, at, bK, gc, gd, ge, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, gf, gg, kQ, au, gh, W, gi, gj, kR, gk, kS, gl, kT, kU int32
	var gm, gn, gp, gq, bL, X, Y, Z, gr, gs, gt, kV, kW, l, gu, gv int32
	var gw, gx, gy, kX, kY, kZ, k0, gz, gA, gB, bh, gC, k1, k2, f, g int32
	var h, gD, bM, bN, bO, gE, N, O, P, gF, Q, aa, ab, ac, ad, gG int32
	var gH, aR, bP, bQ, bR, bS, gI, gJ, bi, bj, bk, bl, av, aw, ax, ay int32
	var gK, gL, aj, ak, al, aS, aT, aU, gM, gN, az, aA, gO, gP, gQ, R int32
	var S, T, gR, gS, gT, gU, gV, gW, ae, bm, gX, gY, gZ, aV int32
	var k3, k4, k5, g0, g1, k6, k7, g2, g3 int64
	var k8, k9 float64
	_, _ = ha, hd
	bT = 0
	g4 = m.G0
	c = g4 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bT
	g5 = m.G1
	k3 = *(*int64)(unsafe.Add(a, uint32(g5)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = k3
	if l3 == bT {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto f
	}
	if bn == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 80323
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + 107829
	hb = m.G16
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, aY+107209, c)
	a = m.M
f:
	gZ = m.G1
	Fn1193(m, gZ+80292, 365, gZ+2429)
	a = m.M
	aV = 0
o:
	m.G0 = c + 64
	return aV
j:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bm == 0 {
		aV = ae
		goto o
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gX {
		aV = ae
		goto o
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gY
	if gY != 0 {
		aV = ae
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aV = ae
	goto o
bf:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b0 + 1
bg:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bp
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aZ = m.Env.PyObject_VectorcallMethod(m, hf, c+56, int32(-2147483647), bp)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	if aZ != 0 {
		goto bh
	}
	f = 369
	g = 0
	h = bp
a:
	gD = m.G1
	Fn1193(m, gD+80292, f, gD+2429)
	a = m.M
	gP = g
	gQ = h
bi:
	R = 0
	S = gP
	T = gQ
k:
	gR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gR {
		goto O
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gS
	if gS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if S == 0 {
		goto v
	}
	gT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gT {
		goto v
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gU
	if gU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if T == 0 {
		ae = R
		goto j
	}
	gV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gV {
		ae = R
		goto j
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gW
	if gW != 0 {
		ae = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ae = R
	goto j
bj:
	if af == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
w:
	bW = 0
	d = m.Env.PyList_New(m, bW)
	a = m.M
	if d != 0 {
		goto bf
	}
	bX = m.G1
	Fn1193(m, bX+80292, 367, bX+2429)
	a = m.M
	ae = bW
	goto j
L:
	if l2 != 1 {
		goto be
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bV + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	b = aX
	goto w
M:
	g6 = m.G1
	g7 = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, bn, g6+80323)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if g7 < 0 {
		goto bj
	}
	if l2 != 0 {
		b = af
		goto w
	}
	if af != 0 {
		b = af
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aW + 80323
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW + 107829
	g8 = m.G16
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, aW+107209, c+32)
	a = m.M
	goto f
bd:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bU + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bo
	goto M
g:
	gO = m.G1
	Fn1193(m, gO+80292, aA, gO+2429)
	a = m.M
	gP = e
	gQ = az
	goto bi
x:
	gM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gM {
		az = aS
		aA = aT
		goto g
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gN
	if gN != 0 {
		az = aS
		aA = aT
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	az = aS
	aA = aT
	goto g
h:
	if al == 0 {
		az = aj
		aA = ak
		goto g
	}
	aS = aj
	aT = ak
	aU = al
	goto x
p:
	gK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gK {
		aj = aw
		ak = ax
		al = ay
		goto h
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gL
	if gL != 0 {
		aj = aw
		ak = ax
		al = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	aj = aw
	ak = ax
	al = ay
	goto h
y:
	if bi == 0 {
		aj = bj
		ak = bk
		al = bl
		goto h
	}
	av = bi
	aw = bj
	ax = bk
	ay = bl
	goto p
z:
	gI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gI {
		goto P
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gJ
	if gJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	bi = bP
	bj = bR
	bk = bQ
	bl = bS
	goto y
d:
	gG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gG {
		goto Q
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gH
	if gH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if aa != 0 {
		goto bm
	}
	aj = ac
	ak = ab
	al = ad
	goto h
b:
	gF = 0
	Q = N
	aa = gF
	ab = O
	ac = P
	ad = gF
	goto d
A:
	gE = 0
	Q = bM
	aa = bN
	ab = bO
	ac = gE
	ad = gE
	goto d
bh:
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
R:
	bq = c + 60
	e = 0
q:
	hg = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[31])))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if b6 == 0 {
		goto bn
	}
	hi = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	v = hi
bo:
	if v != 0 {
		goto bp
	}
	f = 370
	g = e
	h = 0
	goto a
bq:
	f = 388
	g = l
	h = gw
	goto a
bn:
	hj = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	v = hj
	goto bo
bp:
	hk = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[32])))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if b8 == 0 {
		goto br
	}
	hm = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, b, b7)
	a = m.M
	ag = hm
bs:
	a0 = 370
	a1 = 0
	if ag == a1 {
		N = v
		O = a0
		P = a1
		goto b
	}
	b9 = m.Env.PyObject_Size(m, ag)
	a = m.M
	if b9 != -1 {
		goto bt
	}
	Q = v
	aa = ag
	ab = a0
	ac = a1
	ad = 0
	goto d
br:
	hn = m.Env.PyObject_GetAttr(m, b, b7)
	a = m.M
	ag = hn
	goto bs
bt:
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	am = m.Env.PyLong_FromSsize_t(m, b9)
	a = m.M
	if am == 0 {
		N = v
		O = a0
		P = a1
		goto b
	}
	cc = 0
	cd = Fn1263(m, v, am)
	a = m.M
	if !(cc <= cd) {
		Q = v
		aa = am
		ab = a0
		ac = cc
		ad = 0
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	if cd == 0 {
		goto i
	}
	ho = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[32])))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if cj == 0 {
		goto bu
	}
	hq = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, b, ci)
	a = m.M
	q = hq
bv:
	if q != 0 {
		goto bw
	}
	f = 372
	g = e
	h = 0
	goto a
e:
	gs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gs {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = gs + 1
bx:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gt
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	l = m.Env.PyObject_VectorcallMethod(m, kW, c+56, int32(-2147483647), gt)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gu {
		goto V
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gv
	if gv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
V:
	gw = 0
	if l != 0 {
		goto by
	}
	f = 386
	g = e
	h = gw
	goto a
c:
	gr = 0
	aR = X
	bP = gr
	bQ = Y
	bR = gr
	bS = Z
	goto z
B:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto e
l:
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kz = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[33])))
	if f7 <= bf {
		goto W
	}
	if bf <= f7>>1 {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf + 1
	kA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kA+bf<<2))) = bg
bA:
	kC = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[31])))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if ga == 0 {
		goto bB
	}
	kE = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, b, f9)
	a = m.M
	p = kE
bC:
	if p != 0 {
		goto bD
	}
	f = 376
	g = e
	h = 0
	goto a
X:
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f1 {
		goto Y
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if f0 != 0 {
		goto l
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f3 <= kv>>1 {
		goto bE
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f4
	kw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(kw+f4<<2)))
	aQ = kx
bF:
	if aQ != 0 {
		goto bG
	}
	f = 374
	g = e
	h = cL
	goto a
C:
	az = 0
	aA = 379
	goto g
Z:
	fY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fY {
		goto e
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fZ
	if fZ == 0 {
		bL = z
		goto B
	}
	goto e
i:
	ja = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[31])))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eo == 0 {
		goto bH
	}
	jc = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, b, en)
	a = m.M
	B = jc
bI:
	if B == 0 {
		goto aa
	}
	je = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[32])))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if eq == 0 {
		goto bJ
	}
	jg = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, b, ep)
	a = m.M
	ai = jg
bK:
	a9 = 390
	ba = 0
	if ai == ba {
		N = B
		O = a9
		P = ba
		goto b
	}
	er = m.Env.PyObject_Size(m, ai)
	a = m.M
	if er != -1 {
		goto bL
	}
	Q = B
	aa = ai
	ab = a9
	ac = ba
	ad = 0
	goto d
bu:
	hr = m.Env.PyObject_GetAttr(m, b, ci)
	a = m.M
	q = hr
	goto bv
bw:
	hs = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[31])))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if cl == 0 {
		goto bM
	}
	hu = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, b, ck)
	a = m.M
	D = hu
bN:
	if D != 0 {
		goto bO
	}
	X = q
	Y = 372
	Z = 0
	goto c
bM:
	hv = m.Env.PyObject_GetAttr(m, b, ck)
	a = m.M
	D = hv
	goto bN
bO:
	cm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+52))
	co = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	if co == 0 {
		goto ab
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto ab
	}
	hw = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, q, D)
	a = m.M
	i = hw
ac:
	if i != 0 {
		goto bP
	}
	bM = D
	bN = q
	bO = 372
	goto A
ab:
	if cn == 0 {
		goto bQ
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if hx != 0 {
		hy = Fn1275(m, q, D)
		a = m.M
		i = hy
		goto ac
	}
bQ:
	hz = Fn1276(m, q, D)
	a = m.M
	i = hz
	goto ac
bP:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto ae
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cu = 1
	hA = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[33])))
	if i == cv {
		aD = cu
		goto D
	}
	hB = m.G5
	if i == hB {
		goto af
	}
	hC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G33
	if hC != hD {
		goto bR
	}
	hE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hE != 1 {
		goto af
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	br = aB & 32
	cw = int32(uint32(aB)>>2) & 7
	if cw == 1 {
		goto bS
	}
	if cw != 2 {
		goto bT
	}
	if br == 0 {
		goto bU
	}
	if aB&64 != 0 {
		goto bV
	}
	cx = 28
bW:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(i+cx))))
	aC = hF
r:
	if aC == 46 {
		aD = cu
		goto D
	}
af:
	aD = 0
D:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	if aD == 0 {
		goto bX
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF == 0 {
		goto l
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(hO+cF<<2+-4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 1
	if a2 == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 2
ah:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cG
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	x = m.Env.PyObject_VectorcallMethod(m, hQ, c+56, int32(-2147483647), cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto E
	}
	bs = cH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		cJ = bs
		goto bY
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI
bY:
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	cL = 0
	if x != 0 {
		goto bZ
	}
	f = 373
	g = e
	h = cL
	goto a
bR:
	cB = 0
	hN = m.Env.PyObject_RichCompare(m, i, cv, int32(2))
	a = m.M
	cC = Fn1252(m, hN)
	a = m.M
	if cB <= cC {
		aD = cC
		goto D
	}
	bi = i
	bj = 0
	bk = 372
	bl = cB
	goto y
bT:
	if br == 0 {
		goto b0
	}
	if aB&64 != 0 {
		goto b1
	}
	cz = 28
b2:
	cA = i + cz
b3:
	hM = *(*int32)(unsafe.Add(a, uint32(cA)))
	aC = hM
	goto r
bU:
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	aC = hK
	goto r
bS:
	if br == 0 {
		goto b4
	}
	if aB&64 != 0 {
		goto b5
	}
	cy = 28
b6:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(i+cy))))
	aC = hG
	goto r
bV:
	cx = 20
	goto bW
b4:
	hH = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	aC = hI
	goto r
b5:
	cy = 20
	goto b6
b0:
	hL = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cA = hL
	goto b3
b1:
	cz = 20
	goto b2
bX:
	hV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[32])))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if cP == 0 {
		goto b7
	}
	hX = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b, cO)
	a = m.M
	r = hX
b8:
	if r != 0 {
		goto b9
	}
	f = 378
	g = e
	h = 0
	goto a
bZ:
	hR = m.G26
	if x == hR {
		goto ai
	}
	hS = m.G14
	if x == hS {
		goto ai
	}
	hT = m.G5
	if x != hT {
		goto ca
	}
ai:
	hU = m.G26
	f0 = base.B2i32(x == hU)
	goto X
ca:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if cM <= cN {
		f0 = cN
		goto X
	}
	bi = x
	bj = 0
	bk = 373
	bl = cM
	goto y
b7:
	hY = m.Env.PyObject_GetAttr(m, b, cO)
	a = m.M
	r = hY
	goto b8
b9:
	hZ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[31])))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if cR == 0 {
		goto cb
	}
	h1 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, b, cQ)
	a = m.M
	E = h1
cc:
	cS = 378
	a3 = 0
	if E == a3 {
		X = r
		Y = cS
		Z = a3
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+52))
	cV = *(*int32)(unsafe.Add(a, uint32(cT)+56))
	if cV == 0 {
		goto aj
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if cW == 0 {
		goto aj
	}
	h3 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, r, E)
	a = m.M
	j = h3
ak:
	if j != 0 {
		goto cd
	}
	aR = r
	bP = E
	bQ = cS
	bR = 0
	bS = a3
	goto z
cb:
	h2 = m.Env.PyObject_GetAttr(m, b, cQ)
	a = m.M
	E = h2
	goto cc
aj:
	if cU == 0 {
		goto ce
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	if h4 != 0 {
		h5 = Fn1275(m, r, E)
		a = m.M
		j = h5
		goto ak
	}
ce:
	h6 = Fn1276(m, r, E)
	a = m.M
	j = h6
	goto ak
cd:
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cX {
		goto al
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cY
	if cY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	c1 = 1
	h7 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[35])))
	if j == c2 {
		a4 = c1
		goto F
	}
	h8 = m.G5
	if j == h8 {
		goto an
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ia = m.G33
	if h9 != ia {
		goto cf
	}
	ib = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ib != 1 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bt = aE & 32
	c3 = int32(uint32(aE)>>2) & 7
	if c3 == 1 {
		goto cg
	}
	if c3 != 2 {
		goto ch
	}
	if bt == 0 {
		goto ci
	}
	if aE&64 != 0 {
		goto cj
	}
	c4 = 28
ck:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(j+c4))))
	aF = ic
s:
	if aF == 34 {
		a4 = c1
		goto F
	}
an:
	a4 = 0
F:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	if a4 == 0 {
		goto cl
	}
	dc = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[36])))
	bu = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[37])))
	in = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, im, bu, in)
	a = m.M
	if aG == 0 {
		goto cm
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dd {
		y = aG
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dd + 1
	y = aG
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dg {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dg + 1
cn:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dh
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aH = m.Env.PyObject_VectorcallMethod(m, is, c+56, int32(-2147483647), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < di {
		goto aq
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	if dj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aq:
	if aH != 0 {
		goto co
	}
	X = y
	Y = 379
	Z = a3
	goto c
cf:
	c8 = 0
	il = m.Env.PyObject_RichCompare(m, j, c2, int32(2))
	a = m.M
	c9 = Fn1252(m, il)
	a = m.M
	if c8 <= c9 {
		a4 = c9
		goto F
	}
	N = j
	O = 378
	P = c8
	goto b
ch:
	if bt == 0 {
		goto cp
	}
	if aE&64 != 0 {
		goto cq
	}
	c6 = 28
cr:
	c7 = j + c6
cs:
	ik = *(*int32)(unsafe.Add(a, uint32(c7)))
	aF = ik
	goto s
ci:
	ih = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(ih))))
	aF = ii
	goto s
cg:
	if bt == 0 {
		goto ct
	}
	if aE&64 != 0 {
		goto cu
	}
	c5 = 28
cv:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(j+c5))))
	aF = id
	goto s
cj:
	c4 = 20
	goto ck
ct:
	ie = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	aF = ig
	goto s
cu:
	c5 = 20
	goto cv
cp:
	ij = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c7 = ij
	goto cs
cq:
	c6 = 20
	goto cr
cl:
	iD = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[32])))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if dC == 0 {
		goto cw
	}
	iF = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, b, dB)
	a = m.M
	s = iF
cx:
	if s != 0 {
		goto cy
	}
	f = 380
	g = e
	h = 0
	goto a
cm:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto cz
	}
	io = m.G20
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, de, ip)
	a = m.M
	if iq == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	df = Fn1199(m, bu)
	a = m.M
	if df == 0 {
		goto C
	}
	y = df
	goto ap
co:
	it = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iu = m.G32
	if it == iu {
		goto cA
	}
	do = -2147483647
	aI = y
	an = 0
	dp = bq
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = an
	U = Fn1200(m, aI, dp, do)
	a = m.M
	if an == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	ds = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ds {
		goto ar
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dt
	if dt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ar:
	du = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
as:
	if U == 0 {
		goto C
	}
	iv = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[39])))
	iw = m.G5
	if bx == iw {
		goto cC
	}
	dw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(dw)+84))
	iy = m.G33
	if dw == iy {
		goto at
	}
	if ix&268435456 == 0 {
		goto at
	}
cC:
	iz = m.Env.PyNumber_Remainder(m, bx, U)
	a = m.M
	z = iz
cD:
	if z != 0 {
		goto cE
	}
	N = U
	O = 379
	P = 0
	goto b
cA:
	bv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dk {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dk + 1
cF:
	dl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dl {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dl + 1
cG:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto au
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	do = 2
	aI = bv
	an = bw
	dp = c + 56
	goto cB
at:
	iA = m.Env.PyUnicode_Format(m, bx, U)
	a = m.M
	z = iA
	goto cD
cE:
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto av
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dz <= a5 {
		goto aw
	}
	if a5 <= dz>>1 {
		goto aw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dA + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5 + 1
	iB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iB+a5<<2))) = z
	goto Z
aw:
	iC = m.Env.PyList_Append(m, d, z)
	a = m.M
	if iC != -1 {
		goto Z
	}
	X = z
	Y = 379
	Z = 0
	goto c
cw:
	iG = m.Env.PyObject_GetAttr(m, b, dB)
	a = m.M
	s = iG
	goto cx
cy:
	iH = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[31])))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if dE == 0 {
		goto cI
	}
	iJ = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, b, dD)
	a = m.M
	F = iJ
cJ:
	if F != 0 {
		goto cK
	}
	X = s
	Y = 380
	Z = 0
	goto c
cI:
	iK = m.Env.PyObject_GetAttr(m, b, dD)
	a = m.M
	F = iK
	goto cJ
cK:
	dF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+52))
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+56))
	if dH == 0 {
		goto ax
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if dI == 0 {
		goto ax
	}
	iL = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, s, F)
	a = m.M
	G = iL
ay:
	if G != 0 {
		goto cL
	}
	bM = F
	bN = s
	bO = 380
	goto A
ax:
	if dG == 0 {
		goto cM
	}
	iM = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	if iM != 0 {
		iN = Fn1275(m, s, F)
		a = m.M
		G = iN
		goto ay
	}
cM:
	iO = Fn1276(m, s, F)
	a = m.M
	G = iO
	goto ay
cL:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dL {
		goto aA
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	if dM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	iP = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[40])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dO == 0 {
		goto cN
	}
	iR = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, b, dN)
	a = m.M
	ah = iR
cO:
	if ah != 0 {
		goto cP
	}
	aS = 0
	aT = 380
	aU = G
	goto x
cN:
	iS = m.Env.PyObject_GetAttr(m, b, dN)
	a = m.M
	ah = iS
	goto cO
cP:
	dP = 0
	dQ = m.Env.PySequence_Contains(m, ah, G)
	a = m.M
	if !(dP <= dQ) {
		Q = ah
		aa = 0
		ab = 380
		ac = dP
		ad = G
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto aB
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dS
	if dS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	dT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dT {
		goto aC
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dU
	if dU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	if dQ != 1 {
		goto cQ
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iT == 0 {
		goto i
	}
	dV = 381
	dW = -1
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dY = dX + dW
	if uint32(dX) <= uint32(dY) {
		goto cR
	}
	iU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(iU+dY<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dZ {
		d0 = a6
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dZ + 1
	t = a6
cS:
	if t != 0 {
		goto cT
	}
	f = dV
	g = e
	h = 0
	goto a
aE:
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	if eg != 0 {
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ej <= i6>>1 {
		goto cU
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ek
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7+ek<<2)))
	aJ = i8
cV:
	if aJ != 0 {
		goto cW
	}
	f = 382
	g = e
	h = a7
	goto a
cQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d8 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d8 + 1
cX:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d9
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	H = m.Env.PyObject_VectorcallMethod(m, i3, c+56, int32(-2147483647), d9)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ea {
		goto aG
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	if eb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aG:
	if H != 0 {
		goto cY
	}
	az = 0
	aA = 385
	goto g
cT:
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d1 + 1
cZ:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a7
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	A = m.Env.PyObject_VectorcallMethod(m, iX, c+56, int32(-2147483647), a7)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d2 {
		goto H
	}
	by = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		d4 = by
		goto c0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto H
	}
	d4 = d3
c0:
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if A == 0 {
		f = dV
		g = e
		h = a7
		goto a
	}
	iY = m.G26
	if A == iY {
		goto aH
	}
	iZ = m.G14
	if A == iZ {
		goto aH
	}
	i0 = m.G5
	if A != i0 {
		goto c1
	}
aH:
	i1 = m.G26
	eg = base.B2i32(A == i1)
	goto aE
aD:
	t = d0
	goto cS
cR:
	iV = Fn1243(m, d, dW)
	a = m.M
	d0 = iV
	goto aD
c1:
	d6 = 0
	d7 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if d6 <= d7 {
		eg = d7
		goto aE
	}
	N = A
	O = 381
	P = d6
	goto b
cY:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ec <= a8 {
		goto aI
	}
	if a8 <= ec>>1 {
		goto aI
	}
	ed = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ed {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ed + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8 + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+a8<<2))) = H
c3:
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto e
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef == 0 {
		bL = H
		goto B
	}
	goto e
aI:
	i5 = m.Env.PyList_Append(m, d, H)
	a = m.M
	if i5 != -1 {
		goto c3
	}
	N = H
	O = 385
	P = 0
	goto b
cW:
	el = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < el {
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = em
	if em != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto i
cU:
	i9 = Fn1291(m, d)
	a = m.M
	aJ = i9
	goto cV
bH:
	jd = m.Env.PyObject_GetAttr(m, b, en)
	a = m.M
	B = jd
	goto bI
aa:
	f = 390
	g = e
	h = 0
	goto a
bJ:
	jh = m.Env.PyObject_GetAttr(m, b, ep)
	a = m.M
	ai = jh
	goto bK
bL:
	es = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aJ:
	ao = m.Env.PyLong_FromSsize_t(m, er)
	a = m.M
	if ao == 0 {
		N = B
		O = a9
		P = ba
		goto b
	}
	eu = 0
	ev = Fn1250(m, B, ao)
	a = m.M
	if !(eu <= ev) {
		Q = B
		aa = ao
		ab = a9
		ac = eu
		ad = 0
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto aK
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	ey = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ey {
		goto aL
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ez
	if ez != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aL:
	if ev != 0 {
		goto aM
	}
	ji = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[32])))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if eB == 0 {
		goto c4
	}
	jk = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, b, eA)
	a = m.M
	u = jk
c5:
	if u == 0 {
		goto aa
	}
	jm = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[31])))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if eD == 0 {
		goto c6
	}
	jo = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, b, eC)
	a = m.M
	I = jo
c7:
	if I != 0 {
		goto c8
	}
	X = u
	Y = 390
	Z = 0
	goto c
aN:
	f = 391
	g = e
	h = 0
	goto a
c9:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jT = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[42])))
	if fh <= bb {
		goto aO
	}
	if bb <= fh>>1 {
		goto aO
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fi {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fi + 1
da:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	jU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jU+bb<<2))) = bc
db:
	jW = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[31])))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if fk == 0 {
		goto dc
	}
	jY = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, b, fj)
	a = m.M
	n = jY
dd:
	if n != 0 {
		goto de
	}
	f = 394
	g = e
	h = 0
	goto a
aM:
	eX = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[36])))
	bA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[43])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jI, bA, jJ)
	a = m.M
	if aN == 0 {
		goto df
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eY {
		J = aN
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY + 1
	J = aN
aP:
	jN = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[44])))
	jO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if e2 == 0 {
		goto dg
	}
	jP = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, J, e1)
	a = m.M
	K = jP
dh:
	if K != 0 {
		goto di
	}
	X = J
	Y = 391
	Z = 0
	goto c
c4:
	jl = m.Env.PyObject_GetAttr(m, b, eA)
	a = m.M
	u = jl
	goto c5
c6:
	jp = m.Env.PyObject_GetAttr(m, b, eC)
	a = m.M
	I = jp
	goto c7
c8:
	eE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+52))
	eG = *(*int32)(unsafe.Add(a, uint32(eE)+56))
	if eG == 0 {
		goto aQ
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if eH == 0 {
		goto aQ
	}
	jq = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, u, I)
	a = m.M
	k = jq
aR:
	if k != 0 {
		goto dj
	}
	bM = I
	bN = u
	bO = 390
	goto A
aQ:
	if eF == 0 {
		goto dk
	}
	jr = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	if jr != 0 {
		js = Fn1275(m, u, I)
		a = m.M
		k = js
		goto aR
	}
dk:
	jt = Fn1276(m, u, I)
	a = m.M
	k = jt
	goto aR
dj:
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		goto aS
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aS:
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto aT
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aT:
	eM = 0
	ju = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[42])))
	if k == eN {
		aM = eM
		goto t
	}
	jv = m.G5
	if k != jv {
		goto dl
	}
	aM = 1
t:
	eV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eV {
		goto aU
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eW
	if eW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	if aM == 0 {
		goto c9
	}
	goto aM
dl:
	jw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jx = m.G33
	if jw != jx {
		goto dm
	}
	jy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jy != 1 {
		goto dn
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bz = aK & 32
	eO = int32(uint32(aK)>>2) & 7
	if eO == 1 {
		goto do
	}
	if eO != 2 {
		goto dp
	}
	if bz == 0 {
		goto dq
	}
	if aK&64 != 0 {
		goto dr
	}
	eP = 28
ds:
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(k+eP))))
	aL = jz
u:
	if aL == 64 {
		aM = eM
		goto t
	}
dn:
	aM = 1
	goto t
dm:
	eT = 0
	jH = m.Env.PyObject_RichCompare(m, k, eN, int32(3))
	a = m.M
	eU = Fn1252(m, jH)
	a = m.M
	if eU < eT {
		aj = eT
		ak = 390
		al = k
		goto h
	}
	aM = eU
	goto t
dp:
	if bz == 0 {
		goto dt
	}
	if aK&64 != 0 {
		goto du
	}
	eR = 28
dv:
	eS = k + eR
dw:
	jG = *(*int32)(unsafe.Add(a, uint32(eS)))
	aL = jG
	goto u
dq:
	jD = *(*int32)(unsafe.Add(a, uint32(k)+28))
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(jD))))
	aL = jE
	goto u
do:
	if bz == 0 {
		goto dx
	}
	if aK&64 != 0 {
		goto dy
	}
	eQ = 28
dz:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(k+eQ))))
	aL = jA
	goto u
dr:
	eP = 20
	goto ds
dx:
	jB = *(*int32)(unsafe.Add(a, uint32(k)+28))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	aL = jC
	goto u
dy:
	eQ = 20
	goto dz
dt:
	jF = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eS = jF
	goto dw
du:
	eR = 20
	goto dv
df:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto dA
	}
	jK = m.G20
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, eZ, jL)
	a = m.M
	if jM == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	e0 = Fn1199(m, bA)
	a = m.M
	if e0 == 0 {
		goto aN
	}
	J = e0
	goto aP
dg:
	jQ = m.Env.PyObject_GetAttr(m, J, e1)
	a = m.M
	K = jQ
	goto dh
di:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e3 {
		goto aV
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e4
	if e4 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aV:
	jR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jS = m.G32
	if jR == jS {
		goto dB
	}
	aO = K
	e9 = -2147483647
	ap = 0
	fa = bq
dC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ap
	fb = Fn1200(m, aO, fa, e9)
	a = m.M
	if ap == 0 {
		goto I
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fc {
		goto I
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fd
	if fd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	fe = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fe {
		goto aW
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ff
	if ff != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aW:
	fg = 0
	if fb != 0 {
		R = fb
		S = e
		T = fg
		goto k
	}
	f = 391
	g = e
	h = fg
	goto a
dB:
	bB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < e5 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = e5 + 1
dD:
	e6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < e6 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = e6 + 1
dE:
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e7 {
		goto aX
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e8
	if e8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aX:
	aO = bB
	e9 = 2
	ap = bC
	fa = c + 56
	goto dC
aO:
	jV = m.Env.PyList_Append(m, d, bc)
	a = m.M
	if jV != -1 {
		goto db
	}
	f = 393
	g = e
	h = 0
	goto a
dc:
	jZ = m.Env.PyObject_GetAttr(m, b, fj)
	a = m.M
	n = jZ
	goto dd
de:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j0 = m.G27
	j1 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[45])))
	if fl != j0 {
		goto dF
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bD&1 == 0 {
		goto dG
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fm {
		V = aq
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fm + 1
	V = aq
aY:
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto aZ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aZ:
	kb = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[31])))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if fu == 0 {
		goto dH
	}
	kd = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, b, ft, V)
	a = m.M
	fv = kd
dI:
	fw = 0
	if fw <= fv {
		goto dJ
	}
	av = V
	aw = fw
	ax = 394
	ay = 0
	goto p
m:
	if ar != 0 {
		V = ar
		goto aY
	}
	aS = 0
	aT = 394
	aU = n
	goto x
dK:
	fp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if fn != 0 {
		goto dL
	}
	fq = fp
dM:
	ka = m.Env.PyLong_FromLong(m, fq+1)
	a = m.M
	ar = ka
	goto m
dF:
	j7 = m.G25
	if fl != j7 {
		goto dN
	}
	k8 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	j8 = m.Env.PyFloat_FromDouble(m, base.F64_add(k8, float64(1)))
	a = m.M
	ar = j8
	goto m
dG:
	fn = bD & 2
	fo = int32(uint32(bD) >> 3)
	if fo == 1 {
		goto dK
	}
	if fo != 2 {
		goto dO
	}
	k4 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	k5 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	g0 = k4<<30 | k5
	if fn != 0 {
		goto dP
	}
	g1 = g0
dQ:
	j2 = m.Env.PyLong_FromLongLong(m, g1+1)
	a = m.M
	ar = j2
	goto m
dO:
	j3 = m.G27
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+48))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, n, aq)
	a = m.M
	ar = j6
	goto m
dP:
	g1 = 0 - g0
	goto dQ
dN:
	j9 = m.Env.PyNumber_InPlaceAdd(m, n, aq)
	a = m.M
	ar = j9
	goto m
dL:
	fq = 0 - fp
	goto dM
dH:
	ke = m.Env.PyObject_SetAttr(m, b, ft, V)
	a = m.M
	fv = ke
	goto dI
dJ:
	fx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fx {
		goto a0
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fy
	if fy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fz {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fz + 1
dR:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bE
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	bd = m.Env.PyObject_VectorcallMethod(m, kg, c+56, int32(-2147483647), bE)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fA {
		goto a1
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	if fB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a1:
	if bd == 0 {
		f = 395
		g = e
		h = bE
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fC {
		goto a2
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fD
	if fD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a2:
	fE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fE {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fE + 1
dS:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bF
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	o = m.Env.PyObject_VectorcallMethod(m, ki, c+56, int32(-2147483647), bF)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fF {
		goto a3
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	if fG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a3:
	if o == 0 {
		f = 396
		g = e
		h = bF
		goto a
	}
	kj = m.G26
	if o == kj {
		goto a4
	}
	kk = m.G14
	if o == kk {
		goto a4
	}
	kl = m.G5
	if o != kl {
		goto dT
	}
a4:
	km = m.G26
	fI = base.B2i32(o == km)
dU:
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[43])))
	C = Fn1190(m, ko)
	a = m.M
	if fI != 0 {
		goto dV
	}
	if C == 0 {
		goto dW
	}
	R = C
	S = e
	T = o
	goto k
J:
	f = bJ
	g = e
	h = o
	goto a
dT:
	fH = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= fH {
		fI = fH
		goto dU
	}
	bJ = 397
	goto J
a5:
	bJ = 401
	goto J
dW:
	bJ = 400
	goto J
dV:
	if C == 0 {
		goto a5
	}
	kp = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[44])))
	kq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fK == 0 {
		goto dX
	}
	kr = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, C, fJ)
	a = m.M
	L = kr
dY:
	if L != 0 {
		goto dZ
	}
	N = C
	O = 401
	P = o
	goto b
dX:
	ks = m.Env.PyObject_GetAttr(m, C, fJ)
	a = m.M
	L = ks
	goto dY
dZ:
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fL {
		goto a6
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fM
	if fM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	kt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ku = m.G32
	if kt == ku {
		goto d0
	}
	bI = 0
	fR = -2147483647
	aP = L
	fS = bq
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bI
	as = Fn1200(m, aP, fS, fR)
	a = m.M
	Fn1179(m, bI)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		goto a7
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fU
	if fU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a7:
	if as == 0 {
		goto a5
	}
	fV = 0
	be = Fn1251(m, as, o, fV)
	a = m.M
	if be != 0 {
		goto d2
	}
	av = as
	aw = o
	ax = 401
	ay = fV
	goto p
d0:
	bG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fN {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fN + 1
d3:
	fO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fO {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fO + 1
d4:
	fP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fP {
		goto a8
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fQ
	if fQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a8:
	bI = bH
	fR = 2
	aP = bG
	fS = c + 56
	goto d1
d2:
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	if !(fW <= 1073741823) {
		R = be
		S = e
		T = o
		goto k
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fX
	if fX != 0 {
		R = be
		S = e
		T = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	R = be
	S = e
	T = o
	goto k
bE:
	ky = Fn1291(m, d)
	a = m.M
	aQ = ky
	goto bF
bG:
	f5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f5 {
		goto l
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f6
	if f6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto l
W:
	kB = m.Env.PyList_Append(m, d, bg)
	a = m.M
	if kB != -1 {
		goto bA
	}
	f = 375
	g = e
	h = 0
	goto a
bB:
	kF = m.Env.PyObject_GetAttr(m, b, f9)
	a = m.M
	p = kF
	goto bC
bD:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kG = m.G27
	kH = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[45])))
	if gb != kG {
		goto d5
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bK&1 == 0 {
		goto d6
	}
	gc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gc {
		W = at
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gc + 1
	W = at
a9:
	gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gi {
		goto ba
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gj
	if gj != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ba:
	kR = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[31])))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(kS)+76))
	if gl == 0 {
		goto d7
	}
	kT = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, b, gk, W)
	a = m.M
	gm = kT
d8:
	gn = 0
	if gn <= gm {
		goto d9
	}
	X = W
	Y = 376
	Z = gn
	goto c
n:
	if au != 0 {
		W = au
		goto a9
	}
	gh = 0
	av = p
	aw = gh
	ax = 376
	ay = gh
	goto p
ea:
	gf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gd != 0 {
		goto eb
	}
	gg = gf
ec:
	kQ = m.Env.PyLong_FromLong(m, gg+1)
	a = m.M
	au = kQ
	goto n
d5:
	kN = m.G25
	if gb != kN {
		goto ed
	}
	k9 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	kO = m.Env.PyFloat_FromDouble(m, base.F64_add(k9, float64(1)))
	a = m.M
	au = kO
	goto n
d6:
	gd = bK & 2
	ge = int32(uint32(bK) >> 3)
	if ge == 1 {
		goto ea
	}
	if ge != 2 {
		goto ee
	}
	k6 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	k7 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	g2 = k6<<30 | k7
	if gd != 0 {
		goto ef
	}
	g3 = g2
eg:
	kI = m.Env.PyLong_FromLongLong(m, g3+1)
	a = m.M
	au = kI
	goto n
ee:
	kJ = m.G27
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+48))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, p, at)
	a = m.M
	au = kM
	goto n
ef:
	g3 = 0 - g2
	goto eg
ed:
	kP = m.Env.PyNumber_InPlaceAdd(m, p, at)
	a = m.M
	au = kP
	goto n
eb:
	gg = 0 - gf
	goto ec
d7:
	kU = m.Env.PyObject_SetAttr(m, b, gk, W)
	a = m.M
	gm = kU
	goto d8
d9:
	gp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gp {
		goto e
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gq
	if gq != 0 {
		goto e
	}
	bL = W
	goto B
by:
	if e == 0 {
		goto K
	}
	gx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gx {
		goto K
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gy
	if gy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if aD != 0 {
		e = l
		goto q
	}
	kX = m.G26
	if l == kX {
		goto bb
	}
	kY = m.G14
	if l == kY {
		goto bb
	}
	kZ = m.G5
	if l != kZ {
		goto eh
	}
bb:
	k0 = m.G26
	gA = base.B2i32(l == k0)
ei:
	if gA == 0 {
		e = l
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gB <= bh {
		goto bc
	}
	if bh <= gB>>1 {
		goto bc
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gC {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gC + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh + 1
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(k1+bh<<2))) = l
	e = l
	goto q
eh:
	gz = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= gz {
		gA = gz
		goto ei
	}
	f = 387
	g = l
	h = 0
	goto a
bc:
	k2 = m.Env.PyList_Append(m, d, l)
	a = m.M
	if k2 != -1 {
		e = l
		goto q
	}
	goto bq
bm:
	aR = aa
	bP = 0
	bQ = ab
	bR = ac
	bS = ad
	goto z
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ic, b, aj, id, bH, cB, bI, cC, bJ, ie, ig, cD, ih, bg, cE, cF int32
	var cG, ii, cH, ij, cI, Q, cJ, ik, cK, il, cL, R, cM, bh, cN, cO int32
	var cP, im, cQ, in, cR, S, cS, io, cT, ip, cU, T, cV, iq, cW, ir int32
	var cX, U, cY, is, cZ, it, c0, aU, c1, bi, c2, c3, c4, iu, c5, iv int32
	var c6, bK, c7, iw, c8, ix, c9, da, iy, c, ak, bL, iz, iA, iB, iC int32
	var bj, iD, iE, iF, db, j, iG, bM, iH, aV, dc, dd, iI, iJ, iK, de int32
	var bk, iL, iM, iN, ac, iO, iP, bN, bO, df, dg, dh, di, aJ, dj, aW int32
	var dk, dl, bl, dm, dn, do, dp, dq, dr, ds, dt, iQ, bP, iR, aX, du int32
	var dv, iS, iT, iU, dw, ad, iV, iW, bQ, bR, dx, dy, dz, dA, aY, aK int32
	var dB, dC, dD, E, dE, dF, dG, dH, bS, al, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, bm, dI, dJ, bT, i5, bn, dK, dL, dM, d, i6, dN, i7, dO int32
	var i8, i9, V, bo, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, dP, dQ, jp, dR, jq, dS, jr, js, ao, dT, dU, f, dV int32
	var dW, dX, dY, dZ, jt, d0, ju, d1, jv, jw, I, aZ, d2, jx, jy, jz int32
	var d3, d4, d5, jA, bU, bp, d6, e, jB, jC, jD, jE, d7, d8, d9, ea int32
	var bV, ae, a0, W, eb, jF, ec, ed, jG, ee, jH, ef, jI, jJ, J, bq int32
	var bW, jK, jL, jM, eg, eh, ei, jN, br, bX, ej, g, jO, jP, jQ, jR int32
	var ek, el, em, en, bY, af, a1, X, eo, jS, ep, eq, er, jT, bZ, jU int32
	var a2, es, et, jV, jW, jX, eu, Y, jY, ev, jZ, ew, j0, j1, aL, ex int32
	var j2, j3, b0, b1, ey, ez, eA, eB, aM, eC, a3, eD, eE, k, eF, eG int32
	var eH, eI, eJ, eK, ag, j4, eL, j5, eM, j6, j7, F, am, j8, j9, ka int32
	var kb, kc, eN, kd, ke, kf, bs, b2, eO, eP, b3, kg, bt, b4, eQ, eR int32
	var eS, eT, a4, eU, eV, eW, h, kh, ki, kj, kk, eX, eY, eZ, e0, e1 int32
	var ah, a5, K, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, e2, e3, kA, e4, kB, e5, kC, kD, L, a6, kE, kF, kG, e6 int32
	var e7, e8, kH, bu, b5, e9, i, kI, kJ, kK, kL, fa, fb, fc, fd, b6 int32
	var ai, a7, Z, a8, kM, fe, ff, kN, kO, kP, kQ, fg, fh, fi, fj, kR int32
	var fk, kS, fl, kT, kU, aa, a9, l, kV, fm, kW, fn, kX, kY, n, fo int32
	var kZ, k0, k1, k2, fp, fq, ba, fr, ap, fs, ft, G, fu, k3, b7, k4 int32
	var bb, fv, fw, k5, k6, k7, fx, ab, k8, fy, k9, fz, la, lb, aN, bv int32
	var lc, ld, b8, b9, fA, fB, fC, fD, aO, bc, fE, fF, fG, N, fH, fI int32
	var fJ, fK, fL, fM, aP, le, fN, lf, fO, lg, lh, O, bw, fP, li, ca int32
	var lj, bd, fQ, fR, lk, ll, lm, fS, P, ln, fT, lo, fU, lp, lq, aq int32
	var fV, lr, fW, ls, fX, lt, lu, aQ, lv, lw, cb, cc, fY, fZ, f0, f1 int32
	var aR, f2, be, f3, f4, ar, f5, f6, f7, f8, f9, ga, gb, gc, cd, lx int32
	var gd, ly, ge, lz, lA, as, gf, lB, lC, ce, cf, gg, gh, gi, gj, gk int32
	var at, gl, aS, lD, au, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, cg, ch, gV, gW, gX, bx, av, aw, ax int32
	var gY, gZ, g0, g1, g2, ci, cj, ck, cl, cm, cn, bf, g3, g4, g5, g6 int32
	var g7, g8, co, cp, g9, ha, hb, hc, hd, he, hf, hg, hh, ay, az, aA int32
	var aB, hi, aC, aD, aE, aF, aG, aH, by, bz, bA, bB, bC, bD, bE, hj int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, aT, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, H, B, C, D, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, an, h0, h1, cz, bF, h2, h3, h4, h5, h6, lE int32
	var lF, lG, lH, lI, cA, bG, h7, h8, h9, ia, ib int32
	var aI, lJ, lK, lL, lM, lN, lO, lP int64
	_, _, _, _, _, _ = iC, iF, iN, jo, kz, lI
	ic = m.G0
	b = ic - 256
	m.G0 = b
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aj = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = id
	lJ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lP
	if l3 == 0 {
		goto R
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH < 0 {
		goto f
	}
	if bH == 0 {
		goto R
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto S
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj + 73421
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj + 107829
	iD = m.G16
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, bj+107209, b+16)
	a = m.M
f:
	cA = 0
bh:
	bG = *(*int32)(unsafe.Add(a, uint32(b+128+cA)))
	if bG == 0 {
		goto n
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h7 {
		goto n
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = h8
	if h8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
n:
	h9 = cA + 4
	if h9 != 56 {
		cA = h9
		goto bh
	}
	ia = m.G1
	Fn6255(m, ia+73383, 1449, ia+2714)
	a = m.M
	ib = 0
bi:
	m.G0 = b + 256
	return ib
T:
	h6 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(h5)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h6 + 73421
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lF
	lG = m.G16
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_Format(m, lH, h6+97321, b+80)
	a = m.M
	goto f
U:
	cz = 0
bj:
	bF = *(*int32)(unsafe.Add(a, uint32(b+128+cz)))
	if bF == 0 {
		goto o
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h2 {
		goto o
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h3
	if h3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
o:
	h4 = cz + 4
	if h4 != 56 {
		cz = h4
		goto bj
	}
	ib = h1
	goto bi
b:
	h0 = m.G1
	Fn6255(m, h0+73383, an, h0+2714)
	a = m.M
	h1 = 0
	goto U
p:
	iO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iP = m.G32
	if iO == iP {
		goto bk
	}
	aJ = 0
	dj = b + 196
	aW = ac
	dk = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aJ
	dl = 0
	bl = Fn6235(m, aW, dj, dk, dl)
	a = m.M
	if aJ == dl {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
q:
	do = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < do {
		goto V
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dp
	if dp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
V:
	if bl != 0 {
		goto bm
	}
	an = 1470
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk + 73421
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk + 107829
	iL = m.G16
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, bk+107209, b+48)
	a = m.M
	goto f
bo:
	db = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iG = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[56])))
	bM = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[57])))
	iH = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, iG, bM, iH)
	a = m.M
	if aV == 0 {
		goto bp
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dc {
		ac = aV
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dc + 1
	ac = aV
	goto p
R:
	if l2 != 1 {
		goto bg
	}
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL + 73421
	iz = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iz
	iA = m.G16
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, bL+97321, b)
	a = m.M
	goto f
S:
	bJ = 0
	ie = m.G1
	ig = Fn6687(m, l3, l1+l2<<2, b+192, bJ, b+128, l2, bH, ie+73421, bJ)
	a = m.M
	if ig < bJ {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cD != 0 {
		cF = cD
		goto bq
	}
	ih = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[58])))
	cE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cE {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cE + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	cF = bg
bq:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cG != 0 {
		Q = cG
		goto bs
	}
	ii = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < cH {
		goto bt
	}
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(ij))) = cH + 1
bt:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cI
	Q = cI
bs:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cJ != 0 {
		R = cJ
		goto bu
	}
	ik = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < cK {
		goto bv
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = cK + 1
bv:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cL
	R = cL
bu:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cM != 0 {
		cO = cM
		goto bw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cN {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cN + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	cO = bh
bw:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cP != 0 {
		S = cP
		goto by
	}
	im = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < cQ {
		goto bz
	}
	in = m.G5
	*(*int32)(unsafe.Add(a, uint32(in))) = cQ + 1
bz:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cR
	S = cR
by:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cS != 0 {
		T = cS
		goto bA
	}
	io = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < cT {
		goto bB
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = cT + 1
bB:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	T = cU
bA:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cV != 0 {
		U = cV
		goto bC
	}
	iq = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < cW {
		goto bD
	}
	ir = m.G5
	*(*int32)(unsafe.Add(a, uint32(ir))) = cW + 1
bD:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	U = cX
bC:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cY != 0 {
		aU = cY
		goto bE
	}
	is = m.G26
	cZ = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < cZ {
		goto bF
	}
	it = m.G26
	*(*int32)(unsafe.Add(a, uint32(it))) = cZ + 1
bF:
	c0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	aU = c0
bE:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c1 != 0 {
		c3 = c1
		goto bG
	}
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c2 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c2 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bi
	c3 = bi
bG:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if c4 != 0 {
		bK = c4
		goto bI
	}
	iu = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < c5 {
		goto bJ
	}
	iv = m.G5
	*(*int32)(unsafe.Add(a, uint32(iv))) = c5 + 1
bJ:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	bK = c6
bI:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if c7 != 0 {
		da = c7
		goto bK
	}
	iw = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < c8 {
		goto bL
	}
	ix = m.G5
	*(*int32)(unsafe.Add(a, uint32(ix))) = c8 + 1
bL:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c9
	da = c9
bK:
	if l2 != 0 {
		goto bM
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if iy == 0 {
		goto bn
	}
bM:
	c = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c != 0 {
		goto bN
	}
	h5 = b + 192 | 4
	goto T
bf:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cC + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	goto S
bN:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ak != 0 {
		goto bo
	}
	h5 = b + 192 | 8
	goto T
bp:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto W
	}
	iI = m.G20
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, dd, iJ)
	a = m.M
	if iK != 0 {
		goto bP
	}
	an = 1470
	goto b
W:
	de = Fn6258(m, bM)
	a = m.M
	if de != 0 {
		ac = de
		goto p
	}
	an = 1470
	goto b
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bk:
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = df + 1
bQ:
	dg = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dg + 1
bR:
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	aJ = bO
	dj = b + 192
	aW = bN
	dk = 2
	goto bl
bm:
	dq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ds {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ds + 1
bS:
	dt = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[56])))
	bP = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[59])))
	iR = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, bP, iR)
	a = m.M
	if aX == 0 {
		goto bT
	}
	du = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < du {
		ad = aX
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = du + 1
	ad = aX
Z:
	iV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iW = m.G32
	if iV == iW {
		goto bU
	}
	aY = ad
	aK = 0
	dB = b + 196
	dC = -2147483647
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	dD = 0
	E = Fn6235(m, aY, dB, dC, dD)
	a = m.M
	if aK == dD {
		goto r
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		goto r
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	if dF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	dG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dG {
		goto aa
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dH
	if dH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aa:
	bS = 1474
	al = 0
	if E == al {
		hd = al
		he = bS
		goto ab
	}
	iX = m.G5
	if E != iX {
		goto bW
	}
	iY = m.G1
	iZ = m.G16
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	m.Env.PyErr_SetString(m, i0, iY+67885)
	a = m.M
	i1 = m.G5
	ay = al
	az = i1
	aA = bS
	aB = 0
c:
	hi = 0
	aC = hi
	aD = ay
	aE = az
	aF = aA
	aG = hi
	aH = aB
d:
	by = aC
	bz = aD
	bA = aE
	bB = 0
	bC = aF
	bD = aG
	bE = aH
s:
	hj = 0
	cq = by
	cr = bz
	cs = bA
	ct = bB
	cu = hj
	cv = hj
	cw = bC
	cx = bD
	cy = bE
ac:
	hk = 0
	hl = cq
	hm = cr
	hn = cs
	ho = ct
	hp = cu
	hq = cv
	hr = cw
	hs = cx
	ht = cy
bX:
	aT = 0
	o = aT
	p = hk
	q = hl
	r = hm
	s = hn
	t = ho
	u = hp
	v = aT
	w = aT
	x = hq
	y = aT
	z = aT
	A = hr
	H = j
	B = aT
	C = hs
	D = ht
a:
	hu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hu {
		goto ad
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hv
	if hv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	if r == 0 {
		goto t
	}
	hw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hw {
		goto t
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hx
	if hx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if D == 0 {
		goto u
	}
	hy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hy {
		goto u
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hz
	if hz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	hA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hA {
		goto v
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hB
	if hB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if q == 0 {
		goto w
	}
	hC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hC {
		goto w
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hD
	if hD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	hE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hE {
		goto x
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hF
	if hF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if t == 0 {
		goto y
	}
	hG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hG {
		goto y
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hH
	if hH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if x == 0 {
		goto z
	}
	hI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hI {
		goto z
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hJ
	if hJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if u == 0 {
		goto A
	}
	hK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hK {
		goto A
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hL
	if hL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if o == 0 {
		goto B
	}
	hM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hM {
		goto B
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hN
	if hN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if y == 0 {
		goto C
	}
	hO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hO {
		goto C
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hP
	if hP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if w == 0 {
		goto D
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hQ {
		goto D
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hR
	if hR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if v == 0 {
		goto E
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto E
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if z == 0 {
		goto F
	}
	hU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hU {
		goto F
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hV
	if hV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if B == 0 {
		goto G
	}
	hW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hW {
		goto G
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hX
	if hX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if p == 0 {
		an = A
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hY {
		an = A
		goto b
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hZ
	if hZ != 0 {
		an = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	an = A
	goto b
ae:
	ay = hf
	az = 0
	aA = hg
	aB = hh
	goto c
ab:
	hf = hd
	hg = he
	hh = 0
	goto ae
af:
	hd = 0
	he = 1474
	goto ab
bT:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto bY
	}
	iS = m.G20
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, dv, iT)
	a = m.M
	if iU == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dw = Fn6258(m, bP)
	a = m.M
	if dw == 0 {
		goto af
	}
	ad = dw
	goto Z
bU:
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dx {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dx + 1
bZ:
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dy {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dy + 1
b0:
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		goto ag
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	aY = bQ
	aK = bR
	dB = b + 192
	dC = 2
	goto bV
bW:
	i2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i3 = m.G9
	if i2 != i3 {
		goto b1
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if i4 != 1 {
		goto b2
	}
	d = E
g:
	i6 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[60])))
	i7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dO == 0 {
		goto b3
	}
	i8 = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, ak, dN)
	a = m.M
	V = i8
b4:
	bo = 1475
	if V == 0 {
		hc = bo
		goto ah
	}
	ja = m.G5
	if V != ja {
		goto b5
	}
	jb = m.G1
	jc = m.G16
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+67885)
	a = m.M
	je = m.G5
	ay = al
	az = je
	aA = bo
	aB = d
	goto c
ai:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = dM
	goto g
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = E
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	i5 = m.G9
	bn = Fn6235(m, i5, b+196, -2147483647, bT)
	a = m.M
	if bn != 0 {
		goto b6
	}
	ay = 0
	az = E
	aA = 1473
	aB = bT
	goto c
b2:
	bm = m.Env.PyDict_Copy(m, E)
	a = m.M
	if bm == 0 {
		ay = al
		az = E
		aA = bS
		aB = 0
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		d = bm
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ == 0 {
		dM = bm
		goto ai
	}
	d = bm
	goto g
b6:
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		d = bn
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		d = bn
		goto g
	}
	dM = bn
	goto ai
b3:
	i9 = m.Env.PyObject_GetAttr(m, ak, dN)
	a = m.M
	V = i9
	goto b4
ah:
	hf = al
	hg = hc
	hh = d
	goto ae
b5:
	jf = m.Env.PyDict_Update(m, d, V)
	a = m.M
	if -1 < jf {
		goto b7
	}
	jg = m.G4
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_ExceptionMatches(m, jh)
	a = m.M
	if ji == 0 {
		dV = al
		dW = V
		dX = bo
		goto aj
	}
	jj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jk
	jl = m.G1
	jm = m.G16
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, jl+59481, b+96)
	a = m.M
	ay = al
	az = V
	aA = bo
	aB = d
	goto c
b8:
	dY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dY {
		goto ak
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dZ
	if dZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ak:
	jt = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[61])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if d1 == 0 {
		goto b9
	}
	jv = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, c, d0)
	a = m.M
	I = jv
ca:
	aZ = 1478
	d2 = 0
	if I != 0 {
		goto cb
	}
	g9 = d2
	ha = 0
	hb = aZ
cc:
	aC = 0
	aD = g9
	aE = ha
	aF = hb
	aG = f
	aH = d
	goto d
aj:
	ay = dV
	az = dW
	aA = dX
	aB = d
	goto c
b7:
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto al
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	jp = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[62])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if dS == 0 {
		goto cd
	}
	jr = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	ao = jr
ce:
	dT = 1477
	if ao == 0 {
		hc = dT
		goto ah
	}
	dU = 0
	f = Fn6818(m, ao, cF, dU)
	a = m.M
	if f != 0 {
		goto b8
	}
	dV = dU
	dW = ao
	dX = dT
	goto aj
cd:
	js = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	ao = js
	goto ce
b9:
	jw = m.Env.PyObject_GetAttr(m, c, d0)
	a = m.M
	I = jw
	goto ca
cb:
	jx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jy = m.G11
	if jx != jy {
		goto am
	}
	jz = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, I)
	a = m.M
	if jz == 0 {
		goto am
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d3 <= 1073741823 {
		goto cf
	}
	e = I
H:
	jB = m.G26
	if Q == jB {
		goto an
	}
	jC = m.G14
	if Q == jC {
		goto an
	}
	jD = m.G5
	if Q != jD {
		goto cg
	}
an:
	jE = m.G26
	d9 = base.B2i32(Q == jE)
ch:
	if d9 == 0 {
		goto ci
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ea {
		W = Q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ea + 1
	W = Q
h:
	eb = 0
	jF = m.Env.PyList_Extend(m, e, W)
	a = m.M
	if eb <= jF {
		goto cj
	}
	aC = W
	aD = eb
	aE = e
	aF = aZ
	aG = f
	aH = d
	goto d
ao:
	if 1073741823 < bU {
		e = bp
		goto H
	}
	d6 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d6
	if d6 != 0 {
		e = bp
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = bp
	goto H
am:
	d5 = m.Env.PySequence_List(m, I)
	a = m.M
	if d5 != 0 {
		goto ck
	}
	aC = I
	aD = d2
	aE = 0
	aF = aZ
	aG = f
	aH = d
	goto d
cf:
	d4 = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	bU = d4
	bp = I
	goto ao
ck:
	jA = *(*int32)(unsafe.Add(a, uint32(I)))
	bU = jA
	bp = d5
	goto ao
I:
	g9 = co
	ha = e
	hb = cp
	goto cc
cg:
	d7 = 0
	d8 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if d8 < d7 {
		co = d7
		cp = aZ
		goto I
	}
	d9 = d8
	goto ch
ci:
	bV = 0
	ae = m.Env.PyList_New(m, bV)
	a = m.M
	if ae == bV {
		co = bV
		cp = aZ
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		W = ae
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
	if a0 == 1073741823 {
		W = ae
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0
	if a0 != 0 {
		W = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	W = ae
	goto h
cj:
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto ap
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	jG = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[63])))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if ef == 0 {
		goto cl
	}
	jI = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	J = jI
cm:
	bq = 1479
	bW = 0
	if J == bW {
		co = bW
		cp = bq
		goto I
	}
	jK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jL = m.G11
	if jK != jL {
		goto aq
	}
	jM = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, J)
	a = m.M
	if jM == 0 {
		goto aq
	}
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if eg <= 1073741823 {
		goto cn
	}
	g = J
J:
	jO = m.G26
	if R == jO {
		goto ar
	}
	jP = m.G14
	if R == jP {
		goto ar
	}
	jQ = m.G5
	if R != jQ {
		goto co
	}
ar:
	jR = m.G26
	em = base.B2i32(R == jR)
cp:
	if em == 0 {
		goto cq
	}
	en = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < en {
		X = R
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = en + 1
	X = R
i:
	eo = 0
	jS = m.Env.PyList_Extend(m, g, X)
	a = m.M
	if eo <= jS {
		goto cr
	}
	by = g
	bz = eo
	bA = e
	bB = X
	bC = bq
	bD = f
	bE = d
	goto s
cl:
	jJ = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	J = jJ
	goto cm
as:
	if 1073741823 < bX {
		g = br
		goto J
	}
	ej = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ej
	if ej != 0 {
		g = br
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = br
	goto J
aq:
	ei = m.Env.PySequence_List(m, J)
	a = m.M
	if ei != 0 {
		goto cs
	}
	by = 0
	bz = bW
	bA = e
	bB = J
	bC = bq
	bD = f
	bE = d
	goto s
cn:
	eh = eg + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = eh
	br = J
	bX = eh
	goto as
cs:
	jN = *(*int32)(unsafe.Add(a, uint32(J)))
	br = ei
	bX = jN
	goto as
at:
	aC = g
	aD = g8
	aE = e
	aF = bq
	aG = f
	aH = d
	goto d
co:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if el < ek {
		g8 = ek
		goto at
	}
	em = el
	goto cp
cq:
	bY = 0
	af = m.Env.PyList_New(m, bY)
	a = m.M
	if af == bY {
		g8 = bY
		goto at
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a1 {
		X = af
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a1 + 1
	if a1 == 1073741823 {
		X = af
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a1
	if a1 != 0 {
		X = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	X = af
	goto i
cr:
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
au:
	er = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[56])))
	bZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[64])))
	jU = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jT, bZ, jU)
	a = m.M
	if a2 == 0 {
		goto ct
	}
	es = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < es {
		Y = a2
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = es + 1
	Y = a2
av:
	jY = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[65])))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if ew == 0 {
		goto cu
	}
	j0 = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	aL = j0
cv:
	if aL != 0 {
		goto cw
	}
	ex = 0
	g4 = ex
	g5 = ex
	g6 = Y
	g7 = 1481
cx:
	cq = g
	cr = g4
	cs = e
	ct = g5
	cu = g6
	cv = 0
	cw = g7
	cx = f
	cy = d
	goto ac
aw:
	aC = g
	aD = 0
	aE = e
	aF = 1480
	aG = f
	aH = d
	goto d
ct:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto cy
	}
	jV = m.G20
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.Env.PyErr_GivenExceptionMatches(m, et, jW)
	a = m.M
	if jX == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eu = Fn6258(m, bZ)
	a = m.M
	if eu == 0 {
		goto aw
	}
	Y = eu
	goto av
cu:
	j1 = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	aL = j1
	goto cv
cw:
	j2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	j3 = m.G32
	if j2 == j3 {
		goto cz
	}
	aM = 0
	eC = b + 196
	a3 = Y
	eD = -2147483646
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aM
	eE = 0
	k = Fn6235(m, a3, eC, eD, eE)
	a = m.M
	if aM == eE {
		goto K
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto K
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	eH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eH {
		goto ax
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eI
	if eI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ax:
	eJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eJ {
		goto ay
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eK
	if eK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ay:
	ag = 0
	if k != 0 {
		goto cB
	}
	aC = g
	aD = ag
	aE = e
	aF = 1480
	aG = f
	aH = d
	goto d
cz:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ey {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ey + 1
cC:
	ez = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ez {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ez + 1
cD:
	eA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eA {
		goto az
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eB
	if eB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	aM = b1
	eC = b + 192
	a3 = b0
	eD = 3
	goto cA
cB:
	j4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[66])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if eM == 0 {
		goto cE
	}
	j6 = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, c, eL)
	a = m.M
	F = j6
cF:
	am = 1483
	if F != 0 {
		goto cG
	}
	by = g
	bz = ag
	bA = e
	bB = k
	bC = am
	bD = f
	bE = d
	goto s
cE:
	j7 = m.Env.PyObject_GetAttr(m, c, eL)
	a = m.M
	F = j7
	goto cF
cG:
	j8 = m.G5
	if F != j8 {
		goto cH
	}
	j9 = m.G1
	ka = m.G16
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	m.Env.PyErr_SetString(m, kb, j9+67885)
	a = m.M
	kc = m.G5
	eN = 0
	gY = kc
	gZ = ag
	g0 = eN
	g1 = eN
	g2 = am
cI:
	ci = gY
	cj = 0
	ck = gZ
	cl = g0
	cm = g1
	cn = g2
aA:
	bf = 0
	o = ci
	p = cj
	q = g
	r = ck
	s = e
	t = k
	u = cl
	v = bf
	w = bf
	x = cm
	y = bf
	z = bf
	A = cn
	H = j
	B = bf
	C = f
	D = d
	goto a
aB:
	g4 = ag
	g5 = k
	g6 = h
	g7 = g3
	goto cx
cH:
	kd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ke = m.G9
	if kd != ke {
		goto cJ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(F)))
	if kf != 1 {
		goto cK
	}
	h = F
j:
	kh = m.G26
	if S == kh {
		goto aC
	}
	ki = m.G14
	if S == ki {
		goto aC
	}
	kj = m.G5
	if S != kj {
		goto cL
	}
aC:
	kk = m.G26
	e0 = base.B2i32(S == kk)
cM:
	if e0 == 0 {
		goto cN
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e1 {
		K = S
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e1 + 1
	K = S
k:
	kl = m.G5
	if K != kl {
		goto cO
	}
	km = m.G1
	kn = m.G16
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	m.Env.PyErr_SetString(m, ko, km+67885)
	a = m.M
	kp = m.G5
	av = kp
	aw = ag
	ax = am
e:
	gY = av
	gZ = aw
	g0 = h
	g1 = 0
	g2 = ax
	goto cI
aD:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	h = eW
	goto j
cP:
	eU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eU {
		h = bt
		goto j
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eV
	if eV != 0 {
		h = bt
		goto j
	}
	eW = bt
	goto aD
aE:
	a4 = 0
	o = F
	p = eQ
	q = g
	r = eR
	s = e
	t = k
	u = eS
	v = a4
	w = a4
	x = eT
	y = a4
	z = a4
	A = am
	H = j
	B = a4
	C = f
	D = d
	goto a
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = F
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b3
	kg = m.G9
	bt = Fn6235(m, kg, b+196, -2147483647, b3)
	a = m.M
	if bt != 0 {
		goto cP
	}
	b4 = 0
	eQ = b3
	eR = b4
	eS = b4
	eT = b4
	goto aE
cK:
	bs = m.Env.PyDict_Copy(m, F)
	a = m.M
	if bs == 0 {
		b2 = 0
		eQ = b2
		eR = ag
		eS = b2
		eT = b2
		goto aE
	}
	eO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eO {
		h = bs
		goto j
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eP
	if eP == 0 {
		eW = bs
		goto aD
	}
	h = bs
	goto j
cL:
	eX = 0
	eY = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if eX <= eY {
		e0 = eY
		goto cM
	}
	eZ = 0
	hk = eX
	hl = g
	hm = eZ
	hn = e
	ho = k
	hp = h
	hq = eZ
	hr = am
	hs = f
	ht = d
	goto bX
cN:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		g3 = am
		goto aB
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a5 {
		K = ah
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
	if a5 == 1073741823 {
		K = ah
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5
	if a5 != 0 {
		K = ah
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	K = ah
	goto k
cO:
	kq = m.Env.PyDict_Update(m, h, K)
	a = m.M
	if -1 < kq {
		goto cQ
	}
	kr = m.G4
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_ExceptionMatches(m, ks)
	a = m.M
	if kt == 0 {
		av = K
		aw = ag
		ax = am
		goto e
	}
	ku = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kv
	kw = m.G1
	kx = m.G16
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, kw+59481, b+112)
	a = m.M
	av = K
	aw = ag
	ax = am
	goto e
cQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e2 {
		goto aF
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e3
	if e3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	kA = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[67])))
	kB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if e5 == 0 {
		goto cR
	}
	kC = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, c, e4)
	a = m.M
	L = kC
cS:
	a6 = 1484
	if L == 0 {
		g3 = a6
		goto aB
	}
	kE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kF = m.G11
	if kE != kF {
		goto aG
	}
	kG = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, L)
	a = m.M
	if kG == 0 {
		goto aG
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if e6 <= 1073741823 {
		goto cT
	}
	i = L
L:
	kI = m.G26
	if T == kI {
		goto aH
	}
	kJ = m.G14
	if T == kJ {
		goto aH
	}
	kK = m.G5
	if T != kK {
		goto cU
	}
aH:
	kL = m.G26
	fc = base.B2i32(T == kL)
cV:
	if fc == 0 {
		goto cW
	}
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fd {
		Z = T
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fd + 1
	Z = T
l:
	a8 = 0
	kM = m.Env.PyList_Extend(m, i, Z)
	a = m.M
	if a8 <= kM {
		goto cX
	}
	ci = i
	cj = a8
	ck = 0
	cl = h
	cm = Z
	cn = a6
	goto aA
cR:
	kD = m.Env.PyObject_GetAttr(m, c, e4)
	a = m.M
	L = kD
	goto cS
aI:
	if 1073741823 < b5 {
		i = bu
		goto L
	}
	e9 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e9
	if e9 != 0 {
		i = bu
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = bu
	goto L
aG:
	e8 = m.Env.PySequence_List(m, L)
	a = m.M
	if e8 != 0 {
		goto cY
	}
	cq = g
	cr = ag
	cs = e
	ct = k
	cu = h
	cv = L
	cw = a6
	cx = f
	cy = d
	goto ac
cT:
	e7 = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = e7
	bu = L
	b5 = e7
	goto aI
cY:
	kH = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = e8
	b5 = kH
	goto aI
cU:
	fa = 0
	fb = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if fb < fa {
		av = i
		aw = fa
		ax = a6
		goto e
	}
	fc = fb
	goto cV
cW:
	b6 = 0
	ai = m.Env.PyList_New(m, b6)
	a = m.M
	if ai == b6 {
		av = i
		aw = b6
		ax = a6
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		Z = ai
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
	if a7 == 1073741823 {
		Z = ai
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7
	if a7 != 0 {
		Z = ai
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	Z = ai
	goto l
cX:
	fe = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fe {
		goto aJ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ff
	if ff != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	kN = m.G26
	if U == kN {
		goto aK
	}
	kO = m.G14
	if U == kO {
		goto aK
	}
	kP = m.G5
	if U != kP {
		goto cZ
	}
aK:
	kQ = m.G26
	fi = base.B2i32(U == kQ)
c0:
	if fi == 0 {
		goto c1
	}
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fj {
		l = U
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fj + 1
	l = U
m:
	kV = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[68])))
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fn == 0 {
		goto c2
	}
	kX = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	n = kX
c3:
	fo = 1486
	if n != 0 {
		goto c4
	}
	ci = i
	cj = a8
	ck = 0
	cl = h
	cm = l
	cn = fo
	goto aA
cZ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if fg <= fh {
		fi = fh
		goto c0
	}
	av = i
	aw = fg
	ax = 1485
	goto e
c1:
	kR = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[69])))
	kS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if fl == 0 {
		goto c5
	}
	kT = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, c, fk)
	a = m.M
	aa = kT
c6:
	if aa != 0 {
		goto c7
	}
	av = i
	aw = 0
	ax = 1485
	goto e
c5:
	kU = m.Env.PyObject_GetAttr(m, c, fk)
	a = m.M
	aa = kU
	goto c6
c7:
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a9 {
		l = aa
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9 + 1
	if a9 == 1073741823 {
		l = aa
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	if a9 != 0 {
		l = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	l = aa
	goto m
c2:
	kY = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	n = kY
	goto c3
c4:
	kZ = m.G26
	if n == kZ {
		goto aL
	}
	k0 = m.G14
	if n == k0 {
		goto aL
	}
	k1 = m.G5
	if n != k1 {
		goto c8
	}
aL:
	k2 = m.G26
	fr = base.B2i32(n == k2)
c9:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if fr == 0 {
		goto da
	}
	if 1073741823 < ap {
		goto aM
	}
	fs = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	ft = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ft {
		G = aU
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ft + 1
	G = aU
aN:
	fu = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[56])))
	b7 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[64])))
	k4 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, k3, b7, k4)
	a = m.M
	if bb == 0 {
		goto db
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fv {
		ab = bb
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fv + 1
	ab = bb
aO:
	k8 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[70])))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fz == 0 {
		goto dc
	}
	la = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	aN = la
dd:
	if aN != 0 {
		goto de
	}
	bv = 0
	o = i
	p = a8
	q = g
	r = bv
	s = e
	t = k
	u = h
	v = ab
	w = bv
	x = l
	y = G
	z = bv
	A = 1488
	H = j
	B = bv
	C = f
	D = d
	goto a
c8:
	fp = 0
	fq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if fp <= fq {
		fr = fq
		goto c9
	}
	ba = 0
	o = i
	p = ba
	q = g
	r = fp
	s = e
	t = k
	u = h
	v = ba
	w = n
	x = l
	y = ba
	z = ba
	A = fo
	H = j
	B = ba
	C = f
	D = d
	goto a
da:
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	if ap == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	G = n
	goto aN
aP:
	bx = 0
	o = i
	p = gV
	q = g
	r = gW
	s = e
	t = k
	u = h
	v = bx
	w = bx
	x = l
	y = G
	z = bx
	A = gX
	H = j
	B = bx
	C = f
	D = d
	goto a
aQ:
	gV = a8
	gW = 0
	gX = 1487
	goto aP
db:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto df
	}
	k5 = m.G20
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_GivenExceptionMatches(m, fw, k6)
	a = m.M
	if k7 == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	fx = Fn6258(m, b7)
	a = m.M
	if fx == 0 {
		goto aQ
	}
	ab = fx
	goto aO
dc:
	lb = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	aN = lb
	goto dd
de:
	lc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ld = m.G32
	if lc == ld {
		goto dg
	}
	aO = 0
	bc = ab
	fE = -2147483646
	fF = b + 196
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aO
	fG = 0
	N = Fn6235(m, bc, fF, fE, fG)
	a = m.M
	if aO == fG {
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fH {
		goto N
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fI
	if fI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	fJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fJ {
		goto aR
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fK
	if fK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aR:
	fL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aS:
	aP = 0
	if N != 0 {
		goto di
	}
	gV = 0
	gW = aP
	gX = 1487
	goto aP
dg:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fA {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fA + 1
dj:
	fB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fB {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fB + 1
dk:
	fC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fC {
		goto aT
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fD
	if fD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aT:
	aO = b9
	bc = b8
	fE = 3
	fF = b + 192
	goto dh
di:
	le = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[71])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if fO == 0 {
		goto dl
	}
	lg = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, c, fN)
	a = m.M
	O = lg
dm:
	if O != 0 {
		goto dn
	}
	bw = 0
	o = i
	p = bw
	q = g
	r = aP
	s = e
	t = k
	u = h
	v = bw
	w = N
	x = l
	y = G
	z = bw
	A = 1490
	H = j
	B = bw
	C = f
	D = d
	goto a
dl:
	lh = m.Env.PyObject_GetAttr(m, c, fN)
	a = m.M
	O = lh
	goto dm
dn:
	fP = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[56])))
	ca = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[72])))
	lj = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, li, ca, lj)
	a = m.M
	if bd == 0 {
		goto do
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fQ {
		P = bd
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fQ + 1
	P = bd
aU:
	ln = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[73])))
	lo = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if fU == 0 {
		goto dp
	}
	lp = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ak, fT)
	a = m.M
	aq = lp
dq:
	if aq != 0 {
		goto dr
	}
	fV = 0
	o = i
	p = fV
	q = g
	r = aP
	s = e
	t = k
	u = h
	v = O
	w = N
	x = l
	y = G
	z = fV
	A = 1492
	H = j
	B = P
	C = f
	D = d
	goto a
O:
	ch = 0
	o = i
	p = ch
	q = g
	r = cg
	s = e
	t = k
	u = h
	v = O
	w = N
	x = l
	y = G
	z = ch
	A = 1491
	H = j
	B = ch
	C = f
	D = d
	goto a
do:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto ds
	}
	lk = m.G20
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, fR, ll)
	a = m.M
	if lm == 0 {
		cg = aP
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	fS = Fn6258(m, ca)
	a = m.M
	if fS == 0 {
		cg = aP
		goto O
	}
	P = fS
	goto aU
dp:
	lq = m.Env.PyObject_GetAttr(m, ak, fT)
	a = m.M
	aq = lq
	goto dq
dr:
	lr = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[73])))
	ls = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if fX == 0 {
		goto dt
	}
	lt = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, c, fW)
	a = m.M
	aQ = lt
du:
	if aQ != 0 {
		goto dv
	}
	o = i
	p = aq
	q = g
	r = aP
	s = e
	t = k
	u = h
	v = O
	w = N
	x = l
	y = G
	z = 0
	A = 1494
	H = j
	B = P
	C = f
	D = d
	goto a
dt:
	lu = m.Env.PyObject_GetAttr(m, c, fW)
	a = m.M
	aQ = lu
	goto du
dv:
	lv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lw = m.G32
	if lv == lw {
		goto dw
	}
	aR = 0
	f2 = b + 192 | 4
	be = P
	f3 = -2147483645
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aR
	f4 = 0
	ar = Fn6235(m, be, f2, f3, f4)
	a = m.M
	if aR == f4 {
		goto P
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f5 {
		goto P
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f6
	if f6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	f7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f7 {
		goto aV
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f8
	if f8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aV:
	f9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f9 {
		goto aW
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ga
	if ga != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aW:
	gb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gb {
		goto aX
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gc
	if gc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aX:
	cd = 0
	if ar == cd {
		cg = cd
		goto O
	}
	lx = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[74])))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if ge == 0 {
		goto dy
	}
	lz = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, c, gd)
	a = m.M
	as = lz
dz:
	if as != 0 {
		goto dA
	}
	gf = 0
	o = i
	p = gf
	q = g
	r = cd
	s = e
	t = k
	u = h
	v = O
	w = N
	x = l
	y = G
	z = ar
	A = 1496
	H = j
	B = gf
	C = f
	D = d
	goto a
dw:
	cb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fY {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fY + 1
dB:
	fZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fZ {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fZ + 1
dC:
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f0 {
		goto aY
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f1
	if f1 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aY:
	aR = cc
	f2 = b + 192
	be = cb
	f3 = 4
	goto dx
dy:
	lA = m.Env.PyObject_GetAttr(m, c, gd)
	a = m.M
	as = lA
	goto dz
dA:
	lB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lC = m.G32
	if lB == lC {
		goto dD
	}
	gk = b + 192 | 4
	at = 0
	gl = -2147483648
	aS = j
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = at
	lD = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[75])))
	if au == 0 {
		goto dF
	}
	gm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gm {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = gm + 1
dG:
	gn = m.Env.PyObject_Vectorcall(m, aS, gk, gl, au)
	a = m.M
	if at == 0 {
		goto Q
	}
	gp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gp {
		goto Q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gq
	if gq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Q:
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto aZ
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	if gs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	gt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gt {
		goto a0
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gu
	if gu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a0:
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gv {
		goto a1
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gw
	if gw != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	gx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gx {
		goto a2
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gy
	if gy != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gz {
		goto a3
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gA
	if gA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a3:
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gB {
		goto a4
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gC
	if gC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	gD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gD {
		goto a5
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gE
	if gE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	gF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gF {
		goto a6
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gG
	if gG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a6:
	gH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a7:
	gJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gJ {
		goto a8
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gK
	if gK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a8:
	gL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gL {
		goto a9
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gM
	if gM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a9:
	gN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gN {
		goto ba
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gO
	if gO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ba:
	gP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gP {
		goto bb
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gQ
	if gQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bb:
	gR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gR {
		goto bc
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gS
	if gS != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bc:
	gT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gT {
		goto bd
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU
	if gU != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bd:
	if gn != 0 {
		h1 = gn
		goto U
	}
	an = 1471
	goto b
dD:
	ce = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gg {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gg + 1
dH:
	gh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gh {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gh + 1
dI:
	gi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gi {
		goto be
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gj
	if gj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
be:
	gk = b + 192
	at = cf
	gl = 1
	aS = ce
	goto dE
dF:
	o = i
	p = 0
	q = g
	r = at
	s = e
	t = k
	u = h
	v = O
	w = N
	x = l
	y = G
	z = ar
	A = 1471
	H = aS
	B = as
	C = f
	D = d
	goto a
}
func Fn6895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cb, hb, b, d, hc, hd, cc, he, hf, hg, bp, cd, hh, hi, ce, hj int32
	var hk, hl, e, hm, au, hn, ho, bq, hp, hq, hr, hs, cf, ht, cg, ch int32
	var ci, cj, ck, cl, cm, s, hu, hv, hw, hx, hy, br, cn, co, cp, cq int32
	var hz, av, hA, hB, bs, hC, hD, hE, cr, t, hF, hG, hH, hI, hJ, bt int32
	var cs, ct, cu, hK, aw, cv, cw, ak, cx, hL, hM, hN, ax, cy, cz, cA int32
	var cB, cC, cD, cE, hO, a0, cF, cG, ay, bu, cH, hP, hQ, a1, hR, hS int32
	var A, hT, hU, bv, bw, cI, cJ, cK, cL, cM, cN, a2, al, cO, hV, Q int32
	var cP, az, cQ, cR, cS, cT, cU, cV, cW, bx, cX, cY, cZ, hW, by, hX int32
	var aA, c0, c1, hY, hZ, h0, c2, u, h1, h2, bz, bA, c3, c4, c5, c6 int32
	var c7, c8, am, R, c9, h3, S, da, aB, db, dc, dd, de, df, dg, dh int32
	var di, dj, bB, bC, dk, dl, dm, bD, bE, dn, do, dp, an, dq, h4, h5 int32
	var h6, aC, dr, ds, dt, du, dv, dw, h7, a3, dx, dy, f, dz, dA, h8 int32
	var h9, dB, dC, a4, dD, ia, bF, a5, dE, ib, dF, a6, dG, dH, aD, ic int32
	var id, ie, ig, dI, dJ, dK, ih, ii, ij, a7, dL, a8, dM, a9, dN, g int32
	var ik, dO, il, ba, T, im, ao, in, aE, io, ip, dP, dQ, U, k, V int32
	var iq, ir, is, it, dR, iu, dS, bG, iv, dT, iw, ix, h, iy, aF, iz int32
	var iA, bH, iB, iC, iD, dU, v, iE, iF, iG, iH, iI, bI, dV, dW, dX int32
	var iJ, aG, dY, dZ, iK, d0, bJ, iL, d1, iM, iN, W, d2, iO, iP, d3 int32
	var d4, d5, bb, d6, d7, iQ, iR, d8, aH, d9, ea, eb, ec, iS, l, iT int32
	var iU, iV, iW, ed, ee, ef, eg, eh, X, ei, iX, bK, iY, iZ, Y, ej int32
	var i0, i1, aI, ek, el, em, en, eo, ep, eq, er, bc, es, et, i2, eu int32
	var bL, i3, ev, i4, i5, i, i6, aJ, i7, i8, bM, i9, ja, jb, ew, w int32
	var jc, jd, je, jf, jg, bN, ex, ey, ez, jh, aK, eA, eB, ji, eC, bO int32
	var jj, eD, jk, jl, j, jm, aL, jn, jo, bP, jp, jq, jr, eE, x, js int32
	var jt, ju, jv, jw, bQ, eF, eG, eH, jx, aM, eI, eJ, bd, eK, eL, jy int32
	var jz, eM, aN, eN, eO, eP, eQ, jA, n, jB, jC, jD, jE, eR, eS, eT int32
	var eU, eV, eW, jF, bR, jG, aO, eX, eY, jH, jI, jJ, eZ, y, jK, jL int32
	var bS, bT, e0, e1, e2, e3, aP, ap, e4, e5, jM, e6, p, e7, e8, e9 int32
	var fa, jN, jO, jP, jQ, fb, fc, fd, fe, ff, Z, fg, jR, bU, jS, jT int32
	var aa, fh, jU, jV, aQ, fi, fj, fk, fl, fm, fn, fo, fp, be, fq, fr int32
	var fs, jW, bV, jX, aR, ft, fu, jY, jZ, j0, fv, z, j1, j2, bW, bX int32
	var fw, fx, fy, fz, fA, aq, fB, ab, fC, j3, ac, fD, aS, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, bY, bZ, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var b0, b1, fV, fW, b2, fX, j4, j5, fY, j6, j7, j8, o, fZ, f0, f1 int32
	var j9, ka, q, f2, b3, f3, f4, f5, kb, kc, kd, ke, f6, f7, f8, f9 int32
	var ga, kf, kg, B, kh, ki, b4, b5, gb, gc, gd, ge, bf, gf, gg, ar int32
	var kj, kk, ad, gh, r, gi, gj, gk, gl, gm, gn, gp, gq, kl, bg, km int32
	var gr, kn, gs, ko, kp, ae, kq, kr, as, gt, gu, ks, af, gv, kt, ku int32
	var gw, gx, gy, gz, gA, gB, gC, gD, b6, gE, gF, kv, kw, C, kx, ky int32
	var b7, b8, gG, gH, gI, gJ, at, gK, gL, bh, kz, kA, ag, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, bi, gV, kB, kC, kD, kE, kF, gW, b9, ca int32
	var bj, gX, gY, gZ, g0, kG, kH, kI, kJ, kK, D, E, F, G, aT, aU int32
	var aV, aW, aX, g1, g2, H, I, J, K, L, N, O, P, g3, g4, ah int32
	var ai, aj, bk, bl, bm, g5, g6, aY, aZ, bn, bo, g7, g8, c, kL, g9 int32
	var kM, ha int32
	_, _, _ = ig, ij, kK
	cb = 0
	hb = m.G0
	b = hb - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cb
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hc {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	case 4:
		goto bg
	case 5:
		goto bh
	case 6:
		goto bi
	default:
		ha = cb
	}
bj:
	m.G0 = b + 80
	return ha
c:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ha = kM
	goto bj
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto c
a:
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if kL == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	g9 = m.G1
	Fn6255(m, g9+65951, c, g9+2714)
	a = m.M
	goto b
M:
	g7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g7 {
		c = bn
		goto a
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g8
	if g8 != 0 {
		c = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	c = bn
	goto a
i:
	if aZ == 0 {
		c = aY
		goto a
	}
	bn = aY
	bo = aZ
	goto M
N:
	g5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g5 {
		aY = bk
		aZ = bl
		goto i
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g6
	if g6 != 0 {
		aY = bk
		aZ = bl
		goto i
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aY = bk
	aZ = bl
	goto i
f:
	if aj == 0 {
		aY = ah
		aZ = ai
		goto i
	}
	bk = ah
	bl = ai
	bm = aj
	goto N
g:
	g3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g3 {
		ah = L
		ai = O
		aj = P
		goto f
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g4
	if g4 != 0 {
		ah = L
		ai = O
		aj = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ah = L
	ai = O
	aj = P
	goto f
d:
	if I == 0 {
		ah = H
		ai = J
		aj = K
		goto f
	}
	L = H
	N = I
	O = J
	P = K
	goto g
u:
	g1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g1 {
		H = aU
		I = aV
		J = aW
		K = aX
		goto d
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g2
	if g2 != 0 {
		H = aU
		I = aV
		J = aW
		K = aX
		goto d
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	H = aU
	I = aV
	J = aW
	K = aX
	goto d
e:
	if D != 0 {
		goto bk
	}
	ah = E
	ai = G
	aj = F
	goto f
v:
	gX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gX {
		goto O
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gY
	if gY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	gZ = 0
	g0 = 2327
	kG = Fn6738(m)
	a = m.M
	if kG != 0 {
		D = T
		E = g0
		F = gZ
		G = bj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	kH = m.G1
	kI = m.G34
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_Format(m, kJ, kH+56032, b+32)
	a = m.M
	D = T
	E = g0
	F = gZ
	G = bj
	goto e
P:
	if fW == 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	j4 = m.G9
	j5 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[77])))
	if fX == j4 {
		goto bl
	}
	j6 = m.G10
	if fX != j6 {
		goto bm
	}
bl:
	j7 = Fn6799(m, b2, fY)
	a = m.M
	o = j7
bn:
	fZ = 2328
	if o == 0 {
		c = fZ
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f0 + 1
bo:
	f1 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	q = m.Env.PyObject_VectorcallMethod(m, ka, b+48, int32(-2147483646), int32(0))
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f2 {
		goto w
	}
	b3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		f4 = b3
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f3 {
		goto w
	}
	f4 = f3
bp:
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	if f5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if q == 0 {
		c = fZ
		goto a
	}
	kb = m.G26
	if q == kb {
		goto R
	}
	kc = m.G14
	if q == kc {
		goto R
	}
	kd = m.G5
	if q != kd {
		goto bq
	}
R:
	ke = m.G26
	f8 = base.B2i32(q == ke)
br:
	f9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f9 {
		goto S
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ga
	if ga != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if f8 != 0 {
		goto Q
	}
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[80])))
	B = Fn6228(m, kg)
	a = m.M
	if B != 0 {
		goto bs
	}
	c = 2329
	goto a
x:
	fV = 0
	L = b0
	N = b1
	O = fV
	P = fV
	goto g
T:
	D = fS
	E = fT
	F = 0
	G = fU
	goto e
U:
	H = fQ
	I = fP
	J = 0
	K = fR
	goto d
y:
	fs = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[56])))
	bV = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[81])))
	jX = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jW, bV, jX)
	a = m.M
	if aR == 0 {
		goto bt
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ft {
		z = aR
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ft + 1
	z = aR
V:
	j1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j2 = m.G32
	if j1 == j2 {
		goto bu
	}
	fA = b + 52
	aq = z
	fB = -2147483648
	ab = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	fC = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j3
	ac = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[83])))
	if ac == 0 {
		fL = aq
		fM = ab
		goto bw
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fD {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fD + 1
bx:
	aS = m.Env.PyObject_Vectorcall(m, aq, fA, fB, ac)
	a = m.M
	if ab == 0 {
		goto z
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fE {
		goto z
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fF
	if fF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	fG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
W:
	fI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fI {
		goto X
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fJ
	if fJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	if aS != 0 {
		goto by
	}
	fK = 0
	fL = fK
	fM = fK
bw:
	D = fL
	E = 2348
	F = 0
	G = fM
	goto e
Y:
	eW = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[56])))
	bR = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[84])))
	jG = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jF, bR, jG)
	a = m.M
	if aO == 0 {
		goto bz
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eX {
		y = aO
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eX + 1
	y = aO
Z:
	jK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jL = m.G32
	if jK == jL {
		goto bA
	}
	aP = y
	ap = 0
	e4 = b + 52
	e5 = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	jM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jM
	e6 = 0
	p = Fn6235(m, aP, e4, e5, e6)
	a = m.M
	if ap == e6 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e7 {
		goto A
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e8
	if e8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	e9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	if p != 0 {
		goto bC
	}
	c = 2345
	goto a
B:
	jB = m.G26
	if n == jB {
		goto ab
	}
	jC = m.G14
	if n == jC {
		goto ab
	}
	jD = m.G5
	if n != jD {
		goto bD
	}
ab:
	jE = m.G26
	eT = base.B2i32(n == jE)
bE:
	eU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eU {
		goto ac
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eV
	if eV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	if eT == 0 {
		goto y
	}
	goto Y
ad:
	i2 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[85])))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i3 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if ev == 0 {
		goto bF
	}
	i4 = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, bL, eu)
	a = m.M
	i = i4
bG:
	if i != 0 {
		goto bH
	}
	c = 2340
	goto a
ae:
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ei {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ei + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	iX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iX
	bK = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iZ
	Y = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[83])))
	if Y == 0 {
		eo = X
		goto bJ
	}
	ej = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ej {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ej + 1
bK:
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[87])))
	aI = m.Env.PyObject_VectorcallMethod(m, i1, b+48, int32(-2147483645), Y)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ek {
		goto af
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = el
	if el != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	em = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < em {
		goto ag
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = en
	if en != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if aI != 0 {
		goto bL
	}
	eo = 0
bJ:
	fS = eo
	fT = 2337
	fU = 0
	goto T
C:
	iT = m.G26
	if l == iT {
		goto ah
	}
	iU = m.G14
	if l == iU {
		goto ah
	}
	iV = m.G5
	if l != iV {
		goto bM
	}
ah:
	iW = m.G26
	ef = base.B2i32(l == iW)
bN:
	eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eg {
		goto ai
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eh
	if eh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	if ef == 0 {
		goto ad
	}
	goto ae
D:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	dz = m.G5
	if f == dz {
		goto bO
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h8 = m.G13
	if dA == h8 {
		goto bP
	}
	h9 = m.G11
	if dA != h9 {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dB != 3 {
		aD = dB
		goto aj
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dD {
		bF = dC
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dD + 1
	ia = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = ia
bR:
	a5 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dE {
		dF = bF
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dE + 1
	ib = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dF = ib
bS:
	a6 = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dG {
		U = a4
		k = a6
		V = a5
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dG + 1
	U = a4
	k = a6
	V = a5
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	iq = m.G26
	if k == iq {
		goto ak
	}
	ir = m.G14
	if k == ir {
		goto ak
	}
	is = m.G5
	if k != is {
		goto bT
	}
ak:
	it = m.G26
	fW = base.B2i32(k == it)
	goto P
j:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dq + 1
bU:
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h4
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	aC = m.Env.PyObject_VectorcallMethod(m, h6, b+48, int32(-2147483646), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	dt = 2325
	if aC == 0 {
		c = dt
		goto a
	}
	du = Fn6701(m, l0, aC, b+76)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dv {
		goto am
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dw
	if dw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
am:
	if du == 1 {
		goto bV
	}
	if du != 0 {
		c = dt
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	f = h7
	goto D
k:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto j
E:
	dn = 0
	aT = e
	aU = bD
	aV = bE
	aW = dn
	aX = dn
	goto u
an:
	bD = dm
	bE = 0
	goto E
F:
	cZ = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[56])))
	by = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[81])))
	hX = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hW, by, hX)
	a = m.M
	if aA == 0 {
		goto bW
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		u = aA
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c0 + 1
	u = aA
ao:
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h2 = m.G32
	if h1 == h2 {
		goto bX
	}
	c7 = -2147483648
	c8 = b + 52
	am = u
	R = 0
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	c9 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3
	S = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[83])))
	if S == 0 {
		di = am
		dj = R
		goto bZ
	}
	da = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < da {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = da + 1
b0:
	aB = m.Env.PyObject_Vectorcall(m, am, c8, c7, S)
	a = m.M
	if R == 0 {
		goto G
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = de
	if de != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto aq
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	if aB != 0 {
		goto b1
	}
	dh = 0
	di = dh
	dj = dh
bZ:
	ah = 2323
	ai = di
	aj = dj
	goto f
H:
	a1 = 2322
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[81])))
	A = Fn6228(m, hS)
	a = m.M
	if A == 0 {
		c = a1
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hU = m.G32
	if hT == hU {
		goto b2
	}
	cM = -2147483648
	cN = b + 52
	a2 = 0
	al = A
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	cO = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hV
	Q = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[83])))
	if Q == 0 {
		cV = a2
		cW = al
		goto b4
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cP {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cP + 1
b5:
	az = m.Env.PyObject_Vectorcall(m, al, cN, cM, Q)
	a = m.M
	Fn6160(m, a2)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		goto ar
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	if cR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto as
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
as:
	if az != 0 {
		goto b6
	}
	cU = 0
	cV = cU
	cW = cU
b4:
	H = 2322
	I = cV
	J = 0
	K = cW
	goto d
at:
	if 1073741823 < bu {
		goto au
	}
	cH = bu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cH
	if cH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	hP = m.G5
	if ay == hP {
		goto F
	}
	goto H
av:
	if cq == 0 {
		goto k
	}
	hz = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[90])))
	hA = m.G5
	if av != hA {
		goto b7
	}
	hB = m.G5
	if e != hB {
		goto l
	}
	aw = 0
m:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto aw
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if aw == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx + 1
b8:
	hL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hL
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	ax = m.Env.PyObject_VectorcallMethod(m, hN, b+48, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto ax
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	cA = 2321
	if ax == 0 {
		c = cA
		goto a
	}
	cB = Fn6701(m, l0, ax, b+76)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cC {
		goto ay
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cD
	if cD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	if cB == 1 {
		goto b9
	}
	if cB != 0 {
		c = cA
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(cE)))
	ay = cE
	bu = hO
	goto at
n:
	cm = 2320
	s = m.Env.PyObject_RichCompare(m, e, au, int32(3))
	a = m.M
	if s == 0 {
		dm = cm
		goto an
	}
	hu = m.G26
	if s == hu {
		goto az
	}
	hv = m.G14
	if s == hv {
		goto az
	}
	hw = m.G5
	if s != hw {
		goto ca
	}
az:
	hx = m.G26
	br = base.B2i32(s == hx)
cb:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto aA
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	cp = 0
	if br < cp {
		bD = cm
		bE = cp
		goto E
	}
	cq = br
	goto av
bi:
	if l2 != 0 {
		goto cc
	}
	c = 2346
	goto a
bh:
	if l2 != 0 {
		goto cd
	}
	c = 2343
	goto a
bg:
	if l2 != 0 {
		goto ce
	}
	c = 2337
	goto a
bf:
	if l2 != 0 {
		goto cf
	}
	c = 2335
	goto a
be:
	if l2 != 0 {
		goto cg
	}
	c = 2325
	goto a
bd:
	if l2 != 0 {
		goto ch
	}
	c = 2321
	goto a
bc:
	hd = m.G5
	if l2 == hd {
		goto ci
	}
	cc = 2319
	if l2 == 0 {
		c = cc
		goto a
	}
	he = m.G1
	hf = m.G16
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+68759)
	a = m.M
	c = cc
	goto a
ci:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hh = m.G9
	hi = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[76])))
	if cd == hh {
		goto cj
	}
	hj = m.G10
	if cd != hj {
		goto ck
	}
cj:
	hk = Fn6799(m, bp, ce)
	a = m.M
	e = hk
cl:
	if e != 0 {
		goto cm
	}
	c = 2320
	goto a
ck:
	hl = m.Env.PyObject_GetItem(m, bp, ce)
	a = m.M
	e = hl
	goto cl
cm:
	hm = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[91])))
	hn = m.G5
	if au != hn {
		goto cn
	}
	ho = m.G5
	if e != ho {
		goto n
	}
	goto k
cn:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hp = m.G25
	if bq == hp {
		goto n
	}
	hq = m.G27
	if bq != hq {
		goto co
	}
	if e == au {
		goto k
	}
	goto n
co:
	hr = m.G33
	if bq != hr {
		goto n
	}
	if e == au {
		goto k
	}
	hs = m.Env.PyUnicode_Equal(m, e, au)
	a = m.M
	cq = base.B2i32(hs == 0)
	goto av
ch:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cf < 1073741824 {
		goto cp
	}
	ht = m.G5
	if l2 != ht {
		goto H
	}
	goto F
cp:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cg
	ay = l2
	bu = cg
	goto at
cg:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ch {
		f = l2
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ch + 1
	f = l2
	goto D
cf:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ci {
		l = l2
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ci + 1
	l = l2
	goto C
ce:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cj {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	goto b
cd:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ck {
		n = l2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ck + 1
	n = l2
	goto B
cc:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cl {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cl + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	goto b
ca:
	hy = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	br = hy
	goto cb
cs:
	hK = m.Env.PyUnicode_Equal(m, e, av)
	a = m.M
	aw = base.B2i32(hK == 0)
	goto m
l:
	cr = 2320
	t = m.Env.PyObject_RichCompare(m, e, av, int32(3))
	a = m.M
	if t == 0 {
		dm = cr
		goto an
	}
	hF = m.G26
	if t == hF {
		goto aB
	}
	hG = m.G14
	if t == hG {
		goto aB
	}
	hH = m.G5
	if t != hH {
		goto ct
	}
aB:
	hI = m.G26
	bt = base.B2i32(t == hI)
cu:
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto aC
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aC:
	cu = 0
	if bt < cu {
		bD = cr
		bE = cu
		goto E
	}
	aw = bt
	goto m
b7:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hC = m.G25
	if bs == hC {
		goto l
	}
	hD = m.G27
	if bs != hD {
		goto cv
	}
	if e != av {
		goto l
	}
	aw = 0
	goto m
cv:
	hE = m.G33
	if bs != hE {
		goto l
	}
	if e != av {
		goto cs
	}
	aw = 0
	goto m
ct:
	hJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bt = hJ
	goto cu
b9:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
au:
	hQ = m.G5
	if ay == hQ {
		goto F
	}
	goto H
b2:
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cI + 1
cw:
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cJ + 1
cx:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cK {
		goto aD
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	if cL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	cM = 1
	cN = b + 48
	a2 = bw
	al = bv
	goto b3
b6:
	bx = 0
	Fn6291(m, az, bx, bx, bx)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cX {
		c = a1
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cY
	if cY != 0 {
		c = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	c = a1
	goto a
bW:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto aE
	}
	hY = m.G20
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, c1, hZ)
	a = m.M
	if h0 != 0 {
		goto cy
	}
	c = 2323
	goto a
aE:
	c2 = Fn6258(m, by)
	a = m.M
	if c2 != 0 {
		u = c2
		goto ao
	}
	c = 2323
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bX:
	bz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c3 + 1
cz:
	c4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c4 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c4 + 1
cA:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto aF
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	c7 = 1
	c8 = b + 48
	am = bz
	R = bA
	goto bY
b1:
	bB = 0
	Fn6291(m, aB, bB, bB, bB)
	a = m.M
	bC = 2323
	dk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dk {
		c = bC
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dl
	if dl != 0 {
		c = bC
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	c = bC
	goto a
bV:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a3 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dx {
		goto J
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dy
	if dy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
bO:
	iu = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[85])))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	iv = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if dT == 0 {
		goto cB
	}
	iw = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, bG, dS)
	a = m.M
	h = iw
cC:
	if h != 0 {
		goto cD
	}
	c = 2334
	goto a
bQ:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto cE
	}
	c = 2327
	goto a
cF:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dL {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dL + 1
cG:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dM {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dM + 1
cH:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dN {
		U = a7
		k = a9
		V = a8
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dN + 1
	U = a7
	k = a9
	V = a8
	goto h
aj:
	if aD < 4 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ic = m.G1
	id = m.G34
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_Format(m, ie, ic+107293, b)
	a = m.M
	c = 2327
	goto a
bP:
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dH == 3 {
		goto cF
	}
	aD = dH
	goto aj
cI:
	dI = 2327
	if aD < 0 {
		c = dI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	dJ = m.G1
	if aD == 1 {
		goto cJ
	}
	dK = 29282
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ + dK
	ih = m.G34
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, dJ+56032, b+16)
	a = m.M
	c = dI
	goto a
cJ:
	dK = 107829
	goto cK
cE:
	ik = m.G1
	dO = 0
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(il)+112))
	T = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if T == 0 {
		b9 = ik + 29282
		ca = 0
		bj = dO
		goto v
	}
	im = m.G1
	ao = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ao == 0 {
		b9 = im + 107829
		ca = 1
		bj = dO
		goto v
	}
	in = m.G1
	aE = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aE == 0 {
		b9 = in + 29282
		ca = 2
		bj = ao
		goto v
	}
	io = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ip = Fn6741(m, io, 3)
	a = m.M
	if !(0 <= ip) {
		aT = T
		aU = 2327
		aV = aE
		aW = ao
		aX = g
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		U = T
		k = aE
		V = ao
		goto h
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		U = T
		k = aE
		V = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	U = T
	k = aE
	V = ao
	goto h
bT:
	dR = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= dR {
		fW = dR
		goto P
	}
	c = 2328
	goto a
cB:
	ix = m.Env.PyObject_GetAttr(m, bG, dS)
	a = m.M
	h = ix
	goto cC
cD:
	iy = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[86])))
	iz = m.G5
	if aF != iz {
		goto cL
	}
	iA = m.G5
	if h != iA {
		goto o
	}
	aG = 1
p:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto aG
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aG:
	if aG != 0 {
		goto ae
	}
	iK = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[85])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	iL = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if d1 == 0 {
		goto cM
	}
	iM = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, bJ, d0)
	a = m.M
	W = iM
cN:
	if W != 0 {
		goto cO
	}
	c = 2335
	goto a
cP:
	iJ = m.Env.PyUnicode_Equal(m, h, aF)
	a = m.M
	aG = base.B2i32(iJ != 0)
	goto p
o:
	dU = 2334
	v = m.Env.PyObject_RichCompare(m, h, aF, int32(2))
	a = m.M
	if v == 0 {
		b0 = dU
		b1 = h
		goto x
	}
	iE = m.G26
	if v == iE {
		goto aH
	}
	iF = m.G14
	if v == iF {
		goto aH
	}
	iG = m.G5
	if v != iG {
		goto cQ
	}
aH:
	iH = m.G26
	bI = base.B2i32(v == iH)
cR:
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto aI
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aI:
	dX = 0
	if dX <= bI {
		aG = bI
		goto p
	}
	L = dU
	N = h
	O = dX
	P = 0
	goto g
cL:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iB = m.G25
	if bH == iB {
		goto o
	}
	iC = m.G27
	if bH != iC {
		goto cS
	}
	if h != aF {
		goto o
	}
	aG = 1
	goto p
cS:
	iD = m.G33
	if bH != iD {
		goto o
	}
	if h != aF {
		goto cP
	}
	aG = 1
	goto p
cQ:
	iI = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bI = iI
	goto cR
cM:
	iN = m.Env.PyObject_GetAttr(m, bJ, d0)
	a = m.M
	W = iN
	goto cN
cO:
	d2 = 0
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[92])))
	d3 = Fn6751(m, W, iP)
	a = m.M
	if !(d2 <= d3) {
		L = 2335
		N = W
		O = d2
		P = 0
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d4 {
		goto aJ
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d5
	if d5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aJ:
	if d3 == 0 {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < d6 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = d6 + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	d7 = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[93])))
	d8 = 0
	aH = m.Env.PyObject_VectorcallMethod(m, iR, b+48, int32(-2147483646), d8)
	a = m.M
	Fn6160(m, bb)
	a = m.M
	d9 = 2335
	if aH == d8 {
		c = d9
		goto a
	}
	ea = Fn6701(m, l0, aH, b+76)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eb {
		goto aK
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ec
	if ec != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	if ea == 1 {
		goto cU
	}
	if ea != 0 {
		c = d9
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	l = iS
	goto C
cU:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = base.B2i32(f != dz)
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
bM:
	ed = 0
	ee = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if ed <= ee {
		ef = ee
		goto bN
	}
	fP = l
	fQ = 2335
	fR = ed
	goto U
bL:
	ep = Fn6701(m, l0, aI, b+76)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eq {
		goto aL
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = er
	if er != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	if ep == 1 {
		goto cV
	}
	if ep == 0 {
		goto b
	}
	c = 2337
	goto a
cV:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bc == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < es {
		goto K
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = et
	if et != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
bF:
	i5 = m.Env.PyObject_GetAttr(m, bL, eu)
	a = m.M
	i = i5
	goto bG
bH:
	i6 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[94])))
	i7 = m.G5
	if aJ != i7 {
		goto cW
	}
	i8 = m.G5
	if i != i8 {
		goto q
	}
	aK = 1
r:
	eA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eA {
		goto aM
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	if eB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aM:
	if aK != 0 {
		goto Y
	}
	ji = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[85])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jj = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if eD == 0 {
		goto cX
	}
	jk = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, bO, eC)
	a = m.M
	j = jk
cY:
	if j != 0 {
		goto cZ
	}
	c = 2342
	goto a
c0:
	jh = m.Env.PyUnicode_Equal(m, i, aJ)
	a = m.M
	aK = base.B2i32(jh != 0)
	goto r
q:
	ew = 2340
	w = m.Env.PyObject_RichCompare(m, i, aJ, int32(2))
	a = m.M
	if w == 0 {
		b0 = ew
		b1 = i
		goto x
	}
	jc = m.G26
	if w == jc {
		goto aN
	}
	jd = m.G14
	if w == jd {
		goto aN
	}
	je = m.G5
	if w != je {
		goto c1
	}
aN:
	jf = m.G26
	bN = base.B2i32(w == jf)
c2:
	ex = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ex {
		goto aO
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ey
	if ey != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	ez = 0
	if ez <= bN {
		aK = bN
		goto r
	}
	L = ew
	N = i
	O = ez
	P = 0
	goto g
cW:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i9 = m.G25
	if bM == i9 {
		goto q
	}
	ja = m.G27
	if bM != ja {
		goto c3
	}
	if i != aJ {
		goto q
	}
	aK = 1
	goto r
c3:
	jb = m.G33
	if bM != jb {
		goto q
	}
	if i != aJ {
		goto c0
	}
	aK = 1
	goto r
c1:
	jg = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bN = jg
	goto c2
cX:
	jl = m.Env.PyObject_GetAttr(m, bO, eC)
	a = m.M
	j = jl
	goto cY
cZ:
	jm = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[92])))
	jn = m.G5
	if aL != jn {
		goto c4
	}
	jo = m.G5
	if j != jo {
		goto s
	}
	aM = 1
t:
	eI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eI {
		goto aP
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eJ
	if eJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	if aM == 0 {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eK {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eK + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	eL = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[93])))
	eM = 0
	aN = m.Env.PyObject_VectorcallMethod(m, jz, b+48, int32(-2147483646), eM)
	a = m.M
	Fn6160(m, bd)
	a = m.M
	eN = 2343
	if aN == eM {
		c = eN
		goto a
	}
	eO = Fn6701(m, l0, aN, b+76)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aQ:
	if eO == 1 {
		goto c6
	}
	if eO != 0 {
		c = eN
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	n = jA
	goto B
c7:
	jx = m.Env.PyUnicode_Equal(m, j, aL)
	a = m.M
	aM = base.B2i32(jx != 0)
	goto t
s:
	eE = 2342
	x = m.Env.PyObject_RichCompare(m, j, aL, int32(2))
	a = m.M
	if x == 0 {
		b0 = eE
		b1 = j
		goto x
	}
	js = m.G26
	if x == js {
		goto aR
	}
	jt = m.G14
	if x == jt {
		goto aR
	}
	ju = m.G5
	if x != ju {
		goto c8
	}
aR:
	jv = m.G26
	bQ = base.B2i32(x == jv)
c9:
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto aS
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	eH = 0
	if eH <= bQ {
		aM = bQ
		goto t
	}
	L = eE
	N = j
	O = eH
	P = 0
	goto g
c4:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jp = m.G25
	if bP == jp {
		goto s
	}
	jq = m.G27
	if bP != jq {
		goto da
	}
	if j != aL {
		goto s
	}
	aM = 1
	goto t
da:
	jr = m.G33
	if bP != jr {
		goto s
	}
	if j != aL {
		goto c7
	}
	aM = 1
	goto t
c8:
	jw = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bQ = jw
	goto c9
c6:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto c
bD:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eR <= eS {
		eT = eS
		goto bE
	}
	fP = n
	fQ = 2343
	fR = eR
	goto U
bz:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto aT
	}
	jH = m.G20
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, eY, jI)
	a = m.M
	if jJ != 0 {
		goto db
	}
	c = 2345
	goto a
aT:
	eZ = Fn6258(m, bR)
	a = m.M
	if eZ != 0 {
		y = eZ
		goto Z
	}
	c = 2345
	goto a
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
bA:
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < e0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = e0 + 1
dc:
	e1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < e1 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = e1 + 1
dd:
	e2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e2 {
		goto aU
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e3
	if e3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	aP = bS
	ap = bT
	e4 = b + 48
	e5 = 2
	goto bB
bC:
	jN = m.G26
	if p == jN {
		goto aV
	}
	jO = m.G14
	if p == jO {
		goto aV
	}
	jP = m.G5
	if p != jP {
		goto de
	}
aV:
	jQ = m.G26
	fd = base.B2i32(p == jQ)
df:
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fe {
		goto aW
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ff
	if ff != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aW:
	if fd == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fg {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fg + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	jR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jR
	bU = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jT
	aa = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[83])))
	if aa == 0 {
		fm = Z
		goto dh
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fh {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fh + 1
di:
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[87])))
	aQ = m.Env.PyObject_VectorcallMethod(m, jV, b+48, int32(-2147483645), aa)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fi {
		goto aX
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fj
	if fj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aX:
	fk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fk {
		goto aY
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fl
	if fl != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aY:
	if aQ != 0 {
		goto dj
	}
	fm = 0
dh:
	fS = fm
	fT = 2346
	fU = 0
	goto T
de:
	fb = 0
	fc = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if fb <= fc {
		fd = fc
		goto df
	}
	H = 2345
	I = p
	J = 0
	K = fb
	goto d
dj:
	fn = Fn6701(m, l0, aQ, b+76)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fo {
		goto aZ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fp
	if fp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aZ:
	if fn == 1 {
		goto dk
	}
	if fn == 0 {
		goto b
	}
	c = 2346
	goto a
dk:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fq {
		goto L
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fr
	if fr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto c
bt:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto a0
	}
	jY = m.G20
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_GivenExceptionMatches(m, fu, jZ)
	a = m.M
	if j0 != 0 {
		goto dl
	}
	c = 2348
	goto a
a0:
	fv = Fn6258(m, bV)
	a = m.M
	if fv != 0 {
		z = fv
		goto V
	}
	c = 2348
	goto a
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
bu:
	bW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fw {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fw + 1
dm:
	fx = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fx {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fx + 1
dn:
	fy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fy {
		goto a1
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fz
	if fz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	fA = b + 48
	aq = bW
	fB = 1
	ab = bX
	goto bv
by:
	bY = 0
	Fn6291(m, aS, bY, bY, bY)
	a = m.M
	bZ = 2348
	fN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fN {
		c = bZ
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fO
	if fO != 0 {
		c = bZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = bZ
	goto a
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gV {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gV + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	kB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kB
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[96])))
	gW = m.Env.PyObject_VectorcallMethod(m, kF, b+48, int32(-2147483644), int32(0))
	a = m.M
	Fn6160(m, bi)
	a = m.M
	if gW != 0 {
		goto dp
	}
	c = 2332
	goto a
bm:
	j8 = m.Env.PyObject_GetItem(m, b2, fY)
	a = m.M
	o = j8
	goto bn
bq:
	f6 = 0
	f7 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if f6 <= f7 {
		f8 = f7
		goto br
	}
	H = 2328
	I = q
	J = 0
	K = f6
	goto d
bs:
	kh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ki = m.G32
	if kh == ki {
		goto dq
	}
	bf = 0
	gf = b + 52
	gg = -2147483648
	ar = B
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	kj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kj
	kk = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[97])))
	if ad == 0 {
		gn = bf
		gp = ar
		goto ds
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gh {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gh + 1
dt:
	r = m.Env.PyObject_Vectorcall(m, ar, gf, gg, ad)
	a = m.M
	Fn6160(m, bf)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a2:
	gk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gk {
		goto a3
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gl
	if gl != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	if r != 0 {
		goto du
	}
	gm = 0
	gn = gm
	gp = gm
ds:
	D = gn
	E = 2329
	F = 0
	G = gp
	goto e
dq:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gb {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gb + 1
dv:
	gc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gc {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gc + 1
dw:
	gd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gd {
		goto a4
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ge
	if ge != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a4:
	bf = b5
	gf = b + 48
	gg = 1
	ar = b4
	goto dr
du:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	gq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gq {
		bg = r
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gq + 1
	kl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bg = kl
dx:
	km = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[77])))
	kn = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if gs == 0 {
		goto dy
	}
	ko = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, bg, gr)
	a = m.M
	ae = ko
dz:
	if ae != 0 {
		goto dA
	}
	bn = 2330
	bo = r
	goto M
dy:
	kp = m.Env.PyObject_GetAttr(m, bg, gr)
	a = m.M
	ae = kp
	goto dz
dA:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[78])))
	as = m.Env.PyNumber_Add(m, ae, kr)
	a = m.M
	if as == 0 {
		bk = 2330
		bl = r
		bm = ae
		goto N
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gt {
		goto a5
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gu
	if gu != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	ks = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[98])))
	if af != 0 {
		goto dB
	}
	gC = as
	gD = r
dC:
	D = gC
	E = 2330
	F = 0
	G = gD
	goto e
dD:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = gw
	gE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gE {
		goto a6
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gF
	if gF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
a6:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[99])))
	C = Fn6228(m, kw)
	a = m.M
	if C != 0 {
		goto dE
	}
	c = 2331
	goto a
dB:
	gv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gv {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gv + 1
dF:
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[100])))
	gw = m.Env.PyObject_VectorcallMethod(m, ku, b+48, int32(-2147483647), af)
	a = m.M
	Fn6160(m, r)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gx {
		goto a7
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gy
	if gy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a7:
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto a8
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a8:
	if gw != 0 {
		goto dD
	}
	gB = 0
	gC = gB
	gD = gB
	goto dC
dE:
	kx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ky = m.G32
	if kx == ky {
		goto dG
	}
	at = C
	gK = b + 52
	gL = -2147483648
	bh = 0
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	kz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kz
	kA = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[101])))
	if ag == 0 {
		gT = at
		gU = bh
		goto dI
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gM {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = gM + 1
dJ:
	gN = m.Env.PyObject_Vectorcall(m, at, gK, gL, ag)
	a = m.M
	Fn6160(m, bh)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gO {
		goto a9
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gP
	if gP != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	gQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gQ {
		goto ba
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gR
	if gR != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ba:
	if gN != 0 {
		goto dK
	}
	gS = 0
	gT = gS
	gU = gS
dI:
	D = gT
	E = 2331
	F = gU
	G = 0
	goto e
dG:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gG + 1
dL:
	gH = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gH {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gH + 1
dM:
	gI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gI {
		goto bb
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gJ
	if gJ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bb:
	at = b7
	gK = b + 48
	gL = 1
	bh = b8
	goto dH
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gN
	Fn6160(m, 0)
	a = m.M
	goto b
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gW
	Fn6160(m, 0)
	a = m.M
	goto b
bk:
	aT = D
	aU = E
	aV = 0
	aW = G
	aX = F
	goto u
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var du, iM, b, iN, cD, cE, dv, iO, iP, am, bG, iQ, iR, iS, bH, dw int32
	var d, bI, iT, dx, iU, dy, iV, bJ, iW, iX, iY, dz, dA, iZ, K, cF int32
	var dB, i0, i1, dC, i2, i3, i4, n, dD, dE, dF, i5, dG, i6, i7, i8 int32
	var cG, i9, ja, dH, dI, jb, cH, an, dJ, jc, dK, dL, dM, jd, je, cI int32
	var cJ, dN, dO, jf, aD, ag, dP, k, dQ, dR, cK, f, q, D, r, s int32
	var x, dS, e, t, u, cL, jg, jh, y, dT, dU, dV, c, dW, dX, j int32
	var dY, dZ, d0, d1, ji, jj, d2, jk, jl, jm, z, d3, jn, jo, d4, d5 int32
	var d6, bK, jp, d7, jq, bL, cM, bM, bN, d8, bO, bP, bl, v, L, o int32
	var p, g, ao, jr, js, d9, jt, cN, ea, cO, eb, ec, cP, bQ, cQ, ed int32
	var ju, jv, jw, ee, ef, eg, eh, jx, jy, E, ei, ej, bR, jz, jA, jB int32
	var jC, ek, el, em, en, eo, ep, bS, eq, er, jD, jE, es, jF, jG, jH int32
	var ap, et, jI, jJ, aE, eu, ev, ew, ex, cR, ey, jK, jL, jM, ez, eA int32
	var jN, eB, jO, jP, aq, eC, eD, cS, eE, jQ, cT, jR, bm, eF, eG, jS int32
	var jT, jU, eH, N, jV, eI, jW, eJ, jX, jY, F, eK, eL, eM, A, eN int32
	var eO, jZ, j0, aF, eP, eQ, eR, eS, j1, j2, j3, eT, eU, eV, j4, j5 int32
	var j6, cU, j7, j8, j9, ka, kb, kc, eW, eX, kd, ke, bT, bU, eY, eZ int32
	var e0, e1, e2, bn, e3, aG, aH, e4, e5, e6, e7, e8, e9, bV, kf, fa int32
	var kg, fb, kh, ki, ar, fc, kj, fd, fe, ff, fg, kk, cV, fh, fi, fj int32
	var cW, cX, cY, cZ, c0, fk, fl, fm, w, fn, fo, fp, fq, kl, km, fr int32
	var kn, ko, kp, h, fs, kq, kr, ft, ks, kt, ku, aI, fu, kv, aJ, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, kw, kx, l, fE, fF, c1, ky, kz int32
	var kA, kB, fG, fH, fI, as, fJ, fK, fL, kC, c2, kD, bo, fM, fN, kE int32
	var kF, kG, fO, bW, O, kH, fP, kI, fQ, kJ, kK, G, fR, fS, kL, kM int32
	var bX, c3, fT, fU, fV, fW, aK, bp, fX, fY, fZ, H, f0, f1, f2, f3 int32
	var c4, kN, kO, kP, kQ, f4, f5, f6, f7, f8, f9, ga, gb, gc, bq, B int32
	var kR, br, kS, kT, kU, c5, kV, kW, kX, kY, kZ, k0, k1, k2, gd, bs int32
	var c6, ah, ge, gf, bY, bt, gg, c7, P, i, gh, gi, gj, k3, k4, k5 int32
	var k6, gk, gl, gm, gn, k7, c8, k8, bu, gp, gq, k9, la, lb, gr, Q int32
	var lc, gs, ld, gt, le, lf, at, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var bv, lg, lh, li, bZ, c9, b0, bw, lj, gD, gE, gF, gG, b1, lk, gH int32
	var gI, ll, da, gJ, db, lm, b2, I, gK, b3, aL, gL, b4, gM, gN, ln int32
	var b5, gO, b6, b7, b8, lo, gP, lp, gQ, lq, gR, lr, dc, dd, de, df int32
	var gS, ls, gT, gU, lt, dg, bx, lu, lv, b9, gV, gW, gX, gY, aM, gZ int32
	var g0, lw, lx, g1, ly, lz, lA, au, g2, lB, lC, aN, g3, g4, g5, g6 int32
	var by, g7, lD, dh, lE, bz, g8, g9, lF, lG, lH, di, dj, av, lI, ha int32
	var lJ, hb, lK, lL, R, hc, hd, aw, lM, he, lN, hf, lO, lP, hg, lQ int32
	var lR, lS, lT, hh, dk, hi, hj, hk, hl, bA, hm, lU, dl, hn, ho, lV int32
	var hp, hq, hr, lW, hs, lX, ht, lY, lZ, ai, dm, ca, l4, hu, l5, l6 int32
	var l7, l8, l9, aj, hv, hw, dn, J, cb, ma, mb, mc, C, hx, hy, hz int32
	var md, hA, me, hB, mf, mg, ax, mh, mi, ak, hC, mj, mk, bB, hD, hE int32
	var hF, hG, hH, hI, hJ, do, hK, hL, hM, hN, hO, hP, hQ, hR, hS, aO int32
	var aP, aQ, aR, aS, hT, bC, hU, hV, aT, aU, aV, aW, aX, hW, cc, cd int32
	var ce, cf, dp, dq, dr, ds, dt, hX, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, ib, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, ic, id, bD, al, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var ie, ay, cq, cr, az, cs, ct, cu, cv, aA, cw, cx, cy, aB, cz, ig int32
	var ih, cA, ii, ij, ik, il, im, in, io, ip, cB, iq, ir, is, bc, bd int32
	var be, aC, bf, bg, bh, bi, bj, bk, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, cC, iJ, iK, iL, bE, bF int32
	var ml int64
	_, _, _, _, _ = iS, iY, i8, ll, l7
	du = 0
	iM = m.G0
	b = iM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	iN = m.G1
	ml = *(*int64)(unsafe.Add(a, uint32(iN)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ml
	if l3 == du {
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cD < 0 {
		goto c
	}
	if cD == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 22360
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 107829
	iW = m.G16
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, bJ+107209, b+32)
	a = m.M
c:
	iL = m.G1
	Fn8166(m, iL+22335, 491, iL+1010)
	a = m.M
	bE = 0
	bF = b
j:
	m.G0 = bF + 128
	return bE
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	cF = 0
	if K == cF {
		bD = cF
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i0 = m.G9
	i1 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[103])))
	if dB == i0 {
		goto bn
	}
	i2 = m.G10
	if dB != i2 {
		goto bo
	}
bn:
	i3 = Fn8403(m, K, dC)
	a = m.M
	n = i3
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n == 0 {
		bD = cF
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto ac
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dE
	if dE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	i5 = m.G5
	if n != i5 {
		goto bq
	}
	dG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dG + 21364
	i6 = m.G4
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, dG+107469, b)
	a = m.M
	bD = dF
k:
	al = 0
	cg = al
	ch = al
	ci = al
	cj = al
	ck = bD
	cl = 492
	cm = al
	cn = al
	co = al
	cp = al
p:
	ie = 0
	ay = ie
	cq = cg
	cr = ch
	az = b
	cs = ci
	ct = cj
	cu = ck
	cv = cl
	aA = cm
	cw = cn
	cx = co
	cy = cp
	aB = ie
q:
	cz = *(*int32)(unsafe.Add(a, uint32(az)+96))
	if cz == 0 {
		goto r
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ig {
		goto r
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ih
	if ih != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(az)+92))
	if cA == 0 {
		goto s
	}
	ii = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ii {
		goto s
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ij
	if ij != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
s:
	if aA == 0 {
		goto t
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ik {
		goto t
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = il
	if il != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if ay == 0 {
		goto u
	}
	im = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < im {
		goto u
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = in
	if in != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	if aB == 0 {
		goto v
	}
	io = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < io {
		goto v
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ip
	if ip != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	cB = *(*int32)(unsafe.Add(a, uint32(az)+88))
	if cB == 0 {
		goto w
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iq {
		goto w
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ir
	if ir != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
w:
	is = m.G1
	Fn8166(m, is+22335, cv, is+1010)
	a = m.M
	bc = 0
	bd = cq
	be = cr
	aC = az
	bf = cs
	bg = ct
	bh = cu
	bi = cw
	bj = cx
	bk = cy
ad:
	if bh == 0 {
		goto x
	}
	it = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < it {
		goto x
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iu
	if iu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	if be == 0 {
		goto y
	}
	iv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iv {
		goto y
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iw
	if iw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
y:
	if bk == 0 {
		goto z
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ix {
		goto z
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iy
	if iy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	if bd == 0 {
		goto A
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iz {
		goto A
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iA
	if iA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	if bg == 0 {
		goto B
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iB {
		goto B
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iC
	if iC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
B:
	if bf == 0 {
		goto C
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iD {
		goto C
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iE
	if iE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
C:
	if bj == 0 {
		goto D
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iF {
		goto D
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iG
	if iG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
D:
	if bi == 0 {
		goto E
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iH {
		goto E
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iI
	if iI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
E:
	cC = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if cC == 0 {
		bE = bc
		bF = aC
		goto j
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iJ {
		bE = bc
		bF = aC
		goto j
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iK
	if iK != 0 {
		bE = bc
		bF = aC
		goto j
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bE = bc
	bF = aC
	goto j
br:
	iZ = m.Env.PyObject_GetAttr(m, d, dx)
	a = m.M
	K = iZ
	goto ab
bs:
	if am == 0 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dz {
		goto c
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dA
	if dA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto c
F:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	iT = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[104])))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if dy == bI {
		goto br
	}
	iV = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, d, dx)
	a = m.M
	K = iV
	goto ab
Z:
	if l2 != 1 {
		goto bm
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dw + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	d = bH
	goto F
aa:
	iO = m.G1
	iP = Fn8371(m, l3, l1+l2<<2, b+112, b+84, l2, cD, iO+22360)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if iP < 0 {
		goto bs
	}
	if l2 != 0 {
		d = am
		goto F
	}
	if am != 0 {
		d = am
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG + 22360
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG + 107829
	iQ = m.G16
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, bG+107209, b+64)
	a = m.M
	goto c
bl:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	dv = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dv {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dv + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	goto aa
bo:
	i4 = m.Env.PyObject_GetItem(m, K, dC)
	a = m.M
	n = i4
	goto bp
bq:
	cG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i9 = m.G9
	ja = m.G1
	if cG == i9 {
		goto bv
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[105])))
	dI = m.G10
	jb = base.B2i32(cG == dI)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jb
	if cG == dI {
		goto ae
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	if dH == cH {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	an = m.Env.PyObject_VectorcallMethod(m, dH, b+112, int32(-2147483647), int32(0))
	a = m.M
	if an != 0 {
		goto bx
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dJ
	bD = dJ
	goto k
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dQ {
		goto ag
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dR
	if dR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	cK = b + 116
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	q = f
	D = f
	r = f
	s = f
	x = f
	dS = dP
	e = f
	t = f
	u = f
by:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	jg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jh = Fn8446(m, k, jg, b+108, b+96, b+92, dS)
	a = m.M
	switch jh + 1 {
	case 0:
		aY = cL
		aZ = q
		a0 = D
		a1 = b
		a2 = r
		a3 = s
		a4 = x
		a5 = 492
		a6 = k
		a7 = f
		a8 = e
		a9 = t
		ba = u
		bb = cL
		goto G
	case 1:
		goto bz
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto H
	}
	dT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dT {
		goto H
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dU
	if dU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dV
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if D == dV {
		goto I
	}
	dW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	j = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto bA
	}
	dY = 0
	hY = dY
	hZ = q
	h0 = b
	h1 = r
	h2 = s
	h3 = 493
	h4 = k
	h5 = f
	h6 = e
	h7 = t
	h8 = u
	h9 = dY
	ia = y
	ib = c
bB:
	aY = hY
	aZ = hZ
	a0 = ib
	a1 = h0
	a2 = h1
	a3 = h2
	a4 = ia
	a5 = h3
	a6 = h4
	a7 = h5
	a8 = h6
	a9 = h7
	ba = h8
	bb = h9
G:
	ic = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ic {
		ay = aY
		cq = aZ
		cr = a0
		az = a1
		cs = a2
		ct = a3
		cu = a4
		cv = a5
		aA = a7
		cw = a8
		cx = a9
		cy = ba
		aB = bb
		goto q
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = id
	if id != 0 {
		ay = aY
		cq = aZ
		cr = a0
		az = a1
		cs = a2
		ct = a3
		cu = a4
		cv = a5
		aA = a7
		cw = a8
		cx = a9
		cy = ba
		aB = bb
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ay = aY
	cq = aZ
	cr = a0
	az = a1
	cs = a2
	ct = a3
	cu = a4
	cv = a5
	aA = a7
	cw = a8
	cx = a9
	cy = ba
	aB = bb
	goto q
ah:
	dP = 0
	k = an
	goto af
d:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	if ag != 0 {
		dP = aD
		k = ag
		goto af
	}
	bD = 0
	goto k
bw:
	jf = m.Env.PyObject_GetIter(m, n)
	a = m.M
	aD = cH
	ag = jf
	goto d
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jd = m.G13
	if dM == jd {
		goto ah
	}
	je = m.G11
	if dM == je {
		goto ah
	}
	cI = m.Env.PyObject_GetIter(m, an)
	a = m.M
	cJ = 0
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dN {
		aD = cJ
		ag = cI
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dO
	if dO != 0 {
		aD = cJ
		ag = cI
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aD = cJ
	ag = cI
	goto d
ae:
	jc = m.Env.PyDict_Size(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jc
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dK {
		aD = 1
		ag = n
		goto d
	}
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK + dL
	aD = dL
	ag = n
	goto d
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1
	goto ae
a:
	hY = S
	hZ = T
	h0 = U
	h1 = V
	h2 = W
	h3 = X
	h4 = Y
	h5 = Z
	h6 = aa
	h7 = ab
	h8 = af
	h9 = ac
	ia = ad
	ib = ae
	goto bB
J:
	hX = 0
	S = hX
	T = dp
	U = b
	V = dq
	W = dr
	X = ds
	Y = k
	Z = f
	aa = e
	ab = dt
	ac = hX
	ad = y
	ae = c
	af = j
	goto a
l:
	dp = cc
	dq = cd
	dr = ce
	ds = 494
	dt = cf
	goto J
K:
	hW = 0
	S = hW
	T = w
	U = b
	V = o
	W = p
	X = 495
	Y = k
	Z = f
	aa = e
	ab = g
	ac = hW
	ad = y
	ae = c
	af = j
	goto a
e:
	S = aT
	T = w
	U = b
	V = aJ
	W = h
	X = aU
	Y = k
	Z = aV
	aa = e
	ab = aW
	ac = aX
	ad = y
	ae = c
	af = j
	goto a
L:
	hV = 0
	aT = hV
	aU = c1
	aV = f
	aW = g
	aX = hV
	goto e
i:
	hU = 0
	aT = hU
	aU = c1
	aV = hU
	aW = g
	aX = bC
	goto e
f:
	hT = 0
	aT = hT
	aU = aR
	aV = hT
	aW = i
	aX = aS
	goto e
g:
	S = aO
	T = w
	U = b
	V = aJ
	W = aM
	X = 500
	Y = k
	Z = aP
	aa = e
	ab = i
	ac = aQ
	ad = y
	ae = c
	af = j
	goto a
ai:
	aO = hR
	aP = 0
	aQ = hS
	goto g
h:
	aO = by
	aP = aN
	aQ = 0
	goto g
bz:
	hp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hp {
		goto aj
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hq
	if hq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hr
	lW = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[103])))
	lX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if ht == hr {
		goto bC
	}
	lY = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, d, hs)
	a = m.M
	ai = lY
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	dm = 505
	ca = 0
	if ai == ca {
		cg = q
		ch = D
		ci = r
		cj = s
		ck = x
		cl = dm
		cm = ca
		cn = e
		co = t
		cp = u
		goto p
	}
	l4 = m.G5
	if ai != l4 {
		goto bE
	}
	hu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hu + 24194
	l5 = m.G4
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_Format(m, l6, hu+107469, b+16)
	a = m.M
	cg = q
	ch = D
	ci = r
	cj = s
	ck = x
	cl = dm
	cm = ca
	cn = e
	co = t
	cp = u
	goto p
bA:
	if u == 0 {
		goto M
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dZ {
		goto M
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d0
	if d0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ji = m.G9
	jj = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[106])))
	if d1 == ji {
		goto bF
	}
	jk = m.G10
	if d1 != jk {
		goto bG
	}
bF:
	jl = Fn8403(m, c, d2)
	a = m.M
	z = jl
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z == 0 {
		cc = q
		cd = r
		ce = s
		cf = t
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jn = m.G11
	if d3 == jn {
		goto bI
	}
	jo = m.G13
	if d3 != jo {
		goto bJ
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d4 <= 1073741823 {
		goto bK
	}
	bO = z
	bP = 0
	bl = 0
N:
	v = q
	L = bO
	o = r
	p = s
	g = t
	ao = bP
bL:
	if bl != 0 {
		goto bM
	}
	jr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	js = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if jr != js {
		goto bN
	}
	if d9 <= ao {
		goto m
	}
	jt = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(jt+ao<<2)))
	ea = *(*int32)(unsafe.Add(a, uint32(cN)))
	if ea < 1073741824 {
		ec = ea
		cP = cN
		goto ak
	}
	bQ = cN
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	w = bQ
	fn = ao + 1
bO:
	if v == 0 {
		goto O
	}
	fo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fo {
		goto O
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fp
	if fp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kl = m.G9
	km = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[107])))
	if fq == kl {
		goto bP
	}
	kn = m.G10
	if fq != kn {
		goto bQ
	}
bP:
	ko = Fn8403(m, w, fr)
	a = m.M
	h = ko
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kq = m.G9
	kr = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[108])))
	if fs == kq {
		goto bS
	}
	ks = m.G10
	if fs != ks {
		goto bT
	}
bS:
	kt = Fn8403(m, w, ft)
	a = m.M
	aI = kt
bU:
	if aI == 0 {
		goto K
	}
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	kv = m.G9
	aJ = Fn8159(m, kv, cK, -2147483647, fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fv {
		goto am
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fw
	if fw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
am:
	if aJ == 0 {
		goto K
	}
	if p == 0 {
		goto P
	}
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fx {
		goto P
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fy
	if fy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fz
	if o == fz {
		goto Q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fA {
		goto Q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fB
	if fB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fC + 1
bV:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fD
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	l = m.Env.PyObject_VectorcallMethod(m, kx, b+112, int32(-2147483647), fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	fE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fE {
		goto an
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fF
	if fF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	c1 = 496
	if l == 0 {
		goto L
	}
	ky = m.G26
	if l == ky {
		goto ao
	}
	kz = m.G14
	if l == kz {
		goto ao
	}
	kA = m.G5
	if l != kA {
		goto bW
	}
ao:
	kB = m.G26
	fI = base.B2i32(l == kB)
bX:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if fI == 0 {
		goto bY
	}
	if 1073741823 < as {
		goto ap
	}
	fJ = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fJ
	if fJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fK
	fL = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[110])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[111])))
	kD = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, kC, c2, kD)
	a = m.M
	if bo == fK {
		goto bZ
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fM {
		O = bo
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fM + 1
	O = bo
aq:
	kH = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[112])))
	kI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if fQ == 0 {
		goto b0
	}
	kJ = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, O, fP)
	a = m.M
	G = kJ
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	if G != 0 {
		goto b2
	}
	aT = O
	aU = c1
	aV = f
	aW = g
	aX = 0
	goto e
bG:
	jm = m.Env.PyObject_GetItem(m, c, d2)
	a = m.M
	z = jm
	goto bH
ar:
	if 1073741823 < cM {
		bO = bL
		bP = bM
		bl = bN
		goto N
	}
	d8 = cM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		bO = bL
		bP = bM
		bl = bN
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bO = bL
	bP = bM
	bl = bN
	goto N
bJ:
	bK = m.Env.PyObject_GetIter(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	if bK == 0 {
		cc = q
		cd = r
		ce = s
		cf = t
		goto l
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jp)+112))
	if d7 == 0 {
		cc = q
		cd = r
		ce = s
		cf = t
		goto l
	}
	jq = *(*int32)(unsafe.Add(a, uint32(z)))
	bL = bK
	cM = jq
	bM = -1
	bN = d7
	goto ar
bK:
	d5 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	d6 = 0
	bL = z
	cM = d5
	bM = d6
	bN = d6
	goto ar
m:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto as
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eg {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eg + 1
b3:
	eh = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	E = m.Env.PyObject_VectorcallMethod(m, jy, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto at
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ej
	if ej != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	bR = 501
	if E == 0 {
		dp = v
		dq = o
		dr = p
		ds = bR
		dt = g
		goto J
	}
	jz = m.G26
	if E == jz {
		goto au
	}
	jA = m.G14
	if E == jA {
		goto au
	}
	jB = m.G5
	if E != jB {
		goto b4
	}
au:
	jC = m.G26
	em = base.B2i32(E == jC)
b5:
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ep
	if em == ep {
		goto b6
	}
	bS = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS
	if bS == 0 {
		dp = v
		dq = o
		dr = p
		ds = bR
		dt = g
		goto J
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eq + 1
b7:
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jD = m.G9
	jE = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[113])))
	if er == jD {
		goto b8
	}
	jF = m.G10
	if er != jF {
		goto b9
	}
b8:
	jG = Fn8403(m, c, es)
	a = m.M
	ap = jG
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	if ap != 0 {
		goto cb
	}
	et = 0
	S = et
	T = v
	U = b
	V = o
	W = p
	X = bR
	Y = k
	Z = d
	aa = e
	ab = g
	ac = et
	ad = y
	ae = c
	af = j
	goto a
bM:
	cQ = m.T0[bl].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	if cQ != 0 {
		w = cQ
		fn = ao
		goto bO
	}
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto m
	}
	ju = m.G15
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = Fn8200(m, ed, jv)
	a = m.M
	if jw == 0 {
		cc = v
		cd = o
		ce = p
		cf = g
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(cP))) = ec + 1
	bQ = cP
	goto al
bN:
	if d9 <= ao {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(L+ao<<2+16)))
	eb = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eb {
		bQ = cO
		goto al
	}
	ec = eb
	cP = cO
	goto ak
aw:
	S = fl
	T = v
	U = b
	V = o
	W = p
	X = bR
	Y = k
	Z = 0
	aa = e
	ab = g
	ac = fm
	ad = y
	ae = c
	af = j
	goto a
ax:
	fl = 0
	fm = fk
	goto aw
b4:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if el < ek {
		fk = ek
		goto ax
	}
	em = el
	goto b5
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	if e == 0 {
		goto R
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto R
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eD
	if eD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	eE = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[110])))
	cT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[115])))
	jR = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, jQ, cT, jR)
	a = m.M
	if bm == cS {
		goto cc
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eF {
		N = bm
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eF + 1
	N = bm
az:
	jV = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[116])))
	jW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if eJ == 0 {
		goto cd
	}
	jX = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, N, eI)
	a = m.M
	F = jX
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	eK = 502
	if F == 0 {
		cZ = eK
		c0 = N
		goto aA
	}
	eL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eL {
		goto aB
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eM
	if eM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		goto cf
	}
	cZ = 503
	c0 = 0
aA:
	S = 0
	T = v
	U = b
	V = o
	W = p
	X = cZ
	Y = k
	Z = f
	aa = aq
	ab = g
	ac = c0
	ad = y
	ae = c
	af = j
	goto a
b6:
	jN = m.G5
	eB = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < eB {
		goto cg
	}
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(jO))) = eB + 1
cg:
	jP = m.G5
	aq = jP
	goto ay
b9:
	jH = m.Env.PyObject_GetItem(m, c, es)
	a = m.M
	ap = jH
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aE = m.Env.PyObject_VectorcallMethod(m, jJ, b+112, int32(-2147483646), int32(0))
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto aC
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	if aE == cR {
		fk = cR
		goto ax
	}
	ey = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[118])))
	jM = m.Env.PyDict_SetItem(m, bS, jL, aE)
	a = m.M
	if !(ey <= jM) {
		fl = ey
		fm = aE
		goto aw
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ez {
		goto aE
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eA
	if eA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aq = bS
	goto ay
aF:
	cZ = 502
	c0 = 0
	goto aA
cc:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto ch
	}
	jS = m.G20
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_GivenExceptionMatches(m, eG, jT)
	a = m.M
	if jU == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	eH = Fn8169(m, cT)
	a = m.M
	if eH == 0 {
		goto aF
	}
	N = eH
	goto az
cd:
	jY = m.Env.PyObject_GetAttr(m, N, eI)
	a = m.M
	F = jY
	goto ce
cf:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eN + 1
ci:
	eO = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, j0, b+112, int32(-2147483646), int32(0))
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto aG
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if aF != 0 {
		goto cj
	}
	eR = 0
	cW = eR
	cX = 503
	cY = eR
aH:
	S = cW
	T = v
	U = b
	V = o
	W = p
	X = cX
	Y = k
	Z = A
	aa = aq
	ab = g
	ac = cY
	ad = y
	ae = c
	af = j
	goto a
cj:
	eS = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[120])))
	j3 = m.Env.PyDict_SetItem(m, A, j2, aF)
	a = m.M
	if !(eS <= j3) {
		cW = aF
		cX = 503
		cY = eS
		goto aH
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eT {
		goto aI
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eU
	if eU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	eV = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[121])))
	j6 = m.Env.PyDict_SetItem(m, A, j5, aq)
	a = m.M
	if !(eV <= j6) {
		cW = 0
		cX = 503
		cY = eV
		goto aH
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	j8 = m.G10
	if cU == j8 {
		goto aJ
	}
	if j7&536870912 != 0 {
		goto aJ
	}
	j9 = m.G10
	ka = m.Env.PyType_IsSubtype(m, cU, j9)
	a = m.M
	if ka == 0 {
		goto ck
	}
aJ:
	kb = Fn8474(m, A, j)
	a = m.M
	eW = kb
cl:
	eX = 0
	if eX <= eW {
		goto cm
	}
	fh = eX
	fi = 503
	fj = A
cn:
	S = fh
	T = v
	U = b
	V = o
	W = p
	X = fi
	Y = k
	Z = 0
	aa = aq
	ab = g
	ac = fj
	ad = y
	ae = c
	af = j
	goto a
ck:
	kc = Fn8475(m, A, j)
	a = m.M
	eW = kc
	goto cl
cm:
	kd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ke = m.G32
	if kd == ke {
		goto co
	}
	e2 = -2147483647
	bn = F
	e3 = cK
	aG = 0
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = m.Env.PyObject_VectorcallDict(m, bn, e3, e2, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if aG == 0 {
		goto S
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e4 {
		goto S
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e6 {
		goto aK
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e7
	if e7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	e8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e8 {
		goto aL
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = e9
	if e9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aL:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if aH == bV {
		cV = bV
		goto T
	}
	kf = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[103])))
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if fb == 0 {
		goto cq
	}
	kh = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, d, fa)
	a = m.M
	ar = kh
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	if ar == 0 {
		cV = bV
		goto T
	}
	fc = 0
	kj = m.Env.PyObject_SetItem(m, ar, y, aH)
	a = m.M
	if kj < fc {
		cV = fc
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fd {
		goto aM
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fe
	if fe != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q = v
	D = c
	r = o
	s = p
	x = y
	dS = kk
	e = aq
	t = g
	u = j
	goto by
co:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eY {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eY + 1
cs:
	eZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eZ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eZ + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e0 {
		goto aO
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e1
	if e1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aO:
	e2 = 2
	bn = bU
	e3 = b + 112
	aG = bT
	goto cp
T:
	fh = 0
	fi = eK
	fj = cV
	goto cn
cq:
	ki = m.Env.PyObject_GetAttr(m, d, fa)
	a = m.M
	ar = ki
	goto cr
bQ:
	kp = m.Env.PyObject_GetItem(m, w, fr)
	a = m.M
	h = kp
	goto bR
bT:
	ku = m.Env.PyObject_GetItem(m, w, ft)
	a = m.M
	aI = ku
	goto bU
bW:
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fH < fG {
		bC = fG
		goto i
	}
	fI = fH
	goto bX
b:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = gh
	if g == gh {
		goto U
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gj
	if gj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	k3 = m.G26
	if i == k3 {
		goto aP
	}
	k4 = m.G14
	if i == k4 {
		goto aP
	}
	k5 = m.G5
	if i != k5 {
		goto cu
	}
aP:
	k6 = m.G26
	gm = base.B2i32(i == k6)
cv:
	if gm == 0 {
		goto aQ
	}
	gn = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[110])))
	c8 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[115])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, k7, c8, k8)
	a = m.M
	if bu == 0 {
		goto cw
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gp {
		Q = bu
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = gp + 1
	Q = bu
aR:
	lc = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[122])))
	ld = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gt == 0 {
		goto cx
	}
	le = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, Q, gs)
	a = m.M
	at = le
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	gu = 497
	if at != 0 {
		goto cz
	}
	gv = 0
	aT = gv
	aU = gu
	aV = Q
	aW = i
	aX = gv
	goto e
aS:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	P = gg
	i = c7
	goto b
bY:
	bW = b + 92
	if 1073741823 < as {
		P = bW
		i = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	if as == 1073741823 {
		P = bW
		i = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as == 0 {
		gg = bW
		c7 = l
		goto aS
	}
	P = bW
	i = l
	goto b
bZ:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto cA
	}
	kE = m.G20
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, fN, kF)
	a = m.M
	if kG == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	fO = Fn8169(m, c2)
	a = m.M
	if fO == 0 {
		goto L
	}
	O = fO
	goto aq
b0:
	kK = m.Env.PyObject_GetAttr(m, O, fP)
	a = m.M
	G = kK
	goto b1
b2:
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fR {
		goto aT
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fS
	if fS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	kL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kM = m.G32
	if kL == kM {
		goto cB
	}
	aK = 0
	bp = G
	fX = -2147483647
	fY = cK
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	fZ = 0
	H = Fn8159(m, bp, fY, fX, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	if aK == fZ {
		goto V
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f0 {
		goto V
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f1
	if f1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
V:
	f2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f2 {
		goto aU
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f3
	if f3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aU:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	if H == c4 {
		bC = c4
		goto i
	}
	kN = m.G26
	if H == kN {
		goto aV
	}
	kO = m.G14
	if H == kO {
		goto aV
	}
	kP = m.G5
	if H != kP {
		goto cD
	}
aV:
	kQ = m.G26
	f6 = base.B2i32(H == kQ)
cE:
	f7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f7 {
		goto aW
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f8
	if f8 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	if f6 == 0 {
		goto cF
	}
	f9 = b + 92
	ga = m.G14
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < gb {
		P = f9
		i = ga
		goto b
	}
	gc = m.G14
	*(*int32)(unsafe.Add(a, uint32(gc))) = gb + 1
	P = f9
	i = gc
	goto b
cB:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fT {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fT + 1
cG:
	fU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fU {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fU + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fV {
		goto aX
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aX:
	aK = c3
	bp = bX
	fX = 2
	fY = b + 112
	goto cC
cD:
	f4 = 0
	f5 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if f5 < f4 {
		bC = f4
		goto i
	}
	f6 = f5
	goto cE
cF:
	bq = 0
	B = Fn8452(m, h, bq, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	if B == bq {
		bC = bq
		goto i
	}
	kR = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[123])))
	kS = m.G5
	if br != kS {
		goto cI
	}
	kT = m.G5
	kU = m.G14
	if B != kT {
		goto n
	}
	bs = kU
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	ah = bs
cJ:
	ge = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bY = b + 88
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		P = bY
		i = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt + 1
	if bt == 1073741823 {
		P = bY
		i = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt
	if bt != 0 {
		P = bY
		i = ah
		goto b
	}
	gg = bY
	c7 = ah
	goto aS
n:
	c6 = m.Env.PyObject_RichCompare(m, B, br, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	if c6 == 0 {
		bC = bq
		goto i
	}
	ah = c6
	goto cJ
cI:
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kV = m.G25
	if c5 == kV {
		goto n
	}
	kW = m.G27
	if c5 != kW {
		goto cK
	}
	kX = m.G14
	if B == br {
		bs = kX
		goto W
	}
	goto n
cK:
	kY = m.G33
	if c5 != kY {
		goto n
	}
	kZ = m.G14
	if B == br {
		bs = kZ
		goto W
	}
	k0 = m.G26
	k1 = m.G14
	k2 = m.Env.PyUnicode_Equal(m, B, br)
	a = m.M
	if k2 != 0 {
		goto cL
	}
	gd = k0
cM:
	bs = gd
	goto W
cL:
	gd = k1
	goto cM
cu:
	gk = 0
	gl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if gk <= gl {
		gm = gl
		goto cv
	}
	aR = 497
	aS = gk
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gZ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gZ + 1
cN:
	g0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lw = m.G9
	lx = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[124])))
	if g0 == lw {
		goto cO
	}
	ly = m.G10
	if g0 != ly {
		goto cP
	}
cO:
	lz = Fn8403(m, w, g1)
	a = m.M
	au = lz
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	if au != 0 {
		goto cR
	}
	g2 = 0
	aO = g2
	aP = f
	aQ = g2
	goto g
aQ:
	bv = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[125])))
	li = m.Env.PyDict_SetItem(m, aJ, lh, h)
	a = m.M
	if bv <= li {
		goto cS
	}
	aR = 498
	aS = bv
	goto f
aZ:
	gC = 0
	aT = gC
	aU = gB
	aV = f
	aW = i
	aX = gC
	goto e
a0:
	gB = 497
	goto aZ
cw:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cT
	}
	k9 = m.G20
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gq, la)
	a = m.M
	if lb == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	gr = Fn8169(m, c8)
	a = m.M
	if gr == 0 {
		goto a0
	}
	Q = gr
	goto aR
cx:
	lf = m.Env.PyObject_GetAttr(m, Q, gs)
	a = m.M
	at = lf
	goto cy
cz:
	gw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gw {
		goto a1
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gx
	if gx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a1:
	gy = m.Env.PyObject_HasAttrWithError(m, at, h)
	a = m.M
	if gy == -1 {
		gB = gu
		goto aZ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gz {
		goto a2
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gA
	if gA != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if gy != 0 {
		goto aQ
	}
	aM = h
	goto o
cS:
	bZ = 499
	c9 = m.Env.PyDict_Size(m, j)
	a = m.M
	if c9 == -1 {
		aR = bZ
		aS = bv
		goto f
	}
	b0 = c9
	bw = b + 127
cU:
	lj = m.G1
	gD = 100
	gE = base.I32_div_s(b0, gD)
	gF = b0 - gE*gD
	gG = gF >> 31
	b1 = gF ^ gG - gG
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(lj+459168+b1<<1))))
	*(*uint16)(unsafe.Add(a, uint32(bw+-3))) = uint16(lk)
	gH = bw + -2
	if 198 < uint32(b0+99) {
		b0 = gE
		bw = gH
		goto cU
	}
	gI = bw + -3
	ll = base.B2i32(uint32(b1) < 10)
	if uint32(b1) < 10 {
		goto cV
	}
	da = gI
cW:
	gJ = b + 126 - da
	if -1 < c9 {
		b2 = da
		I = gJ
		goto cX
	}
	if uint32(b1) < 10 {
		goto cY
	}
	db = bw + -4
cZ:
	lm = 45
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(lm)
	b2 = db
	I = gJ + 1
cX:
	if I == 1 {
		goto c0
	}
	gK = 0
	if gK < I {
		goto c1
	}
	b3 = gK
c2:
	aL = m.Env.PyUnicode_New(m, b3, int32(127))
	a = m.M
	if aL != 0 {
		goto c3
	}
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gL
	aR = bZ
	aS = gL
	goto f
cV:
	da = gH
	goto cW
cY:
	db = gI
	goto cZ
a3:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[126])))
	b9 = m.Env.PyUnicode_Concat(m, lv, bx)
	a = m.M
	if b9 == 0 {
		aR = bZ
		aS = bv
		goto f
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gV {
		goto a4
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gW
	if gW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a4:
	gX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gX {
		aM = b9
		goto o
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gY
	if gY != 0 {
		aM = b9
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aM = b9
	goto o
c0:
	lt = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	dg = m.Env.PyUnicode_FromOrdinal(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	if dg == 0 {
		aR = bZ
		aS = bv
		goto f
	}
	bx = dg
	goto a3
c3:
	b4 = b3 - I
	gM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if gM&32 == 0 {
		goto c4
	}
	if gM&64 != 0 {
		goto c5
	}
	gN = 28
c6:
	b5 = aL + gN
c7:
	if b4 < 1 {
		goto a5
	}
	if b4 == 0 {
		goto a5
	}
	base.MemoryFill(m, b5, int32(32), b4)
a5:
	if I < 1 {
		goto a6
	}
	gO = I & 3
	if uint32(I) < 4 {
		dd = 0
		goto c8
	}
	b6 = 0
c9:
	b7 = b5 + b4 + b6
	b8 = b2 + b6
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(lo)
	gP = 1
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b8+gP))))
	*(*uint8)(unsafe.Add(a, uint32(b7+gP))) = uint8(lp)
	gQ = 2
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(b8+gQ))))
	*(*uint8)(unsafe.Add(a, uint32(b7+gQ))) = uint8(lq)
	gR = 3
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(b8+gR))))
	*(*uint8)(unsafe.Add(a, uint32(b7+gR))) = uint8(lr)
	dc = b6 + 4
	if I&2147483644 != dc {
		b6 = dc
		goto c9
	}
	if gO == 0 {
		goto a6
	}
	dd = dc
c8:
	de = b5 + (dd + b3 - I)
	df = b2 + dd
	gS = gO
da:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(ls)
	gT = 1
	gU = gS + -1
	if gU != 0 {
		de = de + gT
		df = df + gT
		gS = gU
		goto da
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	bx = aL
	goto a3
c1:
	b3 = I
	goto c2
c4:
	ln = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	b5 = ln
	goto c7
c5:
	gN = 20
	goto c6
cP:
	lA = m.Env.PyObject_GetItem(m, w, g1)
	a = m.M
	au = lA
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aN = m.Env.PyObject_VectorcallMethod(m, lC, b+112, int32(-2147483646), int32(0))
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g3 {
		goto a7
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g4
	if g4 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g5 {
		goto a8
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g6
	if g6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a8:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	if aN == 0 {
		hR = by
		hS = 0
		goto ai
	}
	g7 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[110])))
	dh = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[115])))
	lE = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, lD, dh, lE)
	a = m.M
	if bz == 0 {
		goto db
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g8 + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bz
	av = bz
dd:
	lI = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[127])))
	lJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if hb == 0 {
		goto de
	}
	lK = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, av, ha)
	a = m.M
	R = lK
df:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	if R == 0 {
		goto h
	}
	hc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hc {
		goto a9
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hd
	if hd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a9:
	aw = m.Env.PyDict_Copy(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	if aw == 0 {
		goto h
	}
	lM = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[128])))
	lN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(lN)+64))
	if hf == 0 {
		goto dg
	}
	lO = m.G1
	lP = m.Env.Py_EnterRecursiveCall(m, lO+14230)
	a = m.M
	if lP != 0 {
		goto h
	}
	hg = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, R, he, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hg != 0 {
		dk = hg
		goto ba
	}
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ != 0 {
		goto h
	}
	lR = m.G1
	lS = m.G24
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetString(m, lT, lR+53462)
	a = m.M
	aO = by
	aP = aN
	aQ = 0
	goto g
db:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto bb
	}
	lF = m.G20
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_GivenExceptionMatches(m, g9, lG)
	a = m.M
	if lH != 0 {
		goto dh
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = di
	aO = di
	aP = aN
	aQ = di
	goto g
bb:
	dj = Fn8169(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	if dj == 0 {
		goto h
	}
	av = dj
	goto dd
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
de:
	lL = m.Env.PyObject_GetAttr(m, av, ha)
	a = m.M
	R = lL
	goto df
ba:
	hi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hi {
		goto bc
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hj
	if hj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hk {
		goto bd
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hl
	if hl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bd:
	bA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	if bA != 0 {
		goto di
	}
	aO = by
	aP = aN
	aQ = dk
	goto g
dg:
	hh = m.Env.PyObject_Call(m, R, he, aw)
	a = m.M
	if hh == 0 {
		goto h
	}
	dk = hh
	goto ba
di:
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = dk
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = aN
	hm = 0
	lU = m.Env.PyDict_SetItem(m, j, aM, bA)
	a = m.M
	if !(hm <= lU) {
		hR = 0
		hS = hm
		goto ai
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hn {
		goto be
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ho
	if ho != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
be:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v = w
	L = lV
	o = aJ
	p = aM
	g = i
	ao = fn
	goto bL
bC:
	lZ = m.Env.PyObject_GetAttr(m, d, hs)
	a = m.M
	ai = lZ
	goto bD
bE:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[129])))
	aj = Fn8447(m, ai, l9, b+108, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	if aj == 0 {
		cg = q
		ch = D
		ci = r
		cj = s
		ck = x
		cl = dm
		cm = ca
		cn = e
		co = t
		cp = u
		goto p
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hv {
		goto bf
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hw
	if hw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bf:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dn
	J = D
X:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	ma = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mc = Fn8446(m, aj, ma, b+104, cb, b+88, mb)
	a = m.M
	switch mc + 1 {
	case 0:
		aY = dn
		aZ = q
		a0 = J
		a1 = b
		a2 = r
		a3 = s
		a4 = x
		a5 = 505
		a6 = aj
		a7 = cb
		a8 = e
		a9 = t
		ba = u
		bb = cb
		goto G
	case 1:
		goto dj
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto Y
	}
	hx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hx {
		goto Y
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hy
	if hy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	hz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hz {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hz + 1
dk:
	md = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[103])))
	me = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if hB == 0 {
		goto dl
	}
	mf = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, d, hA)
	a = m.M
	ax = mf
dm:
	if ax != 0 {
		goto dn
	}
	do = 0
bg:
	aY = dn
	aZ = q
	a0 = C
	a1 = b
	a2 = r
	a3 = s
	a4 = x
	a5 = 506
	a6 = aj
	a7 = 0
	a8 = e
	a9 = t
	ba = u
	bb = do
	goto G
dj:
	hM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hM {
		goto bh
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hN
	if hN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bh:
	hO = m.G5
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < hP {
		bc = hO
		bd = q
		be = J
		aC = b
		bf = r
		bg = s
		bh = x
		bi = e
		bj = t
		bk = u
		goto ad
	}
	hQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hP + 1
	bc = hQ
	bd = q
	be = J
	aC = b
	bf = r
	bg = s
	bh = x
	bi = e
	bj = t
	bk = u
	goto ad
dl:
	mg = m.Env.PyObject_GetAttr(m, d, hA)
	a = m.M
	ax = mg
	goto dm
do:
	hK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hK {
		J = C
		goto X
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hL
	if hL != 0 {
		J = C
		goto X
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	J = C
	goto X
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	mh = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	mi = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if ak == 0 {
		do = ax
		goto bg
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hC {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hC + 1
dp:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[131])))
	bB = m.Env.PyObject_VectorcallMethod(m, mk, b+112, int32(-2147483647), ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	hD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hD {
		goto bi
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hE
	if hE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bj:
	hH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hH {
		goto bk
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hI
	if hI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bk:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hJ
	if bB != 0 {
		goto do
	}
	do = hJ
	goto bg
}
func Fn10522(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, hj, b, hk, cy, hl, hm, hn, cz, cA, bi, A, cB, cC, cD, cE int32
	var cF, cG, bM, ho, hp, hq, hr, bN, cH, bO, cI, hs, bP, ht, bQ, hu int32
	var cJ, bR, cK, cL, bS, cM, cN, bT, g, aM, cO, cP, bU, hv, hw, ar int32
	var bj, aa, hx, hy, cQ, cR, hz, cS, cT, bV, aN, hA, hB, bW, bk, bX int32
	var bY, bl, bm, bZ, bn, b0, b1, hC, hD, cU, cV, bo, hE, bp, cW, cX int32
	var hF, cY, cZ, hG, b2, c0, hH, c1, hI, c2, c3, c4, b3, c5, hJ, hK int32
	var hL, c6, b4, hM, c7, c8, hN, c9, bq, hO, hP, da, aO, db, dc, dd int32
	var de, hQ, hR, df, hS, hT, hU, hV, dg, b5, hW, hX, hY, hZ, b6, h0 int32
	var h1, dh, di, h2, h3, n, b7, dj, h4, dk, h5, b8, f, h6, br, h7 int32
	var h8, h9, ia, as, dl, dm, dn, ib, ic, id, do, dp, ab, ie, ig, ac int32
	var dq, dr, ds, ih, ii, ij, dt, du, ad, ik, il, ae, dv, dw, dx, im int32
	var in, io, dy, dz, aP, B, ip, iq, af, dA, ir, is, it, dB, dC, iu int32
	var iv, C, dD, dE, dF, dG, iw, dH, ix, iy, dI, b9, dJ, dK, iz, iA int32
	var D, dL, dM, dN, dO, iB, dP, iC, iD, dQ, aQ, dR, dS, at, ca, iE int32
	var iF, E, iG, dT, iH, dU, iI, iJ, F, dV, dW, iK, iL, G, dX, dY int32
	var iM, iN, o, iO, dZ, iP, d0, iQ, iR, d1, d2, d3, d4, d5, iS, cb int32
	var iT, iU, iV, iW, iX, aR, iY, iZ, d6, i0, H, cc, i1, d7, au, d8 int32
	var d9, i2, i3, i4, ea, eb, ec, ed, aS, bs, i5, i6, I, ee, i7, ef int32
	var i8, eg, i9, ja, J, eh, ei, jb, jc, av, jd, je, aT, bt, ej, ek int32
	var el, em, en, eo, ep, eq, jf, er, jg, jh, ji, jj, jk, aU, aV, cd int32
	var jl, jm, jn, bu, es, et, eu, jo, jp, jq, jr, js, aw, bv, bw, jt int32
	var ju, K, jv, ev, jw, ew, jx, jy, ag, ex, ey, ax, jz, jA, jB, ez int32
	var eA, eB, eC, bx, jC, jD, jE, aW, L, jF, jG, ah, eD, jH, jI, jJ int32
	var eE, eF, jK, jL, N, eG, eH, eI, eJ, eK, jM, eL, jN, jO, eM, ce int32
	var eN, eO, jP, jQ, O, eP, eQ, eR, eS, jR, eT, jS, jT, eU, aX, eV int32
	var eW, ay, jU, jV, P, eX, jW, eY, jX, eZ, jY, jZ, Q, e0, e1, e2 int32
	var j0, j1, ai, e3, e4, j2, j3, p, e5, j4, e6, j5, e7, j6, j7, e8 int32
	var e9, fa, fb, fc, j8, cf, j9, ka, l, kb, kc, kd, aY, ke, kf, fd int32
	var kg, R, cg, kh, fe, az, ff, ki, kj, kk, fg, fh, fi, fj, by, bz int32
	var kl, km, S, kn, fk, ko, fl, kp, kq, aj, fm, fn, kr, ks, aZ, fo int32
	var bA, fp, fq, fr, fs, bB, ft, fu, ch, kt, ku, T, kv, kw, U, kx int32
	var fv, ky, fw, kz, kA, fx, fy, fz, fA, fB, fC, kB, fD, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, fE, fF, fG, fH, fI, fJ, fK, a0, q, kK, kL int32
	var kM, kN, kO, bC, fL, fM, fN, kP, kQ, kR, kS, kT, aA, bD, bE, kU int32
	var kV, V, kW, fO, kX, fP, kY, kZ, ak, fQ, fR, aB, k0, k1, k2, fS int32
	var fT, fU, fV, bF, k3, k4, k5, k6, k7, W, ci, cj, k8, fW, k9, fX int32
	var la, lb, al, fY, fZ, a1, f0, lc, ld, le, f1, f2, lf, lg, X, ck int32
	var lh, f3, li, f4, lj, lk, am, f5, f6, an, f7, ll, lm, ln, f8, f9 int32
	var bG, cl, lo, h, lp, lq, ao, cm, lr, ga, aC, gb, ls, lt, lu, gc int32
	var gd, ge, gf, gg, a2, lv, lw, lx, ly, ap, gh, lz, cn, gi, lA, lB int32
	var lC, gj, gk, a3, lD, lE, lF, lG, Y, gl, lH, lI, co, gm, cp, gn int32
	var lJ, lK, lL, gp, gq, aD, gr, cq, gs, lM, lN, lO, gt, gu, a4, lP int32
	var lQ, lR, lS, aq, gv, lT, cr, gw, lU, lV, lW, gx, gy, aE, gz, gA int32
	var lX, lY, lZ, gB, gC, l1, l2, l3, gD, c, d, e, gE, gF, gG, gH int32
	var cs, r, s, a5, a6, a7, gI, aF, aG, aH, aI, aJ, l4, l5, l6, gJ int32
	var t, u, gK, a8, a9, ba, bb, bc, bd, be, bf, bg, l7, l8, l9, Z int32
	var gL, gM, gN, gO, gP, ct, cu, gQ, gR, ma, mb, mc, cv, gS, gT, gU int32
	var bh, i, j, gV, gW, gX, bH, v, aK, w, x, aL, y, z, bI, gY int32
	var gZ, bJ, g0, g1, bK, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, md, he, me, mf, cw, hf, bL, mg, hg, hh, mh, mi, mj, mk, ml int32
	var mm, hi, cx int32
	_, _, _, _ = hs, lz, lH, lT
	k = 0
	hj = m.G0
	b = hj - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	hk = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[132])))
	if cy == k {
		goto aL
	}
	if cy == l0 {
		cx = k
		goto z
	}
	hl = m.G1
	hm = m.G6
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+106646)
	a = m.M
	cx = -1
z:
	m.G0 = b + 288
	return cx
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cz + 1
aM:
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[132]))) = l0
	bi = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[133]))) = bi
	A = 1
	if bi == 0 {
		bh = A
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cB + 1
aN:
	cC = m.G1
	cD = m.Env.PyImport_AddModuleRef(m, cC+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[134]))) = cD
	if cD == 0 {
		bh = A
		goto h
	}
	cE = m.G1
	cF = m.Env.PyImport_AddModuleRef(m, cE+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[135]))) = cF
	if cF == 0 {
		bh = A
		goto h
	}
	cG = 0
	bM = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[132])))
	hp = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[134])))
	hq = m.Env.PyObject_SetAttrString(m, ho, bM+88977, hp)
	a = m.M
	if hq < cG {
		i = cG
		j = A
		goto b
	}
	hr = m.G7
	bN = *(*int32)(unsafe.Add(a, uint32(hr)))
	if bN&-65536 == 51314688 {
		goto A
	}
	cH = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bN) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bN)>>(uint(cH)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bO + 80889
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO + 58431
	cI = b + 80
	hs = m.Env.PyOS_snprintf(m, cI, int32(200), bO+79963, b+cH)
	a = m.M
	bP = 0
	ht = m.Env.PyErr_WarnEx(m, bP, cI, int32(1))
	a = m.M
	if bP <= ht {
		goto A
	}
	gV = bP
	gW = 1
	gX = 0
aO:
	bH = 0
	v = gV
	aK = gW
	w = gX
	x = bH
	aL = bH
	y = bH
	z = bH
i:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bI == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gY {
		goto o
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gZ
	if gZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bJ == 0 {
		goto p
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g0 {
		goto p
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g1
	if g1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
p:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bK == 0 {
		goto q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g2 {
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g3
	if g3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g4 {
		goto r
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g5
	if g5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g6 {
		goto s
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g7
	if g7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto t
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ha {
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hb
	if hb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	hc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hc {
		goto v
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hd
	if hd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	md = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[132])))
	if he == 0 {
		goto aP
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[133])))
	if aL^1|base.B2i32(mf == 0) != 0 {
		bL = he
		goto aQ
	}
	cw = m.G1
	Fn10533(m, cw+80884, aK, cw+3392)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[132])))
	if hf == 0 {
		goto e
	}
	bL = hf
aQ:
	mg = m.G1
	*(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[132]))) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hg {
		goto e
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hh
	if hh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
e:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[132])))
	if mm != 0 {
		goto aR
	}
	hi = -1
aS:
	cx = hi
	goto z
b:
	gV = i
	gW = j
	gX = 0
	goto aO
h:
	i = 0
	j = bh
	goto b
A:
	bQ = 0
	hu = m.G1
	cJ = m.Env.PyTuple_New(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[136]))) = cJ
	if cJ == bQ {
		i = bQ
		j = A
		goto b
	}
	bR = 0
	cK = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, cK+107829, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[137]))) = cL
	if cL == bR {
		i = bR
		j = A
		goto b
	}
	bS = 0
	cM = m.G1
	cN = m.Env.PyUnicode_FromStringAndSize(m, cM+107829, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[138]))) = cN
	if cN == bS {
		i = bS
		j = A
		goto b
	}
	bT = 0
	g = m.Env.PyBytes_FromStringAndSize(m, bT, int32(1248))
	a = m.M
	if g == bT {
		i = bT
		j = A
		goto b
	}
	aM = g + 16
	cO = 0
	cP = cO
	bU = cO
aT:
	hv = m.G1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv+595664+bU))))
	ar = cP
	bj = hw | 65280
	aa = bU + 1
aU:
	if bj&1 == 0 {
		goto aV
	}
	hx = m.G1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+595664+aa))))
	*(*uint8)(unsafe.Add(a, uint32(aM+ar))) = uint8(hy)
	cQ = 1
	bl = ar + cQ
	bm = aa + cQ
aW:
	if 1248 <= uint32(bl) {
		goto aX
	}
	if bj&512 == 0 {
		cP = bl
		bU = bm
		goto aT
	}
	ar = bl
	bj = int32(uint32(bj) >> 1)
	aa = bm
	goto aU
aX:
	if bm != 985 {
		goto aY
	}
	bZ = 0
	bn = bZ
	b0 = bZ
	b1 = bZ
aZ:
	hC = m.G1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC+595360+bn))))
	cU = hD & 127
	cV = 0
	bo = m.Env.PyUnicode_DecodeUTF8(m, aM+b0, cU, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	if bo == cV {
		bp = bo
		goto B
	}
	if uint32(b1) < 15 {
		bp = bo
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bp = hE
B:
	if bp != 0 {
		goto a0
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	i = 0
	j = 1
	goto b
aV:
	cR = aa + 2
	hz = m.G1
	cS = hz + 595664 + aa
	cT = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	bV = cT & 255
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cS+1))))
	if cT <= -1 {
		goto a1
	}
	bW = cR
	bk = aN
	bX = bV
D:
	bY = bk + 3
	if bY == 0 {
		goto a2
	}
	base.MemoryCopy(m, aM+ar, aM+(ar-(bX+bk))+-3, bY)
a2:
	bl = bY + ar
	bm = bW
	goto aW
a1:
	if !(base.I32_extend8_s(aN) < 0) {
		bW = cR
		bk = aN & 31
		bX = aN<<2&384 + bV
		goto D
	}
	hA = m.G1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA+595664+aa+2))))
	bW = aa + 3
	bk = hB
	bX = aN<<7&16256 + bV
	goto D
E:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = 0
	j = gU
	goto b
aY:
	ma = m.G1
	mb = m.G6
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	m.Env.PyErr_SetString(m, mc, ma+78467)
	a = m.M
	cv = 1
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gS {
		i = 0
		j = cv
		goto b
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gT
	if gT != 0 {
		i = 0
		j = cv
		goto b
	}
	gU = cv
	goto E
a3:
	hG = m.G1
	b2 = aM + cY
	c0 = m.Env.PyBytes_FromStringAndSize(m, b2, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[139]))) = c0
	if c0 == 0 {
		goto w
	}
	hH = m.G1
	c1 = m.Env.PyBytes_FromStringAndSize(m, b2+32, int32(270))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[140]))) = c1
	if c1 == 0 {
		goto w
	}
	hI = m.G1
	c2 = m.Env.PyBytes_FromStringAndSize(m, b2+302, int32(87))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[141]))) = c2
	if c2 == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		goto F
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	b3 = 112
a4:
	c5 = 1
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+1020132+b3)))
	hL = m.Env.PyObject_Hash(m, hK)
	a = m.M
	if hL == -1 {
		bh = c5
		goto h
	}
	c6 = b3 + 4
	if c6 != 416 {
		b3 = c6
		goto a4
	}
	b4 = 0
	hM = m.G1
	c7 = m.Env.PyLong_FromLong(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[142]))) = c7
	if c7 == b4 {
		i = b4
		j = c5
		goto b
	}
	c8 = 1
	hN = m.G1
	c9 = m.Env.PyLong_FromLong(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[143]))) = c9
	if c9 == 0 {
		bh = c8
		goto h
	}
	bq = 0
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO != 0 {
		Z = bq
		goto f
	}
	hP = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hP
	da = 1
	aO = m.Env.PyTuple_Pack(m, da, b)
	a = m.M
	if aO == 0 {
		goto a5
	}
	db = m.G1
	dc = Fn10523(m, 0, db+877232, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[144]))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dd {
		df = dc
		goto a6
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = de
	if de != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[144])))
	df = hR
a6:
	if df != 0 {
		goto a8
	}
a5:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS != 0 {
		gL = bq
		gM = da
		goto G
	}
a8:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT != 0 {
		Z = bq
		goto f
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[145])))
	if hV == 0 {
		goto H
	}
	dg = 0
	b5 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[132])))
	hX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[146])))
	hY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[147])))
	hZ = m.Env.PyObject_SetAttr(m, hW, hX, hY)
	a = m.M
	if dg <= hZ {
		goto H
	}
	gN = 0
	gO = 1
	gP = dg
a9:
	ct = 0
	v = gN
	aK = gO
	w = gP
	x = ct
	aL = 1
	y = ct
	z = ct
	goto i
a0:
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(hF+1020132+bn+112))) = bp
	cY = b0 + cU
	cZ = b1 + 1
	if cZ != 73 {
		bn = bn + 4
		b0 = cY
		b1 = cZ
		goto aZ
	}
	goto a3
w:
	cu = 1
	gQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gQ {
		i = 0
		j = cu
		goto b
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gR
	if gR != 0 {
		i = 0
		j = cu
		goto b
	}
	gU = cu
	goto E
G:
	gN = gL
	gO = gM
	gP = 0
	goto a9
f:
	gL = Z
	gM = 1
	goto G
H:
	b6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b6 == 0 {
		Z = bq
		goto f
	}
	h0 = m.G1
	h1 = m.Env.PyDict_GetItemString(m, b6, h0+80889)
	a = m.M
	if h1 != 0 {
		goto ba
	}
	dh = 0
	di = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[132])))
	h3 = m.Env.PyDict_SetItemString(m, b6, di+80889, h2)
	a = m.M
	if h3 < dh {
		Z = dh
		goto f
	}
ba:
	n = m.G1
	b7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151]))) = n + 1020532
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152]))) = n + 1020496
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153]))) = n + 1020456
	dj = 0
	h4 = Fn10524(m)
	a = m.M
	if h4 < dj {
		Z = dj
		goto f
	}
	dk = 0
	h5 = Fn10525(m)
	a = m.M
	if h5 < dk {
		Z = dk
		goto f
	}
	b8 = 0
	f = 1
	h6 = Fn10526(m)
	a = m.M
	if b8 <= h6 {
		goto bb
	}
	gE = b8
	gF = 1
	gG = 0
	gH = f
bc:
	cs = 0
	v = gE
	aK = gF
	w = gG
	x = cs
	aL = gH
	y = cs
	z = cs
	goto i
j:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10537(m, aP, l7, l8, l9)
	a = m.M
	v = bc
	aK = bd
	w = 0
	x = be
	aL = f
	y = bf
	z = bg
	goto i
k:
	bc = a8
	bd = a9
	be = ba
	bf = 0
	bg = bb
	goto j
c:
	gK = 0
	a8 = t
	a9 = u
	ba = gK
	bb = gK
	goto k
I:
	t = 0
	u = gJ
	goto c
g:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10537(m, aW, l4, l5, l6)
	a = m.M
	v = aF
	aK = aG
	w = aH
	x = aI
	aL = f
	y = aJ
	z = 0
	goto i
l:
	gI = 0
	aF = a5
	aG = a6
	aH = a7
	aI = gI
	aJ = gI
	goto g
d:
	a5 = r
	a6 = s
	a7 = 0
	goto l
bb:
	br = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ia
	as = Fn10527(m, b+80, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	dl = 2
	if as == 0 {
		c = b8
		d = dl
		e = f
		goto a
	}
	dm = 0
	dn = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[133])))
	ic = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[158])))
	id = m.Env.PyDict_SetItem(m, ib, ic, as)
	a = m.M
	if id < dm {
		c = dm
		d = dl
		e = f
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
J:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[159])))
	ac = Fn10528(m, ig, ab, ab, ab, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	dq = 12
	if ac == ab {
		c = ab
		d = dq
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	dr = 0
	ds = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[133])))
	ii = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[159])))
	ij = m.Env.PyDict_SetItem(m, ih, ii, ac)
	a = m.M
	if ij < dr {
		c = dr
		d = dq
		e = f
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		goto K
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = du
	if du != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[160])))
	ae = Fn10528(m, il, ad, ad, ad, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	dv = 13
	if ae == ad {
		c = ad
		d = dv
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	dw = 0
	dx = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[133])))
	in = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[160])))
	io = m.Env.PyDict_SetItem(m, im, in, ae)
	a = m.M
	if io < dw {
		c = dw
		d = dv
		e = f
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10529(m, aP, b+76, b+68, b+64)
	a = m.M
	B = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[161])))
	af = Fn10528(m, iq, B, B, B, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	if af == B {
		goto M
	}
	dA = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[133])))
	is = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[162])))
	it = m.Env.PyDict_SetItem(m, ir, is, af)
	a = m.M
	if it < 0 {
		goto M
	}
	dB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dB {
		goto N
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dC
	if dC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[162])))
	C = Fn10530(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	dD = 23
	if C == 0 {
		gJ = dD
		goto I
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[163])))
	dG = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[146])))
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iw)+76))
	if dH == 0 {
		goto bd
	}
	ix = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, C, dG, dF)
	a = m.M
	dI = ix
be:
	b9 = 0
	if dI < b9 {
		t = b9
		u = dD
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[162])))
	D = Fn10530(m, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	dL = 24
	if D == 0 {
		t = b9
		u = dL
		goto c
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[164])))
	dO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[165])))
	iB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if dP == 0 {
		goto bf
	}
	iC = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, D, dO, dN)
	a = m.M
	dQ = iC
bg:
	aQ = 0
	if dQ < aQ {
		bc = aQ
		bd = dL
		be = aQ
		bf = aQ
		bg = aQ
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto P
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dS
	if dS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10529(m, at, b+60, b+56, b+52)
	a = m.M
	ca = 0
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[166])))
	E = Fn10530(m, iF)
	a = m.M
	if E == ca {
		aU = ca
		aV = ca
		goto n
	}
	iG = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[167])))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dU == 0 {
		goto bh
	}
	iI = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, E, dT)
	a = m.M
	F = iI
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	if F != 0 {
		goto bj
	}
	aU = 0
	aV = E
n:
	Fn10521(m, aV)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn10521(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	jl = m.G17
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = Fn10532(m, at, jm)
	a = m.M
	if jn == cd {
		goto bk
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at)+88))
	es = 0
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = es
	if bu == es {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
x:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10537(m, at, jo, jp, jq)
	a = m.M
bl:
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[162])))
	aw = Fn10530(m, js)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	bv = 31
	bw = 0
	if aw == bw {
		t = bw
		u = bv
		goto c
	}
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[160])))
	K = Fn10530(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if K == 0 {
		t = bw
		u = bv
		goto c
	}
	jv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[168])))
	jw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if ew == 0 {
		goto bm
	}
	jx = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, K, ev)
	a = m.M
	ag = jx
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	if ag == 0 {
		t = bw
		u = bv
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[163])))
	jB = m.Env.PyObject_SetItem(m, ag, jA, aw)
	a = m.M
	if jB < ax {
		bc = ax
		bd = bv
		be = ax
		bf = ax
		bg = ax
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	jC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10521(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	jD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10521(m, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	jE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10521(m, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
bo:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10529(m, aW, b+64, b+68, b+76)
	a = m.M
	L = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[169])))
	ah = Fn10528(m, jG, L, L, L, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == L {
		goto T
	}
	eD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[133])))
	jI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[170])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, ah)
	a = m.M
	if jJ < 0 {
		goto T
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eE {
		goto U
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eF
	if eF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[170])))
	N = Fn10530(m, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	eG = 40
	if N != 0 {
		goto bp
	}
	eH = 0
	a5 = eH
	a6 = eG
	a7 = eH
	goto l
a:
	gE = c
	gF = d
	gG = 0
	gH = e
	goto bc
bq:
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10537(m, ay, l1, l2, l3)
	a = m.M
	gD = 0
	a5 = gD
	a6 = 43
	a7 = gD
	goto l
V:
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[170])))
	W = Fn10530(m, k7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	ci = 51
	cj = 0
	if W == cj {
		c = cj
		d = ci
		e = f
		goto a
	}
	k8 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[171])))
	k9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fX == 0 {
		goto br
	}
	la = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, W, fW)
	a = m.M
	al = la
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	if al == 0 {
		c = cj
		d = ci
		e = f
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fY {
		goto W
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fZ
	if fZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	f0 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[133])))
	ld = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[171])))
	le = m.Env.PyDict_SetItem(m, lc, ld, al)
	a = m.M
	if le < a1 {
		c = a1
		d = ci
		e = f
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f1 {
		goto X
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f2
	if f2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[170])))
	X = Fn10530(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	ck = 52
	if X == 0 {
		c = a1
		d = ck
		e = f
		goto a
	}
	lh = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[172])))
	li = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if f4 == 0 {
		goto bt
	}
	lj = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, X, f3)
	a = m.M
	am = lj
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if am == 0 {
		c = a1
		d = ck
		e = f
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto Y
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	f7 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[133])))
	lm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[172])))
	ln = m.Env.PyDict_SetItem(m, ll, lm, am)
	a = m.M
	if ln < an {
		v = an
		aK = ck
		w = an
		x = an
		aL = f
		y = an
		z = an
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f8 {
		goto Z
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f9
	if f9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	cl = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lo
	h = 1
	lp = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[162])))
	lq = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[173])))
	ao = Fn10528(m, lp, b+80, h, lq, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	cm = 60
	if ao == bG {
		c = bG
		d = cm
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	lr = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[154])))
	aC = Fn10535(m, ao, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	if aC == 0 {
		c = bG
		d = cm
		e = h
		goto a
	}
	gb = 0
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[133])))
	lu = m.Env.PyDict_SetItem(m, lt, ga, aC)
	a = m.M
	if lu < gb {
		c = gb
		d = cm
		e = h
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gc {
		goto aa
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gd
	if gd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gf {
		goto ab
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gg
	if gg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	a2 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[156])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[164])))
	lx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[133])))
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[174])))
	ap = Fn10538(m, a2+877184, lv, lw, lx, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	gh = 63
	if ap == 0 {
		c = ge
		d = gh
		e = h
		goto a
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	cn = 0
	gi = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[133])))
	lB = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[156])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, ap)
	a = m.M
	if lC < cn {
		c = cn
		d = gh
		e = h
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	a3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[155])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[164])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[133])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[175])))
	Y = Fn10538(m, a3+877200, lD, lE, lF, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	gl = 71
	if Y == 0 {
		c = cn
		d = gl
		e = h
		goto a
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	lI = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = co
	gm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gm + 1
bv:
	cp = 0
	gn = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[133])))
	lK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[155])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, Y)
	a = m.M
	if lL < cp {
		c = cp
		d = gl
		e = h
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gp {
		goto ad
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gq
	if gq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ad:
	aD = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	gr = 91
	if aD == 0 {
		c = cp
		d = gr
		e = h
		goto a
	}
	cq = 0
	gs = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[133])))
	lN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[177])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, aD)
	a = m.M
	if lO < cq {
		c = cq
		d = gr
		e = h
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ae:
	a4 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[157])))
	lQ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[164])))
	lR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[133])))
	lS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[178])))
	aq = Fn10538(m, a4+877216, lP, lQ, lR, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	gv = 94
	if aq == 0 {
		c = cq
		d = gv
		e = h
		goto a
	}
	lT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	cr = 0
	gw = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[133])))
	lV = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[157])))
	lW = m.Env.PyDict_SetItem(m, lU, lV, aq)
	a = m.M
	if lW < cr {
		c = cr
		d = gv
		e = h
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gx {
		goto af
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gy
	if gy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	aE = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE == 0 {
		Z = cr
		goto f
	}
	gz = 0
	gA = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[133])))
	lY = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[179])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aE)
	a = m.M
	if lZ < gz {
		Z = gz
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto e
ag:
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[170])))
	aA = Fn10530(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	bD = 48
	bE = 0
	if aA == bE {
		r = bE
		s = bD
		goto d
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[160])))
	V = Fn10530(m, kV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	if V == 0 {
		r = bE
		s = bD
		goto d
	}
	kW = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[168])))
	kX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fP == 0 {
		goto bw
	}
	kY = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, V, fO)
	a = m.M
	ak = kY
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	if ak == 0 {
		r = bE
		s = bD
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		goto ah
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[180])))
	k2 = m.Env.PyObject_SetItem(m, ak, k1, aA)
	a = m.M
	if k2 < aB {
		aF = aB
		aG = bD
		aH = aB
		aI = aB
		aJ = aB
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fS {
		goto ai
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fT
	if fT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fU {
		goto aj
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fV
	if fV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aj:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10521(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10521(m, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10521(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	goto V
m:
	Fn10521(m, a0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	Fn10521(m, q)
	a = m.M
	Fn10521(m, q)
	a = m.M
	Fn10521(m, q)
	a = m.M
	Fn10521(m, q)
	a = m.M
	Fn10521(m, q)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10521(m, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	kL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10521(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	kM = m.G17
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = Fn10532(m, ay, kN)
	a = m.M
	if kO == q {
		goto bq
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = fL
	if bC == fL {
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fM {
		goto y
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fN
	if fN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10537(m, ay, kP, kQ, kR)
	a = m.M
	goto ag
ak:
	aF = fH
	aG = fI
	aH = fJ
	aI = 0
	aJ = fK
	goto g
al:
	fH = fE
	fI = fF
	fJ = 0
	fK = fG
	goto ak
bk:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10537(m, at, kH, kI, kJ)
	a = m.M
	t = 0
	u = 26
	goto c
M:
	Fn10521(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iV = m.G3
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = Fn10532(m, aP, iW)
	a = m.M
	if iX != 0 {
		goto by
	}
	t = B
	u = 16
	goto c
bd:
	iy = m.Env.PyObject_SetAttr(m, C, dG, dF)
	a = m.M
	dI = iy
	goto be
bf:
	iD = m.Env.PyObject_SetAttr(m, D, dO, dN)
	a = m.M
	dQ = iD
	goto bg
bh:
	iJ = m.Env.PyObject_GetAttr(m, E, dT)
	a = m.M
	F = iJ
	goto bi
bj:
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto am
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dW
	if dW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[181])))
	G = Fn10531(m, F, iL)
	a = m.M
	if G == 0 {
		aU = F
		aV = 0
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[162])))
	o = Fn10530(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	if o == 0 {
		aU = 0
		aV = G
		goto n
	}
	iO = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[166])))
	iP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(iP)+76))
	if d0 == 0 {
		goto bz
	}
	iQ = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, o, dZ, G)
	a = m.M
	d1 = iQ
bA:
	if d1 < 0 {
		aU = o
		aV = G
		goto n
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10521(m, iS)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	iT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10521(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	iU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10521(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	goto bl
bz:
	iR = m.Env.PyObject_SetAttr(m, o, dZ, G)
	a = m.M
	d1 = iR
	goto bA
by:
	aR = m.G1
	Fn10533(m, aR+80889, 16, aR+3392)
	a = m.M
	Fn10534(m, aP, b+48, b+44, b+72)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[182])))
	d6 = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[183])))
	H = Fn10528(m, iZ, b+80, d6, i0, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	cc = 18
	if H == 0 {
		t = B
		u = cc
		goto c
	}
	i1 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[162])))
	au = Fn10535(m, H, d7)
	a = m.M
	if au == 0 {
		d8 = 0
		bc = B
		bd = cc
		be = d8
		bf = H
		bg = d8
		goto j
	}
	d9 = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[133])))
	i4 = m.Env.PyDict_SetItem(m, i3, d7, au)
	a = m.M
	if !(d9 <= i4) {
		bc = d9
		bd = cc
		be = 0
		bf = H
		bg = au
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aq:
	ec = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	aS = 19
	bs = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[162])))
	I = Fn10530(m, i6)
	a = m.M
	if I == 0 {
		ee = 0
		a8 = ee
		a9 = aS
		ba = ee
		bb = bs
		goto k
	}
	i7 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[184])))
	i8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if eg == 0 {
		goto bB
	}
	i9 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, I, ef)
	a = m.M
	J = i9
bC:
	if J != 0 {
		goto bD
	}
	a8 = 0
	a9 = aS
	ba = I
	bb = bs
	goto k
bB:
	ja = m.Env.PyObject_GetAttr(m, I, ef)
	a = m.M
	J = ja
	goto bC
bD:
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[160])))
	av = Fn10530(m, jc)
	a = m.M
	if av == 0 {
		a8 = J
		a9 = aS
		ba = 0
		bb = bs
		goto k
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[159])))
	aT = Fn10530(m, je)
	a = m.M
	if aT == 0 {
		a8 = J
		a9 = aS
		ba = av
		bb = bs
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bt = Fn10536(m, J, b+84, -2147483646)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	el = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
au:
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	if bt == 0 {
		gJ = aS
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aw:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10521(m, jf)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	jg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10521(m, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = er
	jh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10521(m, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10537(m, aP, ji, jj, jk)
	a = m.M
	goto bo
bm:
	jy = m.Env.PyObject_GetAttr(m, K, ev)
	a = m.M
	ag = jy
	goto bn
T:
	l = 0
	Fn10521(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	Fn10521(m, l)
	a = m.M
	Fn10521(m, l)
	a = m.M
	Fn10521(m, l)
	a = m.M
	Fn10521(m, l)
	a = m.M
	Fn10521(m, l)
	a = m.M
	Fn10521(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	Fn10521(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	kb = m.G3
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = Fn10532(m, aW, kc)
	a = m.M
	if kd != 0 {
		goto bE
	}
	a5 = L
	a6 = 34
	a7 = 0
	goto l
bp:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[180])))
	eK = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[146])))
	jM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if eL == 0 {
		goto bF
	}
	jN = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, N, eK, eJ)
	a = m.M
	eM = jN
bG:
	ce = 0
	if eM < ce {
		r = ce
		s = eG
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[170])))
	O = Fn10530(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	eP = 41
	if O == 0 {
		r = ce
		s = eP
		goto d
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[164])))
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[165])))
	jR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jR)+76))
	if eT == 0 {
		goto bH
	}
	jS = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, O, eS, eR)
	a = m.M
	eU = jS
bI:
	aX = 0
	if eU < aX {
		aF = aX
		aG = eP
		aH = aX
		aI = aX
		aJ = aX
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto ay
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10529(m, ay, b+52, b+56, b+60)
	a = m.M
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[166])))
	P = Fn10530(m, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	eX = 0
	if P == eX {
		a0 = eX
		goto m
	}
	jW = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[167])))
	jX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if eZ == 0 {
		goto bJ
	}
	jY = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, P, eY)
	a = m.M
	Q = jY
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	e0 = 0
	if Q == e0 {
		a0 = e0
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[185])))
	ai = Fn10531(m, Q, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ai != 0 {
		goto bL
	}
	a0 = Q
	goto m
bF:
	jO = m.Env.PyObject_SetAttr(m, N, eK, eJ)
	a = m.M
	eM = jO
	goto bG
bH:
	jT = m.Env.PyObject_SetAttr(m, O, eS, eR)
	a = m.M
	eU = jT
	goto bI
bJ:
	jZ = m.Env.PyObject_GetAttr(m, P, eY)
	a = m.M
	Q = jZ
	goto bK
bL:
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto aA
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[170])))
	p = Fn10530(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	e5 = 0
	if p == e5 {
		a0 = e5
		goto m
	}
	j4 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[166])))
	j5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if e7 == 0 {
		goto bM
	}
	j6 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, p, e6, ai)
	a = m.M
	e8 = j6
bN:
	if 0 <= e8 {
		goto bO
	}
	a0 = p
	goto m
bM:
	j7 = m.Env.PyObject_SetAttr(m, p, e6, ai)
	a = m.M
	e8 = j7
	goto bN
bO:
	e9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fb {
		goto aC
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fc
	if fc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aC:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10521(m, j8)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10521(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	ka = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10521(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	goto ag
bE:
	aY = m.G1
	Fn10533(m, aY+80889, 34, aY+3392)
	a = m.M
	Fn10534(m, aW, b+44, b+48, b+72)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[182])))
	fd = 1
	kg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[183])))
	R = Fn10528(m, kf, b+80, fd, kg, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	cg = 36
	if R == 0 {
		r = L
		s = cg
		goto d
	}
	kh = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[170])))
	az = Fn10535(m, R, fe)
	a = m.M
	if az == 0 {
		fE = L
		fF = cg
		fG = R
		goto al
	}
	ff = 0
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[133])))
	kk = m.Env.PyDict_SetItem(m, kj, fe, az)
	a = m.M
	if !(ff <= kk) {
		fH = az
		fI = cg
		fJ = ff
		fK = R
		goto ak
	}
	fg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fg {
		goto aD
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fh
	if fh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aD:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto aE
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	by = 37
	bz = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[170])))
	S = Fn10530(m, km)
	a = m.M
	if S == bz {
		r = bz
		s = by
		goto d
	}
	kn = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[186])))
	ko = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if fl == 0 {
		goto bP
	}
	kp = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, S, fk)
	a = m.M
	aj = kp
bQ:
	if aj == 0 {
		a5 = bz
		a6 = by
		a7 = S
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fm {
		goto aF
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fn
	if fn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[162])))
	aZ = Fn10530(m, ks)
	a = m.M
	if aZ != 0 {
		goto bR
	}
	fo = 0
	aF = bz
	aG = by
	aH = fo
	aI = aj
	aJ = fo
	goto g
bP:
	kq = m.Env.PyObject_GetAttr(m, S, fk)
	a = m.M
	aj = kq
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	bA = Fn10536(m, aj, b+84, -2147483647)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aG:
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fr {
		goto aH
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs
	if fs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	bB = 0
	if bA == bB {
		r = bB
		s = by
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aI:
	ch = 38
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[170])))
	T = Fn10530(m, ku)
	a = m.M
	if T == 0 {
		r = bB
		s = ch
		goto d
	}
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[162])))
	U = Fn10530(m, kw)
	a = m.M
	if U == 0 {
		fE = bB
		fF = ch
		fG = T
		goto al
	}
	kx = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[170])))
	ky = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(ky)+76))
	if fw == 0 {
		goto bS
	}
	kz = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, U, fv, T)
	a = m.M
	fx = kz
bT:
	fy = 0
	if fy <= fx {
		goto bU
	}
	aF = fy
	aG = ch
	aH = 0
	aI = U
	aJ = T
	goto g
bS:
	kA = m.Env.PyObject_SetAttr(m, U, fv, T)
	a = m.M
	fx = kA
	goto bT
bU:
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fB {
		goto aK
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fC
	if fC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aK:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10521(m, kB)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fD
	kC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10521(m, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fD
	kD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10521(m, kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10537(m, aW, kE, kF, kG)
	a = m.M
	goto V
bw:
	kZ = m.Env.PyObject_GetAttr(m, V, fO)
	a = m.M
	ak = kZ
	goto bx
br:
	lb = m.Env.PyObject_GetAttr(m, W, fW)
	a = m.M
	al = lb
	goto bs
bt:
	lk = m.Env.PyObject_GetAttr(m, X, f3)
	a = m.M
	am = lk
	goto bu
aP:
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh != 0 {
		goto e
	}
	mi = m.G1
	mj = m.G3
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	m.Env.PyErr_SetString(m, mk, mi+80884)
	a = m.M
	goto e
aR:
	hi = 0
	goto aS
}
