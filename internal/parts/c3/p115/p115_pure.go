//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p114"
	"unsafe"
)

func Fn457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, A+99579, b)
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
	Fn265(m, aR+85849, 608, aR+1573)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 20997
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, E+99579, b+32)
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
	a0 = Fn393(m, l3, W, b+56, N, b+72, l2, z, aZ+86133, N)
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
	aV = Fn393(m, l3, W, b+56, J, b+72, l2, z, aU+86133, J)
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
	Fn235(m, n)
	a = m.M
	Fn235(m, l)
	a = m.M
	Fn235(m, o)
	a = m.M
	Fn235(m, p)
	a = m.M
	aH = m.G1
	Fn265(m, aH+85849, 609, aH+1573)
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
	a8 = m.G18
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ai, a9)
	a = m.M
	if ba == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aj = Fn268(m, R)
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
func Fn1240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+99579, b)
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
	Fn942(m, aH+91752, 772, aH+1742)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, w+99579, b+32)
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
	Fn942(m, ay+91752, 774, ay+1742)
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
	aQ = Fn1153(m, l3, K, b+64, b+56, l2, p, aP+91776)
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
	aL = Fn1153(m, l3, K, b+64, b+56, l2, p, aK+91776)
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
	a0 = m.G14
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
	a1 = m.G12
	if H != a1 {
		goto S
	}
	a2 = m.G12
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
	a5 = m.G34
	if H == a5 {
		a6 = m.G34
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
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 20997
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+99579, b+32)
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
	Fn942(m, aD+73625, 998, aD+1742)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 20997
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, s+99579, b+64)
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
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, aT+58385, b)
	a = m.M
y:
	au = m.G1
	Fn942(m, au+73625, 999, au+1742)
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
	aM = Fn1153(m, l3, F, b+88, b+104, l2, q, aL+76841)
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
	aH = Fn1153(m, l3, F, b+88, b+104, l2, q, aG+76841)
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
	Fn942(m, at+73625, o, at+1742)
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
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+58385, b+16)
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
func Fn1324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, v, aJ, w, H, aK, aL, f, aM, I, aN, J, x, K, aO int32
	var L, aP, N, y, O, aQ, P, aR, Q, z, R, aS, S, aT, T, aU int32
	var d, aV, U, aW, V, aX, W, aY, i, l, aZ, a0, a1, X, Y, n int32
	var Z, aa, o, ab, ac, p, ad, ae, af, A, B, C, D, c, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, ag, be, E, bf, j, ah int32
	var ai, bg, bh, bi, aj, g, h, ak, bj, al, bk, bl, F, bm, bn, am int32
	var bo, an, bp, bq, br, bs, G, ao, ap, aq, ar, as, at, au, av, q int32
	var aw, ax, ay, e, r, az, aA, s, aB, aC, t, aD, aE, u, aF, aG int32
	var k int32
	var aH, bt, bu int64
	_ = a1
	aI = m.G0
	b = aI - 80
	m.G0 = b
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	v = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	bt = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w <= -1 {
		goto a
	}
	if w == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	H = 0
	aK = m.G1
	aL = Fn1153(m, l3, l1+l2<<2, b+32, b+64, H, w, aK+49312)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL < H {
		goto t
	}
	if f != 0 {
		x = f
		goto u
	}
	aM = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < I {
		goto v
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	x = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K != 0 {
		y = K
		goto w
	}
	aO = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < L {
		goto x
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = L + 1
x:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	y = N
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		z = O
		goto y
	}
	aQ = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < P {
		goto z
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = P + 1
z:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	z = Q
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		A = y
		B = x
		C = R
		D = z
		goto n
	}
	aS = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < S {
		goto A
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = S + 1
A:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	A = y
	B = x
	C = T
	D = z
n:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto B
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
	a4 = m.Env.PyDict_SetItem(m, c, a3, B)
	a = m.M
	if a4 < 0 {
		goto c
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[26])))
	a7 = m.Env.PyDict_SetItem(m, c, a6, A)
	a = m.M
	if a7 < 0 {
		goto c
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[27])))
	ba = m.Env.PyDict_SetItem(m, c, a9, D)
	a = m.M
	if ba < 0 {
		goto c
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[28])))
	bd = m.Env.PyDict_SetItem(m, c, bc, C)
	a = m.M
	if bd < 0 {
		goto c
	}
	ag = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
	E = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30])))
	bf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, be, E, bf)
	a = m.M
	if j == 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		g = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
	g = j
o:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ak = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	al = b + 32 | 4
	bk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[32])))
	bl = m.G8
	F = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if bk != F {
		goto E
	}
	am = 24
F:
	bo = m.G8
	an = *(*int32)(unsafe.Add(a, uint32(bo+am)))
	if an == 0 {
		goto p
	}
	bp = m.G8
	bq = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, bp, al, -2147483645, 0)
	a = m.M
	G = bq
G:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if G == 0 {
		goto b
	}
	q = G
H:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		e = q
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		k = e
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		k = e
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		k = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
e:
	m.G0 = b + 80
	return k
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if n == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	af = m.G1
	Fn942(m, af+49294, 1204, af+1742)
	a = m.M
	k = 0
	goto e
t:
	if f == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49312
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, l+99579, b)
	a = m.M
	goto a
l:
	if l2 != 0 {
		goto m
	}
	aU = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d < 1073741824 {
		goto I
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
J:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
K:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
r:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	A = i
	B = i
	C = i
	D = i
	goto n
L:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if d == 1073741821 {
		goto r
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = d + 4
	goto r
M:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	if d < 1073741822 {
		goto L
	}
	goto K
I:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	if d != 1073741823 {
		goto M
	}
	goto J
B:
	ay = m.G1
	Fn942(m, ay+49294, 1212, ay+1742)
	a = m.M
	e = 0
	goto d
b:
	av = m.G1
	Fn942(m, av+49294, 1213, av+1742)
	a = m.M
	q = 0
	goto H
D:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	as = m.G1
	Fn942(m, as+49294, 1212, as+1742)
	a = m.M
	e = 0
	goto d
C:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto N
	}
	bg = m.G18
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ai, bh)
	a = m.M
	if bi == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aj = Fn945(m, E)
	a = m.M
	if aj == 0 {
		goto b
	}
	g = aj
	goto o
p:
	br = m.G8
	bs = m.Env.PyObject_VectorcallDict(m, br, al, int32(-2147483645), int32(0))
	a = m.M
	G = bs
	goto G
E:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if bm&8 == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)+28))
	am = bn
	goto F
}
func Fn2498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 67855
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+99579, b)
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
	Fn2362(m, W+67829, 436, W+2486)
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
	Fn2362(m, aB+67829, j, aB+2486)
	a = m.M
	w = i
	o = 0
	goto o
d:
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[37])))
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
	bj = m.G23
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
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	k = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[39])))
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
	aZ = m.G34
	if E == aZ {
		goto f
	}
	a0 = m.G12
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
	l = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[35])))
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
	t = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35])))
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
	aL = Fn2467(m, l3, l1+l2<<2, b+64, B, b+56, l2, z, aK+67855, B)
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
	q = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 67855
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, r+99579, b+32)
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
	a1 = m.G14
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
	bf = m.G18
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
	ah = Fn2378(m, G)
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
func Fn2562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, w, aP, x, y, K, z, aQ, aR, L, aS, N, aT, O, A int32
	var P, aU, Q, aV, R, B, S, aW, T, aX, U, C, aY, k, aZ, a0 int32
	var a1, l, V, W, D, X, a2, g, a3, Y, a4, Z, a5, n, E, F int32
	var G, aa, a6, a7, H, a8, h, ab, o, a9, ba, bb, p, ac, ad, q int32
	var ae, af, r, ag, ah, ai, aj, bc, bd, be, ak, d, bf, bg, I, J int32
	var al, am, an, ao, c, e, ap, aq, ar, bh, f, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, i, s, aF, aG, t, aH, aI, u int32
	var aJ, aK, v, aL, aM, j int32
	var aN, bi, bj int64
	_, _ = a1, bb
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	w = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	bi = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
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
	switch l2 {
	case 0:
		goto p
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68542
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 100125
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+99579, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn2362(m, ai+68516, 3317, ai+2486)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		j = i
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		j = i
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = i
	goto c
a:
	aE = m.G1
	Fn2362(m, aE+68516, 3348, aE+2486)
	a = m.M
	i = 0
	goto q
k:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G23
	if bf == bg {
		goto x
	}
	c = 0
	e = d
	ap = b + 80 | 4
	aq = -2147483648
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	ar = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	f = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[44])))
	if f == 0 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
A:
	at = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if at == 0 {
		goto a
	}
	i = at
	goto q
B:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto C
	}
	bc = m.G18
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, aj, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	ak = Fn2378(m, H)
	a = m.M
	if ak == 0 {
		goto a
	}
	d = ak
	goto k
m:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	H = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if h == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		d = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	d = h
	goto k
o:
	if l2 != 1 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	a2 = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	if g < 1073741824 {
		goto E
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
F:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
t:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	E = n
	F = n
	G = n
	goto m
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
p:
	z = 0
	aQ = m.G1
	aR = Fn2467(m, l3, l1+l2<<2, b+80, z, b+64, l2, x, aQ+68542, z)
	a = m.M
	if aR < z {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L != 0 {
		A = L
		goto G
	}
	aS = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < N {
		goto H
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = N + 1
H:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	A = O
G:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		B = P
		goto I
	}
	aU = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Q {
		goto J
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q + 1
J:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	B = R
I:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S != 0 {
		C = S
		goto K
	}
	aW = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < T {
		goto L
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = T + 1
L:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	C = U
K:
	if l2 != 0 {
		E = A
		F = C
		G = B
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aY != 0 {
		E = A
		F = C
		G = B
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 68542
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, k+99579, b+32)
	a = m.M
	goto d
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	goto p
N:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if 1073741821 < g {
		goto t
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = g + 3
	goto t
E:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	if g != 1073741823 {
		goto N
	}
	goto F
x:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
O:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = am + 1
P:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	c = J
	e = I
	ap = b + 80
	aq = 1
	goto y
z:
	if c == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 30525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+99579, b)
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
	Fn2362(m, aL+30499, 4155, aL+2486)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 30525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+99579, b+32)
	a = m.M
	goto e
d:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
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
	bb = m.G23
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
	f = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[48])))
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
	aQ = Fn2467(m, l3, l1+l2<<2, b+80, D, b+64, l2, A, aP+30525, D)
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
	Fn2362(m, at+30499, 4182, at+2486)
	a = m.M
	h = 0
	goto D
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a7 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, Z, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn2378(m, I)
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
func Fn2577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 30571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+99579, b)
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
	Fn2362(m, aL+30545, 4271, aL+2486)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 30571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+99579, b+32)
	a = m.M
	goto e
d:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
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
	bb = m.G23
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
	f = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[48])))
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
	aQ = Fn2467(m, l3, l1+l2<<2, b+80, D, b+64, l2, A, aP+30571, D)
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
	Fn2362(m, at+30545, 4306, at+2486)
	a = m.M
	h = 0
	goto D
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a7 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, Z, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn2378(m, I)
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
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aK, b, c, J, aL, p, K, y, L, z, N, aM, aN, A, O int32
	var B, P, q, aO, aP, aQ, aR, aS, Q, C, D, R, aT, S, T, E int32
	var f, g, aU, aV, aW, aX, U, V, aY, aZ, a0, F, a1, k, W, X int32
	var a2, a3, a4, Y, d, e, Z, aa, a5, a6, a7, G, a8, a9, ba, bb int32
	var bc, bd, ab, ac, be, bf, H, I, ad, ae, af, ag, ah, l, h, ai int32
	var aj, ak, al, am, an, ao, ap, i, j, aq, ar, as, at, au, av, aw int32
	var r, s, ax, ay, t, az, aA, aB, aC, n, u, bg, bh, bi, v, aD int32
	var aE, w, aF, aG, aH, aI, aJ, o int32
	var bj int64
	_, _ = aQ, bi
	x = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == x {
		o = x
		goto c
	}
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 36878
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+99579, b)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aJ = m.G1
	Fn2362(m, aJ+36852, 5063, aJ+2486)
	a = m.M
	o = x
c:
	m.G0 = b + 80
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 36878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+99579, b+32)
	a = m.M
	goto d
z:
	n = f + 2
	goto b
A:
	n = f + 3
	goto b
f:
	V = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[51])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a0, F, a1)
	a = m.M
	if k == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	d = k
o:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto C
	}
	Z = 0
	i = Z
	j = Z
p:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if j == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	aw = m.G1
	Fn2362(m, aw+36852, 5065, aw+2486)
	a = m.M
	r = 0
D:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aB {
		o = r
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		o = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = r
	goto c
r:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto E
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
F:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto F
	}
	E = S
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
G:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU == 0 {
		n = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aV != 0 {
		goto H
	}
	n = f + 1
	goto b
w:
	aR = m.G1
	aS = Fn2467(m, l3, K, b+56, c, b+72, l2, p, aR+36878, 1)
	a = m.M
	if aS < 0 {
		goto d
	}
	goto r
l:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aM = m.G1
	aN = Fn2467(m, l3, K, b+56, c, b+72, l2, p, aM+36878, 1)
	a = m.M
	if aN < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto m
H:
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aW == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aX == 0 {
		goto A
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto G
	}
	goto f
B:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto M
	}
	a2 = m.G18
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, X, a3)
	a = m.M
	if a4 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Y = Fn2378(m, F)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto o
C:
	aa = 0
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[52])))
	a7 = m.Env.PyDict_SetItem(m, e, a6, aY)
	a = m.M
	if !(aa <= a7) {
		i = e
		j = aa
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+84))
	a9 = m.G33
	if G == a9 {
		goto s
	}
	if a8&536870912 != 0 {
		goto s
	}
	ba = m.G33
	bb = m.Env.PyType_IsSubtype(m, G, ba)
	a = m.M
	if bb == 0 {
		goto N
	}
s:
	bc = Fn2595(m, e, c)
	a = m.M
	ab = bc
O:
	ac = 0
	if ac <= ab {
		goto P
	}
	i = ac
	j = e
	goto p
N:
	bd = Fn2596(m, e, c)
	a = m.M
	ab = bd
	goto O
P:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G23
	if be == bf {
		goto Q
	}
	ah = b + 60
	l = d
	h = 0
	ai = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = m.Env.PyObject_VectorcallDict(m, l, ah, ai, e)
	a = m.M
	if h == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if aj != 0 {
		r = aj
		goto D
	}
	goto a
Q:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ah = b + 56
	l = H
	h = I
	ai = 2
	goto R
}
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+99579, b)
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
	Fn2794(m, aH+48046, 2117, aH+779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 20997
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, v+99579, b+32)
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
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[55])))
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
	h = Fn2992(m, f, l, 1)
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
	Fn2794(m, ay+48046, d, ay+779)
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
	aQ = Fn2901(m, l3, H, b+56, b+72, l2, s, aP+48604)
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
	aL = Fn2901(m, l3, H, b+56, b+72, l2, s, aK+48604)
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
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[55])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[56])))
	if a5 == 0 {
		goto r
	}
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[57])))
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
	bb = m.G37
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	an = 0
	Fn2831(m, bc, an, an)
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
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[57])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[58])))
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
func Fn3820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aG, b, G, w, x, H, y, I, z, J, aH, aI, K, aJ, L int32
	var aK, N, l, aL, A, aM, n, O, B, C, P, D, Q, aN, R, aO int32
	var S, i, aP, T, U, aQ, aR, aS, g, aT, V, j, f, aU, W, aV int32
	var aW, c, X, aX, aY, k, Y, E, Z, aa, ab, aZ, ac, a0, ad, a1 int32
	var a2, e, a3, ae, a4, af, a5, a6, d, o, ag, ah, a7, a8, ai, aj int32
	var F, ak, al, am, an, ao, p, ap, aq, ar, h, as, at, au, av, aw int32
	var ax, ay, q, a9, ba, bb, r, az, aA, s, aB, aC, t, aD, aE, aF int32
	var u int32
	var bc, bd int64
	_, _, _ = aP, aS, bb
	v = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == v {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 9686
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 20997
	aP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	T = i + 4790
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 2 {
		goto y
	}
	U = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, i+99579, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aF = m.G1
	Fn3764(m, aF+9618, 69, aF+1116)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 9686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 20997
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, q+99579, b+32)
	a = m.M
	goto d
a:
	aT = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[61])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if W == 0 {
		goto A
	}
	aV = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	c = aV
B:
	if c == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto h
	}
	E = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		aa = E
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
D:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if k == 0 {
		goto q
	}
	aZ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[61])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ad == 0 {
		goto E
	}
	a1 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	e = a1
F:
	if e == 0 {
		goto b
	}
	a3 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[63])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if af == 0 {
		goto G
	}
	a5 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	d = a5
H:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto I
	}
	if 1073741823 < o {
		goto r
	}
	ag = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ai = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	F = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		al = F
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
K:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if ai == 0 {
		goto b
	}
	p = ai
L:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		h = p
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		h = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = p
j:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if j == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		u = h
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		u = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = h
	goto g
l:
	switch l2 + -2 {
	case 0:
		B = v
		goto t
	case 1:
		goto M
	default:
		goto v
	}
m:
	aH = m.G1
	aI = Fn3804(m, l3, l1+l2<<2, b+64, b+80, l2, w, aH+9686)
	a = m.M
	if aI < 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K != 0 {
		l = K
		goto N
	}
	aJ = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < L {
		goto O
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = L + 1
O:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	l = N
N:
	if 1 < uint32(l2) {
		g = l
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aL == 0 {
		ay = l2
		goto p
	}
	A = l2 + 1
	if A == 2 {
		g = l
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+80+A<<2)))
	if aM == 0 {
		ay = A
		goto p
	}
	g = l
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto n
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto o
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	if B != 0 {
		g = B
		goto a
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto U
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
U:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	g = S
	goto a
M:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	B = n
	goto t
w:
	T = i + 5543
	goto x
y:
	U = 2
	goto z
A:
	aW = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	c = aW
	goto B
q:
	ar = m.G1
	Fn3764(m, ar+9618, 70, ar+1116)
	a = m.M
	h = 0
	goto j
E:
	a2 = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	e = a2
	goto F
b:
	ao = m.G1
	Fn3764(m, ao+9618, 71, ao+1116)
	a = m.M
	p = 0
	goto L
G:
	a6 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	d = a6
	goto H
I:
	if 1073741823 < o {
		goto b
	}
	an = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn3823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, r, ao, s, t, D, u, E, v, F, w, G, ap, aq, H int32
	var ar, I, as, J, c, at, x, au, y, av, g, K, z, A, L, B int32
	var N, h, O, aw, P, ax, Q, d, ay, R, S, az, aA, aB, e, aC int32
	var f, i, aD, aE, T, U, V, W, j, X, Y, k, Z, aa, ab, ac int32
	var C, l, aF, aG, aH, n, ad, ae, o, af, ag, p, ah, ai, q, aj int32
	var ak, al int32
	var am, aI, aJ int64
	_, _, _ = ay, aB, aH
	an = m.G0
	b = an - 112
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	r = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	aI = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 30247
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 20997
	ay = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto u
	}
	R = d + 4790
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 3 {
		goto w
	}
	S = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, d+99579, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	al = m.G1
	Fn3764(m, al+30150, 99, al+1116)
	a = m.M
g:
	m.G0 = b + 112
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 30247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, l+99579, b+32)
	a = m.M
	goto c
q:
	aD = m.G59
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	T = 0
	Fn3808(m, aE, T)
	a = m.M
	U = m.G1
	Fn3764(m, U+30150, 120, U+1116)
	a = m.M
	if f == T {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto g
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = aC
	i = e
	goto q
l:
	switch l2 + -3 {
	case 0:
		z = 0
		goto r
	case 1:
		goto y
	default:
		goto t
	}
m:
	ap = m.G1
	aq = Fn3804(m, l3, l1+l2<<2, b+64, b+96, l2, s, ap+30247)
	a = m.M
	if aq < 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H != 0 {
		c = H
		goto z
	}
	ar = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < I {
		goto A
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = I + 1
A:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	c = J
z:
	if 2 < uint32(l2) {
		e = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if at != 0 {
		goto B
	}
	C = l2
	goto h
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto n
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto o
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto p
B:
	x = l2 + 1
	if x == 3 {
		e = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+96+x<<2)))
	if au == 0 {
		C = x
		goto h
	}
	y = l2 + 2
	if y == 3 {
		e = c
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+96+y<<2)))
	if av == 0 {
		C = y
		goto h
	}
	e = c
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	if z != 0 {
		f = h
		i = z
		goto q
	}
	aw = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < P {
		goto J
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = P + 1
J:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	e = Q
	goto a
y:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	z = g
	goto r
u:
	R = d + 5543
	goto v
w:
	S = 3
	goto x
}
func Fn4286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 65295
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 20997
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, l+99579, b+16)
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
	Fn4056(m, aM+65281, 856, aM+2134)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 65295
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 20997
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, r+99579, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 65232
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, al+54049, b)
	a = m.M
x:
	az = m.G1
	Fn4056(m, az+65281, 857, az+2134)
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
	aS = Fn4201(m, W, b+96, z, b+92, aR+65295)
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
	aV = Fn4202(m, l3, b+96, b+80, l2, k, aU+65295, 1)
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
	bc = m.G23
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
	au = Fn4081(m, g, as, ar, at)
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
func Fn4452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bi = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 41655
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 100125
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+99579, b)
	a = m.M
a:
	aK = m.G1
	Fn4354(m, aK+41648, 62, aK+2151)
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
	Fn4354(m, aF+41648, 65, aF+2151)
	a = m.M
	w = 0
	goto l
m:
	g = 0
	goto d
e:
	aE = m.G1
	Fn4354(m, aE+41648, 64, aE+2151)
	a = m.M
	goto m
f:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[73])))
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
	a5 = m.G23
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
	n = Fn4353(m, l, Z, aa)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[71])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[71])))
	F = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[75])))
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
	bh = m.G23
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
	at = Fn4353(m, q, ar, as)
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
	aX = m.G18
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Q, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	R = Fn4357(m, B)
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
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[71])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[72])))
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
	aO = Fn4438(m, l3, l1+l2<<2, b+64, b+60, l2, y, aN+41655)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 41655
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 100125
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+99579, b+32)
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
	Fn4354(m, aD+41648, 64, aD+2151)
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
	a8 = m.G18
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ah, a9)
	a = m.M
	if ba == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn4357(m, E)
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
	bd = m.G18
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, al, be)
	a = m.M
	if bf == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn4357(m, F)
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
func Fn4456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bi = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 8892
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 100125
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+99579, b)
	a = m.M
a:
	aK = m.G1
	Fn4354(m, aK+8885, 82, aK+2151)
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
	Fn4354(m, aF+8885, 85, aF+2151)
	a = m.M
	w = 0
	goto l
m:
	g = 0
	goto d
e:
	aE = m.G1
	Fn4354(m, aE+8885, 84, aE+2151)
	a = m.M
	goto m
f:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[77])))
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
	a5 = m.G23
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
	n = Fn4353(m, l, Z, aa)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[71])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[71])))
	F = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[78])))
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
	bh = m.G23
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
	at = Fn4353(m, q, ar, as)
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
	aX = m.G18
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Q, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	R = Fn4357(m, B)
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
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[71])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[72])))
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
	aO = Fn4438(m, l3, l1+l2<<2, b+64, b+60, l2, y, aN+8892)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 8892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 100125
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+99579, b+32)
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
	Fn4354(m, aD+8885, 84, aD+2151)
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
	a8 = m.G18
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ah, a9)
	a = m.M
	if ba == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn4357(m, E)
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
	bd = m.G18
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, al, be)
	a = m.M
	if bf == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn4357(m, F)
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
func Fn4610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, p, J, y, K, z, L, aM, aN, A, N, B, O int32
	var q, aO, aP, aQ, aR, aS, P, C, D, Q, aT, R, S, E, e, f int32
	var aU, aV, aW, aX, T, U, aY, g, aZ, F, a0, j, V, W, a1, a2 int32
	var a3, X, d, a4, Y, a5, Z, a6, a7, c, r, aa, ab, ac, a8, a9 int32
	var k, ad, ae, ba, bb, G, H, af, ag, ah, ai, h, aj, l, ak, s int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var i, t, aB, aC, u, aD, aE, n, v, bc, bd, be, w, aF, aG, x int32
	var aH, aI, aJ, o int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 58141
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+99579, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aJ = m.G1
	Fn4474(m, aJ+58127, 547, aJ+858)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 58141
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 20997
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+99579, b+32)
	a = m.M
	goto c
y:
	n = e + 2
	goto b
z:
	n = e + 3
	goto b
f:
	U = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[81])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, F, a0)
	a = m.M
	if j == 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	d = j
l:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[83])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto B
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	c = a6
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto D
	}
	if 1073741823 < r {
		goto m
	}
	aa = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, a9, b+64, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if k == 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G23
	if ba == bb {
		goto G
	}
	h = 0
	aj = b + 68
	l = c
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	s = Fn4480(m, l, aj, ak)
	a = m.M
	if h == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if s == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		goto r
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		o = i
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		o = i
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		o = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = i
	goto e
s:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto I
	}
	C = l2
	D = b + 56 + l2<<2
	Q = P
J:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto J
	}
	E = R
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
K:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		n = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto L
	}
	n = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn4553(m, l3, J, b+64, b+56, l2, p, aR+58141)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto s
j:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aM = m.G1
	aN = Fn4553(m, l3, J, b+64, b+56, l2, p, aM+58141)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
L:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto z
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto K
	}
	goto f
a:
	aA = m.G1
	Fn4474(m, aA+58127, 548, aA+858)
	a = m.M
	i = 0
	goto r
A:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto Q
	}
	a1 = m.G18
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, W, a2)
	a = m.M
	if a3 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	X = Fn4498(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	d = X
	goto l
B:
	a7 = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	c = a7
	goto C
t:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto a
	}
	az = c
	goto t
D:
	if 1073741823 < r {
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		az = d
		goto t
	}
	goto a
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	h = H
	aj = b + 64
	l = G
	ak = 3
	goto H
}
func Fn4612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, p, J, y, K, z, L, aM, aN, A, N, B, O int32
	var q, aO, aP, aQ, aR, aS, P, C, D, Q, aT, R, S, E, e, f int32
	var aU, aV, aW, aX, T, U, aY, g, aZ, F, a0, j, V, W, a1, a2 int32
	var a3, X, d, a4, Y, a5, Z, a6, a7, c, r, aa, ab, ac, a8, a9 int32
	var k, ad, ae, ba, bb, G, H, af, ag, ah, ai, h, aj, l, ak, s int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var i, t, aB, aC, u, aD, aE, n, v, bc, bd, be, w, aF, aG, x int32
	var aH, aI, aJ, o int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 58141
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+99579, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aJ = m.G1
	Fn4474(m, aJ+58127, 552, aJ+858)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 58141
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 20997
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+99579, b+32)
	a = m.M
	goto c
y:
	n = e + 2
	goto b
z:
	n = e + 3
	goto b
f:
	U = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[81])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, F, a0)
	a = m.M
	if j == 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	d = j
l:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto B
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	c = a6
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto D
	}
	if 1073741823 < r {
		goto m
	}
	aa = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, a9, b+64, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if k == 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G23
	if ba == bb {
		goto G
	}
	h = 0
	aj = b + 68
	l = c
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	s = Fn4480(m, l, aj, ak)
	a = m.M
	if h == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if s == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		goto r
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		o = i
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		o = i
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		o = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = i
	goto e
s:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto I
	}
	C = l2
	D = b + 56 + l2<<2
	Q = P
J:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto J
	}
	E = R
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
K:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		n = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto L
	}
	n = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn4553(m, l3, J, b+64, b+56, l2, p, aR+58141)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto s
j:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aM = m.G1
	aN = Fn4553(m, l3, J, b+64, b+56, l2, p, aM+58141)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
L:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto z
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto K
	}
	goto f
a:
	aA = m.G1
	Fn4474(m, aA+58127, 553, aA+858)
	a = m.M
	i = 0
	goto r
A:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto Q
	}
	a1 = m.G18
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, W, a2)
	a = m.M
	if a3 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	X = Fn4498(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	d = X
	goto l
B:
	a7 = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	c = a7
	goto C
t:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto a
	}
	az = c
	goto t
D:
	if 1073741823 < r {
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		az = d
		goto t
	}
	goto a
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	h = H
	aj = b + 64
	l = G
	ak = 3
	goto H
}
func Fn5173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bb = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6726
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 20997
	aX = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	Z = h + 4790
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 3 {
		goto B
	}
	aa = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, h+99579, b)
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
	Fn5072(m, aK+6693, 98, aK+1422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 6726
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, o+99579, b+32)
	a = m.M
	goto d
a:
	a1 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[89])))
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
	e = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[90])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[91])))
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
	aP = Fn5159(m, l3, l1+l2<<2, b+64, A, b+96, l2, v, aO+6726, A)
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
	Z = h + 5543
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
	Fn5072(m, at+6693, 99, at+1422)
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
func Fn5174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bb = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5023
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 20997
	aX = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	Z = h + 4790
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 3 {
		goto B
	}
	aa = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, h+99579, b)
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
	Fn5072(m, aK+4990, 101, aK+1422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 5023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, o+99579, b+32)
	a = m.M
	goto d
a:
	a1 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[89])))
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
	e = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[90])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[95])))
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
	aP = Fn5159(m, l3, l1+l2<<2, b+64, A, b+96, l2, v, aO+5023, A)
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
	Z = h + 5543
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
	Fn5072(m, at+4990, 102, at+1422)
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
func Fn6453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[98])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+99579, b)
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
	Fn6339(m, aQ+89555, 149, aQ+1169)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+99579, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[100])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 68 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[100]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+890484+aj<<2)+900))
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
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	p = Fn6455(m, ba, a9+3435, bb, c, bc, bd, be)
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
	a0 = Fn6448(m, l3, Q, b+64, b+96, l2, k, aZ+89794)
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
	aV = Fn6448(m, l3, Q, b+64, b+96, l2, k, aU+89794)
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
	Fn6339(m, au+89555, 149, au+1169)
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
func Fn6795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+99579, b)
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
	Fn6649(m, aR+88869, 102, aR+1841)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+99579, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[109])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[110])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[110]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+892308+ak<<2)+1072))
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
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	p = Fn6788(m, bb, ba+3618, bc, c, bd, be, bf)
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
	a1 = Fn6781(m, l3, R, b+64, b+96, l2, l, a0+89794)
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
	aW = Fn6781(m, l3, R, b+64, b+96, l2, l, aV+89794)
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
	Fn6649(m, av+88869, 102, av+1841)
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
func Fn7617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+99579, b)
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
	Fn7374(m, aR+89317, 168, aR+1651)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+99579, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[119])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[120])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[120]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+897476+ak<<2)+2368))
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
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	p = Fn7611(m, bb, ba+4064, bc, c, bd, be, bf)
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
	a1 = Fn7584(m, l3, R, b+64, b+96, l2, l, a0+89794)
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
	aW = Fn7584(m, l3, R, b+64, b+96, l2, l, aV+89794)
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
	Fn7374(m, av+89317, 168, av+1651)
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
func Fn7628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+99579, b)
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
	Fn7374(m, aQ+89228, 264, aQ+1651)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+99579, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[126])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[127])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 68 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[127]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+897476+aj<<2)+2476))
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
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	p = Fn7611(m, ba, a9+4067, bb, c, bc, bd, be)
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
	a0 = Fn7584(m, l3, Q, b+64, b+96, l2, k, aZ+89794)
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
	aV = Fn7584(m, l3, Q, b+64, b+96, l2, k, aU+89794)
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
	Fn7374(m, au+89228, 264, au+1651)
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
func Fn7650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+99579, b)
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
	Fn7374(m, aQ+89275, 368, aQ+1651)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+99579, b+32)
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
	if a6 != 148 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+897476+aj<<2)+2548))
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
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	p = Fn7611(m, ba, a9+4069, bb, c, bc, bd, be)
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
	a0 = Fn7584(m, l3, Q, b+64, b+96, l2, k, aZ+89794)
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
	aV = Fn7584(m, l3, Q, b+64, b+96, l2, k, aU+89794)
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
	Fn7374(m, au+89275, 368, au+1651)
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
func Fn7962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aK, b, e, aL, aM, H, aN, aO, aP, I, aQ, u, aR, l, J int32
	var K, aS, aT, aU, L, g, aV, aW, v, w, N, O, P, Q, h, f int32
	var R, S, aX, aY, aZ, a0, k, T, U, V, W, X, Y, Z, aa, s int32
	var d, ab, a1, a2, a3, ac, a4, a5, a6, ad, a7, a8, a9, ae, ba, bb int32
	var bc, n, bd, be, bf, bg, x, o, t, bh, bi, i, bj, bk, y, z int32
	var af, ag, ah, ai, aj, p, A, ak, bl, bm, j, al, am, bn, bo, B int32
	var C, an, ao, ap, aq, q, D, ar, as, bp, bq, br, r, at, au, av int32
	var aw, ax, E, ay, az, aA, aB, bs, aC, aD, aE, aF, F, aG, aH, c int32
	var bt, aI, bu, aJ int32
	G = 0
	aK = m.G0
	b = aK - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto s
	case 1:
		goto t
	default:
		aJ = G
	}
u:
	m.G0 = b + 32
	return aJ
i:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = bu
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7759(m, l0)
	a = m.M
	goto i
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto c
	}
	aI = m.G1
	Fn7955(m)
	a = m.M
	Fn7746(m, aI+33438, c, aI+2212)
	a = m.M
	goto c
v:
	if f == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	F = 79
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		c = F
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = F
	goto a
b:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		c = s
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = s
	goto a
w:
	Fn7769(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		goto c
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aB + 1
	goto c
f:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = m.G23
	if aV == aW {
		goto x
	}
	h = g
	f = 0
	R = b | 4
	S = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[136])))
	if k == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
z:
	U = m.Env.PyObject_Vectorcall(m, h, R, S, k)
	a = m.M
	if f == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if U != 0 {
		goto A
	}
	c = 79
	goto a
t:
	if l2 != 0 {
		goto d
	}
	c = 84
	goto a
s:
	aM = m.G5
	if l2 == aM {
		goto B
	}
	H = 78
	if l2 == 0 {
		c = H
		goto a
	}
	aN = m.G1
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+54604)
	a = m.M
	c = H
	goto a
B:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, u, aR)
	a = m.M
	if l == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		g = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	g = l
	goto f
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto l
	}
	aS = m.G18
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto D
	}
	c = 79
	goto a
l:
	L = Fn7753(m, u)
	a = m.M
	if L != 0 {
		g = L
		goto f
	}
	c = 79
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
x:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	h = v
	f = w
	R = b
	S = 2
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	s = 81
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = s
		goto a
	}
	ab = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[137])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[138])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	ac = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[139])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[140])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ad = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[141])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[142])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ae = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[143])))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[144])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	x = Fn7740(m, n+775992, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	t = 84
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[148])))
	i = Fn7743(m, bi)
	a = m.M
	if i == 0 {
		c = t
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G23
	if bj == bk {
		goto G
	}
	aj = b + 4
	p = i
	A = 0
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	j = Fn7744(m, p, aj, ak, 0)
	a = m.M
	Fn7707(m, A)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if j == 0 {
		c = t
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bo = m.G23
	if bn == bo {
		goto I
	}
	q = j
	D = 0
	ar = b | 4
	as = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	r = Fn7744(m, q, ar, as, 0)
	a = m.M
	Fn7707(m, D)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		c = t
		goto a
	}
	av = Fn7954(m, l0, r, b+28)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if av == 1 {
		goto w
	}
	if av != 0 {
		c = t
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
G:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
L:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aj = b
	p = y
	A = z
	ak = 3
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
N:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	q = B
	D = C
	ar = b
	as = 4
	goto J
}
func Fn8060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 39600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+99579, b)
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
	Fn7746(m, aS+39575, 666, aS+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 39600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+99579, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[152])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[153])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 84 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+901156+al<<2)+3116))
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
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	p = Fn7953(m, bc, bb+4305, bd, c, be, bf, bg)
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
	a2 = Fn7943(m, l3, S, b+64, J, b+96, l2, k, a1+39600, J)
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
	aX = Fn7943(m, l3, S, b+64, E, b+96, l2, k, aW+39600, E)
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
	Fn7746(m, aw+39575, 666, aw+2212)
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
func Fn8065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 33438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+99579, b)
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
	Fn7746(m, aS+33209, 699, aS+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 33438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+99579, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[158])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[159])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 72 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[159]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+901156+al<<2)+3188))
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
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	p = Fn7953(m, bc, bb+4307, bd, c, be, bf, bg)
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
	a2 = Fn7943(m, l3, S, b+64, J, b+96, l2, k, a1+33438, J)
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
	aX = Fn7943(m, l3, S, b+64, E, b+96, l2, k, aW+33438, E)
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
	Fn7746(m, aw+33209, 699, aw+2212)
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
func Fn8601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8365(m, l0)
	a = m.M
	goto i
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		goto c
	}
	Fn8559(m, 0)
	a = m.M
	aW = m.G1
	Fn8351(m, aW+52144, c, aW+1011)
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
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	B = 193
	bt = m.G6
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	w = Fn8355(m, bu, b+4, -2147483647)
	a = m.M
	if w == aH {
		c = B
		goto a
	}
	aI = 0
	Fn8388(m, w, aI, aI)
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
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+54604)
	a = m.M
	c = L
	goto a
z:
	a4 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[163])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[165])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[166])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[163])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[168])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[169])))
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
	bq = m.G23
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
	v = Fn8355(m, u, an, ao)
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
	aA = Fn8557(m, l0, v, b+28)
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
func Fn8603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+99579, b)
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
	Fn8351(m, aR+89183, 201, aR+1011)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+99579, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[173])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[174])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[174]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+906820+ak<<2)+1552))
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
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	p = Fn8555(m, bb, ba+4657, bc, c, bd, be, bf)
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
	a1 = Fn8542(m, l3, R, b+64, b+96, l2, l, a0+89794)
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
	aW = Fn8542(m, l3, R, b+64, b+96, l2, l, aV+89794)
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
	Fn8351(m, av+89183, 201, av+1011)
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
func Fn8869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bm = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[180])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 3402
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 100125
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+99579, b+16)
	a = m.M
a:
	O = m.G1
	Fn8768(m, O+3392, 378, O+2674)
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
	Fn8768(m, aD+3392, 381, aD+2674)
	a = m.M
	j = 0
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[183])))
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
	aW = m.G23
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
	d = Fn8760(m, l, T, U)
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
	aS = m.G18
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
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[182])))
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
	aJ = Fn8824(m, l3, l1+l2<<2, b+72, b+68, l2, v, aI+3402)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 3402
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 100125
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+99579, b+48)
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
	N = Fn8770(m, x)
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
	aY = m.G12
	if aX != aY {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G12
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
	a6 = m.G35
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if a6 != am {
		n = am
		goto f
	}
	a7 = m.G35
	an = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < an {
		goto g
	}
	a8 = m.G35
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ao
	if ao != 0 {
		goto g
	}
	a9 = m.G35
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
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, be+99970, b)
	a = m.M
	f = d
	goto d
y:
	a4 = m.G12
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
func Fn9669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aA, d, aB, y, z, P, aC, aD, f, s, aE, aF, aG, t, Q int32
	var c, R, aH, A, aI, l, S, u, aJ, aK, aL, T, U, V, aM, aN int32
	var aO, W, b, n, aP, X, aQ, aR, aS, B, aT, aU, aV, Y, aW, aX int32
	var aY, Z, aZ, o, C, a0, aa, D, ab, ac, ad, ae, p, af, E, F int32
	var G, a1, a2, H, ag, a3, I, a4, a5, a6, ah, a7, a8, a9, ba, bb int32
	var ai, bc, bd, be, aj, bf, ak, bg, v, J, w, bh, bi, bj, K, al int32
	var bk, x, bl, am, bm, bn, bo, an, bp, bq, br, bs, bt, bu, bv, ao int32
	var ap, q, aq, ar, bw, bx, g, as, e, at, au, L, av, N, aw, h int32
	var i, ax, ay, az, r int32
	var by int64
	var bz, bA, j, k float64
	_, _ = aG, aL
	O = 0
	aA = m.G0
	d = aA - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = O
	aB = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = by
	if l3 == O {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 91927
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u + 100125
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+99579, d)
	a = m.M
d:
	az = m.G1
	Fn9624(m, az+91921, 137, az+2087)
	a = m.M
	r = 0
e:
	m.G0 = d + 80
	return r
f:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		r = h
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = h
	goto e
h:
	Fn9613(m, L)
	a = m.M
	av = m.G1
	Fn9624(m, av+91921, 138, av+2087)
	a = m.M
	N = 0
	aw = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aw == N {
		r = N
		goto e
	}
	h = N
	i = aw
	goto f
o:
	L = 0
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G34
	if n != aP {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = m.G34
	if X != aQ {
		goto u
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aR = m.G9
	if base.F64_lt(bA, bz) == 0 {
		goto b
	}
	e = aR
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		h = e
		i = c
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		h = e
		i = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = e
	i = c
	goto f
v:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto w
	}
	aM = m.G18
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, V, aN)
	a = m.M
	if aO == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	W = Fn9629(m, A)
	a = m.M
	if W == 0 {
		goto o
	}
	b = W
	goto i
x:
	if f == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
j:
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[186])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aH, A, aI)
	a = m.M
	if l == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		b = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	b = l
	goto i
m:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = t
	c = t
	goto j
n:
	aC = m.G1
	aD = Fn9670(m, l3, l1+l2<<2, d+64, d+76, l2, y, aC+91927)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aD < 0 {
		goto x
	}
	if l2 != 0 {
		c = f
		goto j
	}
	if f != 0 {
		c = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s + 91927
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s + 100125
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+99579, d+32)
	a = m.M
	goto d
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = z
	goto n
k:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
	e = g
	goto a
g:
	bx = m.G10
	g = bx
	goto k
p:
	bw = m.G9
	if ar < 0 {
		g = bw
		goto k
	}
	goto g
l:
	if q == 0 {
		goto g
	}
	if o&2 != 0 {
		goto A
	}
	aq = q
B:
	ar = aq
	goto p
c:
	ao = 0
	ap = m.Env.PyObject_RichCompare(m, c, b, ao)
	a = m.M
	if ap == ao {
		L = b
		goto h
	}
	e = ap
	goto a
b:
	bv = m.G10
	e = bv
	goto a
t:
	aY = m.G12
	if n != aY {
		goto C
	}
	if c == b {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G12
	if Z != aZ {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o != C {
		goto E
	}
	p = int32(uint32(o) >> 3)
F:
	if p == 0 {
		goto g
	}
	if p == 1 {
		goto G
	}
	af = p<<2 + 8
	E = p
	F = c + af
	G = b + af
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	H = a1 - a2
	if uint32(E) < 2 {
		q = H
		goto l
	}
	ag = -4
	if H == 0 {
		E = E + -1
		F = F + ag
		G = G + ag
		goto H
	}
	q = H
	goto l
u:
	aS = m.G12
	if X != aS {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(B) {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = m.G9
	if base.F64_lt(j, base.F64_convert_i32_s(aT*(1-B&3))) == 0 {
		goto b
	}
	e = aU
	goto a
I:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto J
	}
	aV = m.G9
	if base.F64_lt(j, float64(0)) == 0 {
		goto b
	}
	e = aV
	goto a
J:
	Y = B & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto K
	}
	if 1 < uint32(Y) {
		goto b
	}
	aW = m.G9
	if base.F64_lt(j, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = aW
	goto a
K:
	aX = m.G9
	if Y == 0 {
		e = aX
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
G:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = bt - bu
	goto l
C:
	a9 = m.G14
	if n != a9 {
		goto L
	}
	if c == b {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = m.G14
	if ba != bb {
		goto c
	}
	ai = m.Env.PyUnicode_Compare(m, c, b)
	a = m.M
	if ai != -1 {
		goto M
	}
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc != 0 {
		L = b
		goto h
	}
M:
	bd = m.G10
	be = m.G9
	if ai < 0 {
		goto N
	}
	aj = bd
O:
	e = aj
	goto a
D:
	a3 = m.G34
	if Z != a3 {
		goto c
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = m.G9
	if base.F64_gt(k, base.F64_convert_i32_s(a4*(1-I&3))) == 0 {
		goto b
	}
	e = a5
	goto a
E:
	a0 = m.G9
	aa = 3
	D = o & aa
	ab = C & aa
	if uint32(ab) < uint32(D) {
		g = a0
		goto k
	}
	if uint32(D) < uint32(ab) {
		goto g
	}
	ac = 3
	ad = int32(uint32(o) >> (uint(ac) % 32))
	ae = (ad - int32(uint32(C)>>(uint(ac)%32))) * (1 - D)
	if ae != 0 {
		ar = ae
		goto p
	}
	p = ad
	goto F
P:
	if uint64(base.I64_reinterpret_f64(k)<<1) < 18437736874454810624 {
		goto Q
	}
	a6 = m.G9
	if base.F64_gt(k, float64(0)) == 0 {
		goto b
	}
	e = a6
	goto a
Q:
	ah = I & 3
	if base.F64_ge(k, float64(0)) == 0 {
		goto R
	}
	a7 = m.G9
	if 1 < uint32(ah) {
		e = a7
		goto a
	}
	if base.F64_lt(k, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
R:
	if ah == 0 {
		goto b
	}
	a8 = m.G9
	if base.F64_gt(k, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = a8
	goto a
L:
	bf = m.G13
	if n != bf {
		goto S
	}
	if c == b {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = m.G13
	if ak != bg {
		goto T
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v < J {
		goto U
	}
	w = J
V:
	if w != 0 {
		goto W
	}
	bh = m.G9
	if v != 0 {
		goto b
	}
	e = bh
	goto a
N:
	aj = be
	goto O
S:
	bo = m.G36
	if n != bo {
		goto c
	}
	if c == b {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = m.G36
	if an != bp {
		goto X
	}
	bq = Fn9672(m, c, b)
	a = m.M
	e = bq
	goto a
T:
	bm = m.G36
	if ak != bm {
		goto c
	}
	bn = Fn9671(m, c, b)
	a = m.M
	e = bn
	goto a
W:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	K = bi - bj
	if w < 2 {
		x = K
		goto q
	}
	if K != 0 {
		x = K
		goto q
	}
	al = 16
	bk = m.Env.Memcmp(m, c+al, b+al, w)
	a = m.M
	x = bk
q:
	bl = m.G9
	if x != 0 {
		goto Y
	}
	am = v - J
Z:
	if am < 0 {
		e = bl
		goto a
	}
	goto b
U:
	w = v
	goto V
Y:
	am = x
	goto Z
X:
	br = m.G13
	if an != br {
		goto c
	}
	bs = Fn9673(m, c, b)
	a = m.M
	e = bs
	goto a
A:
	aq = 0 - q
	goto B
}
func Fn10154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bz = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[187])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 40321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 100125
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, x+99579, b)
	a = m.M
b:
	aJ = m.G1
	Fn9973(m, aJ+40253, 323, aJ+2323)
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
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[188])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[190])))
	H = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[191])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[192])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[189])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[193])))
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
	p = Fn10134(m, g, o)
	a = m.M
	if p != 0 {
		goto N
	}
	h = g
	i = 0
	j = t
	k = o
a:
	Fn9935(m, k)
	a = m.M
	Fn9935(m, h)
	a = m.M
	Fn9935(m, i)
	a = m.M
	aG = m.G1
	Fn9973(m, aG+40253, j, aG+2323)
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
	N = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[188])))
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
	aN = Fn10103(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aM+40321, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 40321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 100125
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, v+99579, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[189])))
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
	a9 = m.G18
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ac, ba)
	a = m.M
	if bb == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ad = Fn9980(m, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[188])))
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
	z = Fn10134(m, p, q)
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
func Fn11406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, W, aY, y, X, H, Y, I, Z, J, aZ, a0, K, aa, L int32
	var ab, z, a1, a2, a3, N, a4, a5, ac, O, P, ad, a6, ae, af, Q int32
	var j, k, a7, a8, a9, ba, ag, bb, ah, e, c, bc, ai, bd, be, g int32
	var aj, R, bf, ak, bg, al, bh, bi, l, am, an, ao, ap, bj, A, aq int32
	var bk, ar, bl, as, bm, bn, p, h, bo, at, bp, au, bq, br, B, S int32
	var d, av, bs, aw, bt, ax, bu, bv, q, bw, ay, bx, az, by, bz, C int32
	var aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, T, U, V, aL int32
	var r, s, t, u, v, aM, aN, n, o, aO, aP, i, D, aQ, aR, w int32
	var E, bA, bB, bC, F, aS, aT, G, aU, aV, aW, x int32
	var bD int64
	_, _ = a3, bC
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	W = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bD = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto k
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 20997
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, z+99579, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	aW = m.G1
	Fn11290(m, aW+85887, 325, aW+2615)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 20997
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, E+99579, b+32)
	a = m.M
	goto b
v:
	w = j + 2
	goto a
w:
	w = j + 3
	goto a
e:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[196])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ai == 0 {
		goto x
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	g = bd
y:
	aj = 330
	R = 0
	if g == R {
		aJ = aj
		goto m
	}
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[196])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if al == 0 {
		goto z
	}
	bh = m.T0[al].(func(*base.Module, int32, int32) int32)(m, e, ak)
	a = m.M
	l = bh
A:
	if l != 0 {
		goto B
	}
	aA = g
	aB = 0
	aC = aj
C:
	aD = 0
	r = aD
	s = aA
	t = aD
	u = aB
	v = aC
f:
	Fn11269(m, s)
	a = m.M
	Fn11269(m, t)
	a = m.M
	Fn11269(m, u)
	a = m.M
	Fn11269(m, r)
	a = m.M
	aM = m.G1
	Fn11290(m, aM+85887, v, aM+2615)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		i = R
		goto h
	}
	n = aN
	o = R
i:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		i = o
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		i = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		x = i
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		x = i
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		x = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = i
	goto d
n:
	ac = (2 - l2) & 3
	if ac == 0 {
		Q = l2
		goto D
	}
	O = l2
	P = b + 72 + l2<<2
	ad = ac
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a6 == 0 {
		w = O
		goto a
	}
	ae = O + 1
	af = ad + -1
	if af != 0 {
		O = ae
		P = P + 4
		ad = af
		goto E
	}
	Q = ae
D:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = Q
	k = b + 72 + Q<<2
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		w = j
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto G
	}
	w = j + 1
	goto a
s:
	N = 0
	a4 = m.G1
	a5 = Fn11373(m, l3, X, b+56, N, b+72, l2, y, a4+86133, N)
	a = m.M
	if a5 < N {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto e
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	aZ = m.G1
	a0 = Fn11373(m, l3, X, b+56, J, b+72, l2, y, aZ+86133, J)
	a = m.M
	if a0 < J {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto w
	}
	ag = j + 4
	if ag != 2 {
		j = ag
		k = k + 16
		goto F
	}
	goto e
x:
	be = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	g = be
	goto y
j:
	aL = 0
	r = T
	s = aL
	t = aL
	u = U
	v = V
	goto f
m:
	aK = 0
	T = aK
	U = aK
	V = aJ
	goto j
z:
	bi = m.Env.PyObject_GetAttr(m, e, ak)
	a = m.M
	l = bi
	goto A
L:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto M
	}
	r = 0
	s = q
	t = C
	u = d
	v = h
	goto f
B:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == l {
		goto N
	}
	bj = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[197])))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		n = c
		o = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
	n = c
	o = A
	goto i
N:
	bk = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[198])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if as == 0 {
		goto O
	}
	bm = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	p = bm
P:
	h = 332
	if p == 0 {
		aJ = h
		goto m
	}
	bo = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[199])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if au == 0 {
		goto Q
	}
	bq = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	B = bq
R:
	if B != 0 {
		goto S
	}
	S = 0
	r = S
	s = S
	t = p
	u = S
	v = h
	goto f
O:
	bn = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	p = bn
	goto P
Q:
	br = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	B = br
	goto R
S:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		av = 0
		r = av
		s = B
		t = p
		u = av
		v = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	bs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[198])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ax == 0 {
		goto T
	}
	bu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, aw)
	a = m.M
	q = bu
U:
	if q != 0 {
		goto V
	}
	T = 0
	U = d
	V = h
	goto j
T:
	bv = m.Env.PyObject_GetAttr(m, e, aw)
	a = m.M
	q = bv
	goto U
V:
	bw = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[199])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if az == 0 {
		goto W
	}
	by = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	C = by
X:
	if C != 0 {
		goto L
	}
	aA = q
	aB = d
	aC = h
	goto C
W:
	bz = m.Env.PyObject_GetAttr(m, e, ay)
	a = m.M
	C = bz
	goto X
M:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	aE = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if aE == 0 {
		T = f
		U = d
		V = h
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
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
	n = c
	o = aE
	goto i
}
