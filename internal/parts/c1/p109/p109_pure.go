//go:build !arm64 && !amd64

package p109

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p108"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 56144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29060
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, x+106803, b)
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
	Fn277(m, bu+56131, 1093, bu+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 56144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29060
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, F+106803, b+32)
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
	Fn277(m, ba+56131, p, ba+2009)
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
	bz = Fn411(m, l3, l1+l2<<2, b+80, P, b+64, l2, L, by+56144, P)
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
func Fn750(m *base.Module) int32 {
	a := m.M
	var a4, b, L, a5, N, O, a6, P, Q, a7, R, S, T, a8, U, V int32
	var d, a9, ba, bb, W, c, bc, bd, be, X, Y, bf, Z, aa, bg, ab int32
	var ac, e, bh, bi, ad, ae, bj, af, bk, ag, ah, ai, aj, bl, ak, al int32
	var f, bm, bn, am, an, bo, ao, ap, aq, bp, ar, as, g, bq, br, at int32
	var h, bs, bt, au, bu, i, av, j, bv, bw, aw, k, bx, by, ax, l int32
	var bz, bA, ay, n, bB, bC, az, o, bD, bE, aA, p, bF, bG, aB, q int32
	var bH, bI, aC, r, bJ, bK, aD, s, bL, bM, aE, t, bN, bO, aF, u int32
	var bP, bQ, aG, v, bR, bS, aH, w, bT, bU, aI, x, bV, bW, aJ, y int32
	var bX, bY, aK, z, bZ, b0, aL, A, b1, b2, aM, B, b3, b4, aN, C int32
	var b5, b6, aO, D, b7, b8, aP, E, b9, ca, aQ, F, cb, cc, aR, G int32
	var cd, ce, aS, aT, cf, aU, H, cg, ch, aV, aW, ci, aX, I, cj, ck int32
	var aY, J, cl, cm, aZ, K, cn, co, a0, a1, cp, a2, a3 int32
	a4 = m.G0
	b = a4 - 16
	m.G0 = b
	L = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	N = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[9]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	P = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[11]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	R = m.G5
	S = m.Env.PySlice_New(m, a7, R, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	U = m.G5
	V = m.Env.PySlice_New(m, U, a8, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	bb = m.G5
	W = m.Env.PySlice_New(m, a9, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))) = W
	if W == 0 {
		goto a
	}
	c = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	X = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	Z = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	ab = m.G5
	ac = m.Env.PySlice_New(m, ab, bg, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23]))) = ac
	if ac == 0 {
		goto a
	}
	e = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	ad = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	af = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[28]))) = af
	if af == 0 {
		goto a
	}
	bk = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	ak = m.G5
	al = m.Env.PySlice_New(m, bl, ak, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[32]))) = al
	if al == 0 {
		goto a
	}
	f = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	am = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = am
	if am == 0 {
		goto a
	}
	an = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[31])))
	ao = m.G5
	ap = m.Env.PySlice_New(m, ao, bo, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[35]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[36])))
	ar = m.G5
	as = m.Env.PySlice_New(m, ar, bp, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[37]))) = as
	if as == 0 {
		goto a
	}
	g = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	at = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))) = at
	if at == 0 {
		goto a
	}
	h = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	au = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = au
	if au == 0 {
		goto a
	}
	bu = m.G1
	i = m.G5
	av = m.Env.PySlice_New(m, i, i, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[44]))) = av
	if av == 0 {
		goto a
	}
	j = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	aw = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ax = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	ay = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53]))) = ay
	if ay == 0 {
		goto a
	}
	n = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	az = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56]))) = az
	if az == 0 {
		goto a
	}
	o = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	aA = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))) = aA
	if aA == 0 {
		goto a
	}
	p = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	aB = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	aC = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63]))) = aC
	if aC == 0 {
		goto a
	}
	r = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aD = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	aE = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67]))) = aE
	if aE == 0 {
		goto a
	}
	t = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	aF = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69]))) = aF
	if aF == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	aG = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72]))) = aG
	if aG == 0 {
		goto a
	}
	v = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	aH = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75]))) = aH
	if aH == 0 {
		goto a
	}
	w = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	aI = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[78]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	aJ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80]))) = aJ
	if aJ == 0 {
		goto a
	}
	y = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	aK = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83]))) = aK
	if aK == 0 {
		goto a
	}
	z = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0
	aL = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86]))) = aL
	if aL == 0 {
		goto a
	}
	A = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	aM = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[89]))) = aM
	if aM == 0 {
		goto a
	}
	B = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	aN = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90]))) = aN
	if aN == 0 {
		goto a
	}
	C = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	aO = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93]))) = aO
	if aO == 0 {
		goto a
	}
	D = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	aP = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95]))) = aP
	if aP == 0 {
		goto a
	}
	E = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	aQ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[97]))) = aQ
	if aQ == 0 {
		goto a
	}
	F = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	aR = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99]))) = aR
	if aR == 0 {
		goto a
	}
	G = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	aS = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[101]))) = aS
	if aS == 0 {
		goto a
	}
	aT = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	aU = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[103]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	aV = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[106]))) = aV
	if aV == 0 {
		goto a
	}
	aW = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	aX = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[107]))) = aX
	if aX == 0 {
		goto a
	}
	I = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	aY = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109]))) = aY
	if aY == 0 {
		goto a
	}
	J = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	aZ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[112]))) = aZ
	if aZ == 0 {
		goto a
	}
	K = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	a0 = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	a2 = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[116]))) = a2
	if a2 != 0 {
		a3 = 0
		goto b
	}
a:
	a3 = -1
b:
	m.G0 = b + 16
	return a3
}
func Fn2224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, bg, e, s, bh, bi, Q, D, bj, bk, bl, bm, R, E, bn, S int32
	var bo, bp, c, l, o, T, bq, U, F, br, V, bs, bt, p, W, X int32
	var Y, f, Z, bu, bv, aa, bw, ab, ac, bx, by, bz, bA, ad, ae, bB int32
	var bC, af, bD, ag, bE, ah, bF, bG, ai, aj, bH, bI, ak, al, bJ, am int32
	var an, bK, bL, bM, ao, bN, ap, aq, bO, bP, ar, as, bQ, at, bR, au int32
	var bS, av, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, q, b3, aw, b4 int32
	var ax, G, b5, ay, b6, b7, b, r, n, b8, az, H, b9, aA, ca, cb int32
	var d, aB, cc, t, cd, ce, cf, aC, cg, aD, aE, ch, ci, cj, ck, aF int32
	var aG, cl, aH, aI, cm, aJ, cn, aK, co, aL, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, I, cz, aM, aN, cA, aO, aP, cB, cC, cD, aQ, cE int32
	var aR, aS, cF, cG, aT, cH, cI, cJ, aU, aV, cK, aW, cL, aX, cM, aY int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, k, cX, u, v, aZ, g int32
	var h, i, j, cY, a0, w, J, a1, a2, x, a3, a4, y, a5, a6, z int32
	var K, a7, a8, A, a9, ba, B, bb, bc, C int32
	var bd, L, cZ, c0, c1, be, N, c2, bf, O, c3 float64
	_, _, _ = b1, cx, cV
	P = 0
	bg = m.G0
	e = bg - 48
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bh {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		C = P
	}
k:
	m.G0 = e + 48
	return C
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = A
	goto k
v:
	if 1073741823 < K {
		goto w
	}
	a8 = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	A = a7
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	K = z
	a7 = c
	goto v
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	C = x
	goto k
y:
	if 1073741823 < J {
		goto z
	}
	a2 = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
z:
	x = a1
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	J = w
	a1 = b
	goto y
a:
	Fn2049(m, j)
	a = m.M
	Fn2049(m, h)
	a = m.M
	Fn2049(m, g)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cY == 0 {
		goto J
	}
	a0 = m.G1
	Fn2226(m)
	a = m.M
	Fn2071(m, a0+22565, i, a0+2406)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2082(m, l0)
	a = m.M
	C = P
	goto k
f:
	aZ = 0
	g = aZ
	h = aZ
	i = u
	j = v
	goto a
A:
	b4 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[117])))
	G = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if ay == 0 {
		goto K
	}
	b6 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, G, ax)
	a = m.M
	b = b6
L:
	r = 488
	n = 0
	if b == n {
		u = r
		v = n
		goto f
	}
	b8 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[119])))
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aA == 0 {
		goto M
	}
	ca = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, H, az)
	a = m.M
	d = ca
N:
	if d != 0 {
		goto O
	}
	g = b
	h = 0
	i = r
	j = n
	goto a
B:
	u = aw
	v = 0
	goto f
I:
	if l2 != 0 {
		goto A
	}
	aw = 488
	goto B
H:
	if l2 != 0 {
		goto A
	}
	aw = 486
	goto B
G:
	bi = m.G5
	if l2 == bi {
		goto P
	}
	Q = 484
	D = 0
	if l2 == D {
		u = Q
		v = D
		goto f
	}
	bj = m.G1
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	m.Env.PyErr_SetString(m, bl, bj+38801)
	a = m.M
	u = Q
	v = D
	goto f
P:
	bm = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[117])))
	E = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if S == 0 {
		goto Q
	}
	bo = m.T0[S].(func(*base.Module, int32, int32) int32)(m, E, R)
	a = m.M
	c = bo
R:
	l = 486
	o = 0
	if c != 0 {
		goto S
	}
	T = 0
	g = o
	h = T
	i = l
	j = T
	goto a
Q:
	bp = m.Env.PyObject_GetAttr(m, E, R)
	a = m.M
	c = bp
	goto R
S:
	bq = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[118])))
	F = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(F)+4))
	V = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if V == 0 {
		goto T
	}
	bs = m.T0[V].(func(*base.Module, int32, int32) int32)(m, F, U)
	a = m.M
	p = bs
U:
	if p != 0 {
		goto V
	}
	g = o
	h = 0
	i = l
	j = c
	goto a
T:
	bt = m.Env.PyObject_GetAttr(m, F, U)
	a = m.M
	p = bt
	goto U
V:
	W = m.Env.PyObject_Size(m, p)
	a = m.M
	if W == -1 {
		g = o
		h = p
		i = l
		j = c
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto C
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	f = m.Env.PyLong_FromSsize_t(m, W)
	a = m.M
	if f == 0 {
		g = o
		h = 0
		i = l
		j = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G25
	if Z != bu {
		goto W
	}
	bv = m.G5
	if f == bv {
		goto X
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(aa) {
		goto Y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = bw * (1 - aa&3)
	if ab != 0 {
		goto Z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac <= 1073741823 {
		goto aa
	}
	A = c
	goto d
c:
	if q == 0 {
		g = o
		h = f
		i = l
		j = c
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	K = b3
	a7 = q
	goto v
W:
	bH = m.G27
	if Z != bH {
		goto ab
	}
	bI = m.G5
	if f == bI {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ak) {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(al) {
		goto D
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = bJ * (1 - al&3)
	if am != 0 {
		goto ad
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto ae
	}
	A = c
	goto d
X:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bA)+48))
	if ad == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae == 0 {
		goto g
	}
	bB = m.G39
	bC = m.G5
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	if bB != af {
		q = af
		goto c
	}
	bD = m.G39
	ag = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ag {
		goto g
	}
	bE = m.G39
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ah
	if ah != 0 {
		goto g
	}
	bF = m.G39
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
g:
	bG = m.G1
	ai = 0
	aj = m.G5
	Fn2159(m, c, aj, bG+106715, ai)
	a = m.M
	g = ai
	h = aj
	i = l
	j = c
	goto a
q:
	cZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	by = m.Env.PyFloat_FromDouble(m, base.F64_sub(cZ, L))
	a = m.M
	q = by
	goto c
Z:
	L = base.F64_convert_i32_s(ab)
	goto q
Y:
	bd = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(bd, float64(-1)) != 0 {
		L = bd
		goto q
	}
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		L = float64(-1)
		goto q
	}
	g = o
	h = f
	i = l
	j = c
	goto a
aa:
	z = ac + 1
	goto m
ab:
	b2 = m.Env.PyNumber_Subtract(m, c, f)
	a = m.M
	q = b2
	goto c
p:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bP)+48))
	if ar == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto h
	}
	bQ = m.G39
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if bQ != at {
		q = at
		goto c
	}
	bR = m.G39
	au = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < au {
		goto h
	}
	bS = m.G39
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = av
	if av != 0 {
		goto h
	}
	bT = m.G39
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 45
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bV
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 44
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, bY+107203, e)
	a = m.M
	g = o
	h = f
	i = l
	j = c
	goto a
D:
	bN = m.G27
	ap = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	if ap == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto p
	}
	bO = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	q = bO
	goto c
ac:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bM&1 == 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao <= 1073741823 {
		goto af
	}
	A = c
	goto d
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = m.Env.PyLong_FromSsize_t(m, bK*(1-ak&3)-am)
	a = m.M
	q = bL
	goto c
ae:
	z = an + 1
	goto m
af:
	z = ao + 1
	goto m
K:
	b7 = m.Env.PyObject_GetAttr(m, G, ax)
	a = m.M
	b = b7
	goto L
M:
	cb = m.Env.PyObject_GetAttr(m, H, az)
	a = m.M
	d = cb
	goto N
O:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = m.G25
	if aB != cc {
		goto ag
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G25
	if t != cd {
		goto ah
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	c1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ce = m.Env.PyFloat_FromDouble(m, base.F64_sub(c0, c1))
	a = m.M
	k = ce
b:
	if k == 0 {
		g = b
		h = d
		i = r
		j = n
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)))
	J = cX
	a1 = k
	goto y
ag:
	cy = m.G27
	if aB != cy {
		goto ai
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = m.G27
	if I != cz {
		goto aj
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(aM) {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aN) {
		goto E
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = cA * (1 - aN&3)
	if aO != 0 {
		goto al
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if aP <= 1073741823 {
		goto am
	}
	x = b
	goto e
ah:
	cf = m.G27
	if t != cf {
		goto an
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aC) {
		goto ao
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = cg * (1 - aC&3)
	if aD != 0 {
		goto ap
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE <= 1073741823 {
		goto aq
	}
	x = b
	goto e
an:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if cj&1 == 0 {
		goto r
	}
	ck = m.G25
	aF = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto r
	}
	cl = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	k = cl
	goto b
s:
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ci = m.Env.PyFloat_FromDouble(m, base.F64_sub(c2, N))
	a = m.M
	k = ci
	goto b
ap:
	N = base.F64_convert_i32_s(aD)
	goto s
ao:
	be = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(be, float64(-1)) != 0 {
		N = be
		goto s
	}
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		N = float64(-1)
		goto s
	}
	g = b
	h = d
	i = r
	j = n
	goto a
aq:
	w = aE + 1
	goto o
r:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if aH == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto i
	}
	cm = m.G39
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	if cm != aJ {
		k = aJ
		goto b
	}
	cn = m.G39
	aK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aK {
		goto i
	}
	co = m.G39
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = aL
	if aL != 0 {
		goto i
	}
	cp = m.G39
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 45
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cr
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 44
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, cu+107203, e+16)
	a = m.M
	g = b
	h = d
	i = r
	j = n
	goto a
ai:
	cW = m.Env.PyNumber_Subtract(m, b, d)
	a = m.M
	k = cW
	goto b
t:
	aU = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if aU == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto j
	}
	cK = m.G39
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	if cK != aW {
		k = aW
		goto b
	}
	cL = m.G39
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aX {
		goto j
	}
	cM = m.G39
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = aY
	if aY != 0 {
		goto j
	}
	cN = m.G39
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 45
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cR
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cP
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = e + 44
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, cS+107203, e+32)
	a = m.M
	g = b
	h = d
	i = r
	j = n
	goto a
aj:
	cG = m.G25
	if I != cG {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(aT) {
		goto ar
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = base.F64_convert_i32_s(cH * (1 - aT&3))
F:
	c3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cJ = m.Env.PyFloat_FromDouble(m, base.F64_sub(O, c3))
	a = m.M
	k = cJ
	goto b
E:
	cE = m.G27
	aR = *(*int32)(unsafe.Add(a, uint32(cE)+48))
	if aR == 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if aS == 0 {
		goto t
	}
	cF = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	k = cF
	goto b
ak:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cD&1 == 0 {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ <= 1073741823 {
		goto as
	}
	x = b
	goto e
al:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cC = m.Env.PyLong_FromSsize_t(m, cB*(1-aM&3)-aO)
	a = m.M
	k = cC
	goto b
am:
	w = aP + 1
	goto o
as:
	w = aQ + 1
	goto o
ar:
	bf = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(bf, float64(-1)) != 0 {
		O = bf
		goto F
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI != 0 {
		g = b
		h = d
		i = r
		j = n
		goto a
	}
	O = float64(-1)
	goto F
}
func Fn2371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bs, b, bt, O, P, ab, Q, bu, bv, p, B, bw, bx, by, C int32
	var ac, g, bz, ad, bA, ae, bB, D, bC, bD, bE, af, ag, bF, d, ah int32
	var bG, R, bH, u, ai, aj, bI, bJ, bK, ak, l, bL, al, bM, am, bN int32
	var bO, h, an, ao, ap, bP, bQ, j, aq, S, ar, as, at, bR, bS, bT int32
	var bU, au, av, aw, ax, ay, az, bV, T, bW, v, aA, aB, bX, bY, bZ int32
	var aC, k, b0, aD, b1, aE, b2, b3, n, E, aF, b4, b5, U, V, aG int32
	var aH, aI, aJ, aK, s, w, aL, aM, F, aN, aO, aP, aQ, aR, aS, c int32
	var b6, aT, b7, aU, b8, b9, i, ca, cb, cc, cd, aV, aW, aX, aY, aZ int32
	var a0, a1, ce, cf, q, cg, a2, ch, a3, ci, cj, r, a4, a5, a6, a7 int32
	var a8, a9, ck, cl, cm, cn, ba, bb, co, W, bc, cp, cq, bd, be, x int32
	var t, y, z, bf, bg, G, H, I, bh, bi, bj, bk, bl, e, f, bm int32
	var J, K, X, bn, cr, Y, Z, L, bo, o, N, bp, bq, br, A int32
	var cs int64
	_, _ = by, bE
	aa = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bt = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	if l3 == aa {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 80216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 107423
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, D+106803, b)
	a = m.M
b:
	br = m.G1
	Fn2266(m, br+80048, 66, br+777)
	a = m.M
	A = 0
c:
	m.G0 = b + 64
	return A
m:
	if d != 0 {
		goto G
	}
	e = 71
	f = 0
a:
	bm = m.G1
	Fn2266(m, bm+80048, e, bm+777)
	a = m.M
	J = f
	K = 0
n:
	if J == 0 {
		o = K
		goto d
	}
	X = J
	bn = K
H:
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = cr
	Z = X
	L = bn
I:
	if 1073741823 < Y {
		o = L
		goto d
	}
	bo = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo
	if bo != 0 {
		o = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	o = L
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		A = o
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		A = o
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		A = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = o
	goto c
J:
	bF = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bF
	goto m
K:
	if p == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
f:
	bz = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[121])))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ae == 0 {
		goto J
	}
	bB = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bB
	goto m
k:
	if l2 != 1 {
		goto F
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	g = C
	goto f
l:
	Q = 0
	bu = m.G1
	bv = Fn2356(m, l3, l1+l2<<2, b+56, Q, b+52, l2, O, bu+80216, Q)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < Q {
		goto K
	}
	if l2 != 0 {
		g = p
		goto f
	}
	if p != 0 {
		g = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 80216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107423
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+106803, b+32)
	a = m.M
	goto b
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto l
G:
	ah = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[122])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[123])))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bG, R, bH)
	a = m.M
	if u == 0 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		l = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	l = u
o:
	bL = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[124])))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if am == 0 {
		goto O
	}
	bN = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l, al)
	a = m.M
	h = bN
P:
	if h != 0 {
		goto Q
	}
	G = l
	H = 72
	I = d
R:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		e = H
		f = I
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		e = H
		f = I
		goto a
	}
	bj = G
	bk = H
	bl = I
S:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	e = bk
	f = bl
	goto a
N:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto p
	}
	bI = m.G20
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, aj, bJ)
	a = m.M
	if bK != 0 {
		goto T
	}
	e = 72
	f = d
	goto a
p:
	ak = Fn2273(m, R)
	a = m.M
	if ak != 0 {
		l = ak
		goto o
	}
	e = 72
	f = d
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
O:
	bO = m.Env.PyObject_GetAttr(m, l, al)
	a = m.M
	h = bO
	goto P
Q:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	j = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto g
	}
	S = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		as = S
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto g
	}
	as = ar
V:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if j == 0 {
		e = 72
		f = d
		goto a
	}
	bR = m.G26
	if j == bR {
		goto r
	}
	bS = m.G14
	if j == bS {
		goto r
	}
	bT = m.G5
	if j != bT {
		goto W
	}
r:
	bU = m.G26
	aw = base.B2i32(j == bU)
X:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if aw == 0 {
		goto Y
	}
	c = d
h:
	b6 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[126])))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aU == 0 {
		goto Z
	}
	b8 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, g, aT)
	a = m.M
	i = b8
aa:
	if i != 0 {
		goto ab
	}
	e = 74
	f = c
	goto a
e:
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if x == 0 {
		e = y
		f = z
		goto a
	}
	G = x
	H = y
	I = z
	goto R
W:
	au = 0
	av = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if au <= av {
		aw = av
		goto X
	}
	x = au
	t = j
	y = 72
	z = d
	goto e
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if aZ == 0 {
		goto ac
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[127])))
	q = m.Env.PyNumber_Add(m, c, cf)
	a = m.M
	if q != 0 {
		goto ad
	}
	e = 75
	f = c
	goto a
ae:
	if E <= 1073741823 {
		goto af
	}
	e = 73
	f = d
	goto a
Y:
	az = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bV, T, bW)
	a = m.M
	if v == 0 {
		goto ag
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		k = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
	k = v
w:
	b0 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[128])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aE == 0 {
		goto ah
	}
	b2 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	n = b2
ai:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto ae
	}
	if 1073741823 < E {
		goto x
	}
	aF = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b5 = m.G32
	if b4 == b5 {
		goto aj
	}
	aK = b + 60
	s = 0
	w = n
	aL = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aM = 0
	F = Fn2257(m, w, aK, aL, aM)
	a = m.M
	if s == aM {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if F != 0 {
		goto al
	}
	e = 73
	f = d
	goto a
ag:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto z
	}
	bX = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aB, bY)
	a = m.M
	if bZ != 0 {
		goto am
	}
	e = 73
	f = d
	goto a
z:
	aC = Fn2273(m, T)
	a = m.M
	if aC != 0 {
		k = aC
		goto w
	}
	e = 73
	f = d
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ah:
	b3 = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	n = b3
	goto ai
aj:
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
an:
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
ao:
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
	aK = b + 56
	s = V
	w = U
	aL = 2
	goto ak
al:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		c = F
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		c = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = F
	goto h
Z:
	b9 = m.Env.PyObject_GetAttr(m, g, aT)
	a = m.M
	i = b9
	goto aa
ab:
	ca = m.G26
	if i == ca {
		goto B
	}
	cb = m.G14
	if i == cb {
		goto B
	}
	cc = m.G5
	if i != cc {
		goto ap
	}
B:
	cd = m.G26
	aZ = base.B2i32(i == cd)
	goto u
ap:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aV <= aW {
		aZ = aW
		goto u
	}
	x = aV
	t = i
	y = 74
	z = c
	goto e
af:
	aX = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	aY = 73
	if aX != 0 {
		e = aY
		f = d
		goto a
	}
	bj = k
	bk = aY
	bl = d
	goto S
j:
	X = c
	bn = a5
	goto H
ac:
	ck = m.G26
	if c == ck {
		goto C
	}
	cl = m.G14
	if c == cl {
		goto C
	}
	cm = m.G5
	if c != cm {
		goto aq
	}
C:
	cn = m.G26
	bb = base.B2i32(c == cn)
ar:
	if bb != 0 {
		goto as
	}
	co = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[129])))
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if bc <= 1073741823 {
		goto at
	}
	J = c
	K = W
	goto n
ad:
	cg = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[126])))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a3 == 0 {
		goto au
	}
	ci = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, g, a2)
	a = m.M
	r = ci
av:
	a4 = 75
	if r != 0 {
		goto aw
	}
	x = 0
	t = q
	y = a4
	z = c
	goto e
au:
	cj = m.Env.PyObject_GetAttr(m, g, a2)
	a = m.M
	r = cj
	goto av
aw:
	a5 = Fn2372(m, q, r)
	a = m.M
	if a5 == 0 {
		x = r
		t = q
		y = a4
		z = c
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto j
aq:
	ba = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto ar
	}
	e = 76
	f = c
	goto a
as:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd <= 1073741823 {
		goto ax
	}
	o = c
	goto d
at:
	*(*int32)(unsafe.Add(a, uint32(W))) = bc + 1
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[129])))
	J = c
	K = cq
	goto n
ax:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	Y = be
	Z = c
	L = c
	goto I
}
func Fn2427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, by, b, d, S, T, i, U, V, bz, L, N, W, X, Y, bA int32
	var bB, j, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, B, aj, C, bC int32
	var bD, bE, g, q, bF, bG, bH, ak, al, am, D, O, bI, bJ, bK, an int32
	var ao, bL, bM, k, ap, aq, bN, ar, bO, as, bP, bQ, e, at, au, av int32
	var h, bR, aw, bS, bT, ax, bU, bV, bW, bX, ay, E, az, aA, aB, aC int32
	var aD, aE, aF, bY, P, bZ, w, aG, aH, b0, b1, b2, aI, l, b3, aJ int32
	var b4, aK, b5, b6, f, aL, aM, b7, aN, b8, aO, b9, ca, n, cb, aP int32
	var cc, aQ, cd, ce, t, aR, aS, cf, cg, Q, R, aT, aU, aV, aW, aX int32
	var u, x, aY, aZ, o, a0, a1, a2, a3, a4, a5, F, ch, a6, ci, a7 int32
	var cj, ck, a8, G, a9, ba, bb, bc, bd, r, be, bf, bg, y, v, z int32
	var bh, bi, H, I, bj, bk, c, bl, A, J, bm, bn, bo, bp, bq, br int32
	var bs, K, cl, cm, cn, bt, bu, bv, bw, bx, s int32
	var co int64
	_, _ = bE, cn
	p = 0
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == p {
		s = p
		goto c
	}
	S = 1
	if S < l2 {
		goto G
	}
	T = S
H:
	i = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if i != 0 {
		goto I
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		s = p
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		bs = p
		goto i
	}
	s = p
c:
	m.G0 = b + 80
	return s
b:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	bx = m.G1
	Fn2266(m, bx+11606, 514, bx+777)
	a = m.M
	s = p
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 107423
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, K+106803, b+32)
	a = m.M
	goto b
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = bs
	goto c
I:
	bz = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto m
	}
	if l2 == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
J:
	X = 1
	if l2 < X {
		goto L
	}
	Y = X
M:
	bA = m.G1
	bB = Fn2356(m, l3, l1+l2<<2, b+64, d, b+60, Y, L, bA+11825, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bB < 0 {
		goto N
	}
	if 0 < l2 {
		g = j
		goto e
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto O
	}
	aa = l2
	ab = Z
P:
	if j == 0 {
		goto l
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto P
	}
	ae = ac
O:
	if uint32(l2+6) < 7 {
		g = j
		goto e
	}
	af = ae + -1
Q:
	if j == 0 {
		goto l
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto Q
	}
	g = j
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto R
	}
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+53166)
	a = m.M
	c = 515
a:
	bl = m.G1
	Fn2266(m, bl+11606, c, bl+777)
	a = m.M
	A = 0
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		s = A
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		s = A
		goto c
	}
	bs = A
	goto i
G:
	T = l2
	goto H
m:
	if l2 < 1 {
		goto S
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	g = B
	goto e
L:
	Y = l2
	goto M
N:
	if j == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107423
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, C+106803, b)
	a = m.M
	goto b
R:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	al = b + 68
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[130])))
	O = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[131])))
	if O != bI {
		goto V
	}
	an = 24
W:
	ao = *(*int32)(unsafe.Add(a, uint32(D+an)))
	if ao == 0 {
		goto p
	}
	bL = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, al, -2147483646, 0)
	a = m.M
	k = bL
X:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if k != 0 {
		goto Y
	}
	c = 515
	goto a
p:
	bM = m.Env.PyObject_VectorcallDict(m, D, al, int32(-2147483646), int32(0))
	a = m.M
	k = bM
	goto X
V:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bJ&8 == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)+28))
	an = bK
	goto W
Y:
	bN = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[132])))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if as == 0 {
		goto Z
	}
	bP = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	e = bP
aa:
	if e == 0 {
		r = k
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	av = 0
	h = m.Env.PyDict_Copy(m, d)
	a = m.M
	if h != 0 {
		goto ab
	}
	y = av
	v = e
	z = 515
g:
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if y == 0 {
		c = z
		goto a
	}
	H = y
	I = z
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		c = I
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = I
	goto a
Z:
	bQ = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	e = bQ
	goto aa
d:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	bg = 515
	if e == 0 {
		c = bg
		goto a
	}
	y = 0
	v = e
	z = bg
	goto g
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if aw == 0 {
		goto ad
	}
	bS = m.G1
	bT = m.Env.Py_EnterRecursiveCall(m, bS+14034)
	a = m.M
	if bT != 0 {
		r = h
		goto d
	}
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, e, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		E = ax
		goto u
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU != 0 {
		r = h
		goto d
	}
	bV = m.G1
	bW = m.G24
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+53319)
	a = m.M
	r = h
	goto d
u:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	aF = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[122])))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[133])))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bY, P, bZ)
	a = m.M
	if w == 0 {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		l = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	l = w
y:
	b3 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[134])))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aK == 0 {
		goto af
	}
	b5 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l, aJ)
	a = m.M
	f = b5
ag:
	if f != 0 {
		goto ah
	}
	y = av
	v = l
	z = 516
	goto g
ad:
	ay = m.Env.PyObject_Call(m, e, i, h)
	a = m.M
	if ay == 0 {
		r = h
		goto d
	}
	E = ay
	goto u
ae:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	b0 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aH, b1)
	a = m.M
	if b2 != 0 {
		goto ai
	}
	c = 516
	goto a
z:
	aI = Fn2273(m, P)
	a = m.M
	if aI != 0 {
		l = aI
		goto y
	}
	c = 516
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
af:
	b6 = m.Env.PyObject_GetAttr(m, l, aJ)
	a = m.M
	f = b6
	goto ag
ah:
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
	b7 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[135])))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aO == 0 {
		goto aj
	}
	b9 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	n = b9
ak:
	if n != 0 {
		goto al
	}
	H = f
	I = 516
	goto ac
aj:
	ca = m.Env.PyObject_GetAttr(m, g, aN)
	a = m.M
	n = ca
	goto ak
al:
	cb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[136])))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aQ == 0 {
		goto am
	}
	cd = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, n, aP)
	a = m.M
	t = cd
an:
	if t != 0 {
		goto ao
	}
	y = f
	v = n
	z = 516
	goto g
am:
	ce = m.Env.PyObject_GetAttr(m, n, aP)
	a = m.M
	t = ce
	goto an
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cg = m.G32
	if cf == cg {
		goto ap
	}
	aX = -2147483647
	u = 0
	x = f
	aY = b + 68
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	aZ = 0
	o = Fn2257(m, x, aY, aX, aZ)
	a = m.M
	if u == aZ {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	F = 516
	if o == 0 {
		c = F
		goto a
	}
	ch = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[137])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a7 == 0 {
		goto ar
	}
	cj = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, g, a6, o)
	a = m.M
	a8 = cj
as:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if a8 < 0 {
		goto at
	}
	if 1073741823 < G {
		goto E
	}
	a9 = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		A = ba
		goto n
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	A = bc
	goto n
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aT + 1
au:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
av:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aX = 2
	u = R
	x = Q
	aY = b + 64
	goto aq
ar:
	ck = m.Env.PyObject_SetAttr(m, g, a6, o)
	a = m.M
	a8 = ck
	goto as
at:
	if 1073741823 < G {
		c = F
		goto a
	}
	bd = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = F
	goto a
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, bF, b, ag, P, Q, ah, R, ai, S, aj, bG, bH, ak, bI, al int32
	var bJ, am, T, an, bK, ao, bL, ap, U, bM, z, bN, bO, bP, A, aq int32
	var ar, B, as, at, C, au, V, W, X, av, bQ, aw, bR, ax, Y, bS int32
	var ay, bT, az, n, o, aA, aB, bU, Z, bV, p, aC, k, bW, aD, aE int32
	var aF, bX, bY, bZ, D, aG, aH, E, aI, aJ, aK, aL, b0, b1, b2, aM int32
	var h, b3, b4, b5, b6, aN, b7, b8, aO, aP, c, aQ, aR, b9, aS, ca int32
	var cb, q, r, aT, aU, aa, ab, aV, aW, i, f, F, G, aX, j, aY int32
	var aZ, a0, a1, ac, H, I, a2, a3, cc, ad, cd, s, a4, a5, ce, cf int32
	var cg, a6, a7, a8, d, ch, a9, ci, ba, cj, ck, e, cl, bb, bc, cm int32
	var cn, ae, af, bd, be, bf, bg, l, bh, t, bi, bj, bk, bl, bm, bn int32
	var bo, co, J, bp, u, bq, K, br, bs, bt, bu, bv, bw, v, w, bx int32
	var by, g, L, bz, bA, N, bB, bC, O, bD, bE, x int32
	var cp, cq int64
	_, _, _ = bP, bW, bZ
	y = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ag = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	if l3 == y {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 59614
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	aD = k + 7696
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto M
	}
	aE = 3
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto O
	}
	aF = k + 29060
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, k+106803, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aK = m.G1
	Fn3552(m, aK+59595, 43, aK+3459)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		x = g
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		x = g
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		x = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = g
	goto c
k:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		g = w
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = w
	goto a
v:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bv = m.G1
	Fn3552(m, bv+59595, bs, bv+3459)
	a = m.M
	bw = 0
	if br != 0 {
		g = bw
		goto a
	}
	v = bq
	w = bw
	goto k
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	b9 = m.G5
	if c == b9 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
R:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G32
	if ca == cb {
		goto S
	}
	i = c
	f = 0
	F = b + 80 | 4
	G = -2147483645
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aX = 0
	j = Fn3548(m, i, F, G, aX)
	a = m.M
	if f == aX {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j != 0 {
		goto T
	}
	J = 51
n:
	bp = m.G1
	Fn3552(m, bp+59595, J, bp+3459)
	a = m.M
	u = 0
d:
	v = c
	w = u
	goto k
A:
	aP = m.G1
	Fn3552(m, aP+59595, 49, aP+3459)
	a = m.M
	g = 0
	goto a
o:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[142])))
	b5 = m.Env.PyObject_GetOptionalAttr(m, h, b4, b+80)
	a = m.M
	if b5 != 0 {
		goto U
	}
	b6 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aN {
		goto V
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aN + 1
V:
	b8 = m.G5
	c = b8
	goto x
W:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto X
	}
	b0 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aL, b1)
	a = m.M
	if b2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aM = Fn3555(m, Z)
	a = m.M
	if aM == 0 {
		goto A
	}
	h = aM
	goto o
e:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[140])))
	Z = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[141])))
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bU, Z, bV)
	a = m.M
	if p == 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		h = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + 1
	h = p
	goto o
r:
	switch l2 + -1 {
	case 0:
		V = y
		W = 0
		goto B
	case 1:
		at = y
		goto C
	case 2:
		goto Y
	default:
		goto J
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
s:
	bG = m.G1
	bH = Fn3650(m, l3, l1+l2<<2, b+80, b+64, l2, P, bG+59614)
	a = m.M
	if bH < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak != 0 {
		T = ak
		goto Z
	}
	bI = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < al {
		goto aa
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = al + 1
aa:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	T = am
Z:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an != 0 {
		U = an
		goto ab
	}
	bK = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ao {
		goto ac
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ao + 1
ac:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	U = ap
ab:
	if l2 != 0 {
		n = U
		o = T
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM != 0 {
		n = U
		o = T
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 59614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107423
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+106803, b+32)
	a = m.M
	goto f
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto t
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto u
B:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	if W != 0 {
		Y = W
		goto ah
	}
	bQ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aw {
		goto ai
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aw + 1
ai:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	Y = ax
ah:
	if V != 0 {
		n = V
		o = Y
		goto e
	}
	bS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ay {
		goto aj
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ay + 1
aj:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	n = az
	o = Y
	goto e
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	V = at
	W = C
	goto B
Y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = as + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	at = B
	goto C
K:
	aD = k + 8377
	goto L
M:
	aE = 1
	goto N
O:
	aF = k + 107423
	goto P
U:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO != 0 {
		c = aO
		goto x
	}
	bq = 0
	K = h
	br = 1
	bs = 49
	goto v
p:
	ch = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[143])))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if ba == 0 {
		goto am
	}
	cj = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	e = cj
an:
	cl = m.G5
	if e != 0 {
		goto ao
	}
	bq = cl
	K = d
	br = 0
	bs = 52
	goto v
ap:
	if 1073741823 < I {
		goto D
	}
	a7 = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a8 = m.G1
	Fn3552(m, a8+59595, 51, a8+3459)
	a = m.M
	u = 0
	goto d
Q:
	a3 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[140])))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[141])))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ad, cd)
	a = m.M
	if s == 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		d = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
	d = s
	goto p
S:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
as:
	aa = 4
	ab = b + 80
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		i = q
		f = r
		F = ab
		G = aa
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		i = q
		f = r
		F = ab
		G = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = q
	f = r
	F = ab
	G = aa
	goto l
T:
	ac = 0
	H = Fn3651(m, j, ac, ac)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == ac {
		goto ap
	}
	if 1073741823 < I {
		u = H
		goto d
	}
	a2 = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		u = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = H
	goto d
aq:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto E
	}
	ce = m.G20
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, a5, cf)
	a = m.M
	if cg != 0 {
		goto at
	}
	J = 52
	goto n
E:
	a6 = Fn3555(m, ad)
	a = m.M
	if a6 != 0 {
		d = a6
		goto p
	}
	J = 52
	goto n
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
am:
	ck = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	e = ck
	goto an
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cn = m.G32
	if cm == cn {
		goto au
	}
	l = 0
	bh = b + 80 | 4
	t = e
	bi = -2147483645
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	bj = 0
	bk = Fn3548(m, t, bh, bi, bj)
	a = m.M
	if l == bj {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	co = m.G5
	if bk != 0 {
		v = co
		w = bk
		goto k
	}
	J = 52
	goto n
au:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
aw:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
ax:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	l = af
	bh = b + 80
	t = ae
	bi = 4
	goto av
}
func Fn4765(m *base.Module, l0 int32) {
	a := m.M
	var bB, bC, bD, bE, bF, bG, bH, b, X, Y, c, Z, aa, d, ab, ac int32
	var e, ad, ae, f, af, ag, g, ah, ai, h, aj, ak, i, al, am, j int32
	var an, ao, k, ap, aq, l, ar, as, n, at, au, o, av, aw, p, ax int32
	var ay, q, az, aA, r, aB, aC, s, aD, aE, t, aF, aG, u, aH, aI int32
	var v, aJ, aK, w, aL, aM, x, aN, aO, y, aP, aQ, z, aR, aS, A int32
	var aT, aU, B, aV, aW, C, aX, aY, D, aZ, a0, E, a1, a2, F, a3 int32
	var a4, G, a5, a6, H, a7, a8, I, a9, ba, J, bb, bc, K, bd, be int32
	var L, bf, bg, N, bh, bi, O, bj, bk, P, bl, bm, Q, bn, bo, R int32
	var bp, bq, S, br, bs, T, bt, bu, U, bv, bw, V, bx, by, bI, bz int32
	var W, bJ, bA, bK int32
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+196))
	if bC == 0 {
		goto a
	}
	bD = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bD != 0 {
		goto a
	}
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if bG != bE+2502 {
		goto a
	}
	bH = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bH != 0 {
		goto U
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if P == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if R == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if S == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if T == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if U == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if V == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	bI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[144])))
	if 7 < W {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bJ != 196 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[144]))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bA+946148+W<<2+3644))) = l0
	return
U:
	return
V:
	bK = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	m.T0[bK].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto U
}
func Fn5274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b4, b, b5, i, b6, au, b7, b8, b9, ca, cb, cc, cd, ce, av, cf int32
	var cg, aw, ax, ay, ch, aa, ci, v, az, aA, cj, ck, cl, aB, f, cm int32
	var aC, ab, cn, aD, co, cp, r, aE, cq, cr, ac, ad, aF, aG, aH, aI int32
	var w, aJ, aK, s, d, aL, aM, aN, aO, aP, aQ, O, cs, ct, cu, cv int32
	var aR, aS, aT, aU, cw, aV, cx, ae, cy, x, aW, aX, cz, cA, cB, aY int32
	var cC, af, cD, y, aZ, a0, cE, cF, cG, a1, a2, a3, e, h, cH, a4 int32
	var ag, cI, a5, cJ, cK, j, a6, a7, cL, cM, cN, a8, a9, cO, ba, ah int32
	var cP, bb, cQ, cR, k, cS, cT, ai, aj, bc, bd, be, bf, l, t, bg int32
	var bh, cU, cV, n, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var P, bu, bv, bw, bx, by, g, cW, bz, ak, cX, bA, cY, cZ, o, c0 int32
	var c1, al, am, bB, bC, bD, bE, p, bF, u, bG, c2, c3, q, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, an, bR, bS, bT, ao, ap, aq, ar int32
	var as, z, A, B, C, D, bU, bV, E, F, G, H, Q, R, S, T int32
	var bW, bX, I, J, K, U, V, W, bY, bZ, L, N, X, Y, b0, b1 int32
	var c, at, c4, b2, Z, b3 int32
	b4 = m.G0
	b = b4 - 16
	m.G0 = b
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b5 != 0 {
		b3 = 0
		goto G
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b6 = m.G5
	if l2 == b6 {
		goto H
	}
	au = 11
	if l2 == 0 {
		c = au
		goto a
	}
	b7 = m.G1
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+68460)
	a = m.M
	c = au
a:
	at = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c4 == at {
		Z = at
		goto c
	}
	b2 = m.G1
	Fn5280(m)
	a = m.M
	Fn5172(m, b2+42496, c, b2+1420)
	a = m.M
	Z = at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5182(m, l0)
	a = m.M
	b3 = Z
G:
	m.G0 = b + 16
	return b3
H:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[145])))
	cd = m.Env.PyObject_GetOptionalAttr(m, cb, cc, b)
	a = m.M
	if cd != 0 {
		goto I
	}
	ce = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < av {
		goto J
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = av + 1
J:
	cg = m.G5
	ax = cg
K:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ax
	ay = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[146])))
	aa = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[147])))
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ch, aa, ci)
	a = m.M
	if v == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		f = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
	f = v
k:
	cm = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[148])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aD == 0 {
		goto M
	}
	co = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	r = co
N:
	if r != 0 {
		goto O
	}
	aE = 0
	Q = f
	R = 13
	S = aE
	T = aE
P:
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		I = R
		J = S
		K = T
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		I = R
		J = S
		K = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = R
	J = S
	K = T
d:
	if J == 0 {
		L = I
		N = K
		goto e
	}
	U = I
	V = J
	W = K
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		L = U
		N = W
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		L = U
		N = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	L = U
	N = W
e:
	if N == 0 {
		c = L
		goto a
	}
	X = L
	Y = N
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		c = X
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	c = X
	goto a
I:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw != 0 {
		ax = aw
		goto K
	}
	c = 12
	goto a
L:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto l
	}
	cj = m.G20
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aA, ck)
	a = m.M
	if cl != 0 {
		goto S
	}
	c = 13
	goto a
l:
	aB = Fn5214(m, aa)
	a = m.M
	if aB != 0 {
		f = aB
		goto k
	}
	c = 13
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
M:
	cp = m.Env.PyObject_GetAttr(m, ab, aC)
	a = m.M
	r = cp
	goto N
O:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G32
	if cq == cr {
		goto T
	}
	w = f
	aJ = -2147483647
	aK = b + 4
	s = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	d = Fn5198(m, w, aK, aJ)
	a = m.M
	if s == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	O = 13
	if d == 0 {
		c = O
		goto a
	}
	cs = m.G26
	if d == cs {
		goto o
	}
	ct = m.G14
	if d == ct {
		goto o
	}
	cu = m.G5
	if d != cu {
		goto V
	}
o:
	cv = m.G26
	aS = base.B2i32(d == cv)
W:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	cw = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[146])))
	if aS != 0 {
		goto X
	}
	cx = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[151])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aV, ae, cy)
	a = m.M
	if x == 0 {
		goto Y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		g = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
	g = x
q:
	cW = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[148])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bA == 0 {
		goto Z
	}
	cY = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, ak, bz)
	a = m.M
	o = cY
aa:
	if o != 0 {
		goto ab
	}
	U = 14
	V = g
	W = 0
	goto Q
T:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG + 1
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	w = ac
	aJ = 2
	aK = b
	s = ad
	goto U
b:
	if E == 0 {
		I = F
		J = G
		K = H
		goto d
	}
	Q = E
	R = F
	S = G
	T = H
	goto P
g:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		E = z
		F = A
		G = B
		H = D
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		E = z
		F = A
		G = B
		H = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	E = z
	F = A
	G = B
	H = D
	goto b
s:
	if ar == 0 {
		E = ao
		F = ap
		G = aq
		H = as
		goto b
	}
	z = ao
	A = ap
	B = aq
	C = ar
	D = as
	goto g
h:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto ae
	}
	X = 16
	Y = e
	goto R
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		c = O
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = O
	goto a
V:
	aR = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aR < 0 {
		goto af
	}
	aS = aR
	goto W
X:
	cC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[149])))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aV, af, cD)
	a = m.M
	if y == 0 {
		goto ag
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		e = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
	e = y
	goto h
Y:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto t
	}
	cz = m.G20
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aX, cA)
	a = m.M
	if cB != 0 {
		goto ah
	}
	c = 14
	goto a
t:
	aY = Fn5214(m, ae)
	a = m.M
	if aY != 0 {
		g = aY
		goto q
	}
	c = 14
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
ag:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto u
	}
	cE = m.G20
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, a0, cF)
	a = m.M
	if cG != 0 {
		goto ai
	}
	c = 15
	goto a
u:
	a1 = Fn5214(m, af)
	a = m.M
	if a1 != 0 {
		e = a1
		goto h
	}
	c = 15
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
ae:
	cH = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[150])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a5 == 0 {
		goto aj
	}
	cJ = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, ag, a4)
	a = m.M
	j = cJ
ak:
	a6 = 16
	if j == 0 {
		goto v
	}
	a7 = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[150])))
	cN = m.Env.PyDict_SetItem(m, h, cM, j)
	a = m.M
	if cN < a7 {
		z = j
		A = a6
		B = a7
		C = h
		D = e
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	cO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[148])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bb == 0 {
		goto al
	}
	cQ = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ah, ba)
	a = m.M
	k = cQ
am:
	if k == 0 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = m.G32
	if cS == cT {
		goto an
	}
	l = 0
	t = e
	bg = b | 4
	bh = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	cU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	cV = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[152])))
	if n == 0 {
		bu = k
		bv = l
		bw = h
		bx = t
		goto ap
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aq:
	bj = m.Env.PyObject_Vectorcall(m, t, bg, bh, n)
	a = m.M
	if l == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if bj != 0 {
		Z = bj
		goto c
	}
	P = 0
	bu = P
	bv = P
	bw = P
	bx = P
ap:
	ao = bu
	ap = 15
	aq = bv
	ar = bw
	as = bx
	goto s
aj:
	cK = m.Env.PyObject_GetAttr(m, ag, a4)
	a = m.M
	j = cK
	goto ak
v:
	by = 0
	z = by
	A = a6
	B = by
	C = h
	D = e
	goto g
al:
	cR = m.Env.PyObject_GetAttr(m, ah, ba)
	a = m.M
	k = cR
	goto am
an:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bc {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bc + 1
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bd {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + 1
as:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	l = aj
	t = ai
	bg = b
	bh = 2
	goto ao
Z:
	cZ = m.Env.PyObject_GetAttr(m, ak, bz)
	a = m.M
	o = cZ
	goto aa
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = m.G32
	if c0 == c1 {
		goto at
	}
	p = 0
	bF = b + 4
	u = g
	bG = -2147483648
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[152])))
	if q == 0 {
		bR = p
		bS = u
		bT = o
		goto av
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
aw:
	bI = m.Env.PyObject_Vectorcall(m, u, bF, bG, q)
	a = m.M
	if p == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if bI != 0 {
		Z = bI
		goto c
	}
	an = 0
	bR = an
	bS = an
	bT = an
av:
	ao = bR
	ap = 14
	aq = bS
	ar = bT
	as = 0
	goto s
at:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bC + 1
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	p = am
	bF = b
	u = al
	bG = 1
	goto au
}
func Fn5353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bi, b, N, C, D, O, E, P, bj, bk, Q, bl, R, bm, S int32
	var q, bn, F, bo, G, T, H, U, bp, V, bq, W, r, br, bs, bt int32
	var e, bu, X, Y, d, bv, Z, bw, bx, aa, ab, by, ac, bz, ad, bA int32
	var bB, ae, bC, bD, bE, bF, af, ag, ah, ai, f, o, aj, bG, I, J int32
	var K, ak, c, al, bH, bI, g, am, an, bJ, ao, bK, ap, bL, bM, aq int32
	var ar, as, at, au, bN, bO, h, av, aw, bP, ax, bQ, ay, bR, bS, az int32
	var aA, aB, aC, aD, bT, bU, i, aE, aF, bV, aG, bW, aH, bX, bY, aI int32
	var aJ, aK, aL, aM, bZ, b0, j, aN, aO, b1, aP, b2, aQ, b3, b4, aR int32
	var aS, aT, aU, aV, aW, l, s, aX, aY, aZ, t, a0, n, a1, a2, u int32
	var a3, k, v, a4, a5, w, a6, a7, x, a8, a9, ba, y, b5, b6, b7 int32
	var z, bb, bc, A, bd, be, B, bf, bg, bh, p int32
	var b8, b9 int64
	_, _ = bt, b7
	L = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == L {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29060
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, r+106803, b)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	bh = m.G1
	Fn5307(m, bh+85417, 175, bh+1509)
	a = m.M
	p = 0
b:
	m.G0 = b + 96
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, y+106803, b+32)
	a = m.M
	goto e
c:
	bu = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[155])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if Z == 0 {
		goto E
	}
	bw = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, X, Y)
	a = m.M
	aa = bw
F:
	ab = 0
	if ab <= aa {
		goto G
	}
	u = 181
h:
	a3 = m.G1
	Fn5307(m, a3+85417, u, a3+1509)
	a = m.M
	k = ab
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		p = k
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		p = k
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		p = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = k
	goto b
o:
	if l2 != 2 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	bp = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < V {
		goto J
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = V + 1
J:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	e = W
	goto c
p:
	bj = m.G1
	bk = Fn5347(m, l3, l1+l2<<2, b+64, b+80, l2, C, bj+87280)
	a = m.M
	if bk < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		q = Q
		goto K
	}
	bl = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < R {
		goto L
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = R + 1
L:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	q = S
K:
	if 1 < uint32(l2) {
		e = q
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bn == 0 {
		ba = l2
		goto r
	}
	F = l2 + 1
	if F == 2 {
		e = q
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+80+F<<2)))
	if bo == 0 {
		ba = F
		goto r
	}
	e = q
	goto c
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto p
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto q
E:
	bx = m.Env.PyObject_SetAttr(m, d, X, Y)
	a = m.M
	aa = bx
	goto F
G:
	by = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[156])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if ad == 0 {
		goto O
	}
	bA = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, ac, e)
	a = m.M
	ae = bA
P:
	if 0 <= ae {
		goto Q
	}
	u = 182
	goto h
O:
	bB = m.Env.PyObject_SetAttr(m, d, ac, e)
	a = m.M
	ae = bB
	goto P
Q:
	bC = m.G26
	if e == bC {
		goto s
	}
	bD = m.G14
	if e == bD {
		goto s
	}
	bE = m.G5
	if e != bE {
		goto R
	}
s:
	bF = m.G26
	ag = base.B2i32(e == bF)
S:
	if ag == 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		c = e
		goto d
	}
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	I = ai
	J = e
U:
	if 1073741823 < I {
		c = J
		goto d
	}
	K = J
	ak = I + 1
V:
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	c = K
d:
	al = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if g != 0 {
		goto W
	}
	t = 185
l:
	a0 = m.G1
	Fn5307(m, a0+85417, t, a0+1509)
	a = m.M
	n = 0
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		k = n
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		k = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = n
	goto i
R:
	af = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= af {
		ag = af
		goto S
	}
	u = 184
	goto h
T:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		u = 184
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto d
	}
	aj = o + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if o == 1073741823 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		K = f
		ak = aj
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	I = bG
	J = f
	goto U
W:
	bJ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[159])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+76))
	if ap == 0 {
		goto X
	}
	bL = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, ao, g)
	a = m.M
	aq = bL
Y:
	if 0 <= aq {
		goto Z
	}
	l = g
	s = 185
n:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aZ = m.G1
	Fn5307(m, aZ+85417, s, aZ+1509)
	a = m.M
	n = 0
	goto m
X:
	bM = m.Env.PyObject_SetAttr(m, d, ao, g)
	a = m.M
	aq = bM
	goto Y
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
aa:
	au = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if h == 0 {
		t = 186
		goto l
	}
	bP = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[161])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bQ)+76))
	if ay == 0 {
		goto ab
	}
	bR = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, d, ax, h)
	a = m.M
	az = bR
ac:
	if 0 <= az {
		goto ad
	}
	l = h
	s = 186
	goto n
ab:
	bS = m.Env.PyObject_SetAttr(m, d, ax, h)
	a = m.M
	az = bS
	goto ac
ad:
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
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ae:
	aD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if i == 0 {
		t = 187
		goto l
	}
	bV = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[163])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aH == 0 {
		goto af
	}
	bX = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, d, aG, i)
	a = m.M
	aI = bX
ag:
	if 0 <= aI {
		goto ah
	}
	l = i
	s = 187
	goto n
af:
	bY = m.Env.PyObject_SetAttr(m, d, aG, i)
	a = m.M
	aI = bY
	goto ag
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
ai:
	aM = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), int32(0))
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
	if j == 0 {
		t = 188
		goto l
	}
	b1 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[165])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aQ == 0 {
		goto aj
	}
	b3 = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, d, aP, j)
	a = m.M
	aR = b3
ak:
	if 0 <= aR {
		goto al
	}
	l = j
	s = 188
	goto n
aj:
	b4 = m.Env.PyObject_SetAttr(m, d, aP, j)
	a = m.M
	aR = b4
	goto ak
al:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		n = aU
		goto m
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	n = aW
	goto m
}
func Fn6901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, bS, b, w, bT, bU, aj, bV, bW, bX, ak, bY, U, bZ, x, al int32
	var am, b0, b1, b2, an, ao, g, b3, ap, V, b4, aq, b5, b6, n, b7 int32
	var b8, W, X, ar, as, at, au, y, av, o, aw, b9, ax, z, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, ca, I, aI, aJ, d, aK, cb, cc int32
	var aL, aM, J, aN, cd, aO, Y, aP, aQ, A, ce, cf, cg, ch, aR, aS int32
	var ci, cj, ck, K, aT, Z, aU, aV, aW, aa, B, C, aX, aY, e, aZ int32
	var a0, cl, ab, j, D, cm, cn, a1, a2, a3, a4, a5, E, p, co, a6 int32
	var a7, a8, a9, cp, ac, cq, F, ba, bb, cr, cs, ct, bc, h, cu, bd int32
	var cv, be, cw, cx, f, bf, bg, bh, cy, bi, ad, cz, bj, cA, cB, q int32
	var cC, cD, ae, af, bk, bl, bm, bn, G, bo, r, bp, bq, i, br, bs int32
	var bt, bu, bv, bw, H, s, L, bx, by, ag, bz, bA, N, O, P, Q int32
	var bB, bC, bD, bE, bF, bG, bH, cE, bI, bJ, cF, cG, cH, t, u, v int32
	var R, S, T, bK, bL, k, l, bM, bN, ah, bO, bP, c, cI, bQ, cJ int32
	var bR int32
	_, _, _ = ch, ck, cH
	ai = 0
	bS = m.G0
	b = bS - 64
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bT {
	case 0:
		goto H
	case 1:
		goto I
	default:
		bR = ai
	}
J:
	m.G0 = b + 64
	return bR
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bR = cJ
	goto J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto m
a:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cI == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	bQ = m.G1
	Fn6255(m, bQ+15688, c, bQ+2714)
	a = m.M
	goto b
e:
	ah = 2378
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		c = ah
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		c = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = ah
	goto a
f:
	if l == 0 {
		c = k
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		c = k
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = k
	goto a
n:
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		k = S
		l = T
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		k = S
		l = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	k = S
	l = T
	goto f
h:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G13
	if aK == cb {
		goto K
	}
	cc = m.G11
	if aK != cc {
		goto L
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL != 2 {
		A = aL
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		aO = aM
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = cd
M:
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aP <= 1073741823 {
		aV = J
		aW = aP
		aa = Y
		goto p
	}
	B = J
	C = Y
q:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		E = B
		p = C
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY == 0 {
		a3 = d
		a4 = B
		a5 = C
		goto r
	}
	E = B
	p = C
g:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = E
	co = m.G5
	if p != co {
		goto N
	}
	a6 = m.G14
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		s = a6
		goto c
	}
	a8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	s = a8
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	if L == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
i:
	b3 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[168])))
	V = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aq == 0 {
		goto O
	}
	b5 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, V, ap)
	a = m.M
	n = b5
P:
	if n != 0 {
		goto Q
	}
	R = g
	S = 2378
	T = 0
	goto n
I:
	if l2 != 0 {
		goto R
	}
	c = 2378
	goto a
H:
	bU = m.G5
	if l2 == bU {
		goto S
	}
	aj = 2377
	if l2 == 0 {
		c = aj
		goto a
	}
	bV = m.G1
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+68460)
	a = m.M
	c = aj
	goto a
S:
	ak = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[166])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[167])))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bY, U, bZ)
	a = m.M
	if x == 0 {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		g = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	g = x
	goto i
T:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto s
	}
	b0 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, am, b1)
	a = m.M
	if b2 != 0 {
		goto U
	}
	c = 2378
	goto a
s:
	an = Fn6258(m, U)
	a = m.M
	if an != 0 {
		g = an
		goto i
	}
	c = 2378
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
R:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ao {
		d = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao + 1
	d = l2
	goto h
O:
	b6 = m.Env.PyObject_GetAttr(m, V, ap)
	a = m.M
	n = b6
	goto P
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = m.G32
	if b7 == b8 {
		goto V
	}
	y = g
	av = -2147483646
	o = 0
	aw = b + 52
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	ax = 0
	z = Fn6235(m, y, aw, av, ax)
	a = m.M
	if o == ax {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	aE = 2378
	if z == 0 {
		c = aE
		goto a
	}
	aF = Fn6701(m, l0, z, b+60)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if aF == 1 {
		goto X
	}
	if aF != 0 {
		c = aE
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	d = ca
	goto h
V:
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
Y:
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	y = W
	av = 3
	o = X
	aw = b + 48
	goto W
X:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
d:
	if t == 0 {
		k = u
		l = v
		goto f
	}
	R = t
	S = u
	T = v
	goto n
x:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bG = 0
	bH = 2378
	cE = Fn6738(m)
	a = m.M
	if cE != 0 {
		t = j
		u = bH
		v = bG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bI = m.G1
	if j != 0 {
		goto aa
	}
	bJ = 29060
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	cF = m.G34
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, bI+55889, b+32)
	a = m.M
	t = j
	u = bH
	v = bG
	goto d
z:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		t = N
		u = O
		v = Q
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		t = N
		u = O
		v = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	t = N
	u = O
	v = Q
	goto d
r:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	E = a4
	p = a5
	goto g
L:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(cl)+112))
	j = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto ac
	}
	bD = 0
	goto x
p:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW + 1
	B = aV
	C = aa
	goto q
ad:
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741824 <= aU {
		B = K
		C = Z
		goto q
	}
	aV = K
	aW = aU
	aa = Z
	goto p
o:
	if A < 3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ce = m.G1
	cf = m.G34
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, ce+106887, b)
	a = m.M
	goto e
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ == 2 {
		goto ad
	}
	A = aQ
	goto o
af:
	if A < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	aR = m.G1
	if A == 1 {
		goto ag
	}
	aS = 29060
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + aS
	ci = m.G34
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, aR+55889, b+16)
	a = m.M
	goto e
ag:
	aS = 107423
	goto ah
ac:
	D = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if D == 0 {
		bD = 1
		goto x
	}
	cm = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cn = Fn6741(m, cm, 2)
	a = m.M
	if !(0 <= cn) {
		N = j
		O = 2378
		P = e
		Q = D
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		E = j
		p = D
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		E = j
		p = D
		goto g
	}
	a3 = e
	a4 = j
	a5 = D
	goto r
ai:
	ag = 2379
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		c = ag
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		c = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = ag
	goto a
N:
	a9 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[166])))
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[169])))
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ac, cq)
	a = m.M
	if F == 0 {
		goto aj
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		h = F
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ba + 1
	h = F
B:
	cu = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[170])))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if be == 0 {
		goto ak
	}
	cw = m.T0[be].(func(*base.Module, int32, int32) int32)(m, h, bd)
	a = m.M
	f = cw
al:
	if f != 0 {
		goto am
	}
	bf = 0
	N = bf
	O = 2379
	P = h
	Q = bf
	goto z
aj:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto C
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, bb, cs)
	a = m.M
	if ct != 0 {
		goto an
	}
	c = 2379
	goto a
C:
	bc = Fn6258(m, ac)
	a = m.M
	if bc != 0 {
		h = bc
		goto B
	}
	c = 2379
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ak:
	cx = m.Env.PyObject_GetAttr(m, h, bd)
	a = m.M
	f = cx
	goto al
am:
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	cy = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[171])))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if bj == 0 {
		goto ao
	}
	cA = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ad, bi)
	a = m.M
	q = cA
ap:
	if q == 0 {
		goto ai
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = m.G32
	if cC == cD {
		goto aq
	}
	G = f
	bo = b + 52
	r = 0
	bp = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	bq = 0
	i = Fn6235(m, G, bo, bp, bq)
	a = m.M
	if r == bq {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if i != 0 {
		goto as
	}
	c = 2379
	goto a
ao:
	cB = m.Env.PyObject_GetAttr(m, ad, bi)
	a = m.M
	q = cB
	goto ap
aq:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bk + 1
at:
	bl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bl {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bl + 1
au:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	G = ae
	bo = b + 48
	r = af
	bp = 2
	goto ar
as:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		s = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	if H == 1073741823 {
		s = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = i
	goto c
aa:
	bJ = 107423
	goto ab
}
func Fn7433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, b, bD, g, bE, ab, bF, bG, bH, bI, ac, L, bJ, ad, bK, bL int32
	var h, ae, af, ag, bM, bN, ah, ai, N, aj, ak, al, am, bO, O, bP int32
	var s, an, ao, bQ, bR, bS, ap, j, bT, bU, P, Q, aq, ar, as, at int32
	var t, au, p, av, bV, d, aw, ax, ay, az, aA, bW, bX, aB, aC, G int32
	var aD, bY, aE, R, aF, aG, u, bZ, b0, b1, b2, aH, aI, aJ, b3, b4 int32
	var b5, H, aK, S, aL, T, aM, aN, v, w, aO, aP, e, aQ, aR, b6 int32
	var U, k, x, b7, b8, aS, aT, aU, aV, aW, y, z, A, b9, ca, cb int32
	var cc, aX, aY, q, aZ, a0, cd, ce, f, a1, a2, cf, B, cg, ch, V int32
	var ci, cj, ck, a3, l, cl, cm, cn, co, cp, W, a4, a5, cq, C, a6 int32
	var a7, cr, a8, X, cs, a9, ct, cu, i, cv, cw, cx, cy, ba, Y, bb int32
	var cz, bc, bd, be, I, bf, Z, cA, cB, D, J, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, cC, bp, bq, cD, cE, cF, br, E, F, bs, bt, bu int32
	var bv, K, bw, bx, n, o, by, bz, c, aa, cG, bA, r, bB int32
	_, _, _ = b2, b5, cF
	bC = m.G0
	b = bC - 48
	m.G0 = b
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bD != 0 {
		bB = 0
		goto F
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = m.G5
	if l2 == bE {
		goto G
	}
	ab = 536
	if l2 == 0 {
		c = ab
		goto a
	}
	bF = m.G1
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+68460)
	a = m.M
	c = ab
a:
	aa = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == aa {
		r = aa
		goto c
	}
	bA = m.G1
	Fn7429(m)
	a = m.M
	Fn7312(m, bA+94911, c, bA+3488)
	a = m.M
	r = aa
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7323(m, l0)
	a = m.M
	bB = r
F:
	m.G0 = b + 48
	return bB
G:
	bI = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[172])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ad == 0 {
		goto H
	}
	bK = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	h = bK
I:
	ae = 537
	if h == 0 {
		c = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
J:
	ag = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ah = m.Env.PyObject_VectorcallMethod(m, bN, b+40, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	N = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		ak = N
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj
K:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if ah == 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[175])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[176])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, O, bP)
	a = m.M
	if s == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		j = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	j = s
j:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G32
	if bT == bU {
		goto M
	}
	t = j
	au = b + 44
	p = 0
	av = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	d = Fn7310(m, t, au, av)
	a = m.M
	if p == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if d != 0 {
		goto O
	}
	c = 538
	goto a
H:
	bL = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	h = bL
	goto I
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bQ = m.G20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ao, bR)
	a = m.M
	if bS != 0 {
		goto P
	}
	c = 538
	goto a
l:
	ap = Fn7319(m, O)
	a = m.M
	if ap != 0 {
		j = ap
		goto j
	}
	c = 538
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
M:
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
R:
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
	t = P
	au = b + 40
	p = Q
	av = 2
	goto N
O:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G13
	if aA == bW {
		goto S
	}
	bX = m.G11
	if aA != bX {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB != 2 {
		u = aB
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		aE = aC
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aD + 1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = bY
U:
	R = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if aF <= 1073741823 {
		T = R
		aM = G
		aN = aF
		goto o
	}
	v = R
	w = G
p:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		y = v
		z = w
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		aU = v
		aV = d
		aW = w
		goto q
	}
	y = v
	z = w
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = m.G26
	if A == b9 {
		goto r
	}
	ca = m.G14
	if A == ca {
		goto r
	}
	cb = m.G5
	if A != cb {
		goto V
	}
r:
	cc = m.G26
	aY = base.B2i32(A == cc)
W:
	if aY == 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
X:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	f = m.Env.PyObject_VectorcallMethod(m, ce, b+40, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if f != 0 {
		goto Y
	}
	c = 539
	goto a
b:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		c = o
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto a
u:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if E == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	K = 538
	if F == 0 {
		c = K
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		c = K
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = K
	goto a
w:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cC = Fn7435(m)
	a = m.M
	if cC != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	bp = m.G1
	if k != 0 {
		goto aa
	}
	bq = 29060
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + bq
	cD = m.G34
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bp+55889, b+32)
	a = m.M
Z:
	br = 0
	if k != 0 {
		E = br
		F = br
		goto u
	}
	c = 538
	goto a
q:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	y = aU
	z = aW
	goto d
T:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ac
	}
	n = d
	o = 538
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
	v = T
	w = aM
	goto p
ad:
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
ae:
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aL {
		v = S
		w = H
		goto p
	}
	T = S
	aM = H
	aN = aL
	goto o
n:
	if u < 3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bZ = m.G1
	b0 = m.G34
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bZ+106887, b)
	a = m.M
	n = d
	o = 538
	goto b
S:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG == 2 {
		goto ad
	}
	u = aG
	goto n
af:
	aH = 538
	if u < 0 {
		n = d
		o = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	aI = m.G1
	if u != 0 {
		goto ag
	}
	aJ = 29060
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b3 = m.G34
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aI+55889, b+16)
	a = m.M
	n = d
	o = aH
	goto b
ag:
	aJ = 107423
	goto ah
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b6)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		bm = 0
		goto w
	}
	x = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		bm = 1
		goto w
	}
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b8 = Fn7434(m, b7)
	a = m.M
	if b8 < 0 {
		E = x
		F = e
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		y = x
		z = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		y = x
		z = k
		goto d
	}
	aU = x
	aV = e
	aW = k
	goto q
V:
	aX = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto W
	}
	c = 539
	goto a
z:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if bc == 0 {
		goto ai
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bf + 1
aj:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[178])))
	D = m.Env.PyObject_VectorcallMethod(m, cB, b+40, int32(-2147483647), Z)
	a = m.M
	Fn7290(m, I)
	a = m.M
	J = 541
	if D == Z {
		c = J
		goto a
	}
	bg = 0
	Fn7343(m, D, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		c = J
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = J
	goto a
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bb {
		r = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb + 1
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = cz
	goto c
s:
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[179])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a9 == 0 {
		goto al
	}
	ct = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, X, a8)
	a = m.M
	i = ct
am:
	if i != 0 {
		goto an
	}
	c = 540
	goto a
Y:
	cf = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[180])))
	cg = m.G5
	if B != cg {
		goto ao
	}
	ch = m.G5
	if f != ch {
		goto e
	}
	C = 0
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if C == 0 {
		goto ak
	}
	goto s
ap:
	cq = m.Env.PyUnicode_Equal(m, f, B)
	a = m.M
	C = base.B2i32(cq == 0)
	goto f
e:
	a3 = 539
	l = m.Env.PyObject_RichCompare(m, f, B, int32(3))
	a = m.M
	if l == 0 {
		n = f
		o = a3
		goto b
	}
	cl = m.G26
	if l == cl {
		goto C
	}
	cm = m.G14
	if l == cm {
		goto C
	}
	cn = m.G5
	if l != cn {
		goto aq
	}
C:
	co = m.G26
	W = base.B2i32(l == co)
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if W < 0 {
		n = f
		o = a3
		goto b
	}
	C = W
	goto f
ao:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G25
	if V == ci {
		goto e
	}
	cj = m.G27
	if V != cj {
		goto as
	}
	if f != B {
		goto e
	}
	C = 0
	goto f
as:
	ck = m.G33
	if V != ck {
		goto e
	}
	if f != B {
		goto ap
	}
	C = 0
	goto f
aq:
	cp = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	W = cp
	goto ar
al:
	cu = m.Env.PyObject_GetAttr(m, X, a8)
	a = m.M
	i = cu
	goto am
an:
	cv = m.G26
	if i == cv {
		goto E
	}
	cw = m.G14
	if i == cw {
		goto E
	}
	cx = m.G5
	if i != cx {
		goto at
	}
E:
	cy = m.G26
	bc = base.B2i32(i == cy)
	goto z
at:
	ba = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ba {
		bc = ba
		goto z
	}
	n = i
	o = 540
	goto b
ai:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		r = bj
		goto c
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	r = bl
	goto c
aa:
	bq = 107423
	goto ab
}
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, b, bD, g, bE, ab, bF, bG, bH, bI, ac, L, bJ, ad, bK, bL int32
	var h, ae, af, ag, bM, bN, ah, ai, N, aj, ak, al, am, bO, O, bP int32
	var s, an, ao, bQ, bR, bS, ap, j, bT, bU, P, Q, aq, ar, as, at int32
	var t, au, p, av, bV, d, aw, ax, ay, az, aA, bW, bX, aB, aC, G int32
	var aD, bY, aE, R, aF, aG, u, bZ, b0, b1, b2, aH, aI, aJ, b3, b4 int32
	var b5, H, aK, S, aL, T, aM, aN, v, w, aO, aP, e, aQ, aR, b6 int32
	var U, k, x, b7, b8, aS, aT, aU, aV, aW, y, z, A, b9, ca, cb int32
	var cc, aX, aY, q, aZ, a0, cd, ce, f, a1, a2, cf, B, cg, ch, V int32
	var ci, cj, ck, a3, l, cl, cm, cn, co, cp, W, a4, a5, cq, C, a6 int32
	var a7, cr, a8, X, cs, a9, ct, cu, i, cv, cw, cx, cy, ba, Y, bb int32
	var cz, bc, bd, be, I, bf, Z, cA, cB, D, J, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, cC, bp, bq, cD, cE, cF, br, E, F, bs, bt, bu int32
	var bv, K, bw, bx, n, o, by, bz, c, aa, cG, bA, r, bB int32
	_, _, _ = b2, b5, cF
	bC = m.G0
	b = bC - 48
	m.G0 = b
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bD != 0 {
		bB = 0
		goto F
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = m.G5
	if l2 == bE {
		goto G
	}
	ab = 642
	if l2 == 0 {
		c = ab
		goto a
	}
	bF = m.G1
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+68460)
	a = m.M
	c = ab
a:
	aa = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == aa {
		r = aa
		goto c
	}
	bA = m.G1
	Fn7429(m)
	a = m.M
	Fn7312(m, bA+94911, c, bA+3488)
	a = m.M
	r = aa
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7323(m, l0)
	a = m.M
	bB = r
F:
	m.G0 = b + 48
	return bB
G:
	bI = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[172])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ad == 0 {
		goto H
	}
	bK = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	h = bK
I:
	ae = 643
	if h == 0 {
		c = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
J:
	ag = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ah = m.Env.PyObject_VectorcallMethod(m, bN, b+40, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	N = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		ak = N
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj
K:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if ah == 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[175])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[176])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, O, bP)
	a = m.M
	if s == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		j = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	j = s
j:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G32
	if bT == bU {
		goto M
	}
	t = j
	au = b + 44
	p = 0
	av = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	d = Fn7310(m, t, au, av)
	a = m.M
	if p == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if d != 0 {
		goto O
	}
	c = 644
	goto a
H:
	bL = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	h = bL
	goto I
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bQ = m.G20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ao, bR)
	a = m.M
	if bS != 0 {
		goto P
	}
	c = 644
	goto a
l:
	ap = Fn7319(m, O)
	a = m.M
	if ap != 0 {
		j = ap
		goto j
	}
	c = 644
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
M:
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
R:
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
	t = P
	au = b + 40
	p = Q
	av = 2
	goto N
O:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G13
	if aA == bW {
		goto S
	}
	bX = m.G11
	if aA != bX {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB != 2 {
		u = aB
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		aE = aC
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aD + 1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = bY
U:
	R = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if aF <= 1073741823 {
		T = R
		aM = G
		aN = aF
		goto o
	}
	v = R
	w = G
p:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		y = v
		z = w
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		aU = v
		aV = d
		aW = w
		goto q
	}
	y = v
	z = w
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = m.G26
	if A == b9 {
		goto r
	}
	ca = m.G14
	if A == ca {
		goto r
	}
	cb = m.G5
	if A != cb {
		goto V
	}
r:
	cc = m.G26
	aY = base.B2i32(A == cc)
W:
	if aY == 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
X:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	f = m.Env.PyObject_VectorcallMethod(m, ce, b+40, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if f != 0 {
		goto Y
	}
	c = 645
	goto a
b:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		c = o
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto a
u:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if E == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	K = 644
	if F == 0 {
		c = K
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		c = K
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = K
	goto a
w:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cC = Fn7435(m)
	a = m.M
	if cC != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	bp = m.G1
	if k != 0 {
		goto aa
	}
	bq = 29060
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + bq
	cD = m.G34
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bp+55889, b+32)
	a = m.M
Z:
	br = 0
	if k != 0 {
		E = br
		F = br
		goto u
	}
	c = 644
	goto a
q:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	y = aU
	z = aW
	goto d
T:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ac
	}
	n = d
	o = 644
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
	v = T
	w = aM
	goto p
ad:
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
ae:
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aL {
		v = S
		w = H
		goto p
	}
	T = S
	aM = H
	aN = aL
	goto o
n:
	if u < 3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bZ = m.G1
	b0 = m.G34
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bZ+106887, b)
	a = m.M
	n = d
	o = 644
	goto b
S:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG == 2 {
		goto ad
	}
	u = aG
	goto n
af:
	aH = 644
	if u < 0 {
		n = d
		o = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	aI = m.G1
	if u != 0 {
		goto ag
	}
	aJ = 29060
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b3 = m.G34
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aI+55889, b+16)
	a = m.M
	n = d
	o = aH
	goto b
ag:
	aJ = 107423
	goto ah
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b6)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		bm = 0
		goto w
	}
	x = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		bm = 1
		goto w
	}
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b8 = Fn7434(m, b7)
	a = m.M
	if b8 < 0 {
		E = x
		F = e
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		y = x
		z = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		y = x
		z = k
		goto d
	}
	aU = x
	aV = e
	aW = k
	goto q
V:
	aX = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto W
	}
	c = 645
	goto a
z:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if bc == 0 {
		goto ai
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bf + 1
aj:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[178])))
	D = m.Env.PyObject_VectorcallMethod(m, cB, b+40, int32(-2147483647), Z)
	a = m.M
	Fn7290(m, I)
	a = m.M
	J = 647
	if D == Z {
		c = J
		goto a
	}
	bg = 0
	Fn7343(m, D, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		c = J
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = J
	goto a
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bb {
		r = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb + 1
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = cz
	goto c
s:
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[179])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a9 == 0 {
		goto al
	}
	ct = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, X, a8)
	a = m.M
	i = ct
am:
	if i != 0 {
		goto an
	}
	c = 646
	goto a
Y:
	cf = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[180])))
	cg = m.G5
	if B != cg {
		goto ao
	}
	ch = m.G5
	if f != ch {
		goto e
	}
	C = 0
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if C == 0 {
		goto ak
	}
	goto s
ap:
	cq = m.Env.PyUnicode_Equal(m, f, B)
	a = m.M
	C = base.B2i32(cq == 0)
	goto f
e:
	a3 = 645
	l = m.Env.PyObject_RichCompare(m, f, B, int32(3))
	a = m.M
	if l == 0 {
		n = f
		o = a3
		goto b
	}
	cl = m.G26
	if l == cl {
		goto C
	}
	cm = m.G14
	if l == cm {
		goto C
	}
	cn = m.G5
	if l != cn {
		goto aq
	}
C:
	co = m.G26
	W = base.B2i32(l == co)
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if W < 0 {
		n = f
		o = a3
		goto b
	}
	C = W
	goto f
ao:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G25
	if V == ci {
		goto e
	}
	cj = m.G27
	if V != cj {
		goto as
	}
	if f != B {
		goto e
	}
	C = 0
	goto f
as:
	ck = m.G33
	if V != ck {
		goto e
	}
	if f != B {
		goto ap
	}
	C = 0
	goto f
aq:
	cp = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	W = cp
	goto ar
al:
	cu = m.Env.PyObject_GetAttr(m, X, a8)
	a = m.M
	i = cu
	goto am
an:
	cv = m.G26
	if i == cv {
		goto E
	}
	cw = m.G14
	if i == cw {
		goto E
	}
	cx = m.G5
	if i != cx {
		goto at
	}
E:
	cy = m.G26
	bc = base.B2i32(i == cy)
	goto z
at:
	ba = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ba {
		bc = ba
		goto z
	}
	n = i
	o = 646
	goto b
ai:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		r = bj
		goto c
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	r = bl
	goto c
aa:
	bq = 107423
	goto ab
}
func Fn8368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, am, bL, F, an, Q, ao, R, ap, bM, bN, S, aq, T, ar int32
	var G, bO, bP, bQ, bR, bS, as, U, V, at, bT, au, av, W, k, l int32
	var bU, bV, bW, bX, aw, d, w, ax, bY, bZ, ay, az, H, b0, aA, aB int32
	var aC, c, X, f, h, b1, b2, aD, b3, Y, aE, Z, aF, aa, aG, ab int32
	var aH, aI, b4, b5, b6, aJ, aK, aL, aM, aN, g, I, aO, aP, aQ, aR int32
	var b7, ac, b8, x, aS, aT, b9, ca, cb, aU, i, cc, aV, cd, aW, ce int32
	var cf, e, ad, aX, aY, cg, aZ, ch, a0, ci, cj, j, n, a1, ck, cl int32
	var ae, af, a2, a3, a4, a5, y, a6, o, a7, a8, z, a9, ba, bb, bc int32
	var bd, be, bf, bg, cm, cn, J, bh, bi, bj, bk, bl, bm, ag, ah, bn int32
	var bo, ai, aj, ak, al, bp, p, q, r, s, A, t, bq, br, bs, bt int32
	var bu, bv, bw, bx, B, C, by, u, v, bz, bA, K, bB, bC, L, bD int32
	var bE, D, N, co, cp, cq, O, bF, bG, P, bH, bI, bJ, E int32
	var cr int64
	_, _ = bQ, cq
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	am = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	cr = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto q
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto r
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 16374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 29060
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, G+106803, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bJ = m.G1
	Fn8163(m, bJ+16349, 78, bJ+1010)
	a = m.M
	E = 0
d:
	m.G0 = b + 80
	return E
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 16374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 29060
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, N+106803, b+32)
	a = m.M
	goto b
N:
	D = k + 2
	goto a
O:
	D = k + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bY = m.G11
	if ax == bY {
		goto P
	}
	bZ = m.G13
	if ax != bZ {
		goto Q
	}
P:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		az = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	az = 0
R:
	aC = 0
	c = w
	X = az
S:
	f = 0
	h = aC
i:
	if X != 0 {
		goto T
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b1 != b2 {
		goto U
	}
	if aD <= h {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b3+h<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aE < 1073741824 {
		aa = Y
		aG = aE
		goto s
	}
	ab = Y
t:
	g = ab
	I = h + 1
V:
	if f == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
W:
	aR = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[183])))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[184])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ac, b8)
	a = m.M
	if x == 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
u:
	cc = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[185])))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aW == 0 {
		goto Y
	}
	ce = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, i, aV)
	a = m.M
	e = ce
Z:
	ad = 80
	if e != 0 {
		goto aa
	}
	ag = i
	ah = 0
v:
	p = d
	q = ag
	r = ah
	s = g
	A = c
	t = ad
w:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if p == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if r == 0 {
		B = s
		C = t
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		B = s
		C = t
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		B = s
		C = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	B = s
	C = t
g:
	by = m.G1
	Fn8163(m, by+16349, C, by+1010)
	a = m.M
	u = 0
	v = B
y:
	if v == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		E = u
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		E = u
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		E = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = u
	goto d
z:
	as = (2 - l2) & 3
	if as == 0 {
		W = l2
		goto ab
	}
	U = l2
	V = b + 56 + l2<<2
	at = as
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if bT == 0 {
		D = U
		goto a
	}
	au = U + 1
	av = at + -1
	if av != 0 {
		U = au
		V = V + 4
		at = av
		goto ac
	}
	W = au
ab:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = W
	l = b + 56 + W<<2
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if bU == 0 {
		D = k
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bV != 0 {
		goto ae
	}
	D = k + 1
	goto a
K:
	bR = m.G1
	bS = Fn8352(m, l3, an, b+64, b+56, l2, F, bR+16374)
	a = m.M
	if bS < 0 {
		goto b
	}
	goto z
q:
	if l2 != 2 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto e
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bM = m.G1
	bN = Fn8352(m, l3, an, b+64, b+56, l2, F, bM+16374)
	a = m.M
	if bN < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto z
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto r
ae:
	bW = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bW == 0 {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bX == 0 {
		goto O
	}
	aw = k + 4
	if aw != 2 {
		k = aw
		l = l + 16
		goto ad
	}
	goto e
o:
	bp = 0
	p = bp
	q = bp
	r = ai
	s = aj
	A = ak
	t = al
	goto w
Q:
	H = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if H == 0 {
		B = 0
		C = 79
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if aA != 0 {
		aC = -1
		c = H
		X = aA
		goto S
	}
	aB = 0
	ai = aB
	aj = aB
	ak = H
	al = 79
	goto o
A:
	p = d
	q = 0
	r = bn
	s = g
	A = c
	t = bo
	goto w
B:
	bn = 0
	bo = 80
	goto A
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		u = aL
		v = f
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	u = aN
	v = f
	goto y
T:
	aH = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aH != 0 {
		g = aH
		I = h
		goto V
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto f
	}
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn8197(m, aI, b5)
	a = m.M
	if b6 != 0 {
		goto aj
	}
	ai = 0
	aj = f
	ak = c
	al = 79
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
	ab = aa
	goto t
U:
	if aD <= h {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		ab = Z
		goto t
	}
	aa = Z
	aG = aF
	goto s
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
X:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ak
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aT, ca)
	a = m.M
	if cb == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aU = Fn8166(m, ac)
	a = m.M
	if aU == 0 {
		goto B
	}
	i = aU
	goto u
Y:
	cf = m.Env.PyObject_GetAttr(m, i, aV)
	a = m.M
	e = cf
	goto Z
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cg = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[186])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a0 == 0 {
		goto al
	}
	ci = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	j = ci
am:
	if j != 0 {
		goto an
	}
	ag = 0
	ah = e
	goto v
al:
	cj = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	j = cj
	goto am
an:
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n == 0 {
		ag = j
		ah = e
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G32
	if ck == cl {
		goto ap
	}
	y = e
	a6 = -2147483645
	o = 0
	a7 = b + 64 | 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	a8 = 0
	z = Fn8156(m, y, a7, a6, a8)
	a = m.M
	if o == a8 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if z != 0 {
		goto ar
	}
	bn = 0
	bo = ad
	goto A
ap:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	y = ae
	a6 = 4
	o = af
	a7 = b + 64
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	J = m.Env.PyObject_VectorcallMethod(m, cn, b+64, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if J == 0 {
		ai = 0
		aj = g
		ak = c
		al = ad
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		f = g
		h = I
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		f = g
		h = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = g
	h = I
	goto i
}
func Fn8548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bz, b, bA, P, Q, ai, bB, bC, p, H, bD, bE, bF, I, aj int32
	var y, bG, bH, ak, bI, al, bJ, bK, R, J, bL, bM, bN, am, an, bO int32
	var bP, ao, bQ, ap, bR, bS, bT, bU, u, S, aq, bV, T, bW, z, ar int32
	var as, bX, bY, bZ, at, k, b0, b1, U, V, au, av, aw, ax, A, v int32
	var ay, az, K, aA, aB, aC, aD, aE, b2, aF, b3, b4, W, b5, b6, aG int32
	var b7, aH, b8, b9, ca, cb, X, aI, cc, Y, cd, B, aJ, aK, ce, cf int32
	var cg, aL, l, ch, ci, Z, aa, aM, aN, aO, aP, w, C, aQ, aR, aS int32
	var aT, aU, aV, aW, ab, d, c, e, aX, cj, ac, ck, D, aY, aZ, cl int32
	var cm, cn, a0, f, co, a1, cp, a2, cq, cr, n, L, a3, cs, ct, ad int32
	var ae, a4, a5, a6, a7, a8, E, x, a9, o, ba, bb, bc, bd, af, cu int32
	var be, cv, bf, cw, cx, F, N, bg, bh, bi, bj, bk, bl, ag, bm, bn int32
	var bo, g, h, i, j, bp, q, r, s, t, bq, br, bs, bt, bu, bv int32
	var O, bw, bx, by, G int32
	var cy int64
	_, _ = bF, bN
	ah = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bA = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == ah {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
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
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 47662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 107423
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, J+106803, b)
	a = m.M
b:
	by = m.G1
	Fn8467(m, by+47632, 42, by+2696)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
d:
	if q == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	if s == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		G = t
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		G = t
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		G = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	G = t
	goto c
a:
	bp = m.G1
	Fn8467(m, bp+47632, j, bp+2696)
	a = m.M
	q = g
	r = h
	s = i
	t = 0
	goto d
p:
	bo = 0
	g = bo
	h = bm
	i = bo
	j = bn
	goto a
h:
	g = u
	h = ag
	i = 0
	j = 46
	goto a
q:
	bm = 0
	bn = 49
	goto p
J:
	bl = 0
	g = bl
	h = bl
	i = ab
	j = 49
	goto a
r:
	aX = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[189])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[191])))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ac, ck)
	a = m.M
	if D == 0 {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		f = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aY + 1
	f = D
s:
	co = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[192])))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if a2 == 0 {
		goto L
	}
	cq = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	n = cq
M:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto N
	}
	if 1073741823 < L {
		goto t
	}
	a3 = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ct = m.G32
	if cs == ct {
		goto O
	}
	a8 = b + 68
	E = n
	x = 0
	a9 = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	o = Fn8466(m, E, a8, a9)
	a = m.M
	if x == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto u
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	af = 50
	if o == 0 {
		g = d
		h = c
		i = e
		j = af
		goto a
	}
	cu = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[193])))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if bf == 0 {
		goto Q
	}
	cw = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, o, be)
	a = m.M
	F = cw
R:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if F == 0 {
		goto S
	}
	if 1073741823 < N {
		q = d
		r = c
		s = e
		t = F
		goto d
	}
	bg = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		q = d
		r = c
		s = e
		t = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = d
	r = c
	s = e
	t = F
	goto d
T:
	aI = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[189])))
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[190])))
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cc, Y, cd)
	a = m.M
	if B == 0 {
		goto U
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		l = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ + 1
	l = B
v:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ci = m.G32
	if ch == ci {
		goto V
	}
	w = 0
	C = l
	aQ = b + 68
	aR = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aS = Fn8466(m, C, aQ, aR)
	a = m.M
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	ab = 0
	if aS == ab {
		goto J
	}
	d = 0
	c = aS
	e = ab
	goto r
x:
	S = 0
	if u != 0 {
		goto X
	}
	bm = S
	bn = 45
	goto p
y:
	bT = m.G33
	bU = m.Env.PyObject_VectorcallDict(m, bT, al, int32(-2147483646), int32(0))
	a = m.M
	u = bU
	goto x
z:
	bQ = m.G33
	ap = *(*int32)(unsafe.Add(a, uint32(bQ+ao)))
	if ap == 0 {
		goto y
	}
	bR = m.G33
	bS = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, al, -2147483646, 0)
	a = m.M
	u = bS
	goto x
Y:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bO&8 == 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ao = bP
	goto z
Z:
	if p == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+87)))
	if bH&8 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	al = b + 68
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[195])))
	bK = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bJ != R {
		goto Y
	}
	ao = 24
	goto z
n:
	if l2 != 1 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	y = I
	goto k
o:
	bB = m.G1
	bC = Fn8543(m, l3, l1+l2<<2, b+64, b+60, l2, P, bB+47662)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bC < 0 {
		goto Z
	}
	if l2 != 0 {
		y = p
		goto k
	}
	if p != 0 {
		y = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 47662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 107423
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, H+106803, b+32)
	a = m.M
	goto b
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto o
X:
	aq = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[189])))
	T = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[190])))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bV, T, bW)
	a = m.M
	if z == 0 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		k = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	k = z
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b1 = m.G32
	if b0 == b1 {
		goto ad
	}
	A = k
	v = 0
	ay = b + 68
	az = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	K = Fn8466(m, A, ay, az)
	a = m.M
	if v == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if K != 0 {
		goto af
	}
	ag = 0
	goto h
ac:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bX = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, as, bY)
	a = m.M
	if bZ == 0 {
		ag = S
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn8473(m, T)
	a = m.M
	if at == 0 {
		ag = S
		goto h
	}
	k = at
	goto A
ad:
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
ah:
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ai:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto C
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	A = U
	v = V
	ay = b + 64
	az = 2
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aE = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	aF = b + 68
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[195])))
	b4 = m.G42
	W = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if b3 != W {
		goto aj
	}
	aG = 24
ak:
	b7 = m.G42
	aH = *(*int32)(unsafe.Add(a, uint32(b7+aG)))
	if aH == 0 {
		goto D
	}
	b8 = m.G42
	b9 = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, b8, aF, -2147483646, 0)
	a = m.M
	X = b9
al:
	if X != 0 {
		d = u
		c = X
		e = K
		goto r
	}
	g = u
	h = 0
	i = K
	j = 47
	goto a
D:
	ca = m.G42
	cb = m.Env.PyObject_VectorcallDict(m, ca, aF, int32(-2147483646), int32(0))
	a = m.M
	X = cb
	goto al
aj:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+85)))
	if b5&8 == 0 {
		goto D
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	aG = b6
	goto ak
U:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto am
	}
	ce = m.G20
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aK, cf)
	a = m.M
	if cg == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aL = Fn8473(m, Y)
	a = m.M
	if aL == 0 {
		goto q
	}
	l = aL
	goto v
V:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	w = aa
	C = Z
	aQ = b + 64
	aR = 2
	goto W
m:
	g = d
	h = c
	i = e
	j = 50
	goto a
K:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ap
	}
	cl = m.G20
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aZ, cm)
	a = m.M
	if cn == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a0 = Fn8473(m, ac)
	a = m.M
	if a0 == 0 {
		goto m
	}
	f = a0
	goto s
L:
	cr = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	n = cr
	goto M
F:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto m
N:
	bi = 50
	if 1073741823 < L {
		g = d
		h = c
		i = e
		j = bi
		goto a
	}
	bj = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		g = d
		h = c
		i = e
		j = bi
		goto a
	}
	bk = f
	goto F
O:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	a8 = b + 64
	E = ad
	x = ae
	a9 = 2
	goto P
Q:
	cx = m.Env.PyObject_GetAttr(m, o, be)
	a = m.M
	F = cx
	goto R
S:
	if 1073741823 < N {
		g = d
		h = c
		i = e
		j = af
		goto a
	}
	bh = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh == 0 {
		bk = o
		goto F
	}
	g = d
	h = c
	i = e
	j = af
	goto a
}
func Fn8808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ac, bG, ad, S, T, ae, U, af, bH, bI, ag, C, ah, V int32
	var bJ, D, bK, bL, bM, E, ai, aj, F, ak, W, X, al, G, am, c int32
	var bN, an, d, bO, ao, bP, p, bQ, ap, aq, ar, bR, bS, bT, H, as int32
	var at, au, bU, h, av, bV, bW, aw, I, ax, J, bX, ay, bY, az, bZ int32
	var b0, i, aA, j, aB, aC, aD, b1, aE, b2, aF, b3, b4, k, q, aG int32
	var aH, aI, aJ, u, aK, aL, b5, b6, Y, Z, aM, aN, aO, aP, r, aQ int32
	var v, aR, aS, aT, aU, aV, aW, aX, aY, b7, aZ, b8, a0, b9, ca, e int32
	var cb, a1, cc, a2, cd, ce, f, w, a3, a4, a5, a6, cf, cg, aa, ab int32
	var a7, a8, a9, ba, bb, s, bc, x, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, K, bo, y, z, A, bp, bq, br, L, N, O, P, bs int32
	var bt, l, n, o, bu, bv, bw, bx, by, bz, g, bA, t, Q, bB, bC int32
	var R, bD, bE, B int32
	var ch int64
	_, _, _ = bM, bQ, bT
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 82216
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	ap = p + 7696
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto M
	}
	aq = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto O
	}
	ar = p + 29060
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, p+106803, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	au = m.G1
	Fn8606(m, au+82197, 947, au+1614)
	a = m.M
	B = 0
c:
	m.G0 = b + 80
	return B
q:
	av = 949
	if h == 0 {
		g = av
		goto a
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[199])))
	aw = Fn8737(m, h, bW)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if aw < 0 {
		goto Q
	}
	if 1073741823 < I {
		goto r
	}
	ax = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw == 0 {
		goto R
	}
	if 1073741823 < J {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
S:
	bX = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[198])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if az == 0 {
		goto T
	}
	bZ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	i = bZ
U:
	aA = 0
	if i != 0 {
		goto V
	}
	bo = 0
W:
	y = bo
	z = 0
	A = aA
h:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	br = 950
	if A == 0 {
		l = y
		n = z
		o = br
		goto i
	}
	L = y
	N = z
	O = br
	P = A
X:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		l = L
		n = N
		o = O
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		l = L
		n = N
		o = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	l = L
	n = N
	o = O
i:
	if n == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		g = o
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		g = o
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		g = o
		goto a
	}
	by = l
	bz = o
Y:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	g = bz
a:
	bA = m.G1
	Fn8606(m, bA+82197, g, bA+1614)
	a = m.M
	t = 0
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		B = t
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		B = t
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = t
	goto c
Z:
	bU = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	h = bU
	goto q
d:
	bN = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[198])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ao == 0 {
		goto Z
	}
	bP = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	h = bP
	goto q
n:
	switch l2 + -1 {
	case 0:
		W = 0
		goto u
	case 1:
		goto aa
	default:
		goto J
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
o:
	bH = m.G1
	bI = Fn8707(m, l3, l1+l2<<2, b+56, b+72, l2, S, bH+82216)
	a = m.M
	if bI < 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag != 0 {
		V = ag
		goto ab
	}
	C = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	V = C
ab:
	if l2 != 0 {
		c = V
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bJ != 0 {
		c = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 82216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 107423
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, D+106803, b+32)
	a = m.M
	goto f
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	goto o
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto p
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	if W != 0 {
		c = W
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c = G
	goto d
aa:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	W = F
	goto u
K:
	ap = p + 8377
	goto L
M:
	aq = 1
	goto N
O:
	ar = p + 107423
	goto P
e:
	L = K
	N = 0
	O = 952
	P = c
	goto X
v:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		K = f
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		K = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = f
	goto e
Q:
	if 1073741823 < I {
		g = av
		goto a
	}
	bk = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	bl = 949
	if bk == 0 {
		by = h
		bz = bl
		goto Y
	}
	g = bl
	goto a
R:
	if 1073741823 < J {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
ai:
	b7 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[198])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if a0 == 0 {
		goto aj
	}
	b9 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	e = b9
ak:
	if e != 0 {
		goto al
	}
	K = 0
	goto e
T:
	b0 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	i = b0
	goto U
V:
	j = m.Env.PyNumber_Negative(m, i)
	a = m.M
	if j == 0 {
		aB = 0
		y = aB
		z = aB
		A = i
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	b1 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[200])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aF == 0 {
		goto am
	}
	b3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	k = b3
an:
	if k != 0 {
		goto ao
	}
	y = 0
	z = j
	A = aA
	goto h
am:
	b4 = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	k = b4
	goto an
ao:
	q = m.Env.PyNumber_FloorDivide(m, j, k)
	a = m.M
	if q == 0 {
		y = 0
		z = j
		A = k
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	u = m.Env.PyNumber_Negative(m, q)
	a = m.M
	if u == 0 {
		bo = q
		goto W
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G32
	if b5 == b6 {
		goto ap
	}
	r = 0
	aQ = b + 60
	v = c
	aR = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aS = Fn8592(m, v, aQ, aR)
	a = m.M
	if r == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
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
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if aS != 0 {
		t = aS
		goto t
	}
	g = 950
	goto a
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
as:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	r = Z
	aQ = b + 56
	v = Y
	aR = 2
	goto aq
aj:
	ca = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	e = ca
	goto ak
al:
	cb = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[200])))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if a2 == 0 {
		goto at
	}
	cd = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	f = cd
au:
	if f == 0 {
		goto v
	}
	w = m.Env.PyNumber_FloorDivide(m, e, f)
	a = m.M
	if w == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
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
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G32
	if cf == cg {
		goto av
	}
	bb = -2147483647
	s = 0
	bc = b + 60
	x = c
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	bd = Fn8592(m, x, bc, bb)
	a = m.M
	if s == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if bd != 0 {
		t = bd
		goto t
	}
	g = 952
	goto a
at:
	ce = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	f = ce
	goto au
av:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8 + 1
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bb = 2
	s = ab
	bc = b + 56
	x = aa
	goto aw
}
func Fn9431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, a3, b, A, B, C, R, D, S, E, T, F, U, G, V, a4 int32
	var a5, W, a6, X, a7, Y, g, Z, a8, aa, a9, ab, h, ba, H, bb int32
	var I, bc, l, ac, ad, n, ae, J, K, L, af, N, ag, O, ah, bd int32
	var ai, be, aj, P, bf, ak, bg, al, i, bh, am, an, bi, bj, bk, d int32
	var e, bl, ao, ap, aq, c, bm, ar, bn, bo, as, at, bp, au, bq, av int32
	var br, bs, aw, bt, ax, bu, ay, bv, bw, az, bx, aA, by, aB, bz, bA int32
	var aC, aD, aE, aF, o, aG, f, p, aH, aI, q, aJ, aK, r, aL, aM int32
	var s, aN, aO, t, aP, aQ, Q, u, bB, bC, bD, v, aR, aS, w, aT int32
	var aU, x, aV, aW, y, aX, aY, z, aZ, a0, a1, j int32
	var a2, bE, bF, bG int64
	_, _, _ = bh, bk, bD
	k = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	A = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == k {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 29060
	bh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	am = i + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 3 {
		goto B
	}
	an = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, i+106803, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a1 = m.G1
	Fn9226(m, a1+86276, 347, a1+3054)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, u+106803, b+32)
	a = m.M
	goto d
a:
	bl = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[204])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ar == 0 {
		goto D
	}
	bn = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, aq)
	a = m.M
	as = bn
E:
	at = 0
	if at <= as {
		goto F
	}
	o = 348
j:
	aG = m.G1
	Fn9226(m, aG+86276, o, aG+3054)
	a = m.M
	f = at
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		j = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		j = f
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = f
	goto c
o:
	switch l2 + -3 {
	case 0:
		J = k
		K = 0
		goto v
	case 1:
		ad = k
		goto w
	case 2:
		goto G
	default:
		goto y
	}
p:
	a4 = m.G1
	a5 = Fn9377(m, l3, l1+l2<<2, b+64, b+96, l2, B, a4+87280)
	a = m.M
	if a5 < 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		g = W
		goto H
	}
	a6 = m.G14
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < X {
		goto I
	}
	a7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a7))) = X + 1
I:
	Y = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	g = Y
H:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		h = Z
		goto J
	}
	a8 = m.G14
	aa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aa {
		goto K
	}
	a9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa + 1
K:
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	h = ab
J:
	if 2 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ba != 0 {
		goto L
	}
	Q = l2
	goto i
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	H = l2 + 1
	if H == 3 {
		d = h
		e = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if bb == 0 {
		Q = H
		goto i
	}
	I = l2 + 2
	if I == 3 {
		d = h
		e = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+I<<2)))
	if bc == 0 {
		Q = I
		goto i
	}
	d = h
	e = g
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	if K != 0 {
		P = K
		goto U
	}
	bd = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ai {
		goto V
	}
	be = m.G14
	*(*int32)(unsafe.Add(a, uint32(be))) = ai + 1
V:
	aj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	P = aj
U:
	if J != 0 {
		d = J
		e = P
		goto a
	}
	bf = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto W
	}
	bg = m.G14
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
W:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	d = al
	e = P
	goto a
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	J = ad
	K = n
	goto v
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	ad = l
	goto w
z:
	am = i + 8377
	goto A
B:
	an = 3
	goto C
D:
	bo = m.Env.PyObject_SetAttr(m, c, ao, aq)
	a = m.M
	as = bo
	goto E
F:
	bp = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[205])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if av == 0 {
		goto Z
	}
	br = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, ap)
	a = m.M
	aw = br
aa:
	if 0 <= aw {
		goto ab
	}
	o = 349
	goto j
Z:
	bs = m.Env.PyObject_SetAttr(m, c, au, ap)
	a = m.M
	aw = bs
	goto aa
ab:
	bt = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[206])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if ay == 0 {
		goto ac
	}
	bv = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, e)
	a = m.M
	az = bv
ad:
	if 0 <= az {
		goto ae
	}
	o = 350
	goto j
ac:
	bw = m.Env.PyObject_SetAttr(m, c, ax, e)
	a = m.M
	az = bw
	goto ad
ae:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[207])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aB == 0 {
		goto af
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, d)
	a = m.M
	aC = bz
ag:
	if 0 <= aC {
		goto ah
	}
	o = 351
	goto j
af:
	bA = m.Env.PyObject_SetAttr(m, c, aA, d)
	a = m.M
	aC = bA
	goto ag
ah:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		f = aD
		goto u
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	f = aF
	goto u
}
func Fn9678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bB, b, ah, u, ai, J, aj, K, ak, L, al, bC, bD, N, am int32
	var O, an, P, ao, v, bE, bF, bG, bH, bI, ap, aq, Q, R, bJ, S int32
	var T, o, p, bK, bL, bM, bN, ar, f, g, as, at, au, av, aw, ax int32
	var bO, bP, bQ, bR, h, ay, az, aA, aB, aC, aD, d, j, k, aE, aF int32
	var bS, bT, aG, U, bU, aH, aI, bV, bW, bX, bY, bZ, b0, b1, b2, aJ int32
	var aK, b3, c, b4, b5, b6, aL, V, aM, aN, aO, aP, b7, b8, b9, ca int32
	var cb, aQ, W, cc, cd, q, X, w, Y, aR, e, aS, aT, aU, aV, aW int32
	var aX, ce, cf, cg, ch, i, aY, aZ, a0, ci, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, Z, aa, x, y, cj, ab, ac, ad, ae, a9, ba, bb, bc, l int32
	var z, n, A, bd, be, bf, bg, bh, bi, B, r, bj, bk, C, bl, bm int32
	var D, bn, bo, E, bp, bq, s, F, ck, cl, cm, G, br, bs, H, bt int32
	var bu, I, bv, bw, bx, t int32
	var cn, co, cp, cq, by, bz, cr, cs, bA, af int64
	var ct float64
	_, _ = bG, cm
	ag = 0
	bB = m.G0
	b = bB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto u
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 47622
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, v+106803, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn9566(m, bx+47616, 221, bx+2456)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 47622
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29060
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+106803, b+32)
	a = m.M
	goto c
M:
	s = p + 2
	goto a
N:
	s = p + 3
	goto a
O:
	s = l2 + R
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto x
	}
	bO = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	h = bO
y:
	if h == 0 {
		goto Q
	}
	ay = 0
	az = 225
	aA = Fn9681(m, g, at)
	a = m.M
	if ay <= aA {
		goto R
	}
	aB = 0
	ab = aB
	ac = g
	ad = aB
	ae = az
z:
	a9 = m.G1
	Fn9566(m, a9+47616, ae, a9+2456)
	a = m.M
	l = ab
	z = ac
	n = ad
	A = ay
k:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if l == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	B = z
	r = A
S:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		t = r
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		t = r
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = r
	goto e
C:
	ap = 3
	aq = l2 & ap
	if aq == ap {
		T = l2
		goto T
	}
	Q = b + 80 + l2<<2
	R = 0
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bJ == 0 {
		goto O
	}
	S = R + 1
	if aq^S != 3 {
		Q = Q + 4
		R = S
		goto U
	}
	T = l2 + S
T:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + T<<2
	p = T
V:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		s = p
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto W
	}
	s = p + 1
	goto a
J:
	bH = m.G1
	bI = Fn9645(m, l3, ai, b+64, b+80, l2, u, bH+47622)
	a = m.M
	if bI < 0 {
		goto c
	}
	goto C
u:
	if l2 != 3 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bC = m.G1
	bD = Fn9645(m, l3, ai, b+64, b+80, l2, u, bC+47622)
	a = m.M
	if bD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto C
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto v
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto w
W:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto N
	}
	ar = p + 4
	if ar != 3 {
		o = o + 16
		p = ar
		goto V
	}
	goto f
x:
	if av == 0 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bP != 0 {
		bQ = Fn9679(m, f, g)
		a = m.M
		h = bQ
		goto y
	}
ad:
	bR = Fn9680(m, f, g)
	a = m.M
	h = bR
	goto y
ae:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		l = x
		z = d
		n = y
		A = ba
		goto k
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	l = x
	z = d
	n = y
	A = bc
	goto k
R:
	aD = 0
	d = g
	j = aD
	k = aD
	aE = aA
af:
	if aE != 0 {
		goto ag
	}
	x = k
	y = j
ah:
	cj = m.Env.PyObject_SetItem(m, f, d, h)
	a = m.M
	if 0 <= cj {
		goto ae
	}
	ab = x
	ac = d
	ad = y
	ae = 233
	goto z
Q:
	aC = m.G1
	Fn9566(m, aC+47616, 222, aC+2456)
	a = m.M
	B = g
	r = 0
	goto S
p:
	ab = e
	ac = Z
	ad = i
	ae = aa
	goto z
D:
	a8 = m.G1
	Fn9566(m, a8+47616, a7, a8+2456)
	a = m.M
	l = a6
	z = d
	n = j
	A = 0
	goto k
g:
	a6 = k
	a7 = 226
	goto D
ai:
	if 1073741823 < X {
		goto g
	}
	a5 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
E:
	Z = e
	aa = az
	goto p
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G27
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[210])))
	if aF != bS {
		goto aj
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U&1 == 0 {
		goto ak
	}
	bU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = bU
b:
	if c == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G27
	b6 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[210])))
	if b4 != b5 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&1 == 0 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto am
	}
	e = c
r:
	if k == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto F
	}
	ce = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	i = ce
G:
	if i != 0 {
		goto an
	}
	a6 = e
	a7 = 227
	goto D
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH != 0 {
		goto ap
	}
	aK = aJ
aq:
	b3 = m.Env.PyLong_FromLong(m, aK+-1)
	a = m.M
	c = b3
	goto b
aj:
	b0 = m.G25
	if aF != b0 {
		goto ar
	}
	ct = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ct, float64(-1)))
	a = m.M
	c = b1
	goto b
ak:
	aH = U & 2
	aI = int32(uint32(U) >> 3)
	if aI == 1 {
		goto ao
	}
	if aI != 2 {
		goto as
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	by = cp<<30 | cq
	if aH != 0 {
		goto at
	}
	bz = by
au:
	bV = m.Env.PyLong_FromLongLong(m, bz+-1)
	a = m.M
	c = bV
	goto b
as:
	bW = m.G27
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bZ
	goto b
at:
	bz = 0 - by
	goto au
ar:
	b2 = m.Env.PyNumber_Subtract(m, d, aG)
	a = m.M
	c = b2
	goto b
ap:
	aK = 0 - aJ
	goto aq
H:
	if 1073741823 < Y {
		e = w
		goto r
	}
	aR = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = w
	goto r
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto ai
	}
	w = q
	Y = X
	goto H
av:
	cd = m.Env.PyLong_FromLong(m, int32(uint32(W)>>1))
	a = m.M
	q = cd
	goto h
q:
	cc = m.Env.PyNumber_Rshift(m, c, aL)
	a = m.M
	q = cc
	goto h
al:
	aO = V & 2
	aP = int32(uint32(V) >> 3)
	if aP == 1 {
		goto aw
	}
	if aP != 2 {
		goto ax
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bA = cr<<30 | cs
	if aO != 0 {
		goto ay
	}
	af = bA
az:
	if af < 0 {
		goto q
	}
	b7 = m.Env.PyLong_FromLongLong(m, int64(uint64(af)>>1))
	a = m.M
	q = b7
	goto h
am:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	w = c
	Y = aN
	goto H
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aA
	}
	W = aQ
aB:
	if 0 <= W {
		goto av
	}
	goto q
ax:
	b8 = m.G27
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	q = cb
	goto h
ay:
	af = 0 - bA
	goto az
aA:
	W = 0 - aQ
	goto aB
F:
	if aV == 0 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if cf != 0 {
		cg = Fn9679(m, f, e)
		a = m.M
		i = cg
		goto G
	}
aC:
	ch = Fn9680(m, f, e)
	a = m.M
	i = ch
	goto G
an:
	if j == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	a0 = Fn9664(m, h, i)
	a = m.M
	if !(0 <= a0) {
		Z = d
		aa = 228
		goto p
	}
	if a0 == 0 {
		x = e
		y = i
		goto ah
	}
	ci = m.Env.PyObject_SetItem(m, f, d, i)
	a = m.M
	if !(0 <= ci) {
		Z = d
		aa = 229
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a4 = Fn9681(m, e, at)
	a = m.M
	if 0 <= a4 {
		d = e
		j = i
		k = e
		aE = a4
		goto af
	}
	goto E
	goto E
}
func Fn9689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bB, b, ah, u, ai, J, aj, K, ak, L, al, bC, bD, N, am int32
	var O, an, P, ao, v, bE, bF, bG, bH, bI, ap, aq, Q, R, bJ, S int32
	var T, o, p, bK, bL, bM, bN, ar, f, g, as, at, au, av, aw, ax int32
	var bO, bP, bQ, bR, h, ay, az, aA, aB, aC, aD, d, j, k, aE, aF int32
	var bS, bT, aG, U, bU, aH, aI, bV, bW, bX, bY, bZ, b0, b1, b2, aJ int32
	var aK, b3, c, b4, b5, b6, aL, V, aM, aN, aO, aP, b7, b8, b9, ca int32
	var cb, aQ, W, cc, cd, q, X, w, Y, aR, e, aS, aT, aU, aV, aW int32
	var aX, ce, cf, cg, ch, i, aY, aZ, a0, ci, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, Z, aa, x, y, cj, ab, ac, ad, ae, a9, ba, bb, bc, l int32
	var z, n, A, bd, be, bf, bg, bh, bi, B, r, bj, bk, C, bl, bm int32
	var D, bn, bo, E, bp, bq, s, F, ck, cl, cm, G, br, bs, H, bt int32
	var bu, I, bv, bw, bx, t int32
	var cn, co, cp, cq, by, bz, cr, cs, bA, af int64
	var ct float64
	_, _ = bG, cm
	ag = 0
	bB = m.G0
	b = bB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto u
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, v+106803, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn9566(m, bx+5257, 294, bx+2456)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 5263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29060
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+106803, b+32)
	a = m.M
	goto c
M:
	s = p + 2
	goto a
N:
	s = p + 3
	goto a
O:
	s = l2 + R
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto x
	}
	bO = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	h = bO
y:
	if h == 0 {
		goto Q
	}
	ay = 0
	az = 299
	aA = Fn9681(m, g, at)
	a = m.M
	if ay <= aA {
		goto R
	}
	aB = 0
	ab = aB
	ac = g
	ad = aB
	ae = az
z:
	a9 = m.G1
	Fn9566(m, a9+5257, ae, a9+2456)
	a = m.M
	l = ab
	z = ac
	n = ad
	A = ay
k:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if l == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	B = z
	r = A
S:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		t = r
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		t = r
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = r
	goto e
C:
	ap = 3
	aq = l2 & ap
	if aq == ap {
		T = l2
		goto T
	}
	Q = b + 80 + l2<<2
	R = 0
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bJ == 0 {
		goto O
	}
	S = R + 1
	if aq^S != 3 {
		Q = Q + 4
		R = S
		goto U
	}
	T = l2 + S
T:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + T<<2
	p = T
V:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		s = p
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto W
	}
	s = p + 1
	goto a
J:
	bH = m.G1
	bI = Fn9645(m, l3, ai, b+64, b+80, l2, u, bH+5263)
	a = m.M
	if bI < 0 {
		goto c
	}
	goto C
u:
	if l2 != 3 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bC = m.G1
	bD = Fn9645(m, l3, ai, b+64, b+80, l2, u, bC+5263)
	a = m.M
	if bD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto C
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto v
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto w
W:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto N
	}
	ar = p + 4
	if ar != 3 {
		o = o + 16
		p = ar
		goto V
	}
	goto f
x:
	if av == 0 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bP != 0 {
		bQ = Fn9679(m, f, g)
		a = m.M
		h = bQ
		goto y
	}
ad:
	bR = Fn9680(m, f, g)
	a = m.M
	h = bR
	goto y
ae:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		l = x
		z = d
		n = y
		A = ba
		goto k
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	l = x
	z = d
	n = y
	A = bc
	goto k
R:
	aD = 0
	d = g
	j = aD
	k = aD
	aE = aA
af:
	if aE != 0 {
		goto ag
	}
	x = k
	y = j
ah:
	cj = m.Env.PyObject_SetItem(m, f, d, h)
	a = m.M
	if 0 <= cj {
		goto ae
	}
	ab = x
	ac = d
	ad = y
	ae = 307
	goto z
Q:
	aC = m.G1
	Fn9566(m, aC+5257, 296, aC+2456)
	a = m.M
	B = g
	r = 0
	goto S
p:
	ab = e
	ac = Z
	ad = i
	ae = aa
	goto z
D:
	a8 = m.G1
	Fn9566(m, a8+5257, a7, a8+2456)
	a = m.M
	l = a6
	z = d
	n = j
	A = 0
	goto k
g:
	a6 = k
	a7 = 300
	goto D
ai:
	if 1073741823 < X {
		goto g
	}
	a5 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
E:
	Z = e
	aa = az
	goto p
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G27
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[210])))
	if aF != bS {
		goto aj
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U&1 == 0 {
		goto ak
	}
	bU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = bU
b:
	if c == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G27
	b6 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[210])))
	if b4 != b5 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&1 == 0 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto am
	}
	e = c
r:
	if k == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto F
	}
	ce = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	i = ce
G:
	if i != 0 {
		goto an
	}
	a6 = e
	a7 = 301
	goto D
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH != 0 {
		goto ap
	}
	aK = aJ
aq:
	b3 = m.Env.PyLong_FromLong(m, aK+-1)
	a = m.M
	c = b3
	goto b
aj:
	b0 = m.G25
	if aF != b0 {
		goto ar
	}
	ct = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ct, float64(-1)))
	a = m.M
	c = b1
	goto b
ak:
	aH = U & 2
	aI = int32(uint32(U) >> 3)
	if aI == 1 {
		goto ao
	}
	if aI != 2 {
		goto as
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	by = cp<<30 | cq
	if aH != 0 {
		goto at
	}
	bz = by
au:
	bV = m.Env.PyLong_FromLongLong(m, bz+-1)
	a = m.M
	c = bV
	goto b
as:
	bW = m.G27
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bZ
	goto b
at:
	bz = 0 - by
	goto au
ar:
	b2 = m.Env.PyNumber_Subtract(m, d, aG)
	a = m.M
	c = b2
	goto b
ap:
	aK = 0 - aJ
	goto aq
H:
	if 1073741823 < Y {
		e = w
		goto r
	}
	aR = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = w
	goto r
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto ai
	}
	w = q
	Y = X
	goto H
av:
	cd = m.Env.PyLong_FromLong(m, int32(uint32(W)>>1))
	a = m.M
	q = cd
	goto h
q:
	cc = m.Env.PyNumber_Rshift(m, c, aL)
	a = m.M
	q = cc
	goto h
al:
	aO = V & 2
	aP = int32(uint32(V) >> 3)
	if aP == 1 {
		goto aw
	}
	if aP != 2 {
		goto ax
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bA = cr<<30 | cs
	if aO != 0 {
		goto ay
	}
	af = bA
az:
	if af < 0 {
		goto q
	}
	b7 = m.Env.PyLong_FromLongLong(m, int64(uint64(af)>>1))
	a = m.M
	q = b7
	goto h
am:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	w = c
	Y = aN
	goto H
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aA
	}
	W = aQ
aB:
	if 0 <= W {
		goto av
	}
	goto q
ax:
	b8 = m.G27
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	q = cb
	goto h
ay:
	af = 0 - bA
	goto az
aA:
	W = 0 - aQ
	goto aB
F:
	if aV == 0 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if cf != 0 {
		cg = Fn9679(m, f, e)
		a = m.M
		i = cg
		goto G
	}
aC:
	ch = Fn9680(m, f, e)
	a = m.M
	i = ch
	goto G
an:
	if j == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	a0 = Fn9664(m, i, h)
	a = m.M
	if !(0 <= a0) {
		Z = d
		aa = 302
		goto p
	}
	if a0 == 0 {
		x = e
		y = i
		goto ah
	}
	ci = m.Env.PyObject_SetItem(m, f, d, i)
	a = m.M
	if !(0 <= ci) {
		Z = d
		aa = 303
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a4 = Fn9681(m, e, at)
	a = m.M
	if 0 <= a4 {
		d = e
		j = i
		k = e
		aE = a4
		goto af
	}
	goto E
	goto E
}
func Fn9905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, ah, bL, I, J, ai, K, aj, bM, bN, ak, bO, al, bP, am int32
	var L, bQ, A, bR, bS, bT, B, an, ao, C, ap, N, O, aq, bU, ar int32
	var bV, as, r, g, at, bW, au, bX, av, bY, u, bZ, aw, ax, ay, b0 int32
	var b1, b2, D, az, aA, aB, b3, h, aC, P, b4, aD, b5, aE, b6, b7 int32
	var Q, aF, aG, b8, R, aH, q, aI, aJ, aK, aL, b9, aM, ca, aN, cb int32
	var cc, i, aO, cd, aP, ce, aQ, cf, cg, aR, S, aS, aT, ch, aU, aV int32
	var j, aW, aX, aY, aZ, ci, a0, cj, a1, ck, cl, k, T, cm, a2, cn int32
	var a3, co, cp, U, a4, a5, cq, V, a6, l, a7, a8, a9, ba, cr, cs int32
	var ct, cu, bb, bc, bd, cv, be, cw, bf, cx, cy, n, W, cz, bg, cA int32
	var bh, cB, cC, X, Y, Z, bi, bj, cD, bk, bl, o, bm, bn, bo, bp int32
	var cE, bq, cF, br, cG, cH, p, aa, cI, bs, cJ, bt, cK, cL, ab, bu int32
	var bv, cM, ac, bw, E, bx, by, bz, bA, s, bB, bC, v, w, x, y int32
	var cN, cO, cP, ad, ae, bD, d, e, c, f, bE, cQ, af, ag, F, bF int32
	var t, G, bG, bH, H, bI, bJ, z int32
	var cR int64
	_, _, _ = bT, bZ, b2
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	cR = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	if l3 == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto g
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 67968
	bZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aw = u + 7696
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto K
	}
	ax = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto M
	}
	ay = u + 29060
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, u+106803, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aB = m.G1
	Fn9866(m, aB+67951, 12, aB+3278)
	a = m.M
	z = 0
d:
	m.G0 = b + 80
	return z
o:
	aC = 0
	P = 19
	if h == aC {
		ad = g
		ae = P
		goto i
	}
	b4 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[214])))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+64))
	if aE == 0 {
		goto O
	}
	b6 = m.G1
	b7 = m.Env.Py_EnterRecursiveCall(m, b6+14034)
	a = m.M
	if b7 == 0 {
		goto P
	}
	d = 0
	e = h
	c = g
	f = P
a:
	Fn9854(m, e)
	a = m.M
	Fn9854(m, d)
	a = m.M
	bE = m.G1
	Fn9866(m, bE+67951, f, bE+3278)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	af = cQ
	ag = c
	F = aC
Q:
	if 1073741823 < af {
		t = F
		goto j
	}
	bF = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bF
	if bF != 0 {
		t = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	t = F
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		z = t
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		z = t
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		z = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = t
	goto d
R:
	b3 = m.Env.PyObject_GetAttr(m, g, au)
	a = m.M
	h = b3
	goto o
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
S:
	bW = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[213])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if av == 0 {
		goto R
	}
	bY = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, au)
	a = m.M
	h = bY
	goto o
l:
	switch l2 + -1 {
	case 0:
		N = 0
		goto p
	case 1:
		goto T
	default:
		goto H
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
m:
	bM = m.G1
	bN = Fn9906(m, l3, l1+l2<<2, b+56, b+72, l2, I, bM+67968)
	a = m.M
	if bN < 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak != 0 {
		L = ak
		goto U
	}
	bO = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < al {
		goto V
	}
	bP = m.G26
	*(*int32)(unsafe.Add(a, uint32(bP))) = al + 1
V:
	am = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	L = am
U:
	if l2 != 0 {
		r = L
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bQ != 0 {
		r = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 67968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 107423
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, A+106803, b+32)
	a = m.M
	goto g
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	goto m
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto n
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if N != 0 {
		r = N
		goto e
	}
	bU = m.G26
	ar = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ar {
		goto Z
	}
	bV = m.G26
	*(*int32)(unsafe.Add(a, uint32(bV))) = ar + 1
Z:
	as = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	r = as
	goto e
T:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	N = C
	goto p
I:
	aw = u + 8377
	goto J
K:
	ax = 1
	goto L
M:
	ay = u + 107423
	goto N
i:
	bD = 0
	d = bD
	e = bD
	c = ad
	f = ae
	goto a
b:
	cN = m.G1
	cO = m.G24
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+53319)
	a = m.M
	d = v
	e = w
	c = x
	f = y
	goto a
q:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	b9 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[213])))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aN == 0 {
		goto ab
	}
	cb = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, q, aM)
	a = m.M
	i = cb
ac:
	aO = 20
	if i != 0 {
		goto ad
	}
	aR = 0
ae:
	d = aR
	e = 0
	c = q
	f = aO
	goto a
O:
	R = 0
	aH = m.Env.PyObject_Call(m, h, aD, R)
	a = m.M
	if aH == R {
		d = R
		e = h
		c = g
		f = P
		goto a
	}
	q = aH
	goto q
P:
	Q = 0
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, h, aD, Q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aF != 0 {
		q = aF
		goto q
	}
	aG = 19
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 != 0 {
		d = Q
		e = h
		c = g
		f = aG
		goto a
	}
	v = Q
	w = h
	x = g
	y = aG
	goto b
ab:
	cc = m.Env.PyObject_GetAttr(m, q, aM)
	a = m.M
	i = cc
	goto ac
t:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	ci = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[213])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a1 == 0 {
		goto af
	}
	ck = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, j, a0)
	a = m.M
	k = ck
ag:
	T = 21
	if k == 0 {
		ad = j
		ae = T
		goto i
	}
	cm = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[215])))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if a3 == 0 {
		goto ah
	}
	co = m.G1
	cp = m.Env.Py_EnterRecursiveCall(m, co+14034)
	a = m.M
	if cp == 0 {
		goto ai
	}
	d = 0
	e = k
	c = j
	f = T
	goto a
aj:
	aU = 0
	aV = m.Env.PyObject_Call(m, i, aP, aU)
	a = m.M
	if aV != 0 {
		j = aV
		goto t
	}
	d = i
	e = aU
	c = q
	f = aO
	goto a
ak:
	S = 0
	aS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, i, aP, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aS != 0 {
		j = aS
		goto t
	}
	aT = 20
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		v = i
		w = S
		x = q
		y = aT
		goto b
	}
	d = i
	e = S
	c = q
	f = aT
	goto a
ad:
	cd = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[216])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if aQ == 0 {
		goto aj
	}
	cf = m.G1
	cg = m.Env.Py_EnterRecursiveCall(m, cf+14034)
	a = m.M
	if cg == 0 {
		goto ak
	}
	aR = i
	goto ae
af:
	cl = m.Env.PyObject_GetAttr(m, j, a0)
	a = m.M
	k = cl
	goto ag
w:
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
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cr = m.G26
	if r == cr {
		goto z
	}
	cs = m.G14
	if r == cs {
		goto z
	}
	ct = m.G5
	if r != ct {
		goto al
	}
z:
	cu = m.G26
	bd = base.B2i32(r == cu)
am:
	if bd == 0 {
		s = l
		goto f
	}
	cv = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[213])))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bf == 0 {
		goto an
	}
	cx = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, l, be)
	a = m.M
	n = cx
ao:
	W = 23
	if n != 0 {
		goto ap
	}
	X = 0
	Y = W
A:
	d = X
	e = 0
	c = l
	f = Y
	goto a
ah:
	V = 0
	a6 = m.Env.PyObject_Call(m, k, a2, V)
	a = m.M
	if a6 == V {
		d = V
		e = k
		c = j
		f = T
		goto a
	}
	l = a6
	goto w
ai:
	U = 0
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, k, a2, U)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a4 != 0 {
		l = a4
		goto w
	}
	a5 = 21
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		v = U
		w = k
		x = j
		y = a5
		goto b
	}
	d = U
	e = k
	c = j
	f = a5
	goto a
f:
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if bB <= 1073741823 {
		goto aq
	}
	t = s
	goto j
B:
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cE = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[213])))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if br == 0 {
		goto ar
	}
	cG = m.T0[br].(func(*base.Module, int32, int32) int32)(m, o, bq)
	a = m.M
	p = cG
as:
	aa = 24
	if p == 0 {
		ad = o
		ae = aa
		goto i
	}
	cI = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[217])))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	if bt == 0 {
		goto at
	}
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+14034)
	a = m.M
	if cL == 0 {
		goto au
	}
	d = 0
	e = p
	c = o
	f = aa
	goto a
av:
	bk = 0
	bl = m.Env.PyObject_Call(m, n, bg, bk)
	a = m.M
	if bl != 0 {
		o = bl
		goto B
	}
	d = n
	e = bk
	c = l
	f = W
	goto a
aw:
	Z = 0
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, n, bg, Z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bi != 0 {
		o = bi
		goto B
	}
	bj = 23
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		v = n
		w = Z
		x = l
		y = bj
		goto b
	}
	d = n
	e = Z
	c = l
	f = bj
	goto a
al:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bb <= bc {
		bd = bc
		goto am
	}
	X = bb
	Y = 22
	goto A
an:
	cy = m.Env.PyObject_GetAttr(m, l, be)
	a = m.M
	n = cy
	goto ao
ap:
	cz = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[218])))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cA)+64))
	if bh == 0 {
		goto av
	}
	cB = m.G1
	cC = m.Env.Py_EnterRecursiveCall(m, cB+14034)
	a = m.M
	if cC == 0 {
		goto aw
	}
	X = n
	Y = W
	goto A
ar:
	cH = m.Env.PyObject_GetAttr(m, o, bq)
	a = m.M
	p = cH
	goto as
E:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		s = E
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		s = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = E
	goto f
at:
	ac = 0
	bw = m.Env.PyObject_Call(m, p, bs, ac)
	a = m.M
	if bw == ac {
		d = ac
		e = p
		c = o
		f = aa
		goto a
	}
	E = bw
	goto E
au:
	ab = 0
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, p, bs, ab)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		E = bu
		goto E
	}
	bv = 24
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		v = ab
		w = p
		x = o
		y = bv
		goto b
	}
	d = ab
	e = p
	c = o
	f = bv
	goto a
aq:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	af = bC
	ag = s
	F = s
	goto Q
}
func Fn10714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, ab, bk, y, ac, L, ad, N, ae, bl, bm, O, af, P, ag int32
	var z, bn, bo, bp, bq, br, ah, Q, R, ai, bs, aj, ak, S, n, o int32
	var bt, bu, bv, bw, al, bx, by, f, p, bz, d, T, am, an, bA, bB int32
	var U, bC, bD, j, ao, bE, bF, A, ap, aq, ar, as, at, au, bG, av int32
	var bH, aw, bI, bJ, g, bK, ax, bL, ay, bM, bN, e, az, aA, aB, bO int32
	var V, bP, t, aC, aD, bQ, bR, bS, aE, aF, h, bT, aG, bU, aH, bV int32
	var bW, q, aI, aJ, aK, aL, aM, aN, bX, bY, aO, bZ, b0, i, aP, aQ int32
	var aR, b1, b2, u, b3, b4, b5, b6, v, b7, b8, aS, aT, b9, ca, cb int32
	var cc, cd, c, W, aU, ce, cf, aV, aW, aX, cg, B, X, aY, C, aZ int32
	var a0, a1, r, s, a2, a3, D, a4, E, Y, Z, a5, F, a6, aa, a7 int32
	var k, a8, a9, l, G, ba, bb, H, bc, bd, w, I, ch, ci, cj, J int32
	var be, bf, K, bg, bh, bi, x int32
	var ck int64
	_, _ = bp, cj
	bj = m.G0
	b = bj - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	ck = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto p
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 68970
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 29060
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, z+106803, b+16)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bi = m.G1
	Fn10640(m, bi+68943, 220, bi+3015)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 68970
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 29060
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+106803, b+48)
	a = m.M
	goto c
L:
	w = n + 2
	goto a
M:
	w = n + 3
	goto a
f:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = 0
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[221])))
	d = Fn10636(m, bz, p, p, p, p)
	a = m.M
	if d == p {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		an = T
		goto O
	}
	am = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = am
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bA = m.G49
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	U = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	j = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[224])))
	if j == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
Q:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[225])))
	A = m.Env.PyObject_VectorcallMethod(m, bF, b+80, int32(-2147483645), j)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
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
	if A != 0 {
		goto R
	}
	F = 223
k:
	a6 = m.G1
	Fn10640(m, a6+68943, F, a6+3015)
	a = m.M
t:
	k = 0
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		l = k
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		l = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = k
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		x = l
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		x = l
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		x = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = l
	goto e
u:
	ah = (2 - l2) & 3
	if ah == 0 {
		S = l2
		goto S
	}
	Q = l2
	R = b + 72 + l2<<2
	ai = ah
T:
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if bs == 0 {
		w = Q
		goto a
	}
	aj = Q + 1
	ak = ai + -1
	if ak != 0 {
		Q = aj
		R = R + 4
		ai = ak
		goto T
	}
	S = aj
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = S
	o = b + 72 + S<<2
U:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if bt == 0 {
		w = n
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bu != 0 {
		goto V
	}
	w = n + 1
	goto a
I:
	bq = m.G1
	br = Fn10696(m, l3, ac, b+80, b+72, l2, y, bq+68970)
	a = m.M
	if br < 0 {
		goto c
	}
	goto u
p:
	if l2 != 2 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto f
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bl = m.G1
	bm = Fn10696(m, l3, ac, b+80, b+72, l2, y, bl+68970)
	a = m.M
	if bm < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
V:
	bv = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bv == 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bw == 0 {
		goto M
	}
	al = n + 4
	if al != 2 {
		n = al
		o = o + 16
		goto U
	}
	goto f
n:
	a7 = m.G1
	Fn10640(m, a7+68943, aa, a7+3015)
	a = m.M
	goto t
v:
	if 1073741823 < Z {
		F = E
		goto k
	}
	a5 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5
	if a5 != 0 {
		F = E
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = E
	goto k
h:
	a4 = m.G1
	Fn10640(m, a4+68943, D, a4+3015)
	a = m.M
	goto t
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		D = s
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		D = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = s
	goto h
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	a1 = 226
	if e == 0 {
		D = a1
		goto h
	}
	r = e
	s = a1
	goto i
o:
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[226])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aH == 0 {
		goto aa
	}
	bV = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	q = bV
ab:
	if q == 0 {
		C = h
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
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
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if e != q {
		goto ac
	}
	bX = m.G71
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	Fn10707(m, bY)
	a = m.M
	aa = 227
	goto n
N:
	aF = m.G1
	Fn10640(m, aF+68943, 222, aF+3015)
	a = m.M
	l = p
	goto l
P:
	E = 223
	Y = d
	Z = an
	goto v
R:
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto B
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	bG = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[226])))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aw == 0 {
		goto ad
	}
	bI = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	g = bI
ae:
	if g != 0 {
		goto af
	}
	aa = 226
	goto n
ad:
	bJ = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	g = bJ
	goto ae
af:
	bK = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[227])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ay == 0 {
		goto ag
	}
	bM = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	e = bM
ah:
	if e == 0 {
		C = g
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto C
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aB = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[228])))
	V = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[229])))
	bP = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, V, bP)
	a = m.M
	if t == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	h = t
	goto o
ag:
	bN = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	e = bN
	goto ah
ai:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto D
	}
	bQ = m.G20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aD, bR)
	a = m.M
	if bS != 0 {
		goto aj
	}
	r = e
	s = 226
	goto i
D:
	aE = Fn10657(m, V)
	a = m.M
	if aE != 0 {
		h = aE
		goto o
	}
	r = e
	s = 226
	goto i
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aa:
	bW = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	q = bW
	goto ab
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	i = m.Env.PyObject_VectorcallMethod(m, b0, b+80, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if i == 0 {
		aa = 228
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b1 = m.G9
	b2 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[230])))
	if aR == b1 {
		goto al
	}
	b3 = m.G10
	if aR != b3 {
		goto am
	}
al:
	b4 = m.Env.PyDict_GetItemRef(m, i, u, b+80)
	a = m.M
	if b4 != 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+87)))
	if b6&4 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if v == 0 {
		goto b
	}
	b7 = m.G21
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetObject(m, b8, v)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = b9
F:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto ao
	}
	E = 228
	Y = i
	Z = W
	goto v
am:
	cd = m.Env.PyObject_GetItem(m, i, u)
	a = m.M
	c = cd
	goto F
b:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = cc
	goto F
an:
	ca = m.G21
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetObject(m, cb, u)
	a = m.M
	goto b
ao:
	if 1073741823 < W {
		goto G
	}
	aU = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = m.G27
	if ce != cf {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV <= 1073741823 {
		goto aq
	}
	k = c
	goto g
H:
	if 1073741823 < X {
		k = B
		goto g
	}
	aY = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		k = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = B
	goto g
ap:
	aX = m.Env.PyNumber_Long(m, c)
	a = m.M
	if aX != 0 {
		goto ar
	}
	r = c
	s = 228
	goto i
aq:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	B = c
	X = aW
	goto H
ar:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aX
	X = cg
	goto H
}
func Fn11574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bV, h, b, bW, bX, ao, bY, bZ, b0, v, b1, ap, b2, aq, b3, b4 int32
	var Q, b5, b6, ar, b7, R, b8, w, as, at, b9, ca, cb, au, av, aw int32
	var cc, cd, x, ax, ce, cf, ay, az, E, cg, aA, aB, aC, ch, ci, S int32
	var c, y, n, cj, ck, aD, cl, T, aE, U, aF, aG, V, W, aH, aI int32
	var cm, cn, co, aJ, aK, X, aL, F, aM, aN, Y, aO, cp, k, cq, cr int32
	var Z, aa, aP, aQ, aR, aS, z, o, aT, aU, cs, aV, aW, aX, aY, aZ int32
	var G, a0, a1, a2, a3, a4, a5, a6, ct, cu, cv, ab, a7, cw, a8, H int32
	var a9, ba, i, cx, bb, ac, cy, bc, cz, cA, p, cB, cC, ad, ae, bd int32
	var be, bf, bg, q, bh, A, bi, cD, d, bj, bk, bl, bm, bn, bo, bp int32
	var cE, cF, bq, br, bs, r, cG, bt, cH, I, af, J, K, bu, B, s int32
	var j, t, l, cI, cJ, bv, cK, ag, bw, ah, bx, by, ai, aj, bz, bA int32
	var cL, cM, cN, u, bB, bC, bD, bE, bF, bG, ak, bH, bI, bJ, bK, al int32
	var bL, L, bM, bN, cO, cP, cQ, am, bO, cR, bP, N, bQ, bR, e, f int32
	var C, D, bS, bT, g, an, cS, bU, O, P int32
	bV = m.G0
	h = bV - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bW {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
		P = 0
	}
h:
	m.G0 = h + 16
	return P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11487(m, l0)
	a = m.M
	P = O
	goto h
a:
	an = 0
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == an {
		O = an
		goto d
	}
	bU = m.G1
	Fn11581(m)
	a = m.M
	Fn11477(m, bU+51155, g, bU+1690)
	a = m.M
	O = an
	goto d
i:
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		g = C
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		g = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = C
	goto a
b:
	if f == 0 {
		g = e
		goto a
	}
	C = e
	D = f
	goto i
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	if L == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = m.Env.PySet_Add(m, cO, cP)
	a = m.M
	if cQ != -1 {
		goto L
	}
	e = 13
	f = al
	goto b
t:
	ak = 12
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		e = ak
		f = r
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		e = ak
		f = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = ak
	f = r
	goto b
c:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		O = bE
		goto d
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	O = bG
	goto d
u:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto c
e:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto c
	}
	bD = u
	goto u
M:
	bz = m.T0[s].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bz != 0 {
		bJ = B
		bK = s
		al = j
		bL = bz
		goto s
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		u = j
		goto e
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = Fn11501(m, bA, cM)
	a = m.M
	if cN != 0 {
		goto N
	}
	e = 12
	f = j
	goto b
v:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cI != cJ {
		goto O
	}
	if bv <= t {
		u = l
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cK+t<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bw < 1073741824 {
		by = bw
		ai = ag
		goto w
	}
	aj = ag
x:
	bJ = t + 1
	bK = 0
	al = l
	bL = aj
	goto s
f:
	if s != 0 {
		goto M
	}
	t = B
	l = j
	goto v
k:
	cx = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[231])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if bc == 0 {
		goto P
	}
	cz = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ac, bb)
	a = m.M
	p = cz
Q:
	if p != 0 {
		goto R
	}
	C = 12
	D = i
	goto i
l:
	n = S
S:
	if y != 0 {
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cj != ck {
		goto U
	}
	if aD <= n {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(cl+n<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE < 1073741824 {
		aG = aE
		V = T
		goto y
	}
	W = T
z:
	X = n + 1
	aL = W
V:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if F == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		k = Y
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
	cp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = cp
W:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = m.G32
	if cq == cr {
		goto X
	}
	z = k
	o = 0
	aT = -2147483647
	aU = h + 8
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cs
	aV = Fn11499(m, z, aU, aT)
	a = m.M
	if o == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if aV != 0 {
		goto Z
	}
	e = 17
	f = c
	goto b
K:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	if l2 == aC {
		goto aa
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = ci
	c = aB
	y = ch
	goto l
ab:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ce = m.G11
	if ax == ce {
		goto ac
	}
	cf = m.G13
	if ax != cf {
		goto ad
	}
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		az = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
	az = 0
ae:
	S = 0
	c = x
	y = az
	goto l
J:
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if l2 == aw {
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = cd
	s = cc
	j = av
	goto f
I:
	bX = m.G5
	if l2 == bX {
		goto ag
	}
	ao = 5
	if l2 == 0 {
		g = ao
		goto a
	}
	bY = m.G1
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.Env.PyErr_SetString(m, b0, bY+38801)
	a = m.M
	g = ao
	goto a
ag:
	v = m.Env.PySet_New(m, int32(0))
	a = m.M
	if v == 0 {
		g = 9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	b1 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[232])))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aq == 0 {
		goto ah
	}
	b3 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, v, ap)
	a = m.M
	Q = b3
ai:
	if Q != 0 {
		goto aj
	}
	g = 10
	goto a
ah:
	b4 = m.Env.PyObject_GetAttr(m, v, ap)
	a = m.M
	Q = b4
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b6 = m.G5
	if b5 != b6 {
		goto ab
	}
	ar = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[233])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[234])))
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b7, R, b8)
	a = m.M
	if w == 0 {
		goto ak
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		i = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	i = w
	goto k
ak:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto B
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, at, ca)
	a = m.M
	if cb != 0 {
		goto al
	}
	g = 12
	goto a
B:
	au = Fn11500(m, R)
	a = m.M
	if au != 0 {
		i = au
		goto k
	}
	g = 12
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	e = 14
	f = av
	goto b
ad:
	E = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if E == 0 {
		g = 16
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+112))
	if aA != 0 {
		S = -1
		c = E
		y = aA
		goto l
	}
	C = 16
	D = E
	goto i
aa:
	e = 20
	f = aB
	goto b
am:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cv = m.Env.PySet_Add(m, ct, cu)
	a = m.M
	if cv != -1 {
		goto an
	}
	e = 19
	f = c
	goto b
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto c
	}
	bD = c
	goto u
T:
	aH = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aH != 0 {
		X = n
		aL = aH
		goto V
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto g
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = Fn11501(m, aI, cn)
	a = m.M
	if co != 0 {
		goto ao
	}
	e = 16
	f = c
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
	W = V
	goto z
U:
	if aD <= n {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		W = U
		goto z
	}
	aG = aF
	V = U
	goto y
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
X:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	z = Z
	o = aa
	aT = 2
	aU = h + 4
	goto Y
Z:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	if G == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = m.Env.PySet_Contains(m, a2, a3)
	a = m.M
	if -1 < a4 {
		a6 = a4
		goto D
	}
	a5 = Fn11580(m, a2, a3)
	a = m.M
	if 0 <= a5 {
		a6 = a5
		goto D
	}
	e = 18
	f = c
	goto b
D:
	if a6 != 0 {
		n = X
		goto S
	}
	goto am
an:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		a8 = ab
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a7 + 1
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = cw
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = a8
	goto h
P:
	cA = m.Env.PyObject_GetAttr(m, ac, bb)
	a = m.M
	p = cA
	goto Q
R:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cC = m.G32
	if cB == cC {
		goto as
	}
	q = 0
	bh = h + 8
	A = i
	bi = -2147483646
at:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	cD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cD
	d = Fn11499(m, A, bh, bi)
	a = m.M
	if q == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if d != 0 {
		goto au
	}
	g = 12
	goto a
as:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bd + 1
av:
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	q = ae
	bh = h + 4
	A = ad
	bi = 3
	goto at
au:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G11
	if bp == cE {
		goto ax
	}
	cF = m.G13
	if bp != cF {
		goto ay
	}
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq <= 1073741823 {
		goto az
	}
	t = 0
	l = d
	goto v
H:
	if 1073741823 < af {
		B = I
		s = J
		j = K
		goto f
	}
	bu = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		B = I
		s = J
		j = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = I
	s = J
	j = K
	goto f
ay:
	r = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if r == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	if bt == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	I = -1
	af = cH
	J = bt
	K = r
	goto H
az:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	bs = 0
	I = bs
	af = br
	J = bs
	K = d
	goto H
w:
	*(*int32)(unsafe.Add(a, uint32(ai))) = by + 1
	aj = ai
	goto x
O:
	if bv <= t {
		u = l
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+t<<2+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bx {
		aj = ah
		goto x
	}
	by = bx
	ai = ah
	goto w
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	u = j
	goto e
L:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		bP = am
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bO + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = cR
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = bP
	goto h
}
func Fn12112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, at, bX, G, au, T, av, U, aw, bY, bZ, V, ax, W, ay int32
	var H, b0, b1, b2, b3, b4, az, X, Y, aA, b5, aB, aC, Z, t, u int32
	var b6, b7, b8, b9, aD, aE, d, c, ca, aa, cb, w, aF, aG, cc, cd int32
	var ce, aH, p, aI, aJ, aK, cf, I, aL, cg, aM, ch, aN, ci, cj, h int32
	var ab, ac, ck, aO, cl, aP, cm, cn, q, aQ, aR, aS, ad, aT, aU, aV int32
	var aW, aX, aY, aZ, co, a0, J, K, cp, cq, cr, a1, e, cs, L, ct int32
	var cu, cv, a2, i, a3, cw, cx, a4, x, cy, cz, a5, a6, a7, a8, a9 int32
	var y, ba, bb, bc, bd, be, cA, cB, z, bf, bg, v, bh, bi, cC, bj int32
	var cD, bk, cE, cF, j, ae, af, cG, bl, cH, bm, cI, cJ, r, bn, bo int32
	var bp, bq, br, bs, bt, cK, bu, cL, bv, cM, cN, k, ag, N, cO, bw int32
	var cP, bx, cQ, cR, s, O, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, l, n, bK, A, B, C, D, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, bL, as, bM, f, g, bN, bO, o, P, bP, bQ, E int32
	var Q, cS, cT, cU, R, bR, bS, S, bT, bU, bV, F int32
	var cV int64
	_, _ = b2, cU
	bW = m.G0
	b = bW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	at = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	cV = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto l
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 82475
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29060
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+106803, b)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bV = m.G1
	Fn11819(m, bV+82261, 576, bV+1278)
	a = m.M
	F = 0
g:
	m.G0 = b + 96
	return F
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bS
	if bS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 82475
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29060
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, Q+106803, b+32)
	a = m.M
	goto e
G:
	E = t + 2
	goto c
H:
	E = t + 3
	goto c
h:
	aE = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[237])))
	aa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[238])))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ca, aa, cb)
	a = m.M
	if w == 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		p = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	p = w
n:
	aI = m.Env.PyObject_IsInstance(m, d, p)
	a = m.M
	if aI != -1 {
		goto J
	}
	aQ = p
	aR = 0
	aS = 577
K:
	ad = 0
	am = ad
	an = aQ
	ao = ad
	ap = ad
	aq = aR
	ar = aS
o:
	Fn11778(m, an)
	a = m.M
	Fn11778(m, am)
	a = m.M
	Fn11778(m, ao)
	a = m.M
	Fn11778(m, aq)
	a = m.M
	Fn11778(m, ap)
	a = m.M
	bL = m.G1
	Fn11819(m, bL+82261, ar, bL+1278)
	a = m.M
	as = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM == as {
		o = as
		goto i
	}
	f = as
	g = bM
b:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		o = f
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		o = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = f
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		F = o
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		F = o
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		F = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = o
	goto g
p:
	az = (2 - l2) & 3
	if az == 0 {
		Z = l2
		goto L
	}
	X = l2
	Y = b + 64 + l2<<2
	aA = az
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b5 == 0 {
		E = X
		goto c
	}
	aB = X + 1
	aC = aA + -1
	if aC != 0 {
		X = aB
		Y = Y + 4
		aA = aC
		goto M
	}
	Z = aB
L:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = Z
	u = b + 64 + Z<<2
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b6 == 0 {
		E = t
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if b7 != 0 {
		goto O
	}
	E = t + 1
	goto c
D:
	b3 = m.G1
	b4 = Fn12005(m, l3, au, b+80, b+64, l2, G, b3+82475)
	a = m.M
	if b4 < 0 {
		goto e
	}
	goto p
l:
	if l2 != 2 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto h
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bY = m.G1
	bZ = Fn12005(m, l3, au, b+80, b+64, l2, G, bY+82475)
	a = m.M
	if bZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto m
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if b8 == 0 {
		goto G
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if b9 == 0 {
		goto H
	}
	aD = t + 4
	if aD != 2 {
		t = aD
		u = u + 16
		goto N
	}
	goto h
k:
	am = ah
	an = 0
	ao = ai
	ap = aj
	aq = ak
	ar = al
	goto o
d:
	ah = 0
	ai = A
	aj = B
	ak = C
	al = D
	goto k
a:
	bK = 0
	A = bK
	B = bK
	C = l
	D = n
	goto d
q:
	l = 0
	n = 577
	goto a
I:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto T
	}
	cc = m.G20
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aG, cd)
	a = m.M
	if ce == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aH = Fn11826(m, aa)
	a = m.M
	if aH == 0 {
		goto q
	}
	p = aH
	goto n
U:
	aT = 0
	aU = Fn12026(m, h, q)
	a = m.M
	if aT <= aU {
		goto V
	}
	aV = 0
	am = q
	an = h
	ao = aV
	ap = aV
	aq = aT
	ar = ab
	goto o
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aI != 0 {
		goto W
	}
	cf = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[239])))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
X:
	if c != 0 {
		f = I
		g = c
		goto b
	}
	o = I
	goto i
W:
	cg = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[240])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aN == 0 {
		goto Y
	}
	ci = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	h = ci
Z:
	ab = 579
	ac = 0
	if h == ac {
		l = ac
		n = ab
		goto a
	}
	ck = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[240])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aP == 0 {
		goto aa
	}
	cm = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, aO)
	a = m.M
	q = cm
ab:
	if q != 0 {
		goto U
	}
	aQ = h
	aR = ac
	aS = ab
	goto K
Y:
	cj = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	h = cj
	goto Z
aa:
	cn = m.Env.PyObject_GetAttr(m, d, aO)
	a = m.M
	q = cn
	goto ab
V:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aU == 0 {
		goto ac
	}
	co = m.G1
	a0 = 581
	J = 0
	K = m.Env.PyObject_Str(m, c)
	a = m.M
	if K == J {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[241])))
	cq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cr = m.G33
	if cq == cr {
		e = K
		goto ad
	}
	a1 = Fn12006(m, K, cp)
	a = m.M
	if a1 == 0 {
		goto u
	}
	e = a1
ad:
	cs = m.G1
	L = m.Env.PyObject_Str(m, d)
	a = m.M
	if L == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[241])))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cv = m.G33
	if cu == cv {
		i = L
		goto ae
	}
	a2 = Fn12006(m, L, ct)
	a = m.M
	if a2 == 0 {
		goto v
	}
	i = a2
ae:
	a3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	x = 580
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = 25
	a7 = 31
	a8 = 2
	a9 = 7
	y = Fn12049(m, b+80, 4, cy+cz+33, a5<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a5)>>(uint(a8)%32))&a9|(a4<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a4)>>(uint(a8)%32))&a9))
	a = m.M
	if y == 0 {
		A = e
		B = J
		C = i
		D = x
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto x
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	z = Fn11812(m, cB, b+76, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto y
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if z == 0 {
		l = be
		n = x
		goto a
	}
	v = 0
	Fn11853(m, z, v, v, v)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		l = v
		n = x
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		l = v
		n = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = v
	n = x
	goto a
u:
	bJ = 0
	A = bJ
	B = J
	C = bJ
	D = a0
	goto d
v:
	A = e
	B = J
	C = 0
	D = a0
	goto d
ac:
	cC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[244])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bk == 0 {
		goto af
	}
	cE = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	j = cE
ag:
	ae = 582
	af = 0
	if j == af {
		l = af
		n = ae
		goto a
	}
	cG = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[244])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bm == 0 {
		goto ah
	}
	cI = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	r = cI
ai:
	if r != 0 {
		goto aj
	}
	bn = 0
	ah = j
	ai = bn
	aj = bn
	ak = af
	al = ae
	goto k
af:
	cF = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	j = cF
	goto ag
ah:
	cJ = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	r = cJ
	goto ai
aj:
	bo = 0
	bp = Fn12026(m, j, r)
	a = m.M
	if bp < bo {
		bF = j
		bG = r
		bH = bo
		bI = ae
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if bp == 0 {
		goto ak
	}
	cK = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[244])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bv == 0 {
		goto al
	}
	cM = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	k = cM
am:
	ag = 583
	N = 0
	if k == N {
		l = N
		n = ag
		goto a
	}
	cO = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[244])))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bx == 0 {
		goto an
	}
	cQ = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, d, bw)
	a = m.M
	s = cQ
ao:
	if s != 0 {
		goto ap
	}
	A = 0
	B = k
	C = N
	D = ag
	goto d
z:
	ah = bF
	ai = 0
	aj = bG
	ak = bH
	al = bI
	goto k
ak:
	bC = m.G14
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		f = bC
		g = c
		goto b
	}
	bE = m.G14
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	f = bE
	g = c
	goto b
al:
	cN = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	k = cN
	goto am
an:
	cR = m.Env.PyObject_GetAttr(m, d, bw)
	a = m.M
	s = cR
	goto ao
ap:
	O = Fn12113(m, k, s)
	a = m.M
	if O == 0 {
		bF = s
		bG = k
		bH = N
		bI = ag
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto C
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		f = O
		g = c
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
	if bB != 0 {
		f = O
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = O
	g = c
	goto b
}
func Fn12253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bJ, b, bK, Y, Z, ap, bL, bM, l, P, bN, bO, bP, Q, aq int32
	var e, bQ, ar, bR, as, bS, R, bT, bU, bV, at, au, bW, n, bX, bY int32
	var f, aa, av, aw, bZ, ax, ay, b0, b1, b2, az, b3, aA, b4, B, aB int32
	var aC, aD, aE, aF, aG, b5, ab, b6, C, aH, aI, b7, b8, b9, aJ, c int32
	var ca, aK, cb, aL, cc, cd, o, ac, ad, aM, ce, cf, v, aN, aO, cg int32
	var ch, D, aP, aQ, ci, cj, ae, af, aR, aS, aT, aU, w, aV, E, aW int32
	var j, aX, aY, aZ, a0, a1, a2, a3, ck, ag, cl, F, a4, a5, cm, cn int32
	var co, a6, d, cp, a7, cq, a8, cr, cs, p, ah, a9, x, ba, bb, ct int32
	var cu, G, bc, bd, cv, cw, ai, aj, be, bf, bg, bh, y, H, bi, bj int32
	var ak, bk, bl, bm, bn, bo, bp, bq, S, al, am, an, br, z, I, J int32
	var K, L, bs, bt, N, T, U, V, W, bu, bv, bw, q, A, r, s int32
	var t, bx, by, bz, bA, g, h, i, bB, bC, bD, bE, k, bF, u, X int32
	var bG, bH, bI, O int32
	var cx int64
	var cy float64
	_, _ = bP, bV
	ao = 0
	bJ = m.G0
	b = bJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	bK = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	if l3 == ao {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto b
	}
	if Y == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 47438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 107423
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, R+106803, b)
	a = m.M
b:
	bI = m.G1
	Fn11819(m, bI+47416, 2178, bI+1278)
	a = m.M
	O = 0
d:
	m.G0 = b + 64
	return O
p:
	if n != 0 {
		goto M
	}
	k = 2188
a:
	bF = m.G1
	Fn11819(m, bF+47416, k, bF+1278)
	a = m.M
	u = 0
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		O = u
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		O = u
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		O = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	O = u
	goto d
N:
	bW = m.Env.PyObject_GetAttr(m, e, ar)
	a = m.M
	n = bW
	goto p
O:
	if l == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[244])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if as == 0 {
		goto N
	}
	bS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, e, ar)
	a = m.M
	n = bS
	goto p
n:
	if l2 != 1 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	e = Q
	goto g
o:
	bL = m.G1
	bM = Fn12005(m, l3, l1+l2<<2, b+56, b+52, l2, Y, bL+47438)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bM < 0 {
		goto O
	}
	if l2 != 0 {
		e = l
		goto g
	}
	if l != 0 {
		e = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 47438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 107423
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, P+106803, b+32)
	a = m.M
	goto b
K:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto o
M:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[246])))
	f = m.Env.PyNumber_Rshift(m, n, bY)
	a = m.M
	if f != 0 {
		goto R
	}
	aa = 0
	z = n
	I = aa
	J = aa
	K = aa
	L = 2188
h:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if I == 0 {
		g = J
		h = K
		i = L
		goto c
	}
	N = I
	T = 0
	U = J
	V = K
	W = L
r:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	bw = 0
	if T == bw {
		g = U
		h = V
		i = W
		goto c
	}
	q = bw
	A = T
	r = U
	s = V
	t = W
i:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if q == 0 {
		g = r
		h = s
		i = t
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		g = r
		h = s
		i = t
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		g = r
		h = s
		i = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = r
	h = s
	i = t
c:
	if g == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if h == 0 {
		k = i
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		k = i
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		k = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto a
R:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bZ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[247])))
	if f != ax {
		goto S
	}
	B = 0
e:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if B == 0 {
		goto T
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		u = aD
		goto f
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	u = aF
	goto f
k:
	br = 0
	N = al
	T = br
	U = br
	V = am
	W = an
	goto r
S:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G27
	if ay != b0 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1&-6 != 8 {
		B = 1
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = base.B2i32(b4 != 536936448)
	goto e
U:
	b2 = m.G25
	if ay == b2 {
		cy = *(*float64)(unsafe.Add(a, uint32(f)+8))
		B = base.F64_ne(cy, float64(5.36936448e+08))
		goto e
	}
	az = 0
	b3 = m.Env.PyObject_RichCompare(m, f, ax, int32(3))
	a = m.M
	aA = Fn12034(m, b3)
	a = m.M
	if az <= aA {
		B = aA
		goto e
	}
	al = f
	am = az
	an = 2188
	goto k
T:
	aG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[237])))
	ab = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[248])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, b5, ab, b6)
	a = m.M
	if C == 0 {
		goto V
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		c = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH + 1
	c = C
w:
	ca = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[244])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aL == 0 {
		goto W
	}
	cc = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	o = cc
X:
	ac = 2190
	ad = 0
	if o != 0 {
		goto Y
	}
	aM = 0
	q = aM
	A = c
	r = aM
	s = ad
	t = ac
	goto i
V:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto x
	}
	b7 = m.G20
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aI, b8)
	a = m.M
	if b9 != 0 {
		goto Z
	}
	k = 2190
	goto a
x:
	aJ = Fn11826(m, ab)
	a = m.M
	if aJ != 0 {
		c = aJ
		goto w
	}
	k = 2190
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
W:
	cd = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	o = cd
	goto X
Y:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[249])))
	v = m.Env.PyNumber_Rshift(m, o, cf)
	a = m.M
	if v == 0 {
		q = o
		A = c
		r = 0
		s = ad
		t = ac
		goto i
	}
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
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[250])))
	D = Fn12252(m, v, ch)
	a = m.M
	if D == 0 {
		q = 0
		A = c
		r = v
		s = ad
		t = ac
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G32
	if ci == cj {
		goto aa
	}
	w = 0
	aV = b + 60
	E = c
	aW = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	j = Fn11812(m, E, aV, aW)
	a = m.M
	if w == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if j != 0 {
		goto ac
	}
	k = 2190
	goto a
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aS + 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	w = af
	aV = b + 56
	E = ae
	aW = 2
	goto ab
ac:
	a3 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[237])))
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[248])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if F == 0 {
		goto af
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		d = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a4 + 1
	d = F
D:
	cp = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[244])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a8 == 0 {
		goto ag
	}
	cr = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, e, a7)
	a = m.M
	p = cr
ah:
	ah = 2191
	a9 = 0
	if p != 0 {
		goto ai
	}
	z = d
	I = j
	J = a9
	K = 0
	L = ah
	goto h
E:
	al = j
	am = 0
	an = 2191
	goto k
af:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aj
	}
	cm = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a5, cn)
	a = m.M
	if co == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a6 = Fn11826(m, ag)
	a = m.M
	if a6 == 0 {
		goto E
	}
	d = a6
	goto D
ag:
	cs = m.Env.PyObject_GetAttr(m, e, a7)
	a = m.M
	p = cs
	goto ah
ai:
	x = m.Env.PyNumber_Invert(m, p)
	a = m.M
	if x == 0 {
		z = d
		I = j
		J = p
		K = 0
		L = ah
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[250])))
	G = Fn12252(m, x, cu)
	a = m.M
	if G == 0 {
		z = d
		I = j
		J = a9
		K = x
		L = ah
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = m.G32
	if cv == cw {
		goto ak
	}
	y = 0
	H = d
	bi = b + 60
	bj = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	ak = Fn11812(m, H, bi, bj)
	a = m.M
	if y == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	bq = 0
	if ak != 0 {
		goto am
	}
	al = j
	am = bq
	an = 2191
	goto k
ak:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	y = aj
	H = ai
	bi = b + 56
	bj = 2
	goto al
am:
	S = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if S == 0 {
		N = j
		T = ak
		U = 0
		V = bq
		W = 2190
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	u = S
	goto f
}
