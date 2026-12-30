//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p120"
	"unsafe"
)

func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, V, aT, z, W, H, X, I, Y, J, aU, aV, K, Z, L int32
	var aa, A, aW, aX, aY, N, aZ, a0, ab, O, P, ac, a1, ad, ae, Q int32
	var q, r, a2, a3, a4, a5, af, ag, j, c, a6, R, a7, s, ah, ai int32
	var a8, a9, ba, aj, k, ak, al, am, an, ao, ap, S, bb, aq, bc, ar int32
	var bd, be, t, u, bf, as, bg, at, bh, bi, B, au, av, d, bj, aw int32
	var bk, ax, bl, bm, v, ay, bn, az, bo, aA, bp, bq, C, f, e, aB int32
	var aC, aD, aE, aF, w, aG, T, l, n, o, p, aH, U, aI, g, h int32
	var aJ, aK, i, D, aL, aM, x, E, br, bs, bt, F, aN, aO, G, aP int32
	var aQ, aR, y int32
	var bu int64
	_, _ = aY, bt
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, A+104287, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	aR = m.G1
	Fn543(m, aR+89710, 608, aR+1637)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21920
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, E+104287, b+32)
	a = m.M
	goto d
v:
	x = q + 2
	goto c
w:
	x = q + 3
	goto c
g:
	ag = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a6, R, a7)
	a = m.M
	if s == 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
	k = s
l:
	ak = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	if ak == -1 {
		aG = k
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if ak != 0 {
		goto y
	}
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		S = an
		goto z
	}
	ap = m.G10
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	S = ap
z:
	if c != 0 {
		g = c
		h = S
		goto b
	}
	i = S
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		y = i
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		y = i
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	if aM != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = i
	goto f
o:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto A
	}
	O = l2
	P = b + 72 + l2<<2
	ac = ab
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a1 == 0 {
		x = O
		goto c
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto B
	}
	Q = ad
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = Q
	r = b + 72 + Q<<2
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a2 == 0 {
		x = q
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if a3 != 0 {
		goto D
	}
	x = q + 1
	goto c
s:
	N = 0
	aZ = m.G1
	a0 = Fn672(m, l3, W, b+56, N, b+72, l2, z, aZ+90028, N)
	a = m.M
	if a0 < N {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	aU = m.G1
	aV = Fn672(m, l3, W, b+56, J, b+72, l2, z, aU+90028, J)
	a = m.M
	if aV < J {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto k
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if a4 == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if a5 == 0 {
		goto w
	}
	af = q + 4
	if af != 2 {
		q = af
		r = r + 16
		goto C
	}
	goto g
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		i = h
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		i = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto h
a:
	Fn513(m, n)
	a = m.M
	Fn513(m, l)
	a = m.M
	Fn513(m, o)
	a = m.M
	Fn513(m, p)
	a = m.M
	aH = m.G1
	Fn543(m, aH+89710, 609, aH+1637)
	a = m.M
	U = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == U {
		i = U
		goto h
	}
	g = aI
	h = U
	goto b
m:
	T = 0
	l = T
	n = aG
	o = T
	p = T
	goto a
p:
	aG = 0
	goto m
x:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto I
	}
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ai, a9)
	a = m.M
	if ba == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aj = Fn546(m, R)
	a = m.M
	if aj == 0 {
		goto p
	}
	k = aj
	goto l
y:
	bb = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ar == 0 {
		goto J
	}
	bd = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	t = bd
K:
	u = 0
	if t != 0 {
		goto L
	}
	au = 0
M:
	av = 0
	l = av
	n = au
	o = av
	p = u
	goto a
J:
	be = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	t = be
	goto K
N:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto O
	}
	l = B
	n = t
	o = 0
	p = u
	goto a
L:
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[5])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto P
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	B = bh
Q:
	if B != 0 {
		goto N
	}
	au = t
	goto M
P:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	B = bi
	goto Q
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	bj = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ax == 0 {
		goto R
	}
	bl = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, j, aw)
	a = m.M
	v = bl
S:
	if v != 0 {
		goto T
	}
	ay = 0
	l = ay
	n = ay
	o = d
	p = u
	goto a
R:
	bm = m.Env.PyObject_GetAttr(m, j, aw)
	a = m.M
	v = bm
	goto S
T:
	bn = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aA == 0 {
		goto U
	}
	bp = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	C = bp
V:
	if C != 0 {
		goto W
	}
	l = v
	n = 0
	o = d
	p = u
	goto a
U:
	bq = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	C = bq
	goto V
W:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f == 0 {
		l = v
		n = C
		o = d
		p = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	e = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if e == 0 {
		aB = 0
		l = aB
		n = aB
		o = d
		p = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		g = c
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		g = c
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		g = c
		h = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	h = e
	goto b
}
func Fn1521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, J, aJ, p, K, z, L, A, N, aK, aL, B, O, C, P int32
	var q, aM, aN, aO, aP, aQ, Q, D, E, R, aR, S, T, F, g, h int32
	var aS, aT, aU, aV, U, G, d, V, aW, W, aX, X, aY, aZ, c, Y int32
	var H, a0, Z, aa, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, r int32
	var bc, s, I, ab, e, bd, be, i, ac, ad, ae, bf, f, af, bg, bh int32
	var t, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, j, k, as int32
	var at, au, av, aw, ax, ay, l, u, az, aA, v, aB, aC, n, w, bi int32
	var bj, bk, x, aD, aE, y, aF, aG, aH, o int32
	var bl int64
	_, _ = aO, bk
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto l
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+104287, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aH = m.G1
	Fn1222(m, aH+96048, 772, aH+1806)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21920
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, w+104287, b+32)
	a = m.M
	goto b
B:
	n = g + 2
	goto a
C:
	n = g + 3
	goto a
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
D:
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[8])))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto E
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, G, W)
	a = m.M
	c = aY
F:
	if c != 0 {
		goto G
	}
	Y = 0
	j = Y
	k = Y
m:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if k == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if j == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ay = m.G1
	Fn1222(m, ay+96048, 774, ay+1806)
	a = m.M
	l = 0
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = l
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		o = l
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		o = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = l
	goto d
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 56 + l2<<2
	R = Q
I:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR == 0 {
		n = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto I
	}
	F = S
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = F
	h = b + 56 + F<<2
J:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		n = g
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto K
	}
	n = g + 1
	goto a
y:
	aP = m.G1
	aQ = Fn1434(m, l3, K, b+64, b+56, l2, p, aP+96072)
	a = m.M
	if aQ < 0 {
		goto b
	}
	goto p
k:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aK = m.G1
	aL = Fn1434(m, l3, K, b+64, b+56, l2, p, aK+96072)
	a = m.M
	if aL < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
K:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto C
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto J
	}
	goto e
E:
	aZ = m.Env.PyObject_GetAttr(m, G, W)
	a = m.M
	c = aZ
	goto F
G:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G27
	if H != a0 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z <= 1073741823 {
		goto Q
	}
	e = c
j:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[9])))
	i = m.Env.PyUnicode_Concat(m, be, e)
	a = m.M
	if i != 0 {
		goto R
	}
	j = e
	k = 0
	goto m
q:
	j = 0
	k = ar
	goto m
r:
	if 1073741823 < I {
		e = s
		goto j
	}
	ab = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		e = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = s
	goto j
P:
	a1 = m.G28
	if H != a1 {
		goto S
	}
	a2 = m.G28
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = a4
s:
	if r == 0 {
		ar = c
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r
	I = bc
	goto r
Q:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	s = c
	I = aa
	goto r
S:
	a5 = m.G29
	if H == a5 {
		a6 = m.G29
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		r = a8
		goto s
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[10])))
	bb = m.Env.PyObject_Format(m, c, ba)
	a = m.M
	r = bb
	goto s
R:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ae = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	f = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	if f == 0 {
		ar = i
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
T:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	t = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), f)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if t == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		l = ao
		goto o
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	l = aq
	goto o
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, E, aF, q, F, w, G, x, H, aG, aH, y, I, z, J int32
	var r, aI, aJ, aK, aL, aM, K, A, B, L, aN, N, O, C, h, i int32
	var aO, aP, aQ, aR, P, c, d, Q, R, S, aS, aT, aU, aV, aW, aX int32
	var aY, e, aZ, T, a0, U, a1, a2, V, W, X, Y, Z, aa, a3, a4 int32
	var a5, a6, a7, a8, a9, f, ba, ab, bb, ac, bc, bd, ad, ae, af, ag int32
	var be, bf, g, ah, ai, bg, aj, bh, ak, bi, bj, al, am, an, ao, ap int32
	var aq, l, n, ar, as, o, at, au, D, j, av, aw, k, ax, ay, p int32
	var s, bk, bl, bm, t, az, aA, u, aB, aC, aD, v int32
	var bn int64
	_, _, _, _ = aK, aW, a7, bm
	aE = m.G0
	b = aE - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	E = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	bn = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21920
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+104287, b+32)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	aD = m.G1
	Fn1222(m, aD+76991, 998, aD+1806)
	a = m.M
	v = 0
g:
	m.G0 = b + 112
	return v
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 21920
	bk = m.G12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, s+104287, b+64)
	a = m.M
	goto b
u:
	p = h + 2
	goto a
v:
	p = h + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	if R == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S != 0 {
		goto x
	}
w:
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = m.G1
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, aT+61493, b)
	a = m.M
y:
	au = m.G1
	Fn1222(m, au+76991, 999, au+1806)
	a = m.M
	D = 0
	if c == D {
		k = D
		goto h
	}
	j = D
i:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		k = j
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		k = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
h:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		v = k
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		v = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = k
	goto g
l:
	K = (2 - l2) & 3
	if K == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 104 + l2<<2
	L = K
A:
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if aN == 0 {
		p = A
		goto a
	}
	N = A + 1
	O = L + -1
	if O != 0 {
		A = N
		B = B + 4
		L = O
		goto A
	}
	C = N
z:
	if uint32(l2+1) < 3 {
		goto d
	}
	h = C
	i = b + 104 + C<<2
B:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if aO == 0 {
		p = h
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aP != 0 {
		goto C
	}
	p = h + 1
	goto a
r:
	aL = m.G1
	aM = Fn1434(m, l3, F, b+88, b+104, l2, q, aL+80351)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto l
j:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aG = m.G1
	aH = Fn1434(m, l3, F, b+88, b+104, l2, q, aG+80351)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto l
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto k
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aR == 0 {
		goto v
	}
	P = h + 4
	if P != 2 {
		h = P
		i = i + 16
		goto B
	}
	goto d
x:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[16])))
	e = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	if e == 0 {
		goto y
	}
	aZ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[17])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if U == 0 {
		goto H
	}
	a1 = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, e)
	a = m.M
	V = a1
I:
	if 0 <= V {
		goto J
	}
	l = e
	n = 999
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		o = n
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		o = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
e:
	at = m.G1
	Fn1222(m, at+76991, o, at+1806)
	a = m.M
	j = 0
	goto i
H:
	a2 = m.Env.PyObject_SetAttr(m, c, T, e)
	a = m.M
	V = a2
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	if Z == 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa != 0 {
		goto L
	}
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = m.G1
	a5 = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+61493, b+16)
	a = m.M
M:
	o = 1000
	goto e
L:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[18])))
	f = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	if f == 0 {
		goto M
	}
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[19])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if ac == 0 {
		goto N
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, f)
	a = m.M
	ad = bc
O:
	if 0 <= ad {
		goto P
	}
	l = f
	n = 1000
	goto m
N:
	bd = m.Env.PyObject_SetAttr(m, c, ab, f)
	a = m.M
	ad = bd
	goto O
P:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bf, b+88, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if g == 0 {
		o = 1001
		goto e
	}
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[21])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+76))
	if ak == 0 {
		goto R
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, g)
	a = m.M
	al = bi
S:
	if 0 <= al {
		goto T
	}
	l = g
	n = 1001
	goto m
R:
	bj = m.Env.PyObject_SetAttr(m, c, aj, g)
	a = m.M
	al = bj
	goto S
T:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto i
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto i
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, K, aJ, z, A, L, B, aK, aL, N, aM, q, O, C, aN int32
	var r, aO, aP, aQ, s, P, Q, D, R, aR, t, S, c, aS, T, aT int32
	var l, aU, aV, u, aW, aX, aY, v, U, V, W, E, aZ, a0, a1, a2 int32
	var X, f, a3, a4, a5, a6, a7, F, Y, Z, aa, a8, ab, a9, ac, ba int32
	var ad, bb, bc, d, ae, bd, G, be, n, af, ag, bf, bg, bh, ah, g int32
	var bi, bj, H, I, ai, aj, ak, al, h, e, am, an, ao, bk, k, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, J, az, aA, i, j, aB, w int32
	var o, aC, aD, x, aE, aF, y, aG, aH, p int32
	var bl int64
	_, _ = aQ, aY
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto g
	}
	if z == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 71052
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104833
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+104287, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	W = m.G1
	Fn2648(m, W+71026, 436, W+2613)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
o:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		p = o
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		p = o
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = o
	goto c
a:
	aB = m.G1
	Fn2648(m, aB+71026, j, aB+2613)
	a = m.M
	w = i
	o = 0
	goto o
d:
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[25])))
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[26])))
	be = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bd, G, be)
	a = m.M
	if n == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		g = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	g = n
q:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bj = m.G21
	if bi == bj {
		goto B
	}
	h = g
	e = 0
	am = b + 64 | 4
	an = -2147483648
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	ao = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	k = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[28])))
	if k == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
E:
	aq = m.Env.PyObject_Vectorcall(m, h, am, an, k)
	a = m.M
	if e == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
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
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if aq != 0 {
		w = d
		o = aq
		goto o
	}
	i = d
	j = 447
	goto a
e:
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto F
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
F:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = m.G5
	if 1073741823 < ac {
		d = ba
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	bb = m.G5
	if ad != 0 {
		d = bb
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bc = m.G5
	d = bc
	goto d
t:
	if aa != 0 {
		goto e
	}
	d = c
	goto d
f:
	X = 444
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f != 0 {
		goto G
	}
	i = c
	j = X
	goto a
H:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G29
	if E == aZ {
		goto f
	}
	a0 = m.G28
	if E != a0 {
		goto I
	}
	if c == l {
		goto e
	}
	goto f
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
J:
	aT = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[24])))
	aU = m.G5
	if l != aU {
		goto H
	}
	aV = m.G5
	if c != aV {
		goto f
	}
	goto e
m:
	if l2 != 1 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aR = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[24])))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto k
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	B = 0
	aK = m.G1
	aL = Fn2754(m, l3, l1+l2<<2, b+64, B, b+56, l2, z, aK+71052, B)
	a = m.M
	if aL < B {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N != 0 {
		C = N
		goto M
	}
	aM = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[24])))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	C = q
M:
	if l2 != 0 {
		c = C
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN != 0 {
		c = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 71052
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, r+104287, b+32)
	a = m.M
	goto g
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	goto n
I:
	a1 = m.G27
	if E != a1 {
		goto f
	}
	if c == l {
		goto e
	}
	a2 = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	aa = base.B2i32(a2 != 0)
	goto t
G:
	a3 = m.G9
	if f == a3 {
		goto u
	}
	a4 = m.G10
	if f == a4 {
		goto u
	}
	a5 = m.G5
	if f != a5 {
		goto P
	}
u:
	a6 = m.G9
	F = base.B2i32(f == a6)
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto v
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if 0 <= F {
		aa = F
		goto t
	}
	i = c
	j = X
	goto a
P:
	a7 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	F = a7
	goto Q
A:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto w
	}
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh != 0 {
		goto R
	}
	i = d
	j = 447
	goto a
w:
	ah = Fn2664(m, G)
	a = m.M
	if ah != 0 {
		g = ah
		goto q
	}
	i = d
	j = 447
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
B:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
S:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
T:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	h = H
	e = I
	am = b + 64
	an = 1
	goto C
D:
	if e == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	J = 447
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		i = d
		j = J
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		i = d
		j = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = d
	j = J
	goto a
}
func Fn2862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, z, aO, A, B, L, C, N, D, aP, aQ, O, aR, P, aS int32
	var Q, j, R, aT, S, aU, T, k, aV, E, aW, F, U, G, V, aX int32
	var l, aY, W, aZ, H, n, a0, a1, a2, o, p, X, a3, a4, a5, I int32
	var a6, g, Y, Z, a7, a8, a9, aa, d, ba, bb, J, K, ab, ac, ad int32
	var ae, e, c, af, ag, bc, f, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, h, q, au, av, r, aw, ax, s, ay, az, t, aA int32
	var aB, aC, u, bd, be, bf, v, aD, aE, w, aF, aG, x, aH, aI, y int32
	var aJ, aK, aL, i int32
	var aM, bg, bh int64
	_, _ = a2, bf
	aN = m.G0
	b = aN - 112
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	z = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	if l3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 31944
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	a0 = m.G12
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+104287, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aL = m.G1
	Fn2648(m, aL+31918, 4155, aL+2613)
	a = m.M
	i = 0
c:
	m.G0 = b + 112
	return i
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 31944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+104287, b+32)
	a = m.M
	goto e
d:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, a5, I, a6)
	a = m.M
	if g == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		d = g
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	d = g
r:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G21
	if ba == bb {
		goto z
	}
	e = d
	c = 0
	af = b + 80 | 4
	ag = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bc = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[32])))
	if f == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
C:
	ai = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
	a = m.M
	if c == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if ai == 0 {
		goto a
	}
	h = ai
D:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		i = h
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		i = h
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto c
n:
	if l2 != 2 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aX = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	if l < 1073741824 {
		goto G
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
u:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	o = H
	p = H
	goto d
o:
	D = 0
	aP = m.G1
	aQ = Fn2754(m, l3, l1+l2<<2, b+80, D, b+64, l2, A, aP+31944, D)
	a = m.M
	if aQ < D {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		j = O
		goto H
	}
	aR = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < P {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	j = Q
H:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		k = R
		goto J
	}
	aT = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < S {
		goto K
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = S + 1
K:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	k = T
J:
	if 1 < uint32(l2) {
		o = j
		p = k
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aV == 0 {
		aC = l2
		goto q
	}
	E = l2 + 1
	if E == 2 {
		o = j
		p = k
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+64+E<<2)))
	if aW == 0 {
		aC = E
		goto q
	}
	o = j
	p = k
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto o
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto p
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if l == 1073741823 {
		goto u
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l + 2
	goto u
a:
	at = m.G1
	Fn2648(m, at+31918, 4182, at+2613)
	a = m.M
	h = 0
	goto D
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, Z, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn2664(m, I)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto r
z:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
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
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	e = J
	c = K
	af = b + 80
	ag = 1
	goto A
B:
	if c == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, z, aO, A, B, L, C, N, D, aP, aQ, O, aR, P, aS int32
	var Q, j, R, aT, S, aU, T, k, aV, E, aW, F, U, G, V, aX int32
	var l, aY, W, aZ, H, n, a0, a1, a2, o, p, X, a3, a4, a5, I int32
	var a6, g, Y, Z, a7, a8, a9, aa, d, ba, bb, J, K, ab, ac, ad int32
	var ae, e, c, af, ag, bc, f, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, h, q, au, av, r, aw, ax, s, ay, az, t, aA int32
	var aB, aC, u, bd, be, bf, v, aD, aE, w, aF, aG, x, aH, aI, y int32
	var aJ, aK, aL, i int32
	var aM, bg, bh int64
	_, _ = a2, bf
	aN = m.G0
	b = aN - 112
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	z = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	if l3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 31990
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	a0 = m.G12
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+104287, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aL = m.G1
	Fn2648(m, aL+31964, 4271, aL+2613)
	a = m.M
	i = 0
c:
	m.G0 = b + 112
	return i
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 31990
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+104287, b+32)
	a = m.M
	goto e
d:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, a5, I, a6)
	a = m.M
	if g == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		d = g
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	d = g
r:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G21
	if ba == bb {
		goto z
	}
	e = d
	c = 0
	af = b + 80 | 4
	ag = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bc = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[32])))
	if f == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
C:
	ai = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
	a = m.M
	if c == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if ai == 0 {
		goto a
	}
	h = ai
D:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		i = h
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		i = h
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto c
n:
	if l2 != 2 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aX = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	if l < 1073741824 {
		goto G
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
u:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	o = H
	p = H
	goto d
o:
	D = 0
	aP = m.G1
	aQ = Fn2754(m, l3, l1+l2<<2, b+80, D, b+64, l2, A, aP+31990, D)
	a = m.M
	if aQ < D {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		j = O
		goto H
	}
	aR = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < P {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	j = Q
H:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		k = R
		goto J
	}
	aT = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < S {
		goto K
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = S + 1
K:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	k = T
J:
	if 1 < uint32(l2) {
		o = j
		p = k
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aV == 0 {
		aC = l2
		goto q
	}
	E = l2 + 1
	if E == 2 {
		o = j
		p = k
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+64+E<<2)))
	if aW == 0 {
		aC = E
		goto q
	}
	o = j
	p = k
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto o
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto p
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if l == 1073741823 {
		goto u
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l + 2
	goto u
a:
	at = m.G1
	Fn2648(m, at+31964, 4306, at+2613)
	a = m.M
	h = 0
	goto D
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, Z, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn2664(m, I)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto r
z:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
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
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	e = J
	c = K
	af = b + 80
	ag = 1
	goto A
B:
	if c == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, G, aJ, s, H, y, I, z, J, aK, aL, A, K, B, L int32
	var t, aM, aN, aO, aP, aQ, N, C, D, O, aR, P, Q, E, i, j int32
	var aS, aT, aU, aV, R, aW, S, k, c, aX, T, aY, aZ, f, g, U int32
	var V, l, h, n, W, X, Y, Z, aa, ab, ac, ad, a0, ae, a1, af int32
	var a2, a3, ag, u, ah, a4, a5, a6, ai, a7, aj, a8, a9, o, ak, al int32
	var am, ba, bb, bc, an, bd, ao, be, ap, bf, bg, e, aq, ar, bh, bi int32
	var as, at, F, au, av, aw, ax, d, ay, p, az, aA, aB, aC, q, v int32
	var bj, bk, bl, w, aD, aE, x, aF, aG, aH, r int32
	var bm int64
	_, _ = aO, bl
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto i
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto j
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21920
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+104287, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aH = m.G1
	Fn3081(m, aH+50865, 2117, aH+843)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21920
	bj = m.G12
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, v+104287, b+32)
	a = m.M
	goto c
w:
	q = i + 2
	goto b
x:
	q = i + 3
	goto b
f:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[35])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto y
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	f = aY
z:
	g = 2127
	if f == 0 {
		d = g
		goto a
	}
	U = 0
	V = m.Env.PyObject_Size(m, k)
	a = m.M
	if V == -1 {
		n = U
		goto k
	}
	l = m.Env.PyLong_FromSsize_t(m, V)
	a = m.M
	if l == 0 {
		n = U
		goto k
	}
	h = Fn3280(m, f, l, 1)
	a = m.M
	if h != 0 {
		goto A
	}
	n = l
k:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if n == 0 {
		d = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		d = g
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = g
a:
	ay = m.G1
	Fn3081(m, ay+50865, d, ay+843)
	a = m.M
	p = 0
B:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		r = p
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		r = p
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = p
	goto e
n:
	N = (2 - l2) & 3
	if N == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 72 + l2<<2
	O = N
D:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR == 0 {
		q = C
		goto b
	}
	P = C + 1
	Q = O + -1
	if Q != 0 {
		C = P
		D = D + 4
		O = Q
		goto D
	}
	E = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 72 + E<<2
E:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if aS == 0 {
		q = i
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aT != 0 {
		goto F
	}
	q = i + 1
	goto b
t:
	aP = m.G1
	aQ = Fn3189(m, l3, H, b+56, b+72, l2, s, aP+51423)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aK = m.G1
	aL = Fn3189(m, l3, H, b+56, b+72, l2, s, aK+51423)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
F:
	aU = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aU == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aV == 0 {
		goto x
	}
	R = i + 4
	if R != 2 {
		i = R
		j = j + 16
		goto E
	}
	goto f
y:
	aZ = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	f = aZ
	goto z
A:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	a0 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[35])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if af == 0 {
		goto K
	}
	a2 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, h)
	a = m.M
	ag = a2
L:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag < 0 {
		goto M
	}
	if 1073741823 < u {
		goto q
	}
	ah = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[36])))
	if a5 == 0 {
		goto r
	}
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[37])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if aj == 0 {
		goto N
	}
	a8 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = a8
O:
	ak = 2129
	if o == 0 {
		d = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	ba = m.G5
	if o != ba {
		goto r
	}
	bb = m.G40
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	an = 0
	Fn3118(m, bc, an, an)
	a = m.M
	d = ak
	goto a
K:
	a3 = m.Env.PyObject_SetAttr(m, c, ae, h)
	a = m.M
	ag = a3
	goto L
M:
	if 1073741823 < u {
		d = g
		goto a
	}
	ax = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = g
	goto a
r:
	bd = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[37])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ap == 0 {
		goto P
	}
	bf = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = bf
Q:
	aq = 2130
	if e == 0 {
		d = aq
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	as = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto h
	}
	F = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		av = F
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto h
	}
	av = au
S:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if as == 0 {
		d = aq
		goto a
	}
	p = as
	goto B
N:
	a9 = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = a9
	goto O
P:
	bg = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = bg
	goto Q
}
func Fn4577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aN, b, R, k, v, S, w, T, x, U, aO, aP, y, V, z int32
	var A, B, W, X, Y, C, D, aQ, Z, aa, aR, aS, E, ab, F, ac int32
	var aT, ad, aU, aV, ae, af, G, H, aW, I, J, d, e, aX, aY, aZ int32
	var a0, ag, K, ah, L, ai, N, aj, l, a1, a2, a3, ak, n, al, a4 int32
	var a5, a6, am, a7, c, a8, a9, ba, bb, bc, O, P, an, ao, ap, aq int32
	var g, f, ar, as, at, au, av, aw, ax, ay, az, h, o, aA, aB, p int32
	var aC, aD, q, aE, aF, i, r, bd, be, bf, s, aG, aH, t, aI, aJ int32
	var u, aK, aL, aM, j int32
	var bg, bh int64
	_, _, _ = a3, a6, bf
	Q = 0
	aN = m.G0
	b = aN - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	if l3 == Q {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 68484
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 21920
	a1 = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, l+104287, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aM = m.G1
	Fn4346(m, aM+68470, 856, aM+2225)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 68484
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 21920
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, r+104287, b+48)
	a = m.M
	goto b
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
v:
	i = l2 + H
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if n != 0 {
		goto w
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 68421
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, al+57119, b)
	a = m.M
x:
	az = m.G1
	Fn4346(m, az+68470, 857, az+2225)
	a = m.M
	h = 0
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		j = h
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		j = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = h
	goto d
k:
	if l2 != 3 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	goto e
l:
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+87)))
	if aP&4 == 0 {
		goto C
	}
	y = l2 << 2
	V = l1 + y
	z = b + 96 + y
	A = 0
D:
	B = A << 2
	W = *(*int32)(unsafe.Add(a, uint32(l3+16+B)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if X == 0 {
		goto E
	}
	Y = X
	C = z + 4
	D = b + 80 + y
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aQ == W {
		goto G
	}
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if aa != 0 {
		Y = aa
		C = C + Z
		D = D + Z
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aR = m.G1
	aS = Fn4492(m, W, b+96, z, b+92, aR+68484)
	a = m.M
	switch aS + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto H
	}
o:
	ad = A + 1
	if ad != k {
		A = ad
		goto D
	}
I:
	if 2 < l2 {
		goto e
	}
	ae = 3
	af = l2 & ae
	if af == ae {
		J = l2
		goto J
	}
	G = b + 80 + l2<<2
	H = 0
K:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if aW == 0 {
		goto v
	}
	I = H + 1
	if af^I != 3 {
		G = G + 4
		H = I
		goto K
	}
	J = l2 + I
J:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + J<<2
	e = J
L:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		i = e
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aY != 0 {
		goto M
	}
	i = e + 1
	goto a
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
C:
	aU = m.G1
	aV = Fn4493(m, l3, b+96, b+80, l2, k, aU+68484, 1)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto I
H:
	F = *(*int32)(unsafe.Add(a, uint32(V+B)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+aT<<2))) = F
	goto o
G:
	E = *(*int32)(unsafe.Add(a, uint32(V+B)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	goto o
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aZ == 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a0 == 0 {
		goto u
	}
	ag = e + 4
	if ag != 3 {
		d = d + 16
		e = ag
		goto L
	}
	goto e
w:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		c = n
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = a7
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G21
	if bb == bc {
		goto T
	}
	g = c
	f = 0
	ar = -2147483645
	as = b + 96 | 4
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	at = 0
	au = Fn4371(m, g, as, ar, at)
	a = m.M
	if f == at {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if au != 0 {
		h = au
		goto y
	}
	goto x
T:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
V:
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
W:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	g = O
	f = P
	ar = 4
	as = b + 96
	goto U
}
func Fn4744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aL, b, aM, y, z, J, aN, aO, f, s, aP, aQ, aR, t, K int32
	var A, L, aS, B, aT, k, N, u, aU, aV, aW, O, P, Q, aX, aY int32
	var aZ, R, d, a0, S, a1, T, a2, a3, e, v, U, a4, a5, C, D int32
	var V, W, X, Y, l, h, Z, aa, n, ab, ac, ad, ae, af, a6, E int32
	var a7, o, ag, ah, a8, a9, ba, ai, c, aj, bb, F, bc, p, ak, al int32
	var bd, be, bf, am, i, bg, bh, G, H, an, ao, ap, aq, ar, q, j int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, w, aG int32
	var aH, g, x, aI, aJ, aK, r int32
	var bi int64
	_, _ = aR, aW
	I = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aM = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == I {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 44090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104833
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+104287, b)
	a = m.M
a:
	aK = m.G1
	Fn4645(m, aK+44083, 62, aK+2242)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = g
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		r = g
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		r = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = g
	goto c
l:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		g = w
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		g = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = w
	goto d
b:
	aF = m.G1
	Fn4645(m, aF+44083, 65, aF+2242)
	a = m.M
	w = 0
	goto l
m:
	g = 0
	goto d
e:
	aE = m.G1
	Fn4645(m, aE+44083, 64, aE+2242)
	a = m.M
	goto m
f:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[44])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto z
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	e = a2
A:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto B
	}
	if 1073741823 < v {
		goto n
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G21
	if a4 == a5 {
		goto C
	}
	l = e
	h = 0
	Z = b + 68
	aa = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = Fn4644(m, l, Z, aa)
	a = m.M
	if h == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if n == 0 {
		goto e
	}
	af = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[45])))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a6, E, a7)
	a = m.M
	if o == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		c = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	c = o
p:
	aj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[42])))
	F = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[46])))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bb, F, bc)
	a = m.M
	if p == 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		i = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
	i = p
q:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G21
	if bg == bh {
		goto G
	}
	ar = b + 68
	q = c
	j = 0
	as = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	at = Fn4644(m, q, ar, as)
	a = m.M
	if j == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if at != 0 {
		w = at
		goto l
	}
	goto b
I:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto J
	}
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Q, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	R = Fn4648(m, B)
	a = m.M
	if R == 0 {
		goto e
	}
	d = R
	goto f
K:
	if f == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if k == 0 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		d = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	d = k
	goto f
j:
	if l2 != 1 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	A = t
	goto i
k:
	aN = m.G1
	aO = Fn4730(m, l3, l1+l2<<2, b+64, b+60, l2, y, aN+44090)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO < 0 {
		goto K
	}
	if l2 != 0 {
		A = f
		goto i
	}
	if f != 0 {
		A = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 44090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104833
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b+32)
	a = m.M
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
z:
	a3 = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	e = a3
	goto A
B:
	if 1073741823 < v {
		goto t
	}
	aC = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aD = m.G1
	Fn4645(m, aD+44083, 64, aD+2242)
	a = m.M
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
O:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto u
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = C
	h = D
	Z = b + 64
	aa = 2
	goto D
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ah, a9)
	a = m.M
	if ba == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn4648(m, E)
	a = m.M
	if ai == 0 {
		goto b
	}
	c = ai
	goto p
v:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
F:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, al, be)
	a = m.M
	if bf == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn4648(m, F)
	a = m.M
	if am == 0 {
		goto v
	}
	i = am
	goto q
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
R:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
S:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ar = b + 64
	q = G
	j = H
	as = 3
	goto H
}
func Fn4748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aL, b, aM, y, z, J, aN, aO, f, s, aP, aQ, aR, t, K int32
	var A, L, aS, B, aT, k, N, u, aU, aV, aW, O, P, Q, aX, aY int32
	var aZ, R, d, a0, S, a1, T, a2, a3, e, v, U, a4, a5, C, D int32
	var V, W, X, Y, l, h, Z, aa, n, ab, ac, ad, ae, af, a6, E int32
	var a7, o, ag, ah, a8, a9, ba, ai, c, aj, bb, F, bc, p, ak, al int32
	var bd, be, bf, am, i, bg, bh, G, H, an, ao, ap, aq, ar, q, j int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, w, aG int32
	var aH, g, x, aI, aJ, aK, r int32
	var bi int64
	_, _ = aR, aW
	I = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aM = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == I {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 9295
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104833
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+104287, b)
	a = m.M
a:
	aK = m.G1
	Fn4645(m, aK+9288, 82, aK+2242)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = g
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		r = g
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		r = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = g
	goto c
l:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		g = w
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		g = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = w
	goto d
b:
	aF = m.G1
	Fn4645(m, aF+9288, 85, aF+2242)
	a = m.M
	w = 0
	goto l
m:
	g = 0
	goto d
e:
	aE = m.G1
	Fn4645(m, aE+9288, 84, aE+2242)
	a = m.M
	goto m
f:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[48])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto z
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	e = a2
A:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto B
	}
	if 1073741823 < v {
		goto n
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G21
	if a4 == a5 {
		goto C
	}
	l = e
	h = 0
	Z = b + 68
	aa = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = Fn4644(m, l, Z, aa)
	a = m.M
	if h == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if n == 0 {
		goto e
	}
	af = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[45])))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a6, E, a7)
	a = m.M
	if o == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		c = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	c = o
p:
	aj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[42])))
	F = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[49])))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bb, F, bc)
	a = m.M
	if p == 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		i = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
	i = p
q:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G21
	if bg == bh {
		goto G
	}
	ar = b + 68
	q = c
	j = 0
	as = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	at = Fn4644(m, q, ar, as)
	a = m.M
	if j == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if at != 0 {
		w = at
		goto l
	}
	goto b
I:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto J
	}
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Q, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	R = Fn4648(m, B)
	a = m.M
	if R == 0 {
		goto e
	}
	d = R
	goto f
K:
	if f == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if k == 0 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		d = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	d = k
	goto f
j:
	if l2 != 1 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	A = t
	goto i
k:
	aN = m.G1
	aO = Fn4730(m, l3, l1+l2<<2, b+64, b+60, l2, y, aN+9295)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO < 0 {
		goto K
	}
	if l2 != 0 {
		A = f
		goto i
	}
	if f != 0 {
		A = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104833
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b+32)
	a = m.M
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
z:
	a3 = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	e = a3
	goto A
B:
	if 1073741823 < v {
		goto t
	}
	aC = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aD = m.G1
	Fn4645(m, aD+9288, 84, aD+2242)
	a = m.M
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
O:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto u
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = C
	h = D
	Z = b + 64
	aa = 2
	goto D
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ah, a9)
	a = m.M
	if ba == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn4648(m, E)
	a = m.M
	if ai == 0 {
		goto b
	}
	c = ai
	goto p
v:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
F:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, al, be)
	a = m.M
	if bf == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn4648(m, F)
	a = m.M
	if am == 0 {
		goto v
	}
	i = am
	goto q
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
R:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
S:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ar = b + 64
	q = G
	j = H
	as = 3
	goto H
}
func Fn5468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, u, aN, v, w, L, x, N, y, O, z, P, A, aO, aP int32
	var Q, aQ, R, aR, S, g, aS, B, aT, C, aU, l, T, D, E, U int32
	var F, V, G, W, aV, X, aW, Y, h, aX, Z, aa, aY, aZ, a0, d int32
	var a1, ab, i, j, f, a2, ac, a3, a4, c, H, ad, I, a5, e, ae int32
	var a6, a7, n, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, J, aq int32
	var ar, as, at, k, au, av, aw, ax, ay, az, aA, aB, K, o, a8, a9 int32
	var ba, p, aC, aD, q, aE, aF, r, aG, aH, s, aI, aJ, aK, t int32
	var aL, bb, bc int64
	_, _, _ = aX, a0, ba
	aM = m.G0
	b = aM - 112
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	u = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bb = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 7115
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	aX = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	Z = h + 5130
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 3 {
		goto B
	}
	aa = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, h+104287, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	aK = m.G1
	Fn5366(m, aK+7082, 98, aK+1486)
	a = m.M
	t = 0
h:
	m.G0 = b + 112
	return t
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 7115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, o+104287, b+32)
	a = m.M
	goto d
a:
	a1 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[53])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ac == 0 {
		goto D
	}
	a3 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	c = a3
E:
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		I = H
		goto F
	}
	ad = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	I = ad
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[54])))
	if e == 0 {
		goto G
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
H:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[55])))
	n = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483646), e)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if n == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		k = an
		goto u
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	k = ap
u:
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
	if j == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		t = k
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		t = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = k
	goto h
l:
	switch l2 + -3 {
	case 0:
		D = 0
		goto w
	case 1:
		goto I
	default:
		goto y
	}
m:
	A = 0
	aO = m.G1
	aP = Fn5454(m, l3, l1+l2<<2, b+64, A, b+96, l2, v, aO+7115, A)
	a = m.M
	if aP < A {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		g = Q
		goto J
	}
	aQ = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < R {
		goto K
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = R + 1
K:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	g = S
J:
	if 2 < uint32(l2) {
		d = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aS != 0 {
		goto L
	}
	K = l2
	goto i
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto o
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto p
L:
	B = l2 + 1
	if B == 3 {
		d = g
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aT == 0 {
		K = B
		goto i
	}
	C = l2 + 2
	if C == 3 {
		d = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aU == 0 {
		K = C
		goto i
	}
	d = g
	goto a
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if D != 0 {
		d = D
		goto a
	}
	aV = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < X {
		goto T
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = X + 1
T:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	d = Y
	goto a
I:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	D = l
	goto w
z:
	Z = h + 5883
	goto A
B:
	aa = 3
	goto C
D:
	a4 = m.Env.PyObject_GetAttr(m, f, ab)
	a = m.M
	c = a4
	goto E
b:
	at = m.G1
	Fn5366(m, at+7082, 99, at+1486)
	a = m.M
	k = 0
	goto u
G:
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		ar = J
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq
V:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn6709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn6522(m, aQ+93836, 101, aQ+2465)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bf = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+104287, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[59])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[60])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 128 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[60]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+931060+aj<<2)+1028))
	base.MemoryFill(m, o, int32(0), int32(128))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	p = Fn6699(m, ba, a9+3557, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn6692(m, l3, Q, b+64, b+96, l2, k, aZ+93909)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn6692(m, l3, Q, b+64, b+96, l2, k, aU+93909)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn6522(m, au+93836, 101, au+2465)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn6872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn6759(m, aR+93480, 37, aR+880)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+104287, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[69])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[70])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 28 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[70]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+933124+ak<<2)+664))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	p = Fn6874(m, bb, ba+3697, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + K<<2
	g = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn6866(m, l3, R, b+64, b+96, l2, l, a0+93909)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn6866(m, l3, R, b+64, b+96, l2, l, aV+93909)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn6759(m, av+93480, 37, av+880)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn7042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, l, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, N, O, P, Q, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, z int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 65224
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn6920(m, aR+65183, 151, aR+1271)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 65224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+104287, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[79])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[80])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 32 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[80]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+933988+ak<<2)+908))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	p = Fn7030(m, bb, ba+3790, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn7021(m, l3, R, b+64, b+96, l2, l, a0+65224)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn7021(m, l3, R, b+64, b+96, l2, l, aV+65224)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn6920(m, av+65183, 151, av+1271)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn7064(m, aQ+93616, 149, aQ+1233)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bf = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+104287, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[89])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[90])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 68 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[90]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+934980+aj<<2)+900))
	base.MemoryFill(m, o, int32(0), int32(68))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	p = Fn7181(m, ba, a9+3874, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn7174(m, l3, Q, b+64, b+96, l2, k, aZ+93909)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn7174(m, l3, Q, b+64, b+96, l2, k, aU+93909)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn7064(m, au+93616, 149, au+1233)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn7333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn7221(m, aR+93725, 47, aR+1444)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+104287, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[100])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 28 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[100]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+936084+ak<<2)+564))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	p = Fn7335(m, bb, ba+3964, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + K<<2
	g = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn7323(m, l3, R, b+64, b+96, l2, l, a0+93909)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn7323(m, l3, R, b+64, b+96, l2, l, aV+93909)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn7221(m, av+93725, 47, av+1444)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn7514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, l, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, N, O, P, Q, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, z int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn7376(m, aR+93675, 61, aR+1905)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+104287, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[109])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[110])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 32 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[110]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+936804+ak<<2)+1036))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	p = Fn7516(m, bb, ba+4058, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn7509(m, l3, R, b+64, b+96, l2, l, a0+93909)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn7509(m, l3, R, b+64, b+96, l2, l, aV+93909)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn7376(m, av+93675, 61, av+1905)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn7523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn7376(m, aR+92876, 102, aR+1905)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+104287, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[117]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+936804+ak<<2)+1072))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	p = Fn7516(m, bb, ba+4059, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn7509(m, l3, R, b+64, b+96, l2, l, a0+93909)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn7509(m, l3, R, b+64, b+96, l2, l, aV+93909)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn7376(m, av+92876, 102, av+1905)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn8349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn8105(m, aR+93378, 168, aR+1715)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+104287, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[123])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[124])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[124]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+941972+ak<<2)+2368))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	p = Fn8343(m, bb, ba+4509, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn8316(m, l3, R, b+64, b+96, l2, l, a0+93909)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn8316(m, l3, R, b+64, b+96, l2, l, aV+93909)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn8105(m, av+93378, 168, av+1715)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn8105(m, aQ+93289, 264, aQ+1715)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bf = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+104287, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[130])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[131])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 68 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+941972+aj<<2)+2476))
	base.MemoryFill(m, o, int32(0), int32(68))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	p = Fn8343(m, ba, a9+4512, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn8316(m, l3, Q, b+64, b+96, l2, k, aZ+93909)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn8316(m, l3, Q, b+64, b+96, l2, k, aU+93909)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn8105(m, au+93289, 264, au+1715)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn8382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn8105(m, aQ+93336, 368, aQ+1715)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bf = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+104287, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[134])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[135])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 148 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[135]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+941972+aj<<2)+2548))
	base.MemoryFill(m, o, int32(0), int32(148))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	p = Fn8343(m, ba, a9+4514, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn8316(m, l3, Q, b+64, b+96, l2, k, aZ+93909)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn8316(m, l3, Q, b+64, b+96, l2, k, aU+93909)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn8105(m, au+93336, 368, au+1715)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn8390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, l, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, N, O, P, Q, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, z int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 59593
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn8105(m, aR+59560, 458, aR+1715)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 59593
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+104287, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[141])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[142])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 32 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[142]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+941972+ak<<2)+2656))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	p = Fn8343(m, bb, ba+4517, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn8316(m, l3, R, b+64, b+96, l2, l, a0+59593)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn8316(m, l3, R, b+64, b+96, l2, l, aV+59593)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn8105(m, av+59560, 458, av+1715)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn8630(m *base.Module, l0 int32) {
	a := m.M
	var ai, aj, ak, al, am, an, ao, b, v, w, c, x, y, d, z, A int32
	var e, B, C, f, D, E, g, F, G, h, H, I, i, J, K, j int32
	var L, N, k, O, P, l, Q, R, n, S, T, o, U, V, p, W int32
	var X, q, Y, Z, r, aa, ab, s, ac, ad, t, ae, af, ap, ag, u int32
	var aq, ah, ar int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+196))
	if aj == 0 {
		goto a
	}
	ak = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ak != 0 {
		goto a
	}
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != al+4729 {
		goto a
	}
	ao = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ao != 0 {
		goto t
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ap = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[146])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 84 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[146]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+945652+u<<2+3116))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn8771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 61036
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aT = m.G1
	Fn8478(m, aT+60876, 543, aT+2303)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 61036
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+104287, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[150])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[151])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[151]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+945652+am<<2)+2864))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	p = Fn8686(m, bd, bc+4745, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		k = d
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn8676(m, l3, T, b+64, J, b+96, l2, l, a2+61036, J)
	a = m.M
	if a3 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn8676(m, l3, T, b+64, E, b+96, l2, l, aX+61036, E)
	a = m.M
	if aY < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn8478(m, ax+60876, 543, ax+2303)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 74301
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aT = m.G1
	Fn8478(m, aT+74213, 565, aT+2303)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 74301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+104287, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[160])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[161])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[161]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+945652+am<<2)+2936))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	p = Fn8686(m, bd, bc+4747, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		k = d
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn8676(m, l3, T, b+64, J, b+96, l2, l, a2+74301, J)
	a = m.M
	if a3 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn8676(m, l3, T, b+64, E, b+96, l2, l, aX+74301, E)
	a = m.M
	if aY < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn8478(m, ax+74213, 565, ax+2303)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, z, aV, k, S, A, T, B, U, C, V, D, W, E, aW int32
	var aX, F, X, G, Y, H, Z, I, aa, l, aY, aZ, a0, J, a1, a2 int32
	var ab, ac, K, ad, L, a3, ae, af, N, e, f, a4, a5, a6, a7, ag int32
	var ah, ai, n, O, P, Q, R, aj, a8, ak, al, o, a9, ba, am, an int32
	var ao, ap, c, aq, ar, as, at, bb, g, bc, bd, be, bf, bg, p, au int32
	var av, h, aw, ax, ay, az, aA, aB, d, q, aC, aD, r, aE, aF, s int32
	var aG, aH, t, aI, aJ, i, u, bh, bi, bj, v, aK, aL, w, aM, aN int32
	var x, aO, aP, y, aQ, aR, aS, j int32
	var aT, bk, bl int64
	_, _, _ = a0, a9, bj
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 41568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aS = m.G1
	Fn8478(m, aS+41543, 666, aS+2303)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 41568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bh = m.G12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+104287, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ai = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[165])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[146])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 84 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[146]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+945652+al<<2)+3116))
	base.MemoryFill(m, o, int32(0), int32(84))
	a9 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
D:
	bb = m.G2
	g = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	p = Fn8686(m, bc, bb+4751, bd, c, be, bf, bg)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = p
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av == 0 {
		aA = c
		aB = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		j = d
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	ab = 0
	ac = (ab - l2) & 3
	if ac == ab {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ad = ac
	L = l2
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a3 == 0 {
		i = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto F
	}
	N = ae
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		i = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a5 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	J = 0
	a1 = m.G1
	a2 = Fn8676(m, l3, S, b+64, J, b+96, l2, k, a1+41568, J)
	a = m.M
	if a2 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aW = m.G1
	aX = Fn8676(m, l3, S, b+64, E, b+96, l2, k, aW+41568, E)
	a = m.M
	if aX < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a6 == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a7 == 0 {
		goto y
	}
	ag = 4
	ah = f + ag
	if ah != ag {
		e = e + 16
		f = ah
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	d = aB
	goto f
j:
	aw = m.G1
	Fn8478(m, aw+41543, 666, aw+2303)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		d = 0
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = 0
	if ay != 0 {
		d = az
		goto f
	}
	aA = h
	aB = az
	goto s
r:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+152))
	am = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if am != 0 {
		c = am
		goto z
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		h = an
		goto j
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	h = ap
	goto j
}
func Fn8796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aT = m.G1
	Fn8478(m, aT+92713, 693, aT+2303)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+104287, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[169])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[170])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[170]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+945652+am<<2)+3152))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	p = Fn8686(m, bd, bc+4752, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		k = d
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn8676(m, l3, T, b+64, J, b+96, l2, l, a2+93909, J)
	a = m.M
	if a3 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn8676(m, l3, T, b+64, E, b+96, l2, l, aX+93909, E)
	a = m.M
	if aY < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn8478(m, ax+92713, 693, ax+2303)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, z, aV, k, S, A, T, B, U, C, V, D, W, E, aW int32
	var aX, F, X, G, Y, H, Z, I, aa, l, aY, aZ, a0, J, a1, a2 int32
	var ab, ac, K, ad, L, a3, ae, af, N, e, f, a4, a5, a6, a7, ag int32
	var ah, ai, n, O, P, Q, R, aj, a8, ak, al, o, a9, ba, am, an int32
	var ao, ap, c, aq, ar, as, at, bb, g, bc, bd, be, bf, bg, p, au int32
	var av, h, aw, ax, ay, az, aA, aB, d, q, aC, aD, r, aE, aF, s int32
	var aG, aH, t, aI, aJ, i, u, bh, bi, bj, v, aK, aL, w, aM, aN int32
	var x, aO, aP, y, aQ, aR, aS, j int32
	var aT, bk, bl int64
	_, _, _ = a0, a9, bj
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aS = m.G1
	Fn8478(m, aS+34628, 699, aS+2303)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bh = m.G12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+104287, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ai = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[174])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[175])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 72 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[175]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+945652+al<<2)+3188))
	base.MemoryFill(m, o, int32(0), int32(72))
	a9 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
D:
	bb = m.G2
	g = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	p = Fn8686(m, bc, bb+4753, bd, c, be, bf, bg)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = p
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av == 0 {
		aA = c
		aB = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		j = d
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	ab = 0
	ac = (ab - l2) & 3
	if ac == ab {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ad = ac
	L = l2
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a3 == 0 {
		i = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto F
	}
	N = ae
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		i = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a5 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	J = 0
	a1 = m.G1
	a2 = Fn8676(m, l3, S, b+64, J, b+96, l2, k, a1+34857, J)
	a = m.M
	if a2 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aW = m.G1
	aX = Fn8676(m, l3, S, b+64, E, b+96, l2, k, aW+34857, E)
	a = m.M
	if aX < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a6 == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a7 == 0 {
		goto y
	}
	ag = 4
	ah = f + ag
	if ah != ag {
		e = e + 16
		f = ah
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	d = aB
	goto f
j:
	aw = m.G1
	Fn8478(m, aw+34628, 699, aw+2303)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		d = 0
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = 0
	if ay != 0 {
		d = az
		goto f
	}
	aA = h
	aB = az
	goto s
r:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+152))
	am = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if am != 0 {
		c = am
		goto z
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		h = an
		goto j
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	h = ap
	goto j
}
func Fn9336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, aY, b, l, aZ, a0, L, a1, a2, a3, a4, N, C, a5, O, a6 int32
	var a7, d, P, t, Q, R, a8, a9, j, S, T, U, V, W, X, y int32
	var ba, bb, Y, z, Z, D, aa, bc, e, bd, ab, E, be, ac, bf, bg int32
	var f, bh, ad, F, bi, ae, bj, bk, k, af, ag, bl, ah, G, bm, ai int32
	var bn, bo, n, bp, bq, H, I, aj, ak, al, am, u, o, an, ao, v int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, J, aD int32
	var aE, A, aF, aG, aH, br, bs, B, bt, bu, w, aI, aJ, aK, aL, aM int32
	var aN, bv, p, q, r, s, x, aO, aP, aQ, aR, g, h, i, aS, aT int32
	var aU, aV, c, bw, aW, bx, aX int32
	K = 0
	aY = m.G0
	b = aY - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aZ {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aX = K
	}
w:
	m.G0 = b + 32
	return aX
i:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aX = bx
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9099(m, l0)
	a = m.M
	goto i
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		goto c
	}
	Fn9294(m, 0)
	a = m.M
	aW = m.G1
	Fn9085(m, aW+55140, c, aW+1075)
	a = m.M
	goto c
b:
	if g == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if i == 0 {
		c = h
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		c = h
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = h
	goto a
f:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if q == 0 {
		g = p
		h = r
		i = s
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		g = p
		h = r
		i = s
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		g = p
		h = r
		i = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = p
	h = r
	i = s
	goto b
d:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		goto c
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aN + 1
	goto c
x:
	if 1073741823 < z {
		c = y
		goto a
	}
	aL = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = y
	goto a
y:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	B = 193
	bt = m.G6
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	w = Fn9089(m, bu, b+4, -2147483647)
	a = m.M
	if w == aH {
		c = B
		goto a
	}
	aI = 0
	Fn9122(m, w, aI, aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		c = B
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = B
	goto a
v:
	if l2 != 0 {
		goto d
	}
	c = 191
	goto a
u:
	a0 = m.G5
	if l2 == a0 {
		goto z
	}
	L = 189
	if l2 == 0 {
		c = L
		goto a
	}
	a1 = m.G1
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+57674)
	a = m.M
	c = L
	goto a
z:
	a4 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[179])))
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	O = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if O == 0 {
		goto A
	}
	a6 = m.T0[O].(func(*base.Module, int32, int32) int32)(m, C, N)
	a = m.M
	d = a6
B:
	if d != 0 {
		goto C
	}
	c = 190
	goto a
A:
	a7 = m.Env.PyObject_GetAttr(m, C, N)
	a = m.M
	d = a7
	goto B
C:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
D:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		Q = 0
		p = Q
		q = d
		r = 190
		s = Q
		x = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	R = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	j = m.Env.PyObject_VectorcallMethod(m, a9, b, int32(-2147483645), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	y = 190
	if j == 0 {
		c = y
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[182])))
	Y = m.Env.PySequence_Contains(m, j, bb)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y < 0 {
		goto x
	}
	if 1073741823 < z {
		goto n
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if Y != 1 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		e = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = bc
E:
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[179])))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ac == 0 {
		goto F
	}
	bf = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, E, ab)
	a = m.M
	f = bf
G:
	if f != 0 {
		goto H
	}
	g = e
	h = 191
	i = 0
	goto b
F:
	bg = m.Env.PyObject_GetAttr(m, E, ab)
	a = m.M
	f = bg
	goto G
H:
	bh = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[184])))
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ae == 0 {
		goto I
	}
	bj = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, F, ad)
	a = m.M
	k = bj
J:
	af = 191
	ag = 0
	if k != 0 {
		goto K
	}
	p = e
	q = ag
	r = af
	s = 0
	x = f
	goto f
I:
	bk = m.Env.PyObject_GetAttr(m, F, ad)
	a = m.M
	k = bk
	goto J
K:
	bl = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[185])))
	G = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ai == 0 {
		goto L
	}
	bn = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, G, ah)
	a = m.M
	n = bn
M:
	if n == 0 {
		p = e
		q = ag
		r = af
		s = k
		x = f
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G21
	if bp == bq {
		goto N
	}
	u = e
	o = 0
	an = b | 4
	ao = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	v = Fn9089(m, u, an, ao)
	a = m.M
	if o == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	az = 191
	if v == 0 {
		c = az
		goto a
	}
	aA = Fn9292(m, l0, v, b+28)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if aA == 1 {
		goto P
	}
	if aA != 0 {
		c = az
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
L:
	bo = m.Env.PyObject_GetAttr(m, G, ah)
	a = m.M
	n = bo
	goto M
N:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
R:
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
	u = H
	o = I
	an = b
	ao = 4
	goto O
P:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
}
func Fn9338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+104287, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn9085(m, aR+93190, 201, aR+1075)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+104287, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[189])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[190])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[190]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+951316+ak<<2)+1552))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	p = Fn9290(m, bb, ba+5105, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn9277(m, l3, R, b+64, b+96, l2, l, a0+93909)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn9277(m, l3, R, b+64, b+96, l2, l, aV+93909)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn9085(m, av+93190, 201, av+1075)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn9604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aG, b, aH, v, w, E, aI, aJ, h, p, aK, aL, aM, q, F int32
	var c, G, H, aN, x, aO, k, I, r, aP, aQ, aR, J, K, L, aS int32
	var aT, aU, N, O, e, aV, aW, y, z, P, Q, R, S, T, l, i int32
	var U, V, d, W, X, Y, Z, aX, aY, aa, aZ, ab, a0, ac, ad, ae int32
	var a1, af, ag, a2, a3, ah, a4, ai, aj, a5, ak, al, a6, am, a7, an int32
	var a8, ao, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, n, A, bj, f int32
	var ap, aq, ar, as, B, s, C, at, g, bk, bl, t, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, j, u, aE, aF, o int32
	var bm int64
	_, _, _ = aM, aR, bh
	D = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	aH = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	if l3 == D {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 3556
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 104833
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+104287, b+16)
	a = m.M
a:
	O = m.G1
	Fn9503(m, O+3546, 378, O+2801)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		o = j
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		o = j
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = j
	goto e
b:
	aD = m.G1
	Fn9503(m, aD+3546, 381, aD+2801)
	a = m.M
	j = 0
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bl, b+72, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if t == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		j = aA
		goto h
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	j = aC
	goto h
r:
	if 1073741823 < C {
		g = s
		goto c
	}
	at = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		g = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = s
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	s = d
	C = B
	goto r
d:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
i:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = m.G21
	if aV == aW {
		goto B
	}
	T = b + 76
	l = e
	i = 0
	U = -2147483648
C:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	d = Fn9495(m, l, T, U)
	a = m.M
	if i == V {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto u
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if d != 0 {
		goto D
	}
	f = 0
	goto d
E:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto v
	}
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, L, aT)
	a = m.M
	if aU != 0 {
		goto F
	}
	f = 0
	goto d
G:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
H:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[197])))
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[198])))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, x, aO)
	a = m.M
	if k == 0 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		e = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	e = k
	goto i
m:
	if l2 != 1 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	c = q
	goto k
n:
	aI = m.G1
	aJ = Fn9559(m, l3, l1+l2<<2, b+72, b+68, l2, v, aI+3556)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aJ < 0 {
		goto G
	}
	if l2 != 0 {
		c = h
		goto k
	}
	if h != 0 {
		c = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 3556
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 104833
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+104287, b+48)
	a = m.M
	goto a
z:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto n
v:
	N = Fn9505(m, x)
	a = m.M
	if N != 0 {
		e = N
		goto i
	}
	f = 0
	goto d
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
B:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
K:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto w
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	T = b + 72
	l = y
	i = z
	U = 1
	goto C
D:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G28
	if aX != aY {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G28
	if aa != aZ {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ab) {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = a0 * (1 - ab&3)
	if ac != 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		A = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	A = c
x:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	s = A
	C = bj
	goto r
f:
	if n == 0 {
		f = d
		goto d
	}
	A = n
	goto x
M:
	bi = m.Env.PyNumber_Or(m, d, c)
	a = m.M
	n = bi
	goto f
l:
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if ak == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	if al == 0 {
		goto g
	}
	a6 = m.G37
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if a6 != am {
		n = am
		goto f
	}
	a7 = m.G37
	an = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < an {
		goto g
	}
	a8 = m.G37
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ao
	if ao != 0 {
		goto g
	}
	a9 = m.G37
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 124
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	bf = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, be+104678, b)
	a = m.M
	f = d
	goto d
y:
	a4 = m.G28
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	if ai == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+60))
	if aj == 0 {
		goto l
	}
	a5 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	n = a5
	goto f
N:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a3&1 == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto P
	}
	g = d
	goto c
O:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ae) {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = a1 * (1 - ae&3)
	if af != 0 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag <= 1073741823 {
		goto R
	}
	g = d
	goto c
Q:
	a2 = m.Env.PyLong_FromSsize_t(m, af|ac)
	a = m.M
	n = a2
	goto f
R:
	B = ag + 1
	goto s
P:
	B = ah + 1
	goto s
}
func Fn10216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aG, b, aH, z, A, E, B, aI, aJ, i, r, aK, aL, aM, s int32
	var F, c, aN, G, aO, H, aP, t, aQ, aR, aS, I, J, aT, d, aU int32
	var K, L, aV, aW, aX, aY, N, u, O, P, Q, aZ, a0, v, a1, a2 int32
	var k, R, S, a3, T, a4, U, a5, a6, g, V, W, X, a7, Y, a8 int32
	var a9, Z, aa, ba, ab, bb, ac, bc, bd, f, be, ad, bf, ae, bg, bh int32
	var bi, bj, af, bk, ag, bl, ah, bm, bn, e, ai, aj, ak, bo, bp, w int32
	var al, C, am, an, ao, ap, aq, x, ar, as, at, au, av, aw, l, n int32
	var ax, o, p, ay, az, aA, aB, j, aC, h, y, aD, aE, aF, q int32
	var bq int64
	var br float64
	_, _ = aM, aS
	D = 0
	aG = m.G0
	b = aG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aH = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	if l3 == D {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+104287, b)
	a = m.M
a:
	aF = m.G1
	Fn10080(m, aF+49423, 249, aF+2360)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
k:
	if d != 0 {
		goto t
	}
	j = 250
b:
	aC = m.G1
	Fn10080(m, aC+49423, j, aC+2360)
	a = m.M
u:
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		q = h
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		q = h
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		q = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = h
	goto d
v:
	aT = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = aT
	goto k
w:
	if i == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	aN = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[201])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if H == 0 {
		goto v
	}
	aP = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = aP
	goto k
i:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
j:
	B = 0
	aI = m.G1
	aJ = Fn10172(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aI+49440, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ < B {
		goto w
	}
	if l2 != 0 {
		c = i
		goto f
	}
	if i != 0 {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 49440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+104287, b+32)
	a = m.M
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto j
t:
	aU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[202])))
	if d != K {
		goto z
	}
	u = 1
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if u == 0 {
		goto A
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	v = 251
	a1 = m.G6
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	k = Fn10092(m, a2, b+60, -2147483647)
	a = m.M
	if k == Q {
		j = v
		goto b
	}
	Fn10206(m, k, 0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		j = v
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	j = v
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if o == 0 {
		h = p
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		h = p
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		h = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
	goto e
c:
	ax = m.G1
	Fn10080(m, ax+49423, n, ax+2360)
	a = m.M
	o = l
	p = aa
	goto m
o:
	l = 0
	n = aw
	goto c
B:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	av = m.G1
	Fn10080(m, av+49423, 250, av+2360)
	a = m.M
	goto u
z:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G28
	if L == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
		u = aW & 1
		goto g
	}
	aX = m.G29
	if L == aX {
		br = *(*float64)(unsafe.Add(a, uint32(d)+8))
		u = base.F64_eq(br, float64(0))
		goto g
	}
	aY = m.Env.PyObject_RichCompare(m, d, K, int32(2))
	a = m.M
	N = Fn10203(m, aY)
	a = m.M
	if N < 0 {
		goto B
	}
	u = N
	goto g
A:
	a3 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[201])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if U == 0 {
		goto C
	}
	a5 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	g = a5
D:
	if g != 0 {
		goto E
	}
	j = 252
	goto b
C:
	a6 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	g = a6
	goto D
E:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[202])))
	X = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[201])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if Y == 0 {
		goto F
	}
	a8 = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, W)
	a = m.M
	Z = a8
G:
	aa = 0
	if aa <= Z {
		goto H
	}
	aw = 253
	goto o
F:
	a9 = m.Env.PyObject_SetAttr(m, c, X, W)
	a = m.M
	Z = a9
	goto G
H:
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[203])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ac == 0 {
		goto I
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = bc
J:
	if f != 0 {
		goto K
	}
	aw = 254
	goto o
I:
	bd = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = bd
	goto J
K:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[203])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ae == 0 {
		goto L
	}
	bg = m.G5
	bh = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, bg)
	a = m.M
	af = bh
M:
	if 0 <= af {
		goto N
	}
	l = f
	n = 255
	goto c
L:
	bi = m.G5
	bj = m.Env.PyObject_SetAttr(m, c, ad, bi)
	a = m.M
	af = bj
	goto M
N:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[204])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto O
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	e = bm
P:
	ai = 256
	if e == 0 {
		l = f
		n = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
Q:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	w = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto h
	}
	C = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		an = C
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto h
	}
	an = am
R:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if w == 0 {
		l = f
		n = ai
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x != 0 {
		goto S
	}
	l = f
	n = 257
	goto c
O:
	bn = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	e = bn
	goto P
S:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
T:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = g
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = f
	o = f
	p = x
	goto m
}
func Fn10893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, aL, C, D, K, E, aM, aN, n, v, aO, aP, aQ, w int32
	var L, c, aR, N, aS, O, aT, x, aU, aV, aW, P, Q, aX, d, F int32
	var y, aY, aZ, a0, a1, R, S, T, U, V, a2, W, a3, X, a4, a5 int32
	var r, G, Y, Z, a6, aa, a7, H, a8, s, ab, ac, a9, ba, bb, ad int32
	var f, bc, bd, be, ae, af, ag, e, ah, ai, bf, bg, bh, bi, aj, ak int32
	var al, am, an, bj, ao, bk, ap, bl, bm, g, t, bn, aq, bo, ar, bp int32
	var bq, o, p, as, at, au, av, br, aw, bs, ax, bt, bu, q, z, ay int32
	var az, aA, aB, bv, aC, bw, aD, bx, by, I, A, aE, aF, h, i, j int32
	var k, aG, l, B, aH, aI, aJ, u int32
	var bz int64
	_, _ = aQ, aW
	J = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aL = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == J {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 42484
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 104833
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, x+104287, b)
	a = m.M
b:
	aJ = m.G1
	Fn10711(m, aJ+42416, 323, aJ+2414)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
i:
	F = 324
	y = 0
	if d == y {
		A = F
		goto d
	}
	aY = m.G9
	if d == aY {
		goto j
	}
	aZ = m.G10
	if d == aZ {
		goto j
	}
	a0 = m.G5
	if d != a0 {
		goto y
	}
j:
	a1 = m.G9
	T = base.B2i32(d == a1)
z:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if T != 0 {
		goto A
	}
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[208])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto B
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	r = a4
C:
	G = 0
	if r == G {
		h = G
		i = G
		j = F
		k = y
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	a6 = m.G5
	if r == a6 {
		goto m
	}
	aa = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[210])))
	H = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[211])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if s == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		f = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
	f = s
n:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[212])))
	be = m.Env.PyObject_GetOptionalAttr(m, c, bd, b+64)
	a = m.M
	if be != 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
F:
	e = f
G:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bf = m.G9
	if e == bf {
		goto p
	}
	bg = m.G10
	if e == bg {
		goto p
	}
	bh = m.G5
	if e != bh {
		goto H
	}
p:
	bi = m.G9
	al = base.B2i32(e == bi)
I:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if al == 0 {
		goto m
	}
A:
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[209])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ap == 0 {
		goto J
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	g = bl
K:
	t = 326
	if g == 0 {
		A = t
		goto d
	}
	bn = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[213])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ar == 0 {
		goto L
	}
	bp = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bp
M:
	if o == 0 {
		aE = g
		aF = t
		goto r
	}
	p = Fn10873(m, g, o)
	a = m.M
	if p != 0 {
		goto N
	}
	h = g
	i = 0
	j = t
	k = o
a:
	Fn10673(m, k)
	a = m.M
	Fn10673(m, h)
	a = m.M
	Fn10673(m, i)
	a = m.M
	aG = m.G1
	Fn10711(m, aG+42416, j, aG+2414)
	a = m.M
	l = 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = l
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aH {
		u = l
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aI != 0 {
		u = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = l
	goto c
O:
	aX = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = aX
	goto i
P:
	if n == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
f:
	aR = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[208])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if O == 0 {
		goto O
	}
	aT = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aT
	goto i
g:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	c = w
	goto f
h:
	E = 0
	aM = m.G1
	aN = Fn10842(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aM+42484, E)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN < E {
		goto P
	}
	if l2 != 0 {
		c = n
		goto f
	}
	if n != 0 {
		c = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 42484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104833
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, v+104287, b+32)
	a = m.M
	goto b
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
r:
	h = aE
	i = 0
	j = aF
	k = y
	goto a
d:
	aE = 0
	aF = A
	goto r
y:
	R = 0
	S = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R <= S {
		T = S
		goto z
	}
	h = R
	i = 0
	j = F
	k = d
	goto a
s:
	A = 325
	goto d
m:
	bv = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[209])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if aD == 0 {
		goto S
	}
	bx = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	I = bx
T:
	if I != 0 {
		l = I
		goto e
	}
	A = 328
	goto d
B:
	a5 = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	r = a5
	goto C
D:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto U
	}
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ac, ba)
	a = m.M
	if bb == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ad = Fn10718(m, H)
	a = m.M
	if ad == 0 {
		goto s
	}
	f = ad
	goto n
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af != 0 {
		e = af
		goto G
	}
	ag = 0
	h = ag
	i = ag
	j = 325
	k = f
	goto a
H:
	aj = 0
	ak = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aj <= ak {
		al = ak
		goto I
	}
	h = e
	i = aj
	j = 325
	k = 0
	goto a
J:
	bm = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	g = bm
	goto K
L:
	bq = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = bq
	goto M
N:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	br = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[208])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ax == 0 {
		goto V
	}
	bt = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	q = bt
W:
	if q != 0 {
		goto X
	}
	h = 0
	i = p
	j = t
	k = y
	goto a
V:
	bu = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	q = bu
	goto W
X:
	z = Fn10873(m, p, q)
	a = m.M
	if z == 0 {
		h = 0
		i = p
		j = t
		k = q
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		l = z
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		l = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = z
	goto e
S:
	by = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	I = by
	goto T
}
