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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 55464
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29040
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, x+106044, b)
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
	Fn277(m, bu+55451, 1093, bu+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 55464
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29040
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, F+106044, b+32)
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
	Fn277(m, ba+55451, p, ba+2009)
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
	bz = Fn411(m, l3, l1+l2<<2, b+80, P, b+64, l2, L, by+55464, P)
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
	Fn548(m, R+52942, d, R+3302)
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
	m.Env.PyErr_SetString(m, a9, a7+103809)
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
	Y = m.Env.PyImport_AddModuleRef(m, X+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10]))) = Y
	if Y == 0 {
		c = D
		d = 1
		goto a
	}
	Z = m.G1
	aa = m.Env.PyImport_AddModuleRef(m, Z+68205)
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
	bc = m.Env.PyObject_SetAttrString(m, ba, E+87812, bb)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G + 52947
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 57452
	ad = b + 48
	be = m.Env.PyOS_snprintf(m, ad, int32(200), G+78831, b+ac)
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
	aj = m.Env.PyBytes_FromStringAndSize(m, ai+106664, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13]))) = aj
	if aj == 0 {
		c = ah
		d = 1
		goto a
	}
	I = 0
	ak = m.G1
	al = m.Env.PyUnicode_FromStringAndSize(m, ak+106664, I)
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
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(am+122960+y))))
	an = bh & 31
	ao = 0
	z = m.Env.PyUnicode_DecodeUTF8(m, am+123152+K, an, ao)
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
	B = ar + 123152 + ap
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn+907060+N)))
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
	aA = Fn543(m, 0, az+709296, s)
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
	*(*int32)(unsafe.Add(a, uint32(bj+907060+y+100))) = A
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
	bC = m.Env.PyDict_GetItemString(m, P, bB+52947)
	a = m.M
	if bC != 0 {
		goto E
	}
	aE = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8])))
	bE = m.Env.PyDict_SetItemString(m, P, aE+52947, bD)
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
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = f + 907344
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = f + 907324
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = f + 907272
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
	j = Fn547(m, t+709232, bV, bW, bX, bY)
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
	k = Fn547(m, u+709248, b3, b4, b5, b6)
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
	l = Fn547(m, v+709264, cb, cc, cd, ce)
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
	n = Fn547(m, w+709280, cj, ck, cl, cm)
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
	m.Env.PyErr_SetString(m, cB, cz+52942)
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
func Fn1415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, bx, b, c, by, U, V, ad, bz, bA, k, G, bB, bC, bD, H int32
	var ae, l, af, ag, ah, bE, ai, aj, q, r, bF, W, ak, bG, d, X int32
	var al, bH, e, am, an, ao, ap, h, bI, aq, bJ, Y, bK, z, ar, as int32
	var bL, bM, bN, at, s, au, I, Z, bO, bP, bQ, av, aw, bR, bS, f int32
	var ax, ay, az, aA, bT, bU, J, aB, aa, aC, aD, aE, aF, aG, bV, aH int32
	var aI, bW, bX, bY, aJ, bZ, i, aK, b0, aL, b1, aM, b2, b3, g, aN int32
	var b4, aO, b5, aP, b6, b7, t, aQ, aR, b8, b9, j, aS, aT, aU, aV int32
	var aW, ab, aX, ca, cb, aY, cc, cd, ce, cf, ac, cg, ch, A, aZ, a0 int32
	var K, B, a1, a2, a3, a4, a5, a6, a7, a8, L, N, a9, ba, u, v int32
	var w, x, y, n, O, P, o, p, Q, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, C, D, R, bk, bl, bm, bn, S, bo, bp, bq, br, bs, bt int32
	var T, ci, cj, ck, bu, bv, bw, E int32
	var cl int64
	_, _, _ = bD, cf, ck
	F = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == F {
		E = F
		goto c
	}
	by = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	if l3 == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 106664
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+106044, b+16)
	a = m.M
a:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bw = m.G1
	Fn1332(m, bw+85478, 50, bw+2799)
	a = m.M
	E = F
c:
	m.G0 = b + 96
	return E
H:
	if k == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
e:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	ag = m.Env.PyDict_Size(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
I:
	bE = m.Env.PyDict_Size(m, c)
	a = m.M
	if ag != bE {
		aH = af
		aI = 0
		goto J
	}
	ai = b + 76
	aj = 0
	q = aj
	r = aj
K:
	bF = m.Env.PyDict_Next(m, c, b+88, b+72, b+92)
	a = m.M
	if bF == 0 {
		goto L
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		d = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = bG
M:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		e = X
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = bH
N:
	if r == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	if q == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	h = 0
	bI = m.Env.PyObject_HasAttrWithError(m, l, d)
	a = m.M
	switch bI + 1 {
	case 0:
		n = h
		O = e
		P = d
		o = h
		p = h
		Q = 57
		goto h
	case 1:
		goto O
	default:
	}
	aq = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[160])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[161])))
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Y, bK)
	a = m.M
	if z == 0 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		s = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	s = z
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	au = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[162])))
	Z = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[163])))
	if Z != bO {
		goto Q
	}
	av = 24
R:
	aw = *(*int32)(unsafe.Add(a, uint32(I+av)))
	if aw == 0 {
		goto t
	}
	bR = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, ai, -2147483646, 0)
	a = m.M
	f = bR
S:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	az = 58
	if f == 0 {
		L = h
		N = az
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	J = m.Env.PyObject_VectorcallMethod(m, bU, b+72, int32(-2147483645), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto i
	}
	aa = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		aD = aa
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC
U:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if J == 0 {
		L = h
		N = az
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	bV = m.Env.PyDict_Size(m, c)
	a = m.M
	if ag == bV {
		q = e
		r = d
		goto K
	}
	aH = e
	aI = d
J:
	bW = m.G1
	bX = m.G6
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+48936)
	a = m.M
	aJ = 0
	u = aJ
	v = aH
	w = aI
	x = aJ
	y = 56
b:
	n = u
	O = v
	P = w
	o = x
	p = 0
	Q = y
h:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if o == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bj = m.G1
	Fn1332(m, bj+85478, Q, bj+2799)
	a = m.M
	C = O
	D = P
	R = 0
V:
	if D == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if C == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		E = R
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		E = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = R
	goto c
p:
	if l2 != 1 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	l = H
	goto e
q:
	bz = m.G1
	bA = Fn1408(m, l3, l1+l2<<2, b+72, c, b+68, l2, U, bz+86521, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bA < 0 {
		goto H
	}
	if l2 != 0 {
		l = k
		goto e
	}
	if k != 0 {
		l = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 106664
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+106044, b+48)
	a = m.M
	goto a
F:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	goto q
x:
	u = 0
	v = e
	w = d
	x = h
	y = 58
	goto b
y:
	u = a9
	v = e
	w = d
	x = 0
	y = ba
	goto b
d:
	u = 0
	v = e
	w = d
	x = L
	y = N
	goto b
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		a8 = a5
		goto Y
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	a8 = a7
Y:
	C = q
	D = r
	R = a8
	goto V
O:
	bZ = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[165])))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
Z:
	b0 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[166])))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aM == 0 {
		goto aa
	}
	b2 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l, aL)
	a = m.M
	g = b2
ab:
	aN = 62
	if g != 0 {
		goto ac
	}
	n = 0
	O = e
	P = d
	o = h
	p = i
	Q = aN
	goto h
P:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ad
	}
	bL = m.G20
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, as, bM)
	a = m.M
	if bN == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	at = Fn1334(m, Y)
	a = m.M
	if at == 0 {
		goto x
	}
	s = at
	goto s
t:
	bS = m.Env.PyObject_VectorcallDict(m, I, ai, int32(-2147483646), int32(0))
	a = m.M
	f = bS
	goto S
Q:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if bP&8 == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	av = bQ
	goto R
aa:
	b3 = m.Env.PyObject_GetAttr(m, l, aL)
	a = m.M
	g = b3
	goto ab
ac:
	b4 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[167])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aP == 0 {
		goto ae
	}
	b6 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	t = b6
af:
	if t == 0 {
		n = g
		O = e
		P = d
		o = h
		p = i
		Q = aN
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	j = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483645), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aW = 61
	ab = 0
	if j == ab {
		a9 = ab
		ba = aW
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = m.G33
	if aX == ca {
		goto D
	}
	cb = m.G5
	if j == cb {
		goto D
	}
	aY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, aY+28805, b)
	a = m.M
	u = ab
	v = e
	w = d
	x = j
	y = aW
	goto b
ae:
	b7 = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	t = b7
	goto af
D:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	A = Fn1326(m, ch, b+76, -2147483647, ac)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	K = 60
	if A == 0 {
		a9 = ac
		ba = K
		goto y
	}
	B = 0
	Fn1364(m, A, B, B)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		L = B
		N = K
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		L = B
		N = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = 0
	v = e
	w = d
	x = B
	y = K
	goto b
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
	cs = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[169])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 79457
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 106664
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, D+106044, b)
	a = m.M
b:
	br = m.G1
	Fn2266(m, br+79289, 66, br+777)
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
	Fn2266(m, bm+79289, e, bm+777)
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
	ad = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[170])))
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
	bv = Fn2356(m, l3, l1+l2<<2, b+56, Q, b+52, l2, O, bu+79457, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 79457
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 106664
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+106044, b+32)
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
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[171])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[172])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[173])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[174])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[175])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[176])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[171])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[172])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[177])))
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
	W = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[178])))
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if bc <= 1073741823 {
		goto at
	}
	J = c
	K = W
	goto n
ad:
	cg = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[175])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[178])))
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
func Fn3035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bm, b, ac, y, ad, I, ae, J, af, K, ag, L, bn, bo, N int32
	var ah, O, ai, P, aj, z, bp, bq, br, Q, bs, bt, ak, al, R, S int32
	var bu, T, U, k, l, bv, bw, bx, by, am, c, an, bz, bA, bB, ao int32
	var bC, ap, bD, bE, d, n, bF, q, bG, bH, bI, V, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, aq, ar, g, as, at, bR, h, au, bS, bT, f, av int32
	var aw, ax, ay, az, aA, aB, bU, aC, bV, aD, bW, bX, e, bY, bZ, b0 int32
	var b1, aE, aF, r, s, W, aG, aH, t, i, A, j, aI, aJ, aK, aL int32
	var aM, X, aN, aO, aP, aQ, Y, aR, aS, Z, aT, aU, aV, aW, b2, u int32
	var aX, aY, b3, b4, aZ, a0, a1, a2, a3, a4, v, o, aa, a5, a6, a7 int32
	var a8, p, B, a9, ba, C, bb, bc, D, bd, be, w, E, b5, b6, b7 int32
	var F, bf, bg, G, bh, bi, H, bj, bk, bl, x int32
	var b8, b9 int64
	_, _ = br, b7
	ab = 0
	bm = m.G0
	b = bm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	if l3 == ab {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29040
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, z+106044, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bl = m.G1
	Fn2925(m, bl+462, 193, bl+873)
	a = m.M
	x = 0
d:
	m.G0 = b + 96
	return x
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29040
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, E+106044, b+32)
	a = m.M
	goto b
K:
	w = l + 2
	goto a
L:
	w = l + 3
	goto a
M:
	w = l2 + S
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
N:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[181])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ap == 0 {
		goto O
	}
	bD = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	d = bD
P:
	n = 0
	if d == n {
		r = n
		s = n
		goto k
	}
	bF = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[182])))
	bG = m.G5
	if q != bG {
		goto Q
	}
	bH = m.G5
	bI = m.G26
	if d != bH {
		goto f
	}
	g = bI
g:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bR = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[183])))
	if h == 0 {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
S:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[184])))
	f = m.Env.PyObject_VectorcallMethod(m, bT, b+80, int32(-2147483645), h)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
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
	if f != 0 {
		goto T
	}
	aB = m.G1
	Fn2925(m, aB+462, 207, aB+873)
	a = m.M
	p = 0
y:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		x = p
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		x = p
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		x = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = p
	goto d
z:
	ak = 3
	al = l2 & ak
	if al == ak {
		U = l2
		goto U
	}
	R = b + 64 + l2<<2
	S = 0
V:
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if bu == 0 {
		goto M
	}
	T = S + 1
	if al^T != 3 {
		R = R + 4
		S = T
		goto V
	}
	U = l2 + T
U:
	if uint32(l2) < 3 {
		goto e
	}
	k = b + 64 + U<<2
	l = U
W:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if bv == 0 {
		w = l
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bw != 0 {
		goto X
	}
	w = l + 1
	goto a
H:
	Q = 0
	bs = m.G1
	bt = Fn3010(m, l3, ad, b+80, Q, b+64, l2, y, bs+563, Q)
	a = m.M
	if bt < Q {
		goto b
	}
	goto z
r:
	if l2 != 3 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto e
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = 0
	bn = m.G1
	bo = Fn3010(m, l3, ad, b+80, L, b+64, l2, y, bn+563, L)
	a = m.M
	if bo < L {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto z
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	goto s
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto t
X:
	bx = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bx == 0 {
		goto K
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if by == 0 {
		goto L
	}
	am = l + 4
	if am != 3 {
		k = k + 16
		l = am
		goto W
	}
	goto e
O:
	bE = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	d = bE
	goto P
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if o == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	p = aa
	goto y
B:
	a4 = m.G1
	Fn2925(m, a4+462, a2, a4+873)
	a = m.M
	v = f
	o = a3
	aa = 0
	goto n
C:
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
	if aN == 0 {
		goto ae
	}
	aQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[185])))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aR {
		u = Y
		goto E
	}
	aU = aR
	aV = Y
	aW = aQ + 928876
af:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	u = b2
E:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aX + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	aY = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aZ = m.Env.PyObject_VectorcallMethod(m, b4, b+80, int32(-2147483645), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if aZ == 0 {
		goto ah
	}
	v = f
	o = u
	aa = aZ
	goto n
h:
	if i == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	aM = m.G1
	Fn2925(m, aM+462, A, aM+873)
	a = m.M
	X = 0
	if t != 0 {
		v = t
		o = X
		aa = X
		goto n
	}
	p = X
	goto y
k:
	W = 207
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		t = n
		i = r
		A = W
		j = s
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		t = n
		i = r
		A = W
		j = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = n
	i = r
	A = W
	j = s
	goto h
f:
	ar = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	if ar != 0 {
		g = ar
		goto g
	}
	r = d
	s = 0
	goto k
Q:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G25
	if V == bJ {
		goto f
	}
	bK = m.G27
	if V != bK {
		goto ai
	}
	bL = m.G26
	if d == q {
		g = bL
		goto g
	}
	goto f
ai:
	bM = m.G33
	if V != bM {
		goto f
	}
	bN = m.G26
	if d == q {
		g = bN
		goto g
	}
	bO = m.G14
	bP = m.G26
	bQ = m.Env.PyUnicode_Equal(m, d, q)
	a = m.M
	if bQ != 0 {
		goto aj
	}
	aq = bO
ak:
	g = aq
	goto g
aj:
	aq = bP
	goto ak
R:
	r = 0
	s = g
	goto k
T:
	bU = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[185])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aD == 0 {
		goto al
	}
	bW = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	e = bW
am:
	if e != 0 {
		goto an
	}
	a2 = 208
	a3 = 0
	goto B
al:
	bX = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	e = bX
	goto am
an:
	bY = m.G26
	if e == bY {
		goto G
	}
	bZ = m.G14
	if e == bZ {
		goto G
	}
	b0 = m.G5
	if e != b0 {
		goto ao
	}
G:
	b1 = m.G26
	aN = base.B2i32(e == b1)
	goto C
ao:
	aE = 0
	aF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aE <= aF {
		aN = aF
		goto C
	}
	t = f
	i = e
	A = 208
	j = aE
	goto h
ae:
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[188])))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		u = Z
		goto E
	}
	aU = aT
	aV = Z
	aW = aS + 928616
	goto af
ah:
	a2 = 209
	a3 = u
	goto B
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, br, b, bs, Q, R, X, bt, bu, l, H, bv, bw, bx, I, Y int32
	var i, by, Z, bz, aa, bA, J, bB, bC, bD, ab, ac, bE, g, ad, bF int32
	var ae, bG, af, bH, bI, c, S, ag, ah, ai, v, aj, bJ, bK, d, ak int32
	var al, am, an, ao, ap, w, aq, bL, bM, e, ar, as, at, au, av, aw int32
	var K, bN, bO, bP, bQ, ax, ay, az, aA, aB, aC, aD, aE, bR, T, bS int32
	var x, aF, aG, bT, bU, bV, aH, aI, aJ, n, aK, f, bW, aL, bX, aM int32
	var bY, bZ, h, b0, aN, b1, aO, b2, b3, j, aP, aQ, aR, aS, s, b4 int32
	var b5, U, V, aT, aU, aV, aW, aX, t, o, aY, b6, p, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, y, u, z, A, q, bc int32
	var bd, be, bf, B, C, D, bg, bh, E, F, L, N, bi, bj, O, bk int32
	var bl, r, bm, bn, k, P, bo, bp, bq, G int32
	var b7 int64
	_, _ = bx, bD
	W = 0
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bs = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == W {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 28137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 106664
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, J+106044, b)
	a = m.M
a:
	bq = m.G1
	Fn3552(m, bq+28118, 271, bq+3459)
	a = m.M
	G = 0
d:
	m.G0 = b + 80
	return G
o:
	if g != 0 {
		goto J
	}
	ad = m.G1
	Fn3552(m, ad+28118, 272, ad+3459)
	a = m.M
	k = 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		G = k
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bo {
		G = k
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bp
	if bp != 0 {
		G = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	G = k
	goto d
K:
	bE = m.Env.PyObject_GetAttr(m, i, Z)
	a = m.M
	g = bE
	goto o
L:
	if l == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
f:
	by = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[190])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aa == 0 {
		goto K
	}
	bA = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, i, Z)
	a = m.M
	g = bA
	goto o
m:
	if l2 != 1 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	i = I
	goto f
n:
	bt = m.G1
	bu = Fn3650(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bt+28137)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bu < 0 {
		goto L
	}
	if l2 != 0 {
		i = l
		goto f
	}
	if l != 0 {
		i = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 28137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 106664
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, H+106044, b+32)
	a = m.M
	goto a
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
J:
	bF = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[191])))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if af == 0 {
		goto O
	}
	bH = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	c = bH
P:
	if c != 0 {
		goto Q
	}
	S = 0
	y = 272
	u = g
	z = S
	A = S
	q = S
g:
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if q == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if A == 0 {
		E = y
		F = z
		goto i
	}
	B = y
	C = z
	D = A
q:
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		E = B
		F = C
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		E = B
		F = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = B
	F = C
i:
	if F == 0 {
		O = E
		goto j
	}
	L = E
	N = F
R:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		O = L
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		O = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = L
j:
	bk = m.G1
	Fn3552(m, bk+28118, O, bk+3459)
	a = m.M
	bl = 0
	if c != 0 {
		r = bl
		goto c
	}
	k = bl
	goto e
O:
	bI = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	c = bI
	goto P
c:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		k = r
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		k = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = r
	goto e
r:
	r = 0
	goto c
Q:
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
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
S:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		B = 274
		C = 0
		D = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	aj = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bK, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	n = 274
b:
	aK = m.G1
	Fn3552(m, aK+28118, n, aK+3459)
	a = m.M
	goto r
k:
	bW = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[197])))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aM == 0 {
		goto U
	}
	bY = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	h = bY
V:
	if h != 0 {
		goto W
	}
	L = 277
	N = f
	goto R
T:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
X:
	ap = 0
	w = m.Env.PyList_New(m, ap)
	a = m.M
	if w == 0 {
		y = 274
		u = d
		z = ap
		A = 0
		q = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aq = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bM, b+64, int32(-2147483645), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	K = 274
	if e == 0 {
		n = K
		goto b
	}
	bN = m.G26
	if e == bN {
		goto y
	}
	bO = m.G14
	if e == bO {
		goto y
	}
	bP = m.G5
	if e != bP {
		goto Y
	}
y:
	bQ = m.G26
	ay = base.B2i32(e == bQ)
Z:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if ay == 0 {
		goto aa
	}
	aB = m.G26
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		r = aB
		goto c
	}
	aD = m.G26
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	r = aD
	goto c
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		n = K
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		n = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = K
	goto b
Y:
	ax = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ax < 0 {
		goto ab
	}
	ay = ax
	goto Z
aa:
	aE = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[195])))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[196])))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bR, T, bS)
	a = m.M
	if x == 0 {
		goto ac
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		f = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	f = x
	goto k
ac:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto A
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aG, bU)
	a = m.M
	if bV != 0 {
		goto ad
	}
	n = 276
	goto b
A:
	aH = Fn3555(m, T)
	a = m.M
	if aH != 0 {
		f = aH
		goto k
	}
	n = 276
	goto b
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
U:
	bZ = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	h = bZ
	goto V
W:
	b0 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[198])))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aO == 0 {
		goto ae
	}
	b2 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, h, aN)
	a = m.M
	j = b2
af:
	if j != 0 {
		goto ag
	}
	aP = 0
	y = 277
	u = h
	z = f
	A = aP
	q = aP
	goto g
ae:
	b3 = m.Env.PyObject_GetAttr(m, h, aN)
	a = m.M
	j = b3
	goto af
ag:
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
	aS = 0
	s = m.Env.PySet_New(m, aS)
	a = m.M
	if s == 0 {
		B = 277
		C = f
		D = j
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G32
	if b4 == b5 {
		goto ah
	}
	aX = b + 68
	t = f
	o = aS
	aY = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	b6 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[199])))
	if p == 0 {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ + 1
ak:
	a0 = m.Env.PyObject_Vectorcall(m, t, aX, aY, p)
	a = m.M
	if o == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	if a0 != 0 {
		r = a0
		goto c
	}
	bb = m.G1
	Fn3552(m, bb+28118, 276, bb+3459)
	a = m.M
	goto r
ah:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
al:
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aU + 1
am:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	aX = b + 64
	t = U
	o = V
	aY = 2
	goto ai
aj:
	y = 276
	u = s
	z = t
	A = j
	q = o
	goto g
}
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bE, b, bF, Q, R, ae, bG, bH, s, G, bI, bJ, bK, H, af int32
	var t, c, ag, I, bL, bM, bN, ah, ai, aj, bO, bP, ak, al, J, am int32
	var bQ, an, K, e, S, ao, f, d, bR, bS, ap, v, bT, T, aq, U int32
	var ar, as, V, bU, W, X, at, au, bV, bW, bX, av, aw, ax, u, ay int32
	var bY, az, g, h, bZ, b0, Y, aA, b1, L, Z, aB, b2, N, aC, aD int32
	var aE, aF, b3, aG, aH, aI, aJ, aK, aL, b4, b5, b6, B, C, aM, aN int32
	var aO, aP, aQ, j, aR, aS, aT, b7, aa, b8, D, aU, aV, b9, ca, cb int32
	var aW, i, cc, aX, cd, aY, ce, cf, w, aZ, cg, ch, ab, ac, a0, a1 int32
	var a2, a3, E, a4, x, a5, a6, O, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, ci, bg, bh, k, l, n, y, z, A, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, o, p, q, bv, bw, bx, by, bz, bA int32
	var r, P, bB, bC, bD, F int32
	var cj int64
	_, _ = bK, bN
	ad = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bF = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	if l3 == ad {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 46356
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 106664
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+106044, b)
	a = m.M
a:
	bD = m.G1
	Fn3552(m, bD+46337, 492, bD+3459)
	a = m.M
	F = 0
d:
	m.G0 = b + 80
	return F
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		F = r
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		F = r
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		F = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = r
	goto d
J:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = m.G11
	if aj == bO {
		goto K
	}
	bP = m.G13
	if aj != bP {
		goto L
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
M:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	e = t
	S = al
N:
	ao = 0
	f = ao
	d = ao
O:
	if S != 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bR != bS {
		goto Q
	}
	if ap <= v {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bT+v<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if aq < 1073741824 {
		as = aq
		V = T
		goto u
	}
	W = v
	X = T
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W + 1
	j = X
R:
	if f == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	aT = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[195])))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[201])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b7, aa, b8)
	a = m.M
	if D == 0 {
		goto S
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		i = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
	i = D
w:
	cc = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[202])))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aY == 0 {
		goto T
	}
	ce = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, j, aX)
	a = m.M
	w = ce
U:
	aZ = 495
	if w != 0 {
		goto V
	}
	k = 0
	l = i
	n = e
	y = j
	z = d
	A = aZ
c:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if k == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	bo = m.G1
	Fn3552(m, bo+46337, A, bo+3459)
	a = m.M
	bt = y
	bu = z
W:
	o = 0
	p = bt
	q = bu
f:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if p == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		r = o
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		r = o
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		r = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = o
	goto b
X:
	if s == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
k:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto J
	}
	ag = m.G1
	Fn3552(m, ag+46337, 493, ag+3459)
	a = m.M
	r = 0
	goto b
s:
	if l2 != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	t = H
	goto k
t:
	bG = m.G1
	bH = Fn3650(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bG+46356)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < 0 {
		goto X
	}
	if l2 != 0 {
		t = s
		goto k
	}
	if s != 0 {
		t = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 46356
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 106664
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, G+106044, b+32)
	a = m.M
	goto a
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto t
z:
	bs = m.G1
	Fn3552(m, bs+46337, bp, bs+3459)
	a = m.M
	bt = bq
	bu = br
	goto W
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	J = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if J == 0 {
		am = 0
		bp = 494
		bq = am
		br = am
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	if an != 0 {
		e = J
		S = an
		goto N
	}
	K = 0
	k = K
	l = K
	n = J
	y = K
	z = K
	A = 494
	goto c
A:
	bh = 0
	k = bh
	l = bh
	n = e
	y = j
	z = d
	A = bg
	goto c
B:
	bg = 495
	goto A
aa:
	k = 0
	l = bf
	n = e
	y = j
	z = O
	A = 496
	goto c
e:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto C
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto ab
	}
	bp = 497
	bq = f
	br = d
	goto z
P:
	at = m.T0[S].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if at != 0 {
		j = at
		goto R
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto e
	}
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = Fn3576(m, au, bW)
	a = m.M
	if bX != 0 {
		goto ac
	}
	av = 0
	k = av
	l = av
	n = e
	y = f
	z = d
	A = 494
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = bU
	X = V
	goto v
Q:
	if ap <= v {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+16+v<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		W = v
		X = U
		goto v
	}
	as = ar
	V = U
	goto u
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ab:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	bY = m.Env.PyDict_Size(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ad:
	g = 0
	h = ay
ae:
	bZ = m.Env.PyDict_Size(m, c)
	a = m.M
	if bY != bZ {
		goto af
	}
	b0 = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if b0 == 0 {
		goto ag
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		L = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = b1
ah:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		N = Z
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = b2
ai:
	if g == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	b3 = m.Env.PyDict_SetItem(m, u, N, L)
	a = m.M
	if b3 == 0 {
		g = L
		h = N
		goto ae
	}
	B = L
	C = N
aj:
	if B == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	aO = 0
	if C == aO {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	k = c
	l = aO
	n = u
	y = f
	z = d
	A = 497
	goto c
af:
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+48936)
	a = m.M
	B = g
	C = h
	goto aj
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if g == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if h == 0 {
		o = u
		p = f
		q = d
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		o = u
		p = f
		q = d
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		o = u
		p = f
		q = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = u
	p = f
	q = d
	goto f
S:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ak
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aV, ca)
	a = m.M
	if cb == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aW = Fn3555(m, aa)
	a = m.M
	if aW == 0 {
		goto B
	}
	i = aW
	goto w
T:
	cf = m.Env.PyObject_GetAttr(m, j, aX)
	a = m.M
	w = cf
	goto U
V:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = m.G32
	if cg == ch {
		goto al
	}
	E = i
	a4 = -2147483647
	x = 0
	a5 = b + 68
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	a6 = 0
	O = Fn3548(m, E, a5, a4, a6)
	a = m.M
	if x == a6 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if O == 0 {
		bg = aZ
		goto A
	}
	if d == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bf = 0
	ci = m.Env.PyDict_SetItem(m, c, O, j)
	a = m.M
	if bf <= ci {
		f = j
		d = O
		goto O
	}
	goto aa
al:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0 + 1
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
ao:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	E = ab
	a4 = 2
	x = ac
	a5 = b + 64
	goto am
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
	Fn5172(m, bg+42529, j, bg+1420)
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
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[206])))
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
	m.Env.PyErr_SetString(m, bn, bl+67737)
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
	bo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[203])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[204])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[203])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[205])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[207])))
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
	p = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[208])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[209])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[206])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[210])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[210])))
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
	b5 = m.Env.PyErr_Format(m, b4, b2+49350, b+16)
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
	cb = m.Env.PyErr_Format(m, ca, b8+106393, b)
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[206])))
	if J != ce {
		d = f
		goto k
	}
ag:
	cf = m.G1
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetString(m, ch, cf+67864)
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
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bn, b, bo, L, N, aa, O, bp, bq, o, D, br, bs, bt, E int32
	var ab, l, ac, F, ad, bu, ae, af, t, bv, G, bw, bx, by, ag, ah int32
	var bz, ai, aj, ak, al, am, an, c, ao, bA, P, bB, u, ap, aq, bC int32
	var bD, bE, ar, k, bF, bG, Q, R, as, at, au, av, v, aw, q, ax int32
	var ay, g, az, aA, aB, aC, H, bH, bI, bJ, bK, aD, aE, aF, aG, aH int32
	var aI, bL, S, bM, w, aJ, aK, bN, bO, bP, aL, aM, aN, i, bQ, aO int32
	var bR, aP, bS, bT, h, I, aQ, aR, bU, T, bV, x, aS, aT, bW, bX int32
	var bY, aU, r, bZ, b0, U, V, aV, aW, aX, aY, y, s, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, W, a9, X, ba, bb, Y, J, f, bc int32
	var b1, b2, b3, bd, b4, b5, b6, be, b7, b8, b9, bf, ca, cb, cc, z int32
	var cd, ce, cf, cg, j, A, B, bg, bh, d, e, bi, n, p, bj, bk int32
	var K, bl, bm, C int32
	var ch int64
	_, _, _ = bt, bv, by
	Z = 0
	bn = m.G0
	b = bn - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bo = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == Z {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 64867
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 106664
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, G+106044, b)
	a = m.M
b:
	an = m.G1
	Fn6255(m, an+64851, 161, an+2714)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		C = n
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		C = n
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		C = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = n
	goto e
a:
	bi = m.G1
	Fn6255(m, bi+64851, e, bi+2714)
	a = m.M
	n = 0
	p = d
	goto c
n:
	ao = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[214])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[215])))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bA, P, bB)
	a = m.M
	if u == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		k = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
	k = u
o:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bG = m.G32
	if bF == bG {
		goto G
	}
	v = k
	aw = b + 68
	q = 0
	ax = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ay = 0
	g = Fn6235(m, v, aw, ax, ay)
	a = m.M
	if q == ay {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	H = 170
	if g == 0 {
		d = c
		e = H
		goto a
	}
	bH = m.G26
	if g == bH {
		goto q
	}
	bI = m.G14
	if g == bI {
		goto q
	}
	bJ = m.G5
	if g != bJ {
		goto I
	}
q:
	bK = m.G26
	aE = base.B2i32(g == bK)
J:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if aE == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		Y = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
	Y = l
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	J = 174
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		d = c
		e = J
		goto a
	}
	bc = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[218])))
	b2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[219])))
	b3 = m.Env.PyDict_SetItem(m, f, b1, b2)
	a = m.M
	if b3 < 0 {
		goto d
	}
	bd = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[220])))
	b5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[221])))
	b6 = m.Env.PyDict_SetItem(m, f, b4, b5)
	a = m.M
	if b6 < 0 {
		goto d
	}
	be = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[222])))
	b8 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[223])))
	b9 = m.Env.PyDict_SetItem(m, f, b7, b8)
	a = m.M
	if b9 < 0 {
		goto d
	}
	bf = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[224])))
	cb = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[225])))
	cc = m.Env.PyDict_SetItem(m, f, ca, cb)
	a = m.M
	if cc < 0 {
		goto d
	}
	z = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[226])))
	ce = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[227])))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[214])))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
	j = Fn6233(m, z+815160, 8, cd, c, ce, cf, cg)
	a = m.M
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = f
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	if A == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= B {
		n = j
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
	if B == 1073741823 {
		n = j
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		n = j
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = j
	p = c
	goto c
t:
	bz = *(*int32)(unsafe.Add(a, uint32(F)+152))
	ai = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if ai != 0 {
		c = ai
		goto n
	}
	aj = 161
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		d = ak
		e = aj
		goto a
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	d = am
	e = aj
	goto a
L:
	if o == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	ac = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[212])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[213])))
	if ad < 1 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bu != 12 {
		goto t
	}
	ae = m.G1
	af = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[213]))) = af
	t = *(*int32)(unsafe.Add(a, uint32(ae+957284+af<<2)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	bv = m.Env.PyObject_Init(m, t, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	c = t
	goto n
k:
	if l2 != 1 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	l = E
	goto h
l:
	O = 0
	bp = m.G1
	bq = Fn6687(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bp+64867, O)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bq < O {
		goto L
	}
	if l2 != 0 {
		l = o
		goto h
	}
	if o != 0 {
		l = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 64867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 106664
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+106044, b+32)
	a = m.M
	goto b
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto l
F:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto u
	}
	bC = m.G20
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aq, bD)
	a = m.M
	if bE != 0 {
		goto O
	}
	d = c
	e = 170
	goto a
u:
	ar = Fn6258(m, P)
	a = m.M
	if ar != 0 {
		k = ar
		goto o
	}
	d = c
	e = 170
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
Q:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	v = Q
	aw = b + 64
	q = R
	ax = 2
	goto H
i:
	bQ = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[217])))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aP == 0 {
		goto R
	}
	bS = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, i, aO)
	a = m.M
	h = bS
S:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == 0 {
		goto T
	}
	if 1073741823 < I {
		goto w
	}
	aQ = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aR = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[214])))
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[230])))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bU, T, bV)
	a = m.M
	if x == 0 {
		goto U
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		r = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	r = x
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b0 = m.G32
	if bZ == b0 {
		goto V
	}
	y = h
	s = 0
	aZ = b + 68
	a0 = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	a1 = 0
	a2 = Fn6235(m, y, aZ, a0, a1)
	a = m.M
	if s == a1 {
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
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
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
	if a2 != 0 {
		Y = a2
		goto s
	}
	d = c
	e = 171
	goto a
X:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		d = c
		e = H
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		d = c
		e = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = H
	goto a
I:
	aD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aD < 0 {
		goto X
	}
	aE = aD
	goto J
K:
	aI = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[214])))
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[216])))
	bM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bL, S, bM)
	a = m.M
	if w == 0 {
		goto Y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		i = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ + 1
	i = w
	goto i
Y:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto A
	}
	bN = m.G20
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aK, bO)
	a = m.M
	if bP != 0 {
		goto Z
	}
	d = c
	e = 171
	goto a
A:
	aL = Fn6258(m, S)
	a = m.M
	if aL != 0 {
		i = aL
		goto i
	}
	d = c
	e = 171
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
R:
	bT = m.Env.PyObject_GetAttr(m, i, aO)
	a = m.M
	h = bT
	goto S
B:
	X = 171
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		d = c
		e = X
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		d = c
		e = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = c
	e = X
	goto a
T:
	W = 171
	if 1073741823 < I {
		d = c
		e = W
		goto a
	}
	a9 = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		d = c
		e = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = c
	e = W
	goto a
U:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto aa
	}
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aT, bX)
	a = m.M
	if bY == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aU = Fn6258(m, T)
	a = m.M
	if aU == 0 {
		goto B
	}
	r = aU
	goto x
V:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aV {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aV + 1
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aW {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aW + 1
ac:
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
	y = U
	s = V
	aZ = b + 64
	a0 = 3
	goto W
d:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		d = c
		e = J
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		d = c
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = J
	goto a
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
	ce = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[231])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 106664
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, I+106044, b)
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
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[214])))
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[234])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[235])))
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
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[232])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[233])))
	if af < 1 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bz != 12 {
		goto s
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[233]))) = ah
	v = *(*int32)(unsafe.Add(a, uint32(ag+957284+ah<<2)+uint32(_consts[237])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 106664
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+106044, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[236])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[238])))
	b3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[239])))
	b4 = m.Env.PyDict_SetItem(m, f, b2, b3)
	a = m.M
	if b4 < 0 {
		goto e
	}
	a3 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[224])))
	b6 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[240])))
	b7 = m.Env.PyDict_SetItem(m, f, b5, b6)
	a = m.M
	if b7 < 0 {
		goto e
	}
	A = m.G1
	a4 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241])))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[227])))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242])))
	t = Fn6233(m, A+815296, a4, b8, c, b9, ca, cb)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[214])))
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[216])))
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
	bL = 29040
W:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bK + bL
	c1 = m.G34
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, bK+55209, d+32)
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
	bs = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[244])))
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
	m.Env.PyErr_SetString(m, cg, ce+38697)
	a = m.M
	p = ar
	goto a
am:
	as = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[214])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[243])))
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
	cH = m.Env.PyErr_Format(m, cG, cE+106128, d)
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
	ba = 29040
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a9 + ba
	cI = m.G34
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, a9+55209, d+16)
	a = m.M
	goto k
az:
	ba = 106664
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
	bx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[244])))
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
	bL = 106664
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
	Fn6255(m, ca+24827, p, ca+2714)
	a = m.M
	W = b9
	goto c
}
func Fn6885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, N, b, O, l, n, t, o, P, Q, d, i, R, S, T, j int32
	var u, c, U, v, V, k, W, X, Y, w, x, Z, aa, ab, f, p int32
	var y, z, ac, A, ad, ae, af, ag, ah, B, ai, C, aj, g, ak, D int32
	var al, q, E, am, an, F, G, H, I, r, J, e, K, L, h int32
	var ao int64
	_, _ = T, Y
	s = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	O = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == s {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 106664
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, k+106044, b)
	a = m.M
a:
	F = m.G1
	Fn6255(m, F+189, 2244, F+2714)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
c:
	if c == 0 {
		h = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		h = e
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		h = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
	goto b
g:
	J = m.G1
	Fn6255(m, J+189, r, J+2714)
	a = m.M
	e = 0
	goto c
d:
	G = 2247
	H = m.Env.PyObject_Size(m, c)
	a = m.M
	if H == -1 {
		r = G
		goto g
	}
	I = m.Env.PyLong_FromSsize_t(m, H)
	a = m.M
	if I != 0 {
		e = I
		goto c
	}
	r = G
	goto g
h:
	al = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[247])))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		e = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[247])))
	e = an
	goto c
m:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G33
	if Z != aa {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = f & 32
	y = int32(uint32(f)>>2) & 7
	if y == 1 {
		goto o
	}
	if y != 2 {
		goto p
	}
	if p == 0 {
		goto q
	}
	if f&64 != 0 {
		goto r
	}
	z = 28
s:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+z))))
	g = ac
e:
	if g != 47 {
		goto d
	}
	goto h
t:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	U = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[246])))
	if c == v {
		goto h
	}
	V = m.G5
	if c != V {
		goto m
	}
	goto d
i:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto f
j:
	o = 0
	P = m.G1
	Q = Fn6687(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, P+205, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < o {
		goto t
	}
	if l2 != 0 {
		c = d
		goto f
	}
	if d != 0 {
		c = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106664
	R = m.G16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+106044, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto j
n:
	ak = m.Env.PyObject_RichCompare(m, c, v, int32(2))
	a = m.M
	D = Fn6765(m, ak)
	a = m.M
	if D < 0 {
		r = 2245
		goto g
	}
	if D == 0 {
		goto d
	}
	goto h
p:
	if p == 0 {
		goto v
	}
	if f&64 != 0 {
		goto w
	}
	B = 28
x:
	C = c + B
y:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	g = aj
	goto e
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	g = ah
	goto e
o:
	if p == 0 {
		goto z
	}
	if f&64 != 0 {
		goto A
	}
	A = 28
B:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	g = ad
	goto e
r:
	z = 20
	goto s
z:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	g = af
	goto e
A:
	A = 20
	goto B
v:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = ai
	goto y
w:
	B = 20
	goto x
}
func Fn6922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, b, ah, bB, B, ai, S, aj, T, ak, U, bC, bD, V, al, W int32
	var am, C, bE, bF, bG, X, bH, bI, an, Y, Z, ao, bJ, ap, aq, aa int32
	var l, n, bK, bL, bM, bN, ar, bO, h, as, at, bP, i, au, bQ, bR int32
	var c, av, aw, ax, ay, az, aA, bS, bT, aB, aC, D, aD, bU, ab, E int32
	var aE, bV, aF, ac, aG, aH, q, bW, bX, bY, bZ, aI, aJ, b0, b1, b2 int32
	var F, aK, G, aL, ad, aM, ae, aN, aO, aP, r, s, t, aQ, aR, d int32
	var aS, aT, b3, b4, H, j, aU, b5, o, b6, u, b7, b8, aV, aW, aX int32
	var aY, aZ, a0, k, e, f, p, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var af, I, ag, ba, bb, b9, ca, cb, cc, cd, J, K, v, bc, L, bd int32
	var be, bf, bg, w, x, y, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var g, N, br, bs, O, bt, bu, z, P, ce, cf, cg, Q, bv, bw, R int32
	var bx, by, bz, A int32
	var ch int64
	_, _, _, _, _ = bG, bZ, b2, cd, cg
	bA = m.G0
	b = bA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	ah = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bB
	ch = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	if l3 == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto o
	}
	ai = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 27278
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 29040
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, C+106044, b+48)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	bz = m.G1
	Fn6255(m, bz+27128, 2516, bz+2714)
	a = m.M
	A = 0
d:
	m.G0 = b + 128
	return A
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 27278
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 29040
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, P+106044, b+80)
	a = m.M
	goto b
H:
	z = l + 2
	goto a
I:
	z = l + 3
	goto a
e:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	at = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	i = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[251])))
	if i == 0 {
		az = h
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
L:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[252])))
	c = m.Env.PyObject_VectorcallMethod(m, bR, b+112, int32(-2147483646), i)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto M
	}
	az = 0
K:
	J = az
	K = 0
s:
	v = 0
	if J == v {
		w = v
		x = v
		y = K
		goto N
	}
	bc = v
	L = J
	bd = K
	be = v
O:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	w = be
	x = bc
	y = bd
N:
	if y == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bn = m.G1
	Fn6255(m, bn+27128, 2517, bn+2714)
	a = m.M
	g = 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		A = g
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		A = g
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		A = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = g
	goto d
u:
	an = (2 - l2) & 3
	if an == 0 {
		aa = l2
		goto P
	}
	Y = l2
	Z = b + 104 + l2<<2
	ao = an
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bJ == 0 {
		z = Y
		goto a
	}
	ap = Y + 1
	aq = ao + -1
	if aq != 0 {
		Y = ap
		Z = Z + 4
		ao = aq
		goto Q
	}
	aa = ap
P:
	if uint32(l2+1) < 3 {
		goto e
	}
	l = aa
	n = b + 104 + aa<<2
R:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if bK == 0 {
		z = l
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bL != 0 {
		goto S
	}
	z = l + 1
	goto a
E:
	X = 0
	bH = m.G1
	bI = Fn6687(m, l3, ai, b+112, X, b+104, l2, B, bH+27278, X)
	a = m.M
	if bI < X {
		goto b
	}
	goto u
o:
	if l2 != 2 {
		goto G
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	goto e
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = 0
	bC = m.G1
	bD = Fn6687(m, l3, ai, b+112, U, b+104, l2, B, bC+27278, U)
	a = m.M
	if bD < U {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto p
S:
	bM = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bM == 0 {
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bN == 0 {
		goto I
	}
	ar = l + 4
	if ar != 2 {
		l = ar
		n = n + 16
		goto R
	}
	goto e
g:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto v
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bq = m.G1
	Fn6255(m, bq+27128, 2517, bq+2714)
	a = m.M
	g = 0
	goto f
M:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G13
	if aA == bS {
		goto X
	}
	bT = m.G11
	if aA != bT {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB != 3 {
		q = aB
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		ab = aC
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = bU
Z:
	E = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		aF = ab
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = bV
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aG <= 1073741823 {
		ae = ac
		aN = E
		aO = D
		aP = aG
		goto x
	}
	r = ac
	s = E
	t = D
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		k = r
		e = s
		f = t
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR == 0 {
		aX = c
		aY = r
		aZ = s
		a0 = t
		goto z
	}
	k = r
	e = s
	f = t
h:
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		goto ab
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a1 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		g = p
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		g = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = p
	goto f
n:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	b9 = Fn6738(m)
	a = m.M
	if b9 != 0 {
		J = I
		K = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ca = m.G1
	cb = m.G34
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, ca+55209, b+32)
	a = m.M
	J = I
	K = j
	goto s
z:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	k = aY
	e = aZ
	f = a0
	goto h
Y:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	j = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if j != 0 {
		goto af
	}
	aU = 0
	af = b3 + 29040
	I = aU
	ag = aU
	goto n
x:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP + 1
	r = ae
	s = aN
	t = aO
	goto y
ag:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aK + 1
ah:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
ai:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aM {
		r = ad
		s = G
		t = F
		goto y
	}
	ae = ad
	aN = G
	aO = F
	aP = aM
	goto x
w:
	if q < 4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	bW = m.G1
	bX = m.G34
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, bW+106128, b)
	a = m.M
	goto g
X:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH == 3 {
		goto ag
	}
	q = aH
	goto w
aj:
	if q < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aI = m.G1
	if q == 1 {
		goto ak
	}
	aJ = 29040
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b0 = m.G34
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aI+55209, b+16)
	a = m.M
	goto g
ak:
	aJ = 106664
	goto al
af:
	b5 = m.G1
	o = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if o == 0 {
		af = b5 + 106664
		I = 0
		ag = 1
		goto n
	}
	b6 = m.G1
	u = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if u == 0 {
		af = b6 + 29040
		I = o
		ag = 2
		goto n
	}
	b7 = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b8 = Fn6741(m, b7, 3)
	a = m.M
	if b8 < 0 {
		bc = u
		L = o
		bd = j
		be = d
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		k = u
		e = o
		f = j
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		k = u
		e = o
		f = j
		goto h
	}
	aX = d
	aY = u
	aZ = o
	a0 = j
	goto z
ab:
	a3 = m.G1
	Fn6255(m, a3+27128, 2518, a3+2714)
	a = m.M
	goto ae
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
	bs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	ck = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[255])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106664
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, w+106044, b)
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
	Fn7155(m, at+82651, 361, at+2472)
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
	Fn7155(m, bh+82651, f, bh+2472)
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
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	k = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[259])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[256])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[257])))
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
	bu = Fn7261(m, l3, l1+l2<<2, b+64, b+96, l2, J, bt+86521)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 106664
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, s+106044, b+32)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[263])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[260])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[261])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[262])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[264])))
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
	m.Env.PyErr_SetString(m, bH, bF+67737)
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
	Fn7312(m, bA+94152, c, bA+3488)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[265])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[267])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[268])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[269])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[270])))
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
	bq = 29040
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + bq
	cD = m.G34
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bp+55209, b+32)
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
	b2 = m.Env.PyErr_Format(m, b1, bZ+106128, b)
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
	aJ = 29040
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b3 = m.G34
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aI+55209, b+16)
	a = m.M
	n = d
	o = aH
	goto b
ag:
	aJ = 106664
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[271])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[272])))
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
	B = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[273])))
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
	bq = 106664
	goto ab
}
func Fn9847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	cR = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[275])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 67245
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
	ay = u + 29040
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, u+106044, b)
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
	Fn9808(m, aB+67228, 12, aB+3278)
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
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[277])))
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
	Fn9796(m, e)
	a = m.M
	Fn9796(m, d)
	a = m.M
	bE = m.G1
	Fn9808(m, bE+67228, f, bE+3278)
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
	au = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[276])))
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
	bN = Fn9848(m, l3, l1+l2<<2, b+56, b+72, l2, I, bM+67245)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 67245
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 106664
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, A+106044, b+32)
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
	ay = u + 106664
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
	m.Env.PyErr_SetString(m, cP, cN+52899)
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
	aM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[276])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[276])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[278])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[279])))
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
	be = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[276])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[276])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[280])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[281])))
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
func Fn10104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, bQ, b, bR, aa, ab, aw, ac, bS, bT, q, H, bU, bV, bW, I int32
	var ax, f, J, ay, bX, bY, az, e, aA, aB, K, bZ, b0, b1, aC, aD int32
	var aE, b2, b3, aF, aG, L, aH, b4, ad, N, aI, b5, aJ, ae, aK, aL int32
	var v, b6, b7, b8, b9, af, aM, aN, aO, ca, cb, cc, O, aP, P, aQ int32
	var ag, aR, aS, aT, ah, aU, w, x, y, aV, aW, h, aX, aY, cd, ce int32
	var Q, p, aZ, cf, r, cg, z, ch, ci, a0, a1, a2, a3, a4, a5, d int32
	var c, g, a6, a7, cj, ck, cl, cm, a8, a9, cn, co, ba, bb, cp, cq int32
	var n, bc, bd, ai, cr, cs, ct, cu, be, bf, bg, bh, A, cv, cw, bi int32
	var bj, bk, bl, cx, cy, R, bm, bn, o, bo, S, aj, ak, bp, bq, cz int32
	var cA, cB, cC, cD, B, br, bs, bt, bu, bv, C, D, E, bw, bx, by int32
	var bz, bA, al, bB, bC, bD, T, am, an, ao, ap, U, V, W, X, Y int32
	var bE, bF, aq, ar, as, at, au, i, j, k, l, bG, s, t, F, u int32
	var bH, bI, bJ, bK, bL, bM, Z, bN, bO, bP, G int32
	var cE int64
	_, _, _, _, _ = bW, b1, b9, cc, cD
	av = 0
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	bR = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cE
	if l3 == av {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 73900
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 106664
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, K+106044, b+48)
	a = m.M
b:
	bP = m.G1
	Fn9992(m, bP+73888, 187, bP+1036)
	a = m.M
	G = 0
c:
	m.G0 = b + 112
	return G
e:
	if s == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if u == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		G = t
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		G = t
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		G = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = t
	goto c
a:
	bG = m.G1
	Fn9992(m, bG+73888, l, bG+1036)
	a = m.M
	s = i
	t = 0
	F = j
	u = k
	goto e
h:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	i = aq
	j = as
	k = at
	l = au
	goto a
s:
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		i = U
		j = W
		k = X
		l = Y
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		i = U
		j = W
		k = X
		l = Y
		goto a
	}
	aq = U
	ar = V
	as = W
	at = X
	au = Y
	goto h
i:
	U = ao
	V = e
	W = f
	X = 0
	Y = ap
	goto s
j:
	i = am
	j = f
	k = 0
	l = an
	goto a
N:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G13
	if aE == b2 {
		goto O
	}
	b3 = m.G11
	if aE != b3 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != 3 {
		v = aF
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aH {
		ad = aG
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aH + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = b4
Q:
	N = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		aJ = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aI + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = b5
R:
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aK <= 1073741823 {
		aS = N
		aT = L
		ah = ae
		aU = aK
		goto u
	}
	w = N
	x = L
	y = ae
v:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		d = w
		c = x
		g = y
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW == 0 {
		a2 = w
		a3 = e
		a4 = x
		a5 = y
		goto w
	}
	d = w
	c = x
	g = y
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cj = m.G26
	if d == cj {
		goto y
	}
	ck = m.G14
	if d == ck {
		goto y
	}
	cl = m.G5
	if d != cl {
		goto S
	}
y:
	cm = m.G26
	a9 = base.B2i32(d == cm)
T:
	if a9 != 0 {
		goto U
	}
	o = c
k:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if bo <= 1073741823 {
		goto V
	}
	s = d
	t = o
	F = o
	u = g
	goto e
W:
	if q == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
l:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	if J == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 2
z:
	ay = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	az = 0
	e = m.Env.PyObject_VectorcallMethod(m, bY, b+104, int32(-2147483646), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if e != 0 {
		goto N
	}
	am = az
	an = 189
	goto j
p:
	if l2 != 1 {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	f = I
	goto l
q:
	ac = 0
	bS = m.G1
	bT = Fn10093(m, l3, l1+l2<<2, b+104, ac, b+100, l2, aa, bS+73900, ac)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bT < ac {
		goto W
	}
	if l2 != 0 {
		f = q
		goto l
	}
	if q != 0 {
		f = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 73900
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 106664
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, H+106044, b+80)
	a = m.M
	goto b
L:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto q
B:
	if C == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if E == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	bA = 189
	al = 0
	if D == al {
		am = al
		an = bA
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		am = al
		an = bA
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	bD = 189
	T = 0
	if bC != 0 {
		i = T
		j = f
		k = T
		l = bD
		goto a
	}
	aq = T
	ar = D
	as = f
	at = T
	au = bD
	goto h
C:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	C = br
	D = bt
	E = bs
	goto B
o:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cz = Fn9996(m)
	a = m.M
	if cz != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	cA = m.G1
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+55209, b+32)
	a = m.M
Z:
	B = 0
	if p == B {
		C = S
		D = B
		E = B
		goto B
	}
	br = S
	bs = B
	bt = B
	goto C
w:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	d = a2
	c = a4
	g = a5
	goto d
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ce)+112))
	p = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if p != 0 {
		goto ab
	}
	aZ = 0
	S = aZ
	aj = cd + 29040
	ak = aZ
	goto o
G:
	ao = 0
	ap = 189
	goto i
P:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aa
	}
	goto G
u:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
	w = aS
	x = aT
	y = ah
	goto v
ac:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aP + 1
ad:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ + 1
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= aR {
		w = P
		x = O
		y = ag
		goto v
	}
	aS = P
	aT = O
	ah = ag
	aU = aR
	goto u
t:
	if v < 4 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	b6 = m.G1
	b7 = m.G34
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, b6+106128, b)
	a = m.M
	goto G
O:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 3 {
		goto ac
	}
	v = aL
	goto t
af:
	af = 0
	aM = 189
	if v < af {
		ao = af
		ap = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aN = m.G1
	if v == 1 {
		goto ag
	}
	aO = 29040
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN + aO
	ca = m.G34
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aN+55209, b+16)
	a = m.M
	ao = af
	ap = aM
	goto i
ag:
	aO = 106664
	goto ah
ab:
	cf = m.G1
	r = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if r == 0 {
		S = 0
		aj = cf + 106664
		ak = 1
		goto o
	}
	cg = m.G1
	z = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		S = r
		aj = cg + 29040
		ak = 2
		goto o
	}
	ch = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ci = Fn10091(m, ch, 3)
	a = m.M
	if ci < 0 {
		br = r
		bs = z
		bt = h
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		d = r
		c = p
		g = z
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		d = r
		c = p
		g = z
		goto d
	}
	a2 = r
	a3 = h
	a4 = p
	a5 = z
	goto w
S:
	a8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a8 {
		a9 = a8
		goto T
	}
	i = d
	j = c
	k = g
	l = 190
	goto a
U:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[285])))
	if co == 0 {
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
ai:
	bb = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	n = m.Env.PyObject_VectorcallMethod(m, cq, b+104, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	ai = 191
	if n == 0 {
		i = d
		j = c
		k = g
		l = ai
		goto a
	}
	cr = m.G26
	if n == cr {
		goto J
	}
	cs = m.G14
	if n == cs {
		goto J
	}
	ct = m.G5
	if n != ct {
		goto aj
	}
J:
	cu = m.G26
	bf = base.B2i32(n == cu)
ak:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if bf != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	A = m.Env.PyTuple_FromArray(m, b+104, int32(1))
	a = m.M
	if A == 0 {
		i = d
		j = c
		k = g
		l = ai
		goto a
	}
	cv = m.G12
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	bi = 0
	Fn10029(m, cw, A, bi, bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		i = d
		j = c
		k = g
		l = ai
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	bl = 191
	if bk == 0 {
		aq = d
		ar = A
		as = c
		at = g
		au = bl
		goto h
	}
	i = d
	j = c
	k = g
	l = bl
	goto a
H:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[286])))
	R = m.Env.PyNumber_InPlaceAdd(m, c, cy)
	a = m.M
	if R != 0 {
		goto al
	}
	i = d
	j = c
	k = g
	l = 192
	goto a
aj:
	be = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= be {
		bf = be
		goto ak
	}
	U = d
	V = n
	W = c
	X = g
	Y = 191
	goto s
al:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		o = R
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		o = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = R
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = bo + 1
	s = d
	t = o
	F = o
	u = g
	goto e
}
func Fn10225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ah, bG, A, ai, R, aj, S, ak, T, bH, bI, U, al, V int32
	var am, B, bJ, bK, bL, W, bM, bN, an, X, Y, ao, bO, ap, aq, Z int32
	var o, p, bP, bQ, bR, bS, ar, as, at, bT, aa, bU, u, au, av, bV int32
	var bW, bX, aw, g, bY, ax, bZ, ay, b0, b1, h, az, aA, aB, b2, b3 int32
	var ab, ac, aC, aD, aE, aF, q, aG, v, aH, aI, c, aJ, aK, aL, aM int32
	var b4, b5, b6, b7, aN, aO, b8, aP, C, b9, ca, cb, aQ, f, cc, aR int32
	var cd, aS, ce, cf, j, ad, ae, r, aT, aU, cg, D, ch, ci, cj, aV int32
	var i, aW, aX, af, ck, cl, cm, aY, cn, co, aZ, a0, a1, a2, a3, w int32
	var a4, a5, a6, a7, a8, cp, cq, x, a9, ba, bb, ag, bc, bd, be, bf int32
	var bg, bh, bi, bj, E, F, G, bk, bl, H, I, J, K, bm, bn, k int32
	var l, n, bo, bp, bq, br, bs, d, e, bt, s, t, bu, bv, L, bw int32
	var bx, N, by, bz, y, O, cr, cs, ct, P, bA, bB, Q, bC, bD, bE int32
	var z int32
	var cu int64
	_, _ = bL, ct
	bF = m.G0
	b = bF - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	cu = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	if l3 == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto m
	}
	ai = l1 + l2<<2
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 74302
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 29040
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, B+106044, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bE = m.G1
	Fn9992(m, bE+74275, 1329, bE+1036)
	a = m.M
	z = 0
e:
	m.G0 = b + 112
	return z
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 74302
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29040
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+106044, b+32)
	a = m.M
	goto c
G:
	y = o + 2
	goto b
H:
	y = o + 3
	goto b
f:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[291])))
	aa = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[292])))
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bT, aa, bU)
	a = m.M
	if u == 0 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		g = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	g = u
o:
	bY = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[293])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ay == 0 {
		goto J
	}
	b0 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	h = b0
K:
	if h != 0 {
		goto L
	}
	az = 0
	H = g
	I = az
	J = az
	K = 1332
M:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		k = I
		l = J
		n = K
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		k = I
		l = J
		n = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	k = I
	l = J
	n = K
h:
	if k == 0 {
		d = l
		e = n
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		d = l
		e = n
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		d = l
		e = n
		goto a
	}
	bq = k
	br = l
	bs = n
N:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = br
	e = bs
a:
	bt = m.G1
	Fn9992(m, bt+74275, e, bt+1036)
	a = m.M
	s = 0
	t = d
p:
	if t == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		z = s
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		z = s
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		z = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = s
	goto e
q:
	an = (2 - l2) & 3
	if an == 0 {
		Z = l2
		goto O
	}
	X = l2
	Y = b + 64 + l2<<2
	ao = an
P:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bO == 0 {
		y = X
		goto b
	}
	ap = X + 1
	aq = ao + -1
	if aq != 0 {
		X = ap
		Y = Y + 4
		ao = aq
		goto P
	}
	Z = ap
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 64 + Z<<2
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if bP == 0 {
		y = o
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bQ != 0 {
		goto R
	}
	y = o + 1
	goto b
D:
	W = 0
	bM = m.G1
	bN = Fn10093(m, l3, ai, b+80, W, b+64, l2, A, bM+74302, W)
	a = m.M
	if bN < W {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	goto f
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = 0
	bH = m.G1
	bI = Fn10093(m, l3, ai, b+80, T, b+64, l2, A, bH+74302, T)
	a = m.M
	if bI < T {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto n
R:
	bR = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bR == 0 {
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bS == 0 {
		goto H
	}
	ar = o + 4
	if ar != 2 {
		o = ar
		p = p + 16
		goto Q
	}
	goto f
k:
	d = 0
	e = 1332
	goto a
I:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto W
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, av, bW)
	a = m.M
	if bX == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aw = Fn9995(m, aa)
	a = m.M
	if aw == 0 {
		goto k
	}
	g = aw
	goto o
J:
	b1 = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	h = b1
	goto K
L:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b3 = m.G32
	if b2 == b3 {
		goto X
	}
	q = 0
	aG = b + 84
	v = h
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	aI = 0
	c = Fn9976(m, v, aG, aH, aI)
	a = m.M
	if q == aI {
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
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if c == 0 {
		goto k
	}
	b4 = m.G26
	if c == b4 {
		goto t
	}
	b5 = m.G14
	if c == b5 {
		goto t
	}
	b6 = m.G5
	if c != b6 {
		goto Z
	}
t:
	b7 = m.G26
	aO = base.B2i32(c == b7)
aa:
	if aO == 0 {
		goto ab
	}
	b8 = m.G1
	aP = 1335
	C = m.Env.PyObject_Repr(m, at)
	a = m.M
	if C == 0 {
		d = c
		e = aP
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[294])))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cb = m.G33
	if ca == cb {
		f = C
		goto ac
	}
	aQ = Fn10095(m, C, b9)
	a = m.M
	if aQ == 0 {
		d = c
		e = aP
		goto a
	}
	f = aQ
ac:
	cc = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[295])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aS == 0 {
		goto ad
	}
	ce = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	j = ce
ae:
	ad = 1336
	if j != 0 {
		goto af
	}
	bi = 0
	bj = ad
ag:
	E = bi
	F = 0
	G = bj
u:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if E == 0 {
		k = F
		l = c
		n = G
		goto h
	}
	H = E
	I = F
	J = c
	K = G
	goto M
X:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	q = ac
	aG = b + 80
	v = ab
	aH = 2
	goto Y
Z:
	aN = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto aa
	}
	d = c
	e = 1333
	goto a
x:
	E = 0
	F = r
	G = ad
	goto u
ab:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		s = bf
		t = c
		goto p
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	s = bh
	t = c
	goto p
ad:
	cf = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	j = cf
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = 0
	r = Fn9976(m, j, b+80|4, -2147483648, ae)
	a = m.M
	if r == ae {
		E = j
		F = ae
		G = ad
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cg = m.G1
	D = m.Env.PyObject_Repr(m, r)
	a = m.M
	if D == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[294])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cj = m.G33
	if ci == cj {
		i = D
		goto aj
	}
	aV = Fn10095(m, D, ch)
	a = m.M
	if aV == 0 {
		goto x
	}
	i = aV
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	af = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a0 = 25
	a1 = 31
	a2 = 2
	a3 = 7
	w = Fn10096(m, b+80, 5, cn+co+59, aZ<<(uint(a0)%32)>>(uint(a1)%32)+int32(uint32(aZ)>>(uint(a2)%32))&a3|(aY<<(uint(a0)%32)>>(uint(a1)%32)+int32(uint32(aY)>>(uint(a2)%32))&a3))
	a = m.M
	if w == 0 {
		bi = i
		bj = 1335
		goto ag
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	cp = m.G34
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	x = Fn9976(m, cq, b+76, -2147483647, a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bb = 1334
	if x == 0 {
		d = c
		e = bb
		goto a
	}
	ag = 0
	Fn10029(m, x, ag, ag, ag)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		d = c
		e = bb
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	be = 1334
	if bd != 0 {
		d = c
		e = be
		goto a
	}
	bq = x
	br = c
	bs = be
	goto N
}
func Fn10655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ar, bC, G, as, W, at, X, au, bD, bE, Y, av, Z, aw int32
	var H, bF, bG, bH, bI, bJ, ax, aa, ab, ay, bK, az, aA, ac, t, u int32
	var bL, bM, bN, bO, aB, ad, c, aC, bP, bQ, aD, j, aE, aF, bR, bS int32
	var aG, aH, aI, aJ, aK, k, bT, ae, l, bU, aL, af, aM, ag, aN, bV int32
	var n, d, e, aO, bW, bX, o, aP, aQ, bY, aR, aS, aT, aU, aV, aW int32
	var y, bZ, p, h, b0, aX, b1, b2, b3, b4, b5, ah, aY, ai, aZ, b6 int32
	var a0, aj, a1, b7, b8, ak, b9, I, a2, J, a3, a4, ca, al, a5, cb int32
	var cc, z, a6, K, a7, a8, a9, ba, bb, bc, bd, L, be, bf, bg, bh int32
	var A, B, C, bi, bj, bk, g, bl, cd, ce, bm, bn, bo, cf, v, w int32
	var x, cg, am, N, an, ao, ch, O, ap, P, Q, aq, bp, q, r, s int32
	var bq, br, i, f, R, bs, bt, S, bu, bv, D, T, ci, cj, ck, U int32
	var bw, bx, V, by, bz, bA, E, F int32
	var cl int64
	_, _ = bH, ck
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ar = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	cl = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto u
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto v
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 72997
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29040
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, H+106044, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	bA = m.G1
	Fn10582(m, bA+72967, 172, bA+3015)
	a = m.M
	E = 0
	F = b
f:
	m.G0 = F + 80
	return E
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 72997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29040
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+106044, b+32)
	a = m.M
	goto d
F:
	D = t + 2
	goto b
G:
	D = t + 3
	goto b
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aD = 0
	j = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bR = m.G1
	if j != 0 {
		goto I
	}
	v = 178
	w = aD
	x = bR + 3015
c:
	cg = m.G1
	Fn10582(m, cg+72967, v, x)
	a = m.M
	am = 0
	N = j
	an = w
	ao = b
J:
	if N == 0 {
		q = am
		r = an
		s = ao
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	O = am
	ap = N
	P = an
	Q = ao
	aq = ch
K:
	if 1073741823 < aq {
		q = O
		r = P
		s = Q
		goto l
	}
	bp = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bp
	if bp != 0 {
		q = O
		r = P
		s = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	q = O
	r = P
	s = Q
l:
	if r == 0 {
		i = q
		f = s
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		i = q
		f = s
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		i = q
		f = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = q
	f = s
h:
	R = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if R == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if S == 0 {
		E = i
		F = f
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		E = i
		F = f
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bv
	if bv != 0 {
		E = i
		F = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = i
	F = f
	goto f
x:
	ax = (2 - l2) & 3
	if ax == 0 {
		ac = l2
		goto L
	}
	aa = l2
	ab = b + 56 + l2<<2
	ay = ax
M:
	bK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bK == 0 {
		D = aa
		goto b
	}
	az = aa + 1
	aA = ay + -1
	if aA != 0 {
		aa = az
		ab = ab + 4
		ay = aA
		goto M
	}
	ac = az
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = ac
	u = b + 56 + ac<<2
N:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if bL == 0 {
		D = t
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bM != 0 {
		goto O
	}
	D = t + 1
	goto b
C:
	bI = m.G1
	bJ = Fn10638(m, l3, as, b+64, b+56, l2, G, bI+72997)
	a = m.M
	if bJ < 0 {
		goto d
	}
	goto x
u:
	if l2 != 2 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto g
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bD = m.G1
	bE = Fn10638(m, l3, as, b+64, b+56, l2, G, bD+72997)
	a = m.M
	if bE < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto v
O:
	bN = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bN == 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bO == 0 {
		goto G
	}
	aB = t + 4
	if aB != 2 {
		t = aB
		u = u + 16
		goto N
	}
	goto g
I:
	bS = m.G5
	if j != bS {
		goto T
	}
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		i = aG
		f = b
		goto h
	}
	aI = m.G5
	aJ = aH + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	O = aI
	ap = j
	P = 0
	Q = b
	aq = aJ
	goto K
T:
	if j != 0 {
		goto U
	}
	aK = 178
V:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ae = bT
W:
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	if l == 0 {
		goto X
	}
	bU = m.G5
	if l != bU {
		goto Y
	}
X:
	aL = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aL != 0 {
		ae = aL
		goto W
	}
	af = 0
	n = af
	d = af
	e = af
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bY = m.G1
	if o == 0 {
		goto ab
	}
	if d == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e == 0 {
		g = o
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		g = o
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		g = o
		goto a
	}
	bk = o
ac:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = bk
a:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bl + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bm = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483644), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	cf = m.G1
	if bm != 0 {
		am = bm
		N = j
		an = g
		ao = b
		goto J
	}
	v = 185
	w = g
	x = cf + 3015
	goto c
U:
	aK = 0
	goto V
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
af:
	bV = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = l
	d = ag
	e = bV
	goto Z
ab:
	y = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bZ = m.G3
	if y == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if p != h {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	J = y
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	ca = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[304])))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a5 {
		z = al
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a5 + 1
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[304])))
	z = cc
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	K = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = n
	if K == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		g = z
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		g = z
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc == 0 {
		bk = z
		goto ac
	}
	g = z
	goto a
i:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = n
	if L == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if o != 0 {
		goto aj
	}
	A = 182
ak:
	if o != 0 {
		goto al
	}
	B = bY + 3015
am:
	C = 0
	if e == C {
		v = A
		w = C
		x = B
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		v = A
		w = C
		x = B
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		v = A
		w = C
		x = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = A
	w = C
	x = B
	goto c
ag:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if aX&67108864 == 0 {
		goto an
	}
	b1 = Fn10597(m, p, h)
	a = m.M
	ak = b1
A:
	if ak == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	I = b9
B:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = a2
	if I == a2 {
		goto p
	}
	J = I
	goto ah
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if -1 < b3 {
		goto j
	}
	if -1 < aX {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if b4&1073741824 == 0 {
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if b5&64 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if ah == 0 {
		goto ao
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if aY < 1 {
		goto i
	}
	ai = ah + 16
	aZ = aY
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b6 == h {
		I = y
		goto B
	}
	a0 = aZ + -1
	if a0 == 0 {
		goto i
	}
	ai = ai + 4
	aZ = a0
	goto ap
j:
	b8 = m.Env.PyErr_GivenExceptionMatches(m, p, h)
	a = m.M
	ak = b8
	goto A
ao:
	aj = p
aq:
	if aj == 0 {
		goto ar
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if a1 != h {
		aj = a1
		goto aq
	}
	I = y
	goto B
ar:
	b7 = m.G23
	ak = base.B2i32(h == b7)
	goto A
aj:
	A = aK
	goto ak
al:
	B = 0
	goto am
}
func Fn10939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, ah, bu, x, ai, N, aj, O, ak, P, bv, bw, Q, al, R int32
	var am, y, bx, by, bz, S, bA, bB, an, T, U, ao, bC, ap, aq, V int32
	var q, r, bD, bE, bF, bG, ar, as, c, s, bH, W, i, bI, at, X int32
	var au, Y, av, bJ, Z, d, e, aw, bK, f, ax, bL, bM, j, ay, az int32
	var aA, aB, aC, k, z, aD, aE, aF, t, aG, aH, aI, A, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, bN, bO, bP, bQ, bR, aS, B, aT, aU, aV int32
	var aW, bS, C, l, g, bT, aX, bU, bV, bW, bX, bY, aa, aY, ab, aZ int32
	var bZ, a0, ac, a1, b0, b1, ad, a2, ae, D, b2, b3, u, af, a3, a4 int32
	var h, a5, E, a6, a7, a8, a9, ba, bb, F, bc, bd, G, be, bf, H int32
	var bg, bh, bi, ag, bj, n, o, bk, bl, p, I, bm, bn, v, J, b4 int32
	var b5, b6, K, bo, bp, L, bq, br, bs, w int32
	var b7 int64
	_, _, _ = bz, bR, b6
	bt = m.G0
	b = bt - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ah = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	b7 = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	if l3 == 0 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto w
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto x
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 91927
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 29040
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+106044, b+16)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	bs = m.G1
	Fn10704(m, bs+91725, 324, bs+3421)
	a = m.M
	w = 0
f:
	m.G0 = b + 112
	return w
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 91927
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 29040
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, J+106044, b+48)
	a = m.M
	goto d
H:
	v = q + 2
	goto b
I:
	v = q + 3
	goto b
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = bH
J:
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	if i == 0 {
		goto K
	}
	bI = m.G5
	if i != bI {
		goto L
	}
K:
	at = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if at != 0 {
		W = at
		goto J
	}
	X = 0
	Z = X
	d = X
	e = X
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bK = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	if f == 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
P:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[308])))
	j = m.Env.PyObject_VectorcallMethod(m, bM, b+72, int32(-2147483647), f)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if j != 0 {
		goto Q
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
h:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bS = m.G15
	C = 329
	if aW == aV {
		h = C
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bS)))
	if l == g {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(bT)+84))
	if aX&67108864 == 0 {
		goto R
	}
	bU = Fn10941(m, l, g)
	a = m.M
	ad = bU
A:
	if ad == 0 {
		h = C
		goto a
	}
m:
	a2 = m.G1
	Fn10704(m, a2+91725, 329, a2+3421)
	a = m.M
	Fn10906(m, s, b+108, b+100, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	D = 331
	b2 = m.G21
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	u = Fn10696(m, b3, b+76, -2147483647, ae)
	a = m.M
	if u == ae {
		h = D
		goto a
	}
	af = 0
	Fn10738(m, u, af, af, af)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		h = D
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		h = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = D
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	if E == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	bi = m.G1
	Fn10704(m, bi+91725, h, bi+3421)
	a = m.M
	ag = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bj == ag {
		p = ag
		goto t
	}
	n = ag
	o = bj
i:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		p = n
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		p = n
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		w = p
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		w = p
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		w = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = p
	goto f
B:
	an = (2 - l2) & 3
	if an == 0 {
		V = l2
		goto S
	}
	T = l2
	U = b + 88 + l2<<2
	ao = an
T:
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if bC == 0 {
		v = T
		goto b
	}
	ap = T + 1
	aq = ao + -1
	if aq != 0 {
		T = ap
		U = U + 4
		ao = aq
		goto T
	}
	V = ap
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = V
	r = b + 88 + V<<2
U:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if bD == 0 {
		v = q
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bE != 0 {
		goto V
	}
	v = q + 1
	goto b
E:
	S = 0
	bA = m.G1
	bB = Fn10893(m, l3, ai, b+72, S, b+88, l2, x, bA+91927, S)
	a = m.M
	if bB < S {
		goto d
	}
	goto B
w:
	if l2 != 2 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	goto g
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	P = 0
	bv = m.G1
	bw = Fn10893(m, l3, ai, b+72, P, b+88, l2, x, bv+91927, P)
	a = m.M
	if bw < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto x
V:
	bF = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bF == 0 {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bG == 0 {
		goto I
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto U
	}
	goto g
L:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ab:
	bJ = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	Z = i
	d = Y
	e = bJ
	goto M
j:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == aS {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto j
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	bO = m.G1
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, bO+38407, b)
	a = m.M
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto j
Q:
	k = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto ad
	}
	if 1073741823 < z {
		goto C
	}
	aD = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if aF == 0 {
		goto ac
	}
	t = m.T0[aF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if t != 0 {
		goto ae
	}
	Fn10940(m)
	a = m.M
	goto c
ad:
	if 1073741823 < z {
		goto c
	}
	aP = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = Z
	if A == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if d == 0 {
		goto v
	}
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
	if e == 0 {
		n = t
		o = c
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		n = t
		o = c
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		n = t
		o = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = t
	o = c
	goto i
R:
	bV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto k
	}
	if -1 < aX {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bX&1073741824 == 0 {
		goto k
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bY&64 == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if aa == 0 {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if aY < 1 {
		h = C
		goto a
	}
	ab = aa + 16
	aZ = aY
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bZ == g {
		goto m
	}
	a0 = aZ + -1
	if a0 == 0 {
		h = C
		goto a
	}
	ab = ab + 4
	aZ = a0
	goto ag
k:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, l, g)
	a = m.M
	ad = b1
	goto A
af:
	ac = l
ah:
	if ac == 0 {
		goto ai
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if a1 != g {
		ac = a1
		goto ah
	}
	goto m
ai:
	b0 = m.G23
	ad = base.B2i32(g == b0)
	goto A
}
func Fn10955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, aq, bM, D, ar, U, as, V, at, W, bN, bO, X, au, Y int32
	var av, E, bP, bQ, bR, Z, bS, bT, aw, aa, ab, ax, bU, ay, az, ac int32
	var k, l, bV, bW, bX, bY, aA, n, aB, o, aC, bZ, b0, c, aD, aE int32
	var aF, aG, b1, b2, aH, aI, F, aJ, b3, ad, G, aK, b4, aL, ae, aM int32
	var aN, q, b5, b6, b7, b8, aO, aP, b9, ca, cb, H, aQ, I, aR, af int32
	var aS, aT, aU, ag, aV, r, s, t, aW, aX, d, aY, aZ, cc, cd, J int32
	var i, a0, ce, p, cf, u, cg, ch, a1, a2, a3, a4, a5, a6, h, f int32
	var e, ci, a7, cj, a8, ck, cl, a9, ba, bb, bc, cm, bd, cn, be, co int32
	var cp, bf, bg, bh, bi, bj, bk, bl, K, ah, ai, bm, bn, cq, cr, cs int32
	var ct, cu, v, aj, w, ak, al, bo, bp, x, am, an, bq, br, ao, L int32
	var N, O, bs, bt, y, j, bu, bv, bw, ap, z, A, bx, by, bz, bA int32
	var bB, g, P, bC, bD, Q, bE, bF, B, R, cv, cw, cx, S, bG, bH int32
	var T, bI, bJ, bK, C int32
	var cy int64
	_, _, _, _, _ = bR, b8, cb, cu, cx
	bL = m.G0
	b = bL - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	cy = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto p
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto q
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 29040
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, E+106044, b+48)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bK = m.G1
	Fn10704(m, bK+85212, 392, bK+3421)
	a = m.M
	C = 0
e:
	m.G0 = b + 128
	return C
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R + 29040
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, R+106044, b+80)
	a = m.M
	goto c
J:
	B = k + 2
	goto a
K:
	B = k + 3
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
L:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	c = m.Env.PyObject_VectorcallMethod(m, b0, b+104, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if c != 0 {
		goto M
	}
	aF = m.G1
	Fn10704(m, aF+85212, 393, aF+3421)
	a = m.M
	g = 0
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		C = g
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		C = g
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		C = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = g
	goto e
s:
	aw = (2 - l2) & 3
	if aw == 0 {
		ac = l2
		goto N
	}
	aa = l2
	ab = b + 120 + l2<<2
	ax = aw
O:
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bU == 0 {
		B = aa
		goto a
	}
	ay = aa + 1
	az = ax + -1
	if az != 0 {
		aa = ay
		ab = ab + 4
		ax = az
		goto O
	}
	ac = ay
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = ac
	l = b + 120 + ac<<2
P:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if bV == 0 {
		B = k
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bW != 0 {
		goto Q
	}
	B = k + 1
	goto a
G:
	Z = 0
	bS = m.G1
	bT = Fn10893(m, l3, ar, b+104, Z, b+120, l2, D, bS+86521, Z)
	a = m.M
	if bT < Z {
		goto c
	}
	goto s
p:
	if l2 != 2 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	goto f
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = 0
	bN = m.G1
	bO = Fn10893(m, l3, ar, b+104, W, b+120, l2, D, bN+86521, W)
	a = m.M
	if bO < W {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto q
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bX == 0 {
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bY == 0 {
		goto K
	}
	aA = k + 4
	if aA != 2 {
		k = aA
		l = l + 16
		goto P
	}
	goto f
M:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G13
	if aG == b1 {
		goto V
	}
	b2 = m.G11
	if aG != b2 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 3 {
		q = aH
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		ad = aI
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = b3
X:
	G = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		aL = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = b4
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aM <= 1073741823 {
		aT = G
		aU = F
		ag = ae
		aV = aM
		goto u
	}
	r = G
	s = F
	t = ae
v:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		h = r
		f = s
		e = t
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX == 0 {
		a3 = r
		a4 = s
		a5 = c
		a6 = t
		goto w
	}
	h = r
	f = s
	e = t
g:
	ci = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[313])))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if a8 == 0 {
		goto Z
	}
	ck = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, o, a7, f)
	a = m.M
	a9 = ck
aa:
	ba = 0
	if a9 < ba {
		aj = h
		w = f
		ak = e
		al = ba
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cm = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[314])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if be == 0 {
		goto ab
	}
	co = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, o, bd, e)
	a = m.M
	bf = co
ac:
	bg = 0
	if bf < bg {
		L = h
		N = bg
		O = e
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		z = h
		A = bj
		goto A
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	z = h
	A = bl
A:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		g = A
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		g = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = A
	goto b
h:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bB = m.G1
	Fn10704(m, bB+85212, 393, bB+3421)
	a = m.M
	g = 0
	goto b
i:
	if j == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	bw = m.G1
	Fn10704(m, bw+85212, 393, bw+3421)
	a = m.M
	ap = 0
	if y == ap {
		g = ap
		goto b
	}
	z = y
	A = ap
	goto A
y:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		y = L
		j = N
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		y = L
		j = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	y = L
	j = N
	goto i
C:
	if x == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ao = 0
	if an == ao {
		y = ao
		j = am
		goto i
	}
	L = ao
	N = am
	O = an
	goto y
l:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	x = aj
	am = al
	an = ak
	goto C
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cq = Fn10901(m)
	a = m.M
	if cq != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	cr = m.G1
	cs = m.G34
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, cr+55209, b+32)
	a = m.M
ad:
	v = 0
	if i == v {
		x = K
		am = v
		an = v
		goto C
	}
	aj = K
	w = i
	ak = v
	al = v
	goto l
w:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	h = a3
	f = a4
	e = a6
	goto g
W:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	i = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if i != 0 {
		goto ae
	}
	a0 = 0
	K = a0
	ah = cc + 29040
	ai = a0
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
	r = aT
	s = aU
	t = ag
	goto v
af:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
ag:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
ah:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= aS {
		r = I
		s = H
		t = af
		goto v
	}
	aT = I
	aU = H
	ag = af
	aV = aS
	goto u
t:
	if q < 4 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	b5 = m.G1
	b6 = m.G34
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, b5+106128, b)
	a = m.M
	goto h
V:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN == 3 {
		goto af
	}
	q = aN
	goto t
ai:
	if q < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aO = m.G1
	if q == 1 {
		goto aj
	}
	aP = 29040
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + aP
	b9 = m.G34
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aO+55209, b+16)
	a = m.M
	goto h
aj:
	aP = 106664
	goto ak
ae:
	ce = m.G1
	p = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if p == 0 {
		K = 0
		ah = ce + 106664
		ai = 1
		goto o
	}
	cf = m.G1
	u = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if u == 0 {
		K = p
		ah = cf + 29040
		ai = 2
		goto o
	}
	cg = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ch = Fn10900(m, cg, 3)
	a = m.M
	if ch < 0 {
		aj = p
		w = i
		ak = u
		al = d
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		h = p
		f = i
		e = u
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		h = p
		f = i
		e = u
		goto g
	}
	a3 = p
	a4 = i
	a5 = d
	a6 = u
	goto w
Z:
	cl = m.Env.PyObject_SetAttr(m, o, a7, f)
	a = m.M
	a9 = cl
	goto aa
ab:
	cp = m.Env.PyObject_SetAttr(m, o, bd, e)
	a = m.M
	bf = cp
	goto ac
}
func Fn11001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, af, bw, C, ag, R, ah, S, ai, T, bx, by, U, aj, V int32
	var ak, D, bz, bA, bB, W, bC, bD, al, X, Y, am, bE, an, ao, Z int32
	var o, p, bF, bG, bH, bI, ap, bJ, bK, q, r, bL, g, aq, bM, aa int32
	var bN, u, ar, as, bO, bP, bQ, at, au, d, bR, av, bS, aw, bT, bU int32
	var s, bV, bW, ab, ac, ax, ay, az, aA, t, v, aB, aC, aD, c, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, bX, bY, aM, e, aN, aO, ad, w, bZ int32
	var b0, b1, b2, h, b3, b4, E, i, aP, aQ, aR, aS, b5, aT, ae, b6 int32
	var aU, j, aV, x, y, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, F, z, G, bd, be, H, I, J, bf, bg int32
	var k, l, bh, bi, f, bj, K, bk, bl, n, L, bm, bn, N, bo, bp int32
	var A, O, b7, b8, b9, P, bq, br, Q, bs, bt, bu, B int32
	var ca int64
	_, _ = bB, b9
	bv = m.G0
	b = bv - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	ca = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto m
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto n
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 47432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29040
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+106044, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bu = m.G1
	Fn10704(m, bu+47400, 732, bu+3421)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 47432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29040
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, O+106044, b+32)
	a = m.M
	goto c
H:
	A = o + 2
	goto b
I:
	A = o + 3
	goto b
f:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[317])))
	g = Fn10689(m, bL, r, r, r, r)
	a = m.M
	if g == r {
		goto J
	}
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[318])))
	aa = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[319])))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bM, aa, bN)
	a = m.M
	if u == 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		d = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
	d = u
o:
	bR = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[320])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aw == 0 {
		goto L
	}
	bT = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, av)
	a = m.M
	s = bT
M:
	if s != 0 {
		goto N
	}
	H = 0
	I = d
	J = 736
O:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		k = H
		l = J
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		k = H
		l = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = H
	l = J
h:
	if k == 0 {
		f = l
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		f = l
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = l
a:
	bj = m.G1
	Fn10704(m, bj+47400, f, bj+3421)
	a = m.M
	K = 0
P:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		n = K
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		n = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = K
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		B = n
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		B = n
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		B = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = n
	goto e
p:
	al = (2 - l2) & 3
	if al == 0 {
		Z = l2
		goto Q
	}
	X = l2
	Y = b + 56 + l2<<2
	am = al
R:
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bE == 0 {
		A = X
		goto b
	}
	an = X + 1
	ao = am + -1
	if ao != 0 {
		X = an
		Y = Y + 4
		am = ao
		goto R
	}
	Z = an
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
S:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if bF == 0 {
		A = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bG != 0 {
		goto T
	}
	A = o + 1
	goto b
E:
	W = 0
	bC = m.G1
	bD = Fn10893(m, l3, ag, b+64, W, b+56, l2, C, bC+47432, W)
	a = m.M
	if bD < W {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto f
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = 0
	bx = m.G1
	by = Fn10893(m, l3, ag, b+64, T, b+56, l2, C, bx+47432, T)
	a = m.M
	if by < T {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
T:
	bH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bH == 0 {
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bI == 0 {
		goto I
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto S
	}
	goto f
J:
	au = m.G1
	Fn10704(m, au+47400, 734, au+3421)
	a = m.M
	n = r
	goto i
K:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto q
	}
	bO = m.G20
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ != 0 {
		goto Y
	}
	f = 736
	goto a
q:
	at = Fn10711(m, aa)
	a = m.M
	if at != 0 {
		d = at
		goto o
	}
	f = 736
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
L:
	bU = m.Env.PyObject_GetAttr(m, g, av)
	a = m.M
	s = bU
	goto M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G32
	if bV == bW {
		goto Z
	}
	t = 0
	v = d
	aB = b + 68
	aC = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aD = 0
	c = Fn10696(m, v, aB, aC, aD)
	a = m.M
	if t == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	aK = 736
	if c == 0 {
		f = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aM = 0
	e = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if e != 0 {
		goto ac
	}
	F = aM
	z = c
	G = 737
u:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if e == 0 {
		k = F
		l = G
		goto h
	}
	H = F
	I = e
	J = G
	goto O
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
ae:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	t = ac
	v = ab
	aB = b + 64
	aC = 2
	goto aa
ac:
	ad = 0
	w = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[322])))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[323])))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[318])))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[324])))
	h = Fn10695(m, w+881248, ad, bZ, ad, b0, b1, b2)
	a = m.M
	if h == 0 {
		F = ad
		z = c
		G = 738
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G32
	if b3 != b4 {
		goto af
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	b5 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[325])))
	if aT == 0 {
		goto ai
	}
	j = aT
	aV = b + 64
	x = E
	y = i
	aW = 2
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
ak:
	aY = m.Env.PyObject_Vectorcall(m, x, aV, aW, j)
	a = m.M
	if y == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if aY == 0 {
		f = aK
		goto a
	}
	K = aY
	goto P
C:
	F = h
	z = bb
	G = bc
	goto u
al:
	bb = c
	bc = 736
	goto C
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bb = E
	bc = 736
	goto C
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	b6 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[325])))
	if aU == ae {
		goto al
	}
	j = aU
	aV = b + 68
	x = c
	y = ae
	aW = -2147483647
	goto aj
}
func Fn11395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, bo, b, e, U, V, h, W, X, bp, L, N, Y, Z, aa, bq int32
	var br, i, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, D, al, E, bs int32
	var bt, bu, x, am, y, bv, O, bw, z, an, ao, bx, by, bz, ap, f int32
	var bA, aq, bB, ar, bC, bD, d, F, as, bE, bF, bG, P, Q, at, au int32
	var av, aw, ax, v, A, ay, bH, B, az, aA, aB, aC, G, aD, bI, bJ int32
	var bK, aE, bL, j, bM, bN, R, S, aF, aG, aH, aI, C, aJ, w, aK int32
	var c, aL, aM, aN, aO, H, aP, bO, bP, bQ, bR, aQ, bS, aR, bT, bU int32
	var l, bV, aS, aT, g, bW, aU, T, bX, bY, aV, bZ, b0, b1, b2, aW int32
	var I, aX, aY, aZ, a0, a1, b3, b4, b5, a2, a3, a4, n, o, a5, a6 int32
	var p, q, a7, r, s, a8, a9, ba, bb, t, J, bc, bd, be, bf, bg int32
	var bh, bi, K, b6, b7, b8, bj, bk, bl, bm, bn, u int32
	var b9 int64
	_, _, _, _, _ = bu, bK, bQ, b5, b8
	k = 0
	bo = m.G0
	b = bo - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == k {
		u = k
		goto b
	}
	U = 1
	if U < l2 {
		goto C
	}
	V = U
D:
	h = m.Env.PyTuple_FromArray(m, l1+4, V+-1)
	a = m.M
	if h != 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		u = k
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X == 0 {
		bi = k
		goto l
	}
	u = k
b:
	m.G0 = b + 128
	return u
a:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bn = m.G1
	Fn11328(m, bn+41744, 77, bn+1730)
	a = m.M
	u = k
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 41787
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 106664
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, K+106044, b+80)
	a = m.M
	goto a
l:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = bi
	goto b
E:
	bp = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	if l3 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto p
	}
	if l2 == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
F:
	Z = 1
	if l2 < Z {
		goto H
	}
	aa = Z
I:
	bq = m.G1
	br = Fn11389(m, l3, l1+l2<<2, b+112, e, b+108, aa, L, bq+41787, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br < 0 {
		goto J
	}
	if 0 < l2 {
		x = i
		goto g
	}
	ab = (1 - l2) & 7
	if ab == 0 {
		ag = l2
		goto K
	}
	ac = l2
	ad = ab
L:
	if i == 0 {
		goto o
	}
	ae = ac + 1
	af = ad + -1
	if af != 0 {
		ac = ae
		ad = af
		goto L
	}
	ag = ae
K:
	if uint32(l2+6) < 7 {
		x = i
		goto g
	}
	ah = ag + -1
M:
	if i == 0 {
		goto o
	}
	ai = ah + 8
	if ai != 0 {
		ah = ai
		goto M
	}
	x = i
g:
	am = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[327])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[328])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if z == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		f = z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
	f = z
q:
	bA = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[329])))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ar == 0 {
		goto O
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	d = bC
P:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto Q
	}
	if 1073741823 < F {
		goto r
	}
	as = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bE == 0 {
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G32
	if bF == bG {
		goto S
	}
	ax = -2147483646
	v = 0
	A = d
	ay = b + 116
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	B = Fn11327(m, A, ay, ax)
	a = m.M
	if v == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if B == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if G != 0 {
		goto U
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 41409
	bI = m.G17
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aD+67147, b+48)
	a = m.M
V:
	p = 80
	q = 0
d:
	a7 = m.G1
	Fn11328(m, a7+41744, p, a7+1730)
	a = m.M
	r = q
	s = 0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if r == 0 {
		t = s
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		t = s
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		t = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = s
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		u = t
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		u = t
		goto b
	}
	bi = t
	goto l
C:
	V = l2
	goto D
p:
	if l2 < 1 {
		goto W
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	x = D
	goto g
H:
	aa = l2
	goto I
J:
	if i == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 41787
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 106664
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, E+106044, b)
	a = m.M
	goto a
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		p = n
		q = c
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		p = n
		q = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
	q = c
	goto d
v:
	t = 0
	goto f
R:
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 74462
	b3 = m.G17
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, a1+67147, b+32)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	a4 = m.G1
	Fn11328(m, a4+41744, 79, a4+1730)
	a = m.M
	goto v
c:
	a0 = m.G1
	Fn11328(m, a0+41744, 79, a0+1730)
	a = m.M
	goto v
N:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto Y
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ao, by)
	a = m.M
	if bz == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ap = Fn11335(m, O)
	a = m.M
	if ap == 0 {
		goto c
	}
	f = ap
	goto q
O:
	bD = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	d = bD
	goto P
Q:
	if 1073741823 < F {
		goto c
	}
	aZ = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
S:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
Z:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ax = 3
	v = Q
	A = P
	ay = b + 112
	goto T
ab:
	H = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if H != 0 {
		goto ac
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP + 74462
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aP+67147, b+64)
	a = m.M
	p = 81
	q = c
	goto d
U:
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		j = G
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = bL
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = m.G32
	if bM == bN {
		goto ae
	}
	C = j
	aJ = b + 116
	w = 0
	aK = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	c = Fn11327(m, C, aJ, aK)
	a = m.M
	if w == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if c != 0 {
		goto ab
	}
	goto V
ae:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	C = R
	aJ = b + 112
	w = S
	aK = 2
	goto af
ac:
	bR = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[330])))
	bS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aR == 0 {
		goto ai
	}
	bT = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, H, aQ)
	a = m.M
	l = bT
aj:
	if l != 0 {
		goto ak
	}
	p = 81
	q = c
	goto d
ai:
	bU = m.Env.PyObject_GetAttr(m, H, aQ)
	a = m.M
	l = bU
	goto aj
ak:
	bV = m.Env.PyObject_SetAttr(m, x, l, c)
	a = m.M
	if bV == -1 {
		n = 81
		o = l
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		p = 82
		q = c
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+64))
	if aU == 0 {
		goto al
	}
	T = 82
	bX = m.G1
	bY = m.Env.Py_EnterRecursiveCall(m, bX+14034)
	a = m.M
	if bY != 0 {
		n = T
		o = g
		goto e
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, h, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		I = aV
		goto B
	}
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ != 0 {
		n = T
		o = g
		goto e
	}
	b0 = m.G1
	b1 = m.G24
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.Env.PyErr_SetString(m, b2, b0+52899)
	a = m.M
	n = T
	o = g
	goto e
B:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		r = c
		s = I
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		r = c
		s = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = c
	s = I
	goto i
al:
	aW = m.Env.PyObject_Call(m, c, h, g)
	a = m.M
	if aW != 0 {
		I = aW
		goto B
	}
	n = 82
	o = g
	goto e
}
