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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 55607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29262
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, x+106450, b)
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
	Fn277(m, bu+55594, 1093, bu+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 55607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29262
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, F+106450, b+32)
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
	Fn277(m, ba+55594, p, ba+2009)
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
	bz = Fn411(m, l3, l1+l2<<2, b+80, P, b+64, l2, L, by+55607, P)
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
func Fn542(m *base.Module, l0 int32) int32 {
	a := m.M
	var a5, b, a6, T, a7, a8, a9, U, V, x, D, W, X, Y, Z, aa int32
	var ab, E, ba, bb, bc, bd, F, ac, G, ad, be, ae, H, bf, af, bg int32
	var ag, ah, ai, aj, I, ak, al, J, y, K, L, am, bh, an, ao, z int32
	var bi, A, bj, ap, aq, ar, B, as, r, o, bk, at, au, bl, av, bm int32
	var aw, N, bn, bo, bp, ax, bq, ay, s, az, aA, aB, aC, br, bs, aD int32
	var bt, bu, bv, bw, O, bx, by, bz, bA, P, bB, bC, aE, bD, bE, f int32
	var Q, bF, bG, e, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, g int32
	var p, aF, bS, bT, bU, aG, aH, t, bV, bW, bX, bY, j, bZ, aI, b0 int32
	var b1, b2, aJ, aK, u, b3, b4, b5, b6, k, b7, aL, b8, b9, ca, aM int32
	var aN, v, cb, cc, cd, ce, l, cf, aO, cg, ch, ci, aP, aQ, w, cj int32
	var ck, cl, cm, n, cn, aR, co, cp, cq, aS, aT, q, aU, cr, cs, ct int32
	var aV, aW, h, i, aX, aY, aZ, c, d, cu, a0, cv, cw, R, a1, C int32
	var cx, a2, a3, cy, cz, cA, cB, cC, cD, a4, S int32
	var cE, cF, cG int64
	_, _, _, _, _ = be, bZ, b7, cf, cn
	a5 = m.G0
	b = a5 - 256
	m.G0 = b
	a6 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[8])))
	if T == 0 {
		goto m
	}
	if T != l0 {
		goto n
	}
	S = 0
e:
	m.G0 = b + 256
	return S
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
o:
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))) = l0
	x = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9]))) = x
	D = 0
	if x != 0 {
		goto p
	}
	c = D
	d = 1
a:
	cu = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[8])))
	if a0 == 0 {
		goto q
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[9])))
	if c^1|base.B2i32(cw == 0) != 0 {
		C = a0
		goto r
	}
	R = m.G1
	Fn548(m, R+53085, d, R+3302)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	if a1 == 0 {
		goto b
	}
	C = a1
r:
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[8]))) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[8])))
	if cD != 0 {
		goto s
	}
	a4 = -1
t:
	S = a4
	goto e
n:
	a7 = m.G1
	a8 = m.G6
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+104215)
	a = m.M
	S = -1
	goto e
p:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
u:
	X = m.G1
	Y = m.Env.PyImport_AddModuleRef(m, X+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10]))) = Y
	if Y == 0 {
		c = D
		d = 1
		goto a
	}
	Z = m.G1
	aa = m.Env.PyImport_AddModuleRef(m, Z+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11]))) = aa
	if aa == 0 {
		c = D
		d = 1
		goto a
	}
	ab = 0
	E = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	bc = m.Env.PyObject_SetAttrString(m, ba, E+88218, bb)
	a = m.M
	if !(ab <= bc) {
		c = ab
		d = 1
		goto a
	}
	bd = m.G7
	F = *(*int32)(unsafe.Add(a, uint32(bd)))
	if F&-65536 == 51314688 {
		goto v
	}
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(F) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(F)>>(uint(ac)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G + 53090
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 57751
	ad = b + 48
	be = m.Env.PyOS_snprintf(m, ad, int32(200), G+79204, b+ac)
	a = m.M
	ae = 1
	H = 0
	bf = m.Env.PyErr_WarnEx(m, H, ad, ae)
	a = m.M
	if bf < H {
		c = H
		d = ae
		goto a
	}
v:
	af = 0
	bg = m.G1
	ag = m.Env.PyTuple_New(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[12]))) = ag
	if ag == 0 {
		c = af
		d = 1
		goto a
	}
	ah = 0
	ai = m.G1
	aj = m.Env.PyBytes_FromStringAndSize(m, ai+107070, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13]))) = aj
	if aj == 0 {
		c = ah
		d = 1
		goto a
	}
	I = 0
	ak = m.G1
	al = m.Env.PyUnicode_FromStringAndSize(m, ak+107070, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[14]))) = al
	if al == I {
		c = I
		d = 1
		goto a
	}
	J = 0
	y = J
	K = J
	L = J
w:
	am = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(am+123360+y))))
	an = bh & 31
	ao = 0
	z = m.Env.PyUnicode_DecodeUTF8(m, am+123552+K, an, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	if z == ao {
		A = z
		goto f
	}
	if uint32(L) < 3 {
		A = z
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	A = bi
f:
	if A != 0 {
		goto x
	}
	c = 0
	d = 1
	goto a
y:
	ar = m.G1
	B = ar + 123552 + ap
	as = m.Env.PyBytes_FromStringAndSize(m, B, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[15]))) = as
	r = 1
	o = 0
	if as == o {
		c = o
		d = r
		goto a
	}
	bk = m.G1
	at = 29
	au = m.Env.PyBytes_FromStringAndSize(m, B+at, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[16]))) = au
	if au == 0 {
		c = o
		d = r
		goto a
	}
	bl = m.G1
	av = m.Env.PyBytes_FromStringAndSize(m, B+58, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[17]))) = av
	if av == 0 {
		c = o
		d = r
		goto a
	}
	bm = m.G1
	aw = m.Env.PyBytes_FromStringAndSize(m, B+87, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[18]))) = aw
	if aw == 0 {
		c = o
		d = r
		goto a
	}
	N = 100
z:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn+908612+N)))
	bp = m.Env.PyObject_Hash(m, bo)
	a = m.M
	if bp == -1 {
		c = o
		d = r
		goto a
	}
	ax = N + 4
	if ax != 304 {
		N = ax
		goto z
	}
	bq = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	ay = 1
	s = m.Env.PyTuple_Pack(m, ay, b)
	a = m.M
	if s == 0 {
		goto A
	}
	az = m.G1
	aA = Fn543(m, 0, az+710384, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[19]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		aD = aA
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[19])))
	aD = bs
B:
	if aD != 0 {
		goto g
	}
A:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto g
	}
	c = ay
	d = 1
	goto a
x:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj+908612+y+100))) = A
	ap = K + an
	aq = L + 1
	if aq != 47 {
		y = y + 4
		K = ap
		L = aq
		goto w
	}
	goto y
g:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu != 0 {
		goto c
	}
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[20])))
	if bw == 0 {
		goto D
	}
	O = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	by = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[21])))
	bz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22])))
	bA = m.Env.PyObject_SetAttr(m, bx, by, bz)
	a = m.M
	if bA < 0 {
		goto c
	}
D:
	P = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if P == 0 {
		goto c
	}
	bB = m.G1
	bC = m.Env.PyDict_GetItemString(m, P, bB+53090)
	a = m.M
	if bC != 0 {
		goto E
	}
	aE = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8])))
	bE = m.Env.PyDict_SetItemString(m, P, aE+53090, bD)
	a = m.M
	if bE < 0 {
		goto c
	}
E:
	f = m.G1
	Q = m.G9
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = f + 908896
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = f + 908876
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = f + 908824
	bF = Fn544(m)
	a = m.M
	if bF < 0 {
		goto c
	}
	bG = Fn545(m)
	a = m.M
	if bG < 0 {
		goto c
	}
	e = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	cF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cG
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	g = 1
	p = Fn546(m, b+48, 17)
	a = m.M
	if p != 0 {
		goto F
	}
	c = g
	d = 7
	goto a
c:
	aZ = 1
	c = aZ
	d = aZ
	goto a
F:
	aF = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[9])))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[43])))
	bU = m.Env.PyDict_SetItem(m, bS, bT, p)
	a = m.M
	if 0 <= bU {
		goto G
	}
	h = p
	i = 7
d:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		c = g
		d = i
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		c = g
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = g
	d = i
	goto a
G:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	t = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	j = Fn547(m, t+710320, bV, bW, bX, bY)
	a = m.M
	if j == 0 {
		c = g
		d = 31
		goto a
	}
	bZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	aI = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[9])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[37])))
	b2 = m.Env.PyDict_SetItem(m, b0, b1, j)
	a = m.M
	if !(0 <= b2) {
		h = j
		i = 31
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	u = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	k = Fn547(m, u+710336, b3, b4, b5, b6)
	a = m.M
	if k == 0 {
		c = g
		d = 39
		goto a
	}
	b7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	aL = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[9])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[38])))
	ca = m.Env.PyDict_SetItem(m, b8, b9, k)
	a = m.M
	if !(0 <= ca) {
		h = k
		i = 39
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	v = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	l = Fn547(m, v+710352, cb, cc, cd, ce)
	a = m.M
	if l == 0 {
		c = g
		d = 47
		goto a
	}
	cf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	aO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9])))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[35])))
	ci = m.Env.PyDict_SetItem(m, cg, ch, l)
	a = m.M
	if !(0 <= ci) {
		h = l
		i = 47
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	w = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	n = Fn547(m, w+710368, cj, ck, cl, cm)
	a = m.M
	if n == 0 {
		c = g
		d = 55
		goto a
	}
	cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	aR = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[9])))
	cp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[36])))
	cq = m.Env.PyDict_SetItem(m, co, cp, n)
	a = m.M
	if !(0 <= cq) {
		h = n
		i = 55
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto c
	}
	aU = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[9])))
	cs = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[49])))
	ct = m.Env.PyDict_SetItem(m, cr, cs, q)
	a = m.M
	if !(0 <= ct) {
		h = q
		i = 1
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
q:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy != 0 {
		goto b
	}
	cz = m.G1
	cA = m.G3
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetString(m, cB, cz+53085)
	a = m.M
	goto b
s:
	a4 = 0
	goto t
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
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	N = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[51]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	P = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[54])))
	R = m.G5
	S = m.Env.PySlice_New(m, a7, R, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[55]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[56])))
	U = m.G5
	V = m.Env.PySlice_New(m, U, a8, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[57]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	bb = m.G5
	W = m.Env.PySlice_New(m, a9, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = W
	if W == 0 {
		goto a
	}
	c = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	X = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	Z = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[64]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[54])))
	ab = m.G5
	ac = m.Env.PySlice_New(m, ab, bg, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[65]))) = ac
	if ac == 0 {
		goto a
	}
	e = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	ad = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	af = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[70]))) = af
	if af == 0 {
		goto a
	}
	bk = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[72]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[73])))
	ak = m.G5
	al = m.Env.PySlice_New(m, bl, ak, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[74]))) = al
	if al == 0 {
		goto a
	}
	f = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	am = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = am
	if am == 0 {
		goto a
	}
	an = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[73])))
	ao = m.G5
	ap = m.Env.PySlice_New(m, ao, bo, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[77]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[78])))
	ar = m.G5
	as = m.Env.PySlice_New(m, ar, bp, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[79]))) = as
	if as == 0 {
		goto a
	}
	g = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	at = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))) = at
	if at == 0 {
		goto a
	}
	h = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	au = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))) = au
	if au == 0 {
		goto a
	}
	bu = m.G1
	i = m.G5
	av = m.Env.PySlice_New(m, i, i, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[86]))) = av
	if av == 0 {
		goto a
	}
	j = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	aw = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ax = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	ay = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95]))) = ay
	if ay == 0 {
		goto a
	}
	n = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	az = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98]))) = az
	if az == 0 {
		goto a
	}
	o = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	aA = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100]))) = aA
	if aA == 0 {
		goto a
	}
	p = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	aB = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	aC = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105]))) = aC
	if aC == 0 {
		goto a
	}
	r = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aD = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	aE = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109]))) = aE
	if aE == 0 {
		goto a
	}
	t = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	aF = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111]))) = aF
	if aF == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	aG = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114]))) = aG
	if aG == 0 {
		goto a
	}
	v = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	aH = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117]))) = aH
	if aH == 0 {
		goto a
	}
	w = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	aI = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	aJ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[122]))) = aJ
	if aJ == 0 {
		goto a
	}
	y = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	aK = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125]))) = aK
	if aK == 0 {
		goto a
	}
	z = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0
	aL = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128]))) = aL
	if aL == 0 {
		goto a
	}
	A = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	aM = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[131]))) = aM
	if aM == 0 {
		goto a
	}
	B = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	aN = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[132]))) = aN
	if aN == 0 {
		goto a
	}
	C = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	aO = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[135]))) = aO
	if aO == 0 {
		goto a
	}
	D = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	aP = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137]))) = aP
	if aP == 0 {
		goto a
	}
	E = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	aQ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[139]))) = aQ
	if aQ == 0 {
		goto a
	}
	F = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	aR = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[141]))) = aR
	if aR == 0 {
		goto a
	}
	G = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	aS = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[143]))) = aS
	if aS == 0 {
		goto a
	}
	aT = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	aU = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[145]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	aV = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[148]))) = aV
	if aV == 0 {
		goto a
	}
	aW = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	aX = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[149]))) = aX
	if aX == 0 {
		goto a
	}
	I = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	aY = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[151]))) = aY
	if aY == 0 {
		goto a
	}
	J = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	aZ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[154]))) = aZ
	if aZ == 0 {
		goto a
	}
	K = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	a0 = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[156]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	a2 = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[158]))) = a2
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
	Fn2071(m, a0+22741, i, a0+2406)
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
	ax = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[159])))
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
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[161])))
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
	m.Env.PyErr_SetString(m, bl, bj+38840)
	a = m.M
	u = Q
	v = D
	goto f
P:
	bm = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[159])))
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
	U = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[160])))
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
	Fn2159(m, c, aj, bG+106362, ai)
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
	b1 = m.Env.PyErr_Format(m, b0, bY+106850, e)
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
	cx = m.Env.PyErr_Format(m, cw, cu+106850, e+16)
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
	cV = m.Env.PyErr_Format(m, cU, cS+106850, e+32)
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
	cs = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[162])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 79830
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 107070
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, D+106450, b)
	a = m.M
b:
	br = m.G1
	Fn2266(m, br+79662, 66, br+777)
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
	Fn2266(m, bm+79662, e, bm+777)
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
	ad = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[163])))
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
	bv = Fn2356(m, l3, l1+l2<<2, b+56, Q, b+52, l2, O, bu+79830, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 79830
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107070
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+106450, b+32)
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
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[164])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[165])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[166])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[167])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[168])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[169])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[164])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[165])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[170])))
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
	W = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[171])))
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if bc <= 1073741823 {
		goto at
	}
	J = c
	K = W
	goto n
ad:
	cg = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[168])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[171])))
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
	Fn2266(m, bx+11802, 514, bx+777)
	a = m.M
	s = p
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 12021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 107070
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, K+106450, b+32)
	a = m.M
	goto b
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = bs
	goto c
I:
	bz = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[162])))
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
	bB = Fn2356(m, l3, l1+l2<<2, b+64, d, b+60, Y, L, bA+12021, 1)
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
	m.Env.PyErr_SetString(m, bH, bF+52889)
	a = m.M
	c = 515
a:
	bl = m.G1
	Fn2266(m, bl+11802, c, bl+777)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 12021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107070
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, C+106450, b)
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
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[172])))
	O = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[173])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[174])))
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
	bT = m.Env.Py_EnterRecursiveCall(m, bS+14230)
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
	m.Env.PyErr_SetString(m, bX, bV+53042)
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
	bY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[164])))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[175])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[176])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[177])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[178])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[179])))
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
func Fn3773(m *base.Module) int32 {
	a := m.M
	var ac, b, n, ad, ae, v, f, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, w, o, av, aw, x, p, ax, ay, y int32
	var z, az, A, q, aA, aB, B, g, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, C, r, aQ, aR, D, i, aS, aT, aU, aV int32
	var aW, E, s, aX, aY, F, G, aZ, H, j, a0, a1, a2, a3, a4, I int32
	var k, a5, a6, a7, a8, a9, J, c, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, K int32
	var t, bx, by, L, l, bz, bA, bB, N, d, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var O, u, bY, bZ, P, h, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, Q, e, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, R, S, cx, T, U, cy, V int32
	var W, cz, X, Y, cA, Z, cB, cC, aa, ab int32
	var cD, cE, cF int64
	ac = m.G0
	b = ac - 112
	m.G0 = b
	n = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	w = m.Env.PyTuple_FromArray(m, b, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199]))) = w
	if w == 0 {
		goto a
	}
	o = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[202]))) = x
	if x == 0 {
		goto a
	}
	p = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[206]))) = A
	if A == 0 {
		goto a
	}
	q = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	C = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222]))) = C
	if C == 0 {
		goto a
	}
	r = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	E = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[230]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[231]))) = H
	if H == 0 {
		goto a
	}
	j = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	I = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237]))) = I
	if I == 0 {
		goto a
	}
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[239]))) = J
	if J == 0 {
		goto a
	}
	c = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	cD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	K = m.Env.PyTuple_FromArray(m, b, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[257]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	N = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[259]))) = N
	if N == 0 {
		goto a
	}
	d = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	cE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cE
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX
	O = m.Env.PyTuple_FromArray(m, b, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260]))) = O
	if O == 0 {
		goto a
	}
	u = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[261]))) = P
	if P == 0 {
		goto a
	}
	h = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	Q = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263]))) = Q
	if Q == 0 {
		goto a
	}
	e = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	cF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	R = m.Env.PyTuple_FromArray(m, b, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[265]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cy
	V = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[267]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cz
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[269]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	Z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[271]))) = Z
	if Z == 0 {
		goto a
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	cC = m.G1
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[272]))) = aa
	if aa != 0 {
		ab = 0
		goto b
	}
a:
	ab = -1
b:
	m.G0 = b + 112
	return ab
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
	m.Env.PyErr_SetString(m, b9, b7+68036)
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
	Fn5172(m, b2+42527, c, b2+1420)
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
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[273])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[274])))
	aa = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[275])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[276])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[274])))
	if aS != 0 {
		goto X
	}
	cx = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[279])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[276])))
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
	af = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[277])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[278])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[278])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[276])))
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
	n = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[280])))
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
	q = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[280])))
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
func Fn5285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, bi, b, Q, bj, bk, R, bl, bm, bn, i, S, T, bo, D, bp int32
	var t, U, V, bq, br, bs, W, g, X, bt, E, bu, u, Y, Z, bv int32
	var bw, bx, aa, h, q, ab, F, by, bz, v, ac, ad, ae, bA, bB, G int32
	var H, af, ag, ah, ai, aj, w, r, ak, s, al, am, an, ao, ap, aq int32
	var ar, bC, p, as, bD, bE, c, at, au, av, aw, ax, ay, az, aA, aB int32
	var bF, I, bG, bH, bI, bJ, bK, bL, aC, aD, bM, aE, aF, aG, aH, bN int32
	var bO, bP, bQ, aI, bR, bS, y, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, f, b6, J, b7, b8, b9, ca, cb, K, aJ, aK, cc int32
	var cd, ce, cf, cg, ch, L, aL, aM, d, ci, aN, cj, ck, cl, cm, cn int32
	var co, aO, aP, cp, aQ, aR, x, aS, aT, cq, aU, cr, aV, aW, cs, ct int32
	var z, aX, aY, A, B, e, aZ, a0, N, a1, a2, a3, a4, cu, C, a5 int32
	var a6, a7, O, k, l, n, o, a8, a9, ba, bb, bc, bd, be, bf, j int32
	var cv, bg, cw, bh int32
	_, _ = b5, cb
	P = 0
	bi = m.G0
	b = bi - 48
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bj {
	case 0:
		goto H
	case 1:
		goto I
	default:
		bh = P
	}
J:
	m.G0 = b + 48
	return bh
m:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bh = cw
	goto J
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5182(m, l0)
	a = m.M
	goto m
b:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cv == 0 {
		goto d
	}
	bg = m.G1
	Fn5280(m)
	a = m.M
	Fn5172(m, bg+42672, j, bg+1420)
	a = m.M
	goto d
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if k == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		j = o
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		j = o
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		j = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = o
	goto b
o:
	O = 0
	k = O
	l = O
	n = O
	o = 33
	goto c
p:
	a7 = 0
	k = g
	l = a7
	n = a7
	o = 33
	goto c
K:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
e:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
		goto d
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = a4 + 1
	goto d
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if e == 1 {
		goto K
	}
	if e != 0 {
		j = aB
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
f:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = B
	goto a
k:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[283])))
	if aN != cj {
		goto L
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ck == 0 {
		goto M
	}
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+4460)
	a = m.M
	x = -1
r:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		e = x
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT == 0 {
		A = d
		B = x
		goto f
	}
	e = x
	goto a
g:
	if f != 0 {
		goto N
	}
	Fn5286(m, c)
	a = m.M
	e = -1
	goto a
O:
	k = g
	l = s
	n = ar
	o = 32
	goto c
I:
	if l2 != 0 {
		goto e
	}
	j = 32
	goto b
H:
	bk = m.G5
	if l2 == bk {
		goto P
	}
	R = 29
	if l2 == 0 {
		j = R
		goto b
	}
	bl = m.G1
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+68036)
	a = m.M
	j = R
	goto b
P:
	i = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
Q:
	T = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[274])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[281])))
	bp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bo, D, bp)
	a = m.M
	if t == 0 {
		goto R
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		g = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
	g = t
s:
	X = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[274])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[282])))
	bu = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bt, E, bu)
	a = m.M
	if u == 0 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Y {
		h = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + 1
	h = u
t:
	q = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
T:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	v = m.Env.PyObject_VectorcallMethod(m, bz, b+32, int32(-2147483647), F)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	ae = 33
	if v == 0 {
		k = g
		l = F
		n = h
		o = ae
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bB = m.G32
	if bA == bB {
		goto U
	}
	aj = b + 36
	w = h
	r = 0
	ak = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	s = Fn5198(m, w, aj, ak)
	a = m.M
	if r == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	ar = 0
	if s != 0 {
		goto W
	}
	k = g
	l = 0
	n = ar
	o = ae
	goto c
R:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto X
	}
	bq = m.G20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, V, br)
	a = m.M
	if bs == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	W = Fn5214(m, D)
	a = m.M
	if W == 0 {
		goto o
	}
	g = W
	goto s
S:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto Y
	}
	bv = m.G20
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, Z, bw)
	a = m.M
	if bx == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aa = Fn5214(m, E)
	a = m.M
	if aa == 0 {
		goto p
	}
	h = aa
	goto t
U:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aj = b + 32
	w = G
	r = H
	ak = 2
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	bC = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[285])))
	if p == 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
ab:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[286])))
	c = m.Env.PyObject_VectorcallMethod(m, bE, b+32, int32(-2147483647), p)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	aB = 32
	if c == 0 {
		j = aB
		goto b
	}
	bF = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[283])))
	if I != bG {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bH == 0 {
		goto ad
	}
	bI = m.G1
	bJ = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+4460)
	a = m.M
	e = -1
	goto a
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if aG == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		goto C
	}
	bN = m.T0[aH].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	f = bN
	goto g
ad:
	bL = m.G5
	aC = Fn5187(m, c, bL, b+44)
	a = m.M
	if aC != 1 {
		e = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+40))
	if aE == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aF
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 1
	goto a
C:
	bO = m.G59
	if I != bO {
		goto E
	}
	bP = m.Env.PyGen_GetCode(m, c)
	a = m.M
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+25)))
	if bQ&1 == 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		d = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
	d = c
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[287])))
	y = m.Env.PyObject_VectorcallMethod(m, bS, b+32, int32(-2147483647), int32(0))
	a = m.M
	if y != 0 {
		f = y
		goto g
	}
	bT = m.G4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_ExceptionMatches(m, bU)
	a = m.M
	if bV == 0 {
		f = y
		goto g
	}
	bW = m.G1
	bX = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[287])))
	bZ = m.Env.PyObject_HasAttr(m, c, bY)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, bX)
	a = m.M
	if bZ != 0 {
		f = y
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = m.G1
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, b2+49493, b+16)
	a = m.M
	e = -1
	goto a
N:
	b6 = m.Env.PyIter_Check(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b6 != 0 {
		goto af
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = m.G1
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, b8+106799, b)
	a = m.M
	K = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		e = K
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK == 0 {
		A = f
		B = K
		goto f
	}
	e = K
	goto a
af:
	cc = m.G60
	cd = m.G1
	if J == cc {
		goto ag
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[283])))
	if J != ce {
		d = f
		goto k
	}
ag:
	cf = m.G1
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetString(m, ch, cf+68163)
	a = m.M
	L = -1
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		e = L
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM == 0 {
		A = f
		B = L
		goto f
	}
	e = L
	goto a
L:
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	aU = m.T0[cq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	if aU == 0 {
		goto ah
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cr)+40))
	if aV == 0 {
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if aW == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aW
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
M:
	co = m.G5
	aO = Fn5187(m, d, co, b+44)
	a = m.M
	if aO != 1 {
		x = aO
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	if aQ == 0 {
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if aR == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aR
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	x = 1
	goto r
ah:
	cs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ct = Fn5203(m, cs, b+44)
	a = m.M
	if ct != 0 {
		goto aj
	}
	z = 0
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		e = z
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		e = z
		goto a
	}
	A = d
	B = z
	goto f
aj:
	z = -1
	goto ak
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
	b8 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[289])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, r+106450, b)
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
	Fn5307(m, bh+85064, 175, bh+1509)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29262
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, y+106450, b+32)
	a = m.M
	goto e
c:
	bu = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[290])))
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
	Fn5307(m, a3+85064, u, a3+1509)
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
	bk = Fn5347(m, l3, l1+l2<<2, b+64, b+80, l2, C, bj+86927)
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
	ac = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[291])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[293])))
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
	Fn5307(m, a0+85064, t, a0+1509)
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
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[294])))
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
	Fn5307(m, aZ+85064, s, aZ+1509)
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
	bN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[293])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[296])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[293])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[298])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[293])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[300])))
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
func Fn6718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bs, b, bt, N, O, ac, P, bu, bv, o, F, bw, bx, by, G int32
	var ad, Q, ae, H, af, bz, ag, ah, v, bA, I, bB, bC, bD, ai, aj int32
	var bE, ak, al, am, an, ao, ap, c, aq, bF, R, bG, w, ar, as, bH int32
	var bI, bJ, at, h, bK, au, bL, av, bM, bN, j, J, aw, bO, bP, S int32
	var T, ax, ay, az, aA, x, q, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var bQ, U, bR, y, aK, aL, bS, bT, bU, aM, V, aN, i, bV, aO, bW int32
	var aP, bX, bY, k, K, aQ, bZ, b0, W, X, aR, aS, aT, aU, z, r int32
	var aV, aW, b1, aX, g, aY, aZ, a0, a1, s, f, a2, b2, b3, b4, a3 int32
	var b5, b6, b7, A, a4, b8, b9, ca, cb, t, B, cc, cd, Y, Z, a5 int32
	var a6, a7, a8, a9, C, u, ba, bb, l, bc, bd, be, bf, bg, bh, D int32
	var bi, bj, bk, bl, aa, bm, d, e, bn, n, p, bo, bp, L, bq, br int32
	var E int32
	var ce int64
	_, _, _ = by, bA, bD
	ab = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	bt = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	if l3 == ab {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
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
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 6162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 107070
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, I+106450, b)
	a = m.M
b:
	ap = m.G1
	Fn6255(m, ap+6146, 259, ap+2714)
	a = m.M
	E = 0
d:
	m.G0 = b + 64
	return E
c:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		E = n
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		E = n
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		E = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = n
	goto d
a:
	bn = m.G1
	Fn6255(m, bn+6146, d, bn+2714)
	a = m.M
	n = 0
	p = e
	goto c
o:
	aq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[304])))
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[305])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bF, R, bG)
	a = m.M
	if w == 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		h = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
	h = w
p:
	bK = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[306])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if av == 0 {
		goto G
	}
	bM = m.T0[av].(func(*base.Module, int32, int32) int32)(m, h, au)
	a = m.M
	j = bM
H:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto I
	}
	if 1073741823 < J {
		goto q
	}
	aw = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bP = m.G32
	if bO == bP {
		goto J
	}
	x = j
	q = 0
	aB = b + 60
	aC = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aD = 0
	aE = Fn6235(m, x, aB, aC, aD)
	a = m.M
	if q == aD {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aE != 0 {
		goto L
	}
	d = 267
	e = c
	goto a
s:
	bE = *(*int32)(unsafe.Add(a, uint32(H)+152))
	ak = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto o
	}
	al = 259
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		d = al
		e = am
		goto a
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	d = al
	e = ao
	goto a
M:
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
g:
	ae = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[302])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[303])))
	if af < 1 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bz != 12 {
		goto s
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[303]))) = ah
	v = *(*int32)(unsafe.Add(a, uint32(ag+958836+ah<<2)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	bA = m.Env.PyObject_Init(m, v, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
	goto o
l:
	if l2 != 1 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	Q = G
	goto g
m:
	P = 0
	bu = m.G1
	bv = Fn6687(m, l3, l1+l2<<2, b+56, P, b+52, l2, N, bu+6162, P)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < P {
		goto M
	}
	if l2 != 0 {
		Q = o
		goto g
	}
	if o != 0 {
		Q = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 6162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107070
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+106450, b+32)
	a = m.M
	goto b
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto m
F:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto t
	}
	bH = m.G20
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, as, bI)
	a = m.M
	if bJ != 0 {
		goto P
	}
	d = 267
	e = c
	goto a
t:
	at = Fn6258(m, R)
	a = m.M
	if at != 0 {
		h = at
		goto p
	}
	d = 267
	e = c
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
G:
	bN = m.Env.PyObject_GetAttr(m, h, au)
	a = m.M
	j = bN
	goto H
h:
	bV = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[308])))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aP == 0 {
		goto Q
	}
	bX = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, i, aO)
	a = m.M
	k = bX
R:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto S
	}
	if 1073741823 < K {
		goto u
	}
	aQ = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = m.G32
	if bZ == b0 {
		goto T
	}
	z = k
	r = 0
	aV = b + 60
	aW = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	aX = 0
	g = Fn6235(m, z, aV, aW, aX)
	a = m.M
	if r == aX {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	s = 269
	if g == 0 {
		d = s
		e = c
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto e
	}
	a2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[310])))
	b3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[311])))
	b4 = m.Env.PyDict_SetItem(m, f, b2, b3)
	a = m.M
	if b4 < 0 {
		goto e
	}
	a3 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[312])))
	b6 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[313])))
	b7 = m.Env.PyDict_SetItem(m, f, b5, b6)
	a = m.M
	if b7 < 0 {
		goto e
	}
	A = m.G1
	a4 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[314])))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[315])))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[304])))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[316])))
	t = Fn6233(m, A+816384, a4, b8, c, b9, ca, cb)
	a = m.M
	if t == a4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = f
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	if B == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G32
	if cc == cd {
		goto V
	}
	a9 = b + 60
	C = g
	u = 0
	ba = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	bb = 0
	l = Fn6235(m, C, a9, ba, bb)
	a = m.M
	if u == bb {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if l == 0 {
		d = s
		e = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= D {
		n = l
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
	if D == 1073741823 {
		n = l
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		n = l
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = l
	p = c
	goto c
I:
	V = 267
	if 1073741823 < J {
		d = V
		e = c
		goto a
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		d = V
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = V
	e = c
	goto a
J:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
X:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	x = S
	q = T
	aB = b + 56
	aC = 2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	aJ = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[304])))
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[307])))
	bR = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, U, bR)
	a = m.M
	if y == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
	goto h
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto z
	}
	bS = m.G20
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aL, bT)
	a = m.M
	if bU != 0 {
		goto aa
	}
	d = 269
	e = c
	goto a
z:
	aM = Fn6258(m, U)
	a = m.M
	if aM != 0 {
		i = aM
		goto h
	}
	d = 269
	e = c
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Q:
	bY = m.Env.PyObject_GetAttr(m, i, aO)
	a = m.M
	k = bY
	goto R
S:
	aa = 269
	if 1073741823 < K {
		d = aa
		e = c
		goto a
	}
	bm = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		d = aa
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = aa
	e = c
	goto a
T:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aR + 1
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aS + 1
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	z = W
	r = X
	aV = b + 56
	aW = 2
	goto U
e:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if f == 0 {
		d = s
		e = c
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		d = s
		e = c
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		d = s
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = s
	e = c
	goto a
V:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5 + 1
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a9 = b + 56
	C = Y
	u = Z
	ba = 2
	goto W
}
func Fn6877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cb, d, b, cc, cd, ar, ce, cf, cg, as, ch, Y, ci, A, at, au int32
	var cj, ck, cl, av, aw, Z, ax, ay, az, cm, cn, l, co, cp, aa, ab int32
	var aA, aB, aC, aD, aE, s, B, aF, cq, aG, e, aH, aI, aJ, aK, aL int32
	var cr, cs, aM, aN, aO, I, ct, aP, cu, J, ac, K, L, aQ, C, n int32
	var t, u, q, cv, cw, aR, cx, ad, aS, ae, aT, af, aU, ag, aV, aW int32
	var cy, cz, cA, v, aX, aY, aZ, a0, a1, ah, c, g, ai, a2, cB, cC int32
	var a3, a4, N, a5, cD, a6, aj, a7, a8, D, cE, cF, cG, cH, a9, ba int32
	var cI, cJ, cK, O, bb, ak, bc, bd, be, al, E, F, bf, bg, f, bh int32
	var bi, cL, am, o, G, cM, cN, bj, bk, bl, bm, bn, H, r, P, bo int32
	var bp, Q, bq, br, cO, w, cP, cQ, bs, cR, bt, cS, cT, x, bu, bv int32
	var bw, cU, cV, bx, an, cW, by, cX, cY, ao, bz, bA, R, bB, bC, ap int32
	var bD, cZ, bE, S, bF, bG, bH, bI, bJ, c0, bK, bL, c1, c2, c3, aq int32
	var T, U, bM, bN, bO, bP, bQ, y, z, bR, bS, bT, bU, V, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, h, i, j, k, b3, b4, b5, b6, b7, b8 int32
	var p, c4, b9, ca, W, X int32
	_, _, _ = cH, cK, c3
	cb = m.G0
	d = cb - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cc {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
		X = 0
	}
h:
	m.G0 = d + 48
	return X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	X = W
	goto h
a:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c4 != 0 {
		goto S
	}
	W = 0
	goto c
b:
	if j == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if k == 0 {
		p = h
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		p = h
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		p = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = h
	goto a
q:
	h = bZ
	i = b2
	j = b0
	k = b1
	goto b
r:
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	bZ = 2194
	b0 = bV
	b1 = bW
	b2 = bY
	goto q
d:
	bR = 2194
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if bS <= 1073741823 {
		goto T
	}
	bT = 0
	h = bR
	i = bT
	j = y
	k = bT
	goto b
s:
	h = 2194
	i = 0
	j = bP
	k = bQ
	goto b
k:
	y = g
	z = c
	goto d
t:
	bM = 2194
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		bZ = bM
		b0 = g
		b1 = T
		b2 = U
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO == 0 {
		bV = g
		bW = T
		bX = o
		bY = U
		goto r
	}
	h = bM
	i = U
	j = g
	k = T
	goto b
u:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	c0 = Fn6738(m)
	a = m.M
	if c0 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bH
	bK = m.G1
	if o != 0 {
		goto V
	}
	bL = 29262
W:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bK + bL
	c1 = m.G34
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, bK+55352, d+32)
	a = m.M
U:
	aq = 0
	if o == aq {
		bP = g
		bQ = aq
		goto s
	}
	T = aq
	U = 0
	goto t
w:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bD {
		bE = ap
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = cZ
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	X = bE
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	X = ao
	goto h
x:
	h = 2196
	i = 0
	j = bz
	k = bA
	goto b
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G13
	if a2 == cB {
		goto Z
	}
	cC = m.G11
	if a2 != cC {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 2 {
		D = a3
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a5 {
		a6 = a4
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a5 + 1
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = cD
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a7 <= 1073741823 {
		bd = a7
		be = N
		al = aj
		goto A
	}
	E = N
	F = aj
B:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		H = E
		r = F
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg == 0 {
		bl = c
		bm = E
		bn = F
		goto C
	}
	H = E
	r = F
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	if P == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if Q == 0 {
		w = r
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bq {
		w = r
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = br
	if br != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = cO
D:
	cP = m.G5
	if w == cP {
		goto w
	}
	cQ = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[318])))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bt == 0 {
		goto ad
	}
	cS = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, w, bs)
	a = m.M
	x = cS
ae:
	bu = 0
	if x != 0 {
		goto af
	}
	h = 2195
	i = 0
	j = g
	k = bu
	goto b
f:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		W = aZ
		goto c
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	W = a1
	goto c
ag:
	aV = m.T0[t].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aV != 0 {
		ah = C
		c = aV
		g = n
		ai = t
		goto y
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		v = n
		goto f
	}
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = Fn6292(m, aW, cz)
	a = m.M
	if cA != 0 {
		goto ah
	}
	bP = n
	bQ = 0
	goto s
F:
	cv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cv != cw {
		goto ai
	}
	if aR <= u {
		v = q
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(cx+u<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aS < 1073741824 {
		af = ad
		aU = aS
		goto G
	}
	ag = ad
H:
	ah = u + 1
	c = ag
	g = q
	ai = 0
	goto y
g:
	if t != 0 {
		goto ag
	}
	u = C
	q = n
	goto F
o:
	co = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cp = m.G32
	if co == cp {
		goto aj
	}
	aE = d + 44
	s = 0
	B = l
	aF = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cq
	aG = 0
	e = Fn6235(m, B, aE, aF, aG)
	a = m.M
	if s == aG {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto I
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if e != 0 {
		goto al
	}
	p = 2194
	goto a
J:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = cn
	n = az
	t = cm
	goto g
R:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if l2 != 0 {
		az = ax
		goto J
	}
	h = 2198
	i = 0
	j = ax
	k = ay
	goto b
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if l2 == Z {
		bz = aw
		bA = Z
		goto x
	}
	az = aw
	goto J
P:
	cd = m.G5
	if l2 == cd {
		goto am
	}
	ar = 2193
	if l2 == 0 {
		p = ar
		goto a
	}
	ce = m.G1
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+38840)
	a = m.M
	p = ar
	goto a
am:
	as = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[304])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[317])))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ch, Y, ci)
	a = m.M
	if A == 0 {
		goto an
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		l = A
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
	l = A
	goto o
an:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto K
	}
	cj = m.G20
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, au, ck)
	a = m.M
	if cl != 0 {
		goto ao
	}
	p = 2194
	goto a
K:
	av = Fn6258(m, Y)
	a = m.M
	if av != 0 {
		l = av
		goto o
	}
	p = 2194
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aj:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto L
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	aE = d + 40
	s = ab
	B = aa
	aF = 2
	goto ak
al:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G11
	if aL == cr {
		goto ar
	}
	cs = m.G13
	if aL != cs {
		goto as
	}
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if aM <= 1073741823 {
		goto at
	}
	u = 0
	q = e
	goto F
M:
	if 1073741823 < ac {
		C = J
		n = K
		t = L
		goto g
	}
	aQ = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		C = J
		n = K
		t = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = J
	n = K
	t = L
	goto g
as:
	I = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if I != 0 {
		goto au
	}
	y = 0
	z = e
	goto d
at:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	aO = 0
	J = aO
	ac = aN
	K = e
	L = aO
	goto M
au:
	ct = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+112))
	if aP == 0 {
		y = I
		z = e
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	J = -1
	ac = cu
	K = I
	L = aP
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(af))) = aU + 1
	ag = af
	goto H
ai:
	if aR <= u {
		v = q
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+u<<2+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aT {
		ag = ae
		goto H
	}
	af = ae
	aU = aT
	goto G
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	v = n
	goto f
C:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	H = bm
	r = bn
	goto e
aa:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto N
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	cL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	o = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o != 0 {
		goto av
	}
	bH = 0
	goto u
A:
	*(*int32)(unsafe.Add(a, uint32(al))) = bd + 1
	E = be
	F = al
	goto B
aw:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bb + 1
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= bc {
		E = O
		F = ak
		goto B
	}
	bd = bc
	be = O
	al = ak
	goto A
z:
	if D < 3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	cE = m.G1
	cF = m.G34
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, cE+106534, d)
	a = m.M
	y = g
	z = c
	goto d
Z:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == 2 {
		goto aw
	}
	D = a8
	goto z
ay:
	if D < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	a9 = m.G1
	if D == 1 {
		goto az
	}
	ba = 29262
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a9 + ba
	cI = m.G34
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, a9+55352, d+16)
	a = m.M
	goto k
az:
	ba = 107070
	goto aA
av:
	G = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if G == 0 {
		bH = 1
		goto u
	}
	cM = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cN = Fn6741(m, cM, 2)
	a = m.M
	if cN < 0 {
		T = f
		U = G
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		H = o
		r = G
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		H = o
		r = G
		goto e
	}
	bl = f
	bm = o
	bn = G
	goto C
ad:
	cT = m.Env.PyObject_GetAttr(m, w, bs)
	a = m.M
	x = cT
	goto ae
af:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	cU = m.G5
	if x == cU {
		goto w
	}
	cV = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[318])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(an)+4))
	by = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if by == 0 {
		goto aB
	}
	cX = m.T0[by].(func(*base.Module, int32, int32) int32)(m, an, bx)
	a = m.M
	ao = cX
aC:
	if ao != 0 {
		goto Y
	}
	bz = g
	bA = bu
	goto x
aB:
	cY = m.Env.PyObject_GetAttr(m, an, bx)
	a = m.M
	ao = cY
	goto aC
V:
	bL = 107070
	goto W
T:
	bU = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	V = 0
	if bU != 0 {
		h = bR
		i = V
		j = y
		k = V
		goto b
	}
	bV = y
	bW = V
	bX = z
	bY = V
	goto r
S:
	b9 = 0
	Fn6696(m, b9)
	a = m.M
	ca = m.G1
	Fn6255(m, ca+25049, p, ca+2714)
	a = m.M
	W = b9
	goto c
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
	Fn6255(m, bQ+15864, c, bQ+2714)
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
	ap = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[320])))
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
	m.Env.PyErr_SetString(m, bX, bV+68036)
	a = m.M
	c = aj
	goto a
S:
	ak = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[304])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[319])))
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
	bJ = 29262
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	cF = m.G34
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, bI+55352, b+32)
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
	ch = m.Env.PyErr_Format(m, cg, ce+106534, b)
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
	aS = 29262
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + aS
	ci = m.G34
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, aR+55352, b+16)
	a = m.M
	goto e
ag:
	aS = 107070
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
	cp = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[304])))
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[321])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[322])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[323])))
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
	bJ = 107070
	goto ab
}
func Fn7285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, I, bs, J, K, U, bt, bu, V, bv, W, bw, X, L, Y int32
	var bx, Z, by, aa, N, ab, bz, ac, bA, ad, O, bB, s, bC, bD, bE int32
	var t, ae, af, P, ag, bF, u, bG, ah, bH, bI, bJ, ai, bK, aj, ak int32
	var d, Q, v, al, c, bL, R, bM, p, am, w, bN, bO, bP, x, an int32
	var ao, y, ap, aq, z, ar, as, at, au, bQ, bR, bS, av, i, bT, bU int32
	var S, T, aw, ax, ay, az, n, g, aA, aB, aC, bV, k, aD, l, aE int32
	var aF, aG, aH, aI, aJ, bW, aK, bX, aL, bY, bZ, aM, aN, aO, b0, b1 int32
	var b2, b3, aP, aQ, aR, aS, aT, b4, aU, b5, aV, b6, b7, j, b8, aW int32
	var b9, aX, ca, cb, h, aY, aZ, q, e, cc, a0, cd, a1, ce, cf, a2 int32
	var a3, a4, cg, a5, ch, a6, ci, cj, a7, a8, a9, ba, A, B, bb, bc int32
	var C, D, bd, be, bf, bg, f, bh, o, E, bi, bj, F, bk, bl, G int32
	var bm, bn, H, bo, bp, r int32
	var bq, ck, cl int64
	_, _ = bE, bP
	br = m.G0
	b = br - 112
	m.G0 = b
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	I = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	ck = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, w+106450, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	at = m.G1
	Fn7155(m, at+83024, 361, at+2472)
	a = m.M
	r = 0
d:
	m.G0 = b + 112
	return r
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		r = o
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		r = o
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		r = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = o
	goto d
a:
	bh = m.G1
	Fn7155(m, bh+83024, f, bh+2472)
	a = m.M
	o = 0
	goto i
m:
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = m.G32
	if bT == bU {
		goto H
	}
	n = i
	g = 0
	aA = b + 68
	aB = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	aC = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	k = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[330])))
	if k == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
K:
	l = m.Env.PyObject_Vectorcall(m, n, aA, aB, k)
	a = m.M
	if g == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if l != 0 {
		goto L
	}
	f = 404
	goto a
M:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	bQ = m.G20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, au, bR)
	a = m.M
	if bS != 0 {
		goto N
	}
	f = 404
	goto a
o:
	al = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[327])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[328])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bL, R, bM)
	a = m.M
	if p == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		i = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	i = p
	goto m
q:
	if l2 != 1 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	bF = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(bF)))
	if u < 1073741824 {
		goto P
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
v:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ai {
		goto Q
	}
	bK = m.G26
	*(*int32)(unsafe.Add(a, uint32(bK))) = ai + 1
Q:
	aj = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	ak = m.G5
	d = ak
	Q = ak
	v = aj
	goto o
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
r:
	bt = m.G1
	bu = Fn7261(m, l3, l1+l2<<2, b+64, b+96, l2, J, bt+86927)
	a = m.M
	if bu < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if V != 0 {
		L = V
		goto R
	}
	bv = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < W {
		goto S
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = W + 1
S:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	L = X
R:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y != 0 {
		N = Y
		goto T
	}
	bx = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < Z {
		goto U
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = Z + 1
U:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	N = aa
T:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		O = ab
		goto V
	}
	bz = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ac {
		goto W
	}
	bA = m.G26
	*(*int32)(unsafe.Add(a, uint32(bA))) = ac + 1
W:
	ad = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	O = ad
V:
	if l2 != 0 {
		d = L
		Q = N
		v = O
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB != 0 {
		d = L
		Q = N
		v = O
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, s+106450, b+32)
	a = m.M
	goto e
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto r
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if u == 1073741823 {
		goto v
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = u + 2
	goto v
u:
	av = Fn7158(m, R)
	a = m.M
	if av != 0 {
		i = av
		goto m
	}
	f = 404
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
H:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	n = S
	g = T
	aA = b + 64
	aB = 1
	goto I
x:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	f = bf
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		f = C
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		f = C
		goto a
	}
	bf = C
	bg = D
	goto x
z:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		f = A
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		f = A
		goto a
	}
	bf = A
	bg = B
	goto x
A:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
	e = d
b:
	cc = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[334])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if a1 == 0 {
		goto ab
	}
	ce = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, e)
	a = m.M
	a2 = ce
ac:
	if 0 <= a2 {
		goto ad
	}
	C = 405
	D = e
	goto y
J:
	if g == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	A = 404
	B = n
	goto z
L:
	bW = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[331])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if aL == 0 {
		goto ae
	}
	bY = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = bY
af:
	if 0 <= aM {
		goto ag
	}
	C = 404
	D = l
	goto y
ae:
	bZ = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = bZ
	goto af
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b0 = m.G26
	if d == b0 {
		goto C
	}
	b1 = m.G14
	if d == b1 {
		goto C
	}
	b2 = m.G5
	if d != b2 {
		goto ah
	}
C:
	b3 = m.G26
	aS = base.B2i32(d == b3)
	goto A
ah:
	aP = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto A
	}
	f = 405
	goto a
aa:
	b4 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[332])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aV == 0 {
		goto ai
	}
	b6 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	j = b6
aj:
	if j != 0 {
		goto ak
	}
	f = 405
	goto a
ai:
	b7 = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	j = b7
	goto aj
ak:
	b8 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[333])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aX == 0 {
		goto al
	}
	ca = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, j, aW)
	a = m.M
	h = ca
am:
	if h != 0 {
		goto an
	}
	A = 405
	B = j
	goto z
al:
	cb = m.Env.PyObject_GetAttr(m, j, aW)
	a = m.M
	h = cb
	goto am
an:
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
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	if q == 1073741823 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if q != 0 {
		e = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = h
	goto b
ab:
	cf = m.Env.PyObject_SetAttr(m, c, a0, e)
	a = m.M
	a2 = cf
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	cg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[335])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a6 == 0 {
		goto ao
	}
	ci = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, v)
	a = m.M
	a7 = ci
ap:
	if 0 <= a7 {
		goto aq
	}
	f = 406
	goto a
ao:
	cj = m.Env.PyObject_SetAttr(m, c, a5, v)
	a = m.M
	a7 = cj
	goto ap
aq:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		o = a8
		goto i
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	o = ba
	goto i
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
	m.Env.PyErr_SetString(m, bH, bF+68036)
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
	Fn7312(m, bA+94558, c, bA+3488)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[336])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[338])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[339])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[340])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[341])))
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
	bq = 29262
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + bq
	cD = m.G34
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bp+55352, b+32)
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
	b2 = m.Env.PyErr_Format(m, b1, bZ+106534, b)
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
	aJ = 29262
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b3 = m.G34
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aI+55352, b+16)
	a = m.M
	n = d
	o = aH
	goto b
ag:
	aJ = 107070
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[342])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[343])))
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
	B = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[344])))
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
	bq = 107070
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
	m.Env.PyErr_SetString(m, bH, bF+68036)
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
	Fn7312(m, bA+94558, c, bA+3488)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[336])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[338])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[339])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[340])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[341])))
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
	bq = 29262
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + bq
	cD = m.G34
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bp+55352, b+32)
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
	b2 = m.Env.PyErr_Format(m, b1, bZ+106534, b)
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
	aJ = 29262
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b3 = m.G34
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aI+55352, b+16)
	a = m.M
	n = d
	o = aH
	goto b
ag:
	aJ = 107070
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[342])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[343])))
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
	B = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[344])))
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
	bq = 107070
	goto ab
}
func Fn8521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cy = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[345])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 47444
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 107070
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, J+106450, b)
	a = m.M
b:
	by = m.G1
	Fn8440(m, by+47414, 42, by+2696)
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
	Fn8440(m, bp+47414, j, bp+2696)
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
	cj = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[346])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[348])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[349])))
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
	o = Fn8439(m, E, a8, a9)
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
	be = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[350])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[346])))
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[347])))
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
	aS = Fn8439(m, C, aQ, aR)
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
	bI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	al = b + 68
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[352])))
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
	bC = Fn8516(m, l3, l1+l2<<2, b+64, b+60, l2, P, bB+47444)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 47444
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 107070
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, H+106450, b+32)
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
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[346])))
	T = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[347])))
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
	K = Fn8439(m, A, ay, az)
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
	at = Fn8446(m, T)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	aF = b + 68
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[352])))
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
	aL = Fn8446(m, Y)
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
	a0 = Fn8446(m, ac)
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
func Fn9651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[354])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 47404
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29262
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, v+106450, b)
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
	Fn9539(m, bx+47398, 221, bx+2456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 47404
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29262
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+106450, b+32)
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
	aA = Fn9654(m, g, at)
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
	Fn9539(m, a9+47398, ae, a9+2456)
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
	bI = Fn9618(m, l3, ai, b+64, b+80, l2, u, bH+47404)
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
	bD = Fn9618(m, l3, ai, b+64, b+80, l2, u, bC+47404)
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
		bQ = Fn9652(m, f, g)
		a = m.M
		h = bQ
		goto y
	}
ad:
	bR = Fn9653(m, f, g)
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
	Fn9539(m, aC+47398, 222, aC+2456)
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
	Fn9539(m, a8+47398, a7, a8+2456)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[355])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[355])))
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
		cg = Fn9652(m, f, e)
		a = m.M
		i = cg
		goto G
	}
aC:
	ch = Fn9653(m, f, e)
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
	a0 = Fn9637(m, h, i)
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
	a4 = Fn9654(m, e, at)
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
func Fn9662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[354])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29262
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, v+106450, b)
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
	Fn9539(m, bx+5257, 294, bx+2456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29262
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+106450, b+32)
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
	aA = Fn9654(m, g, at)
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
	Fn9539(m, a9+5257, ae, a9+2456)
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
	bI = Fn9618(m, l3, ai, b+64, b+80, l2, u, bH+5263)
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
	bD = Fn9618(m, l3, ai, b+64, b+80, l2, u, bC+5263)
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
		bQ = Fn9652(m, f, g)
		a = m.M
		h = bQ
		goto y
	}
ad:
	bR = Fn9653(m, f, g)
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
	Fn9539(m, aC+5257, 296, aC+2456)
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
	Fn9539(m, a8+5257, a7, a8+2456)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[355])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[355])))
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
		cg = Fn9652(m, f, e)
		a = m.M
		i = cg
		goto G
	}
aC:
	ch = Fn9653(m, f, e)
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
	a0 = Fn9637(m, i, h)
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
	a4 = Fn9654(m, e, at)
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
func Fn9878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	cR = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[357])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 67544
	bZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aw = u + 7868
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
	ay = u + 29262
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, u+106450, b)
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
	Fn9839(m, aB+67527, 12, aB+3278)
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
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[359])))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+64))
	if aE == 0 {
		goto O
	}
	b6 = m.G1
	b7 = m.Env.Py_EnterRecursiveCall(m, b6+14230)
	a = m.M
	if b7 == 0 {
		goto P
	}
	d = 0
	e = h
	c = g
	f = P
a:
	Fn9827(m, e)
	a = m.M
	Fn9827(m, d)
	a = m.M
	bE = m.G1
	Fn9839(m, bE+67527, f, bE+3278)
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
	au = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[358])))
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
	bN = Fn9879(m, l3, l1+l2<<2, b+56, b+72, l2, I, bM+67544)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 67544
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 107070
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, A+106450, b+32)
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
	aw = u + 8549
	goto J
K:
	ax = 1
	goto L
M:
	ay = u + 107070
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
	m.Env.PyErr_SetString(m, cP, cN+53042)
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
	aM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[358])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[358])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[360])))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if a3 == 0 {
		goto ah
	}
	co = m.G1
	cp = m.Env.Py_EnterRecursiveCall(m, co+14230)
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
	aP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[361])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if aQ == 0 {
		goto aj
	}
	cf = m.G1
	cg = m.Env.Py_EnterRecursiveCall(m, cf+14230)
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
	be = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[358])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[358])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[362])))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	if bt == 0 {
		goto at
	}
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+14230)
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
	bg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[363])))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cA)+64))
	if bh == 0 {
		goto av
	}
	cB = m.G1
	cC = m.Env.Py_EnterRecursiveCall(m, cB+14230)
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
func Fn10687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	ck = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[365])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 68546
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 29262
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, z+106450, b+16)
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
	Fn10613(m, bi+68519, 220, bi+3015)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 68546
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 29262
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+106450, b+48)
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
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[366])))
	d = Fn10609(m, bz, p, p, p, p)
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
	bC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	j = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[369])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[370])))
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
	Fn10613(m, a6+68519, F, a6+3015)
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
	br = Fn10669(m, l3, ac, b+80, b+72, l2, y, bq+68546)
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
	bm = Fn10669(m, l3, ac, b+80, b+72, l2, y, bl+68546)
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
	Fn10613(m, a7+68519, aa, a7+3015)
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
	Fn10613(m, a4+68519, D, a4+3015)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[371])))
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
	Fn10680(m, bY)
	a = m.M
	aa = 227
	goto n
N:
	aF = m.G1
	Fn10613(m, aF+68519, 222, aF+3015)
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
	av = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[371])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[372])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[373])))
	V = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[374])))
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
	aE = Fn10630(m, V)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[371])))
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
	u = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[375])))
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
func Fn11547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11460(m, l0)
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
	Fn11554(m)
	a = m.M
	Fn11450(m, bU+50878, g, bU+1690)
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
	cN = Fn11474(m, bA, cM)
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
	bb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[376])))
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
	aV = Fn11472(m, z, aU, aT)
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
	m.Env.PyErr_SetString(m, b0, bY+38840)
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
	ap = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[377])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[378])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[379])))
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
	au = Fn11473(m, R)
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
	co = Fn11474(m, aI, cn)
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
	a5 = Fn11553(m, a2, a3)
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
	d = Fn11472(m, A, bh, bi)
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
func Fn12085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	cV = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[381])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 82089
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29262
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+106450, b)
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
	Fn11792(m, bV+81875, 576, bV+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 82089
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29262
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, Q+106450, b+32)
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
	ca = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[382])))
	aa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[383])))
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
	Fn11751(m, an)
	a = m.M
	Fn11751(m, am)
	a = m.M
	Fn11751(m, ao)
	a = m.M
	Fn11751(m, aq)
	a = m.M
	Fn11751(m, ap)
	a = m.M
	bL = m.G1
	Fn11792(m, bL+81875, ar, bL+1278)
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
	b4 = Fn11978(m, l3, au, b+80, b+64, l2, G, b3+82089)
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
	bZ = Fn11978(m, l3, au, b+80, b+64, l2, G, bY+82089)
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
	aH = Fn11799(m, aa)
	a = m.M
	if aH == 0 {
		goto q
	}
	p = aH
	goto n
U:
	aT = 0
	aU = Fn11999(m, h, q)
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
	I = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[384])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[385])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[385])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[386])))
	cq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cr = m.G33
	if cq == cr {
		e = K
		goto ad
	}
	a1 = Fn11979(m, K, cp)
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
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[386])))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cv = m.G33
	if cu == cv {
		i = L
		goto ae
	}
	a2 = Fn11979(m, L, ct)
	a = m.M
	if a2 == 0 {
		goto v
	}
	i = a2
ae:
	a3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[388])))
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
	y = Fn12022(m, b+80, 4, cy+cz+33, a5<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a5)>>(uint(a8)%32))&a9|(a4<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a4)>>(uint(a8)%32))&a9))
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
	z = Fn11785(m, cB, b+76, -2147483647)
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
	Fn11826(m, z, v, v, v)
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
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[389])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[389])))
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
	bp = Fn11999(m, j, r)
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
	bu = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[389])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[389])))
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
	O = Fn12086(m, k, s)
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
