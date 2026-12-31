//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p116"
	"unsafe"
)

func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bh, b, T, U, f, bi, H, I, V, W, X, bj, Y, bk, h int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, x, bl, bm, bn int32
	var d, bo, ak, bp, al, bq, br, l, am, an, ao, ap, aq, ar, as, at int32
	var au, av, bs, bt, aw, ax, ay, az, y, aA, aB, J, K, bu, aC, c int32
	var L, z, j, n, bv, bw, aD, bx, N, aE, O, aF, aG, P, Q, aH int32
	var aI, by, bz, bA, aJ, aK, aL, aM, aN, aO, e, aP, aQ, aR, bB, aS int32
	var bC, aT, bD, bE, i, R, A, bF, aU, bG, bH, aV, bI, bJ, bK, bL int32
	var S, aW, g, aX, aY, bM, bN, bO, bP, aZ, a0, a1, a2, a3, bQ, a4 int32
	var bR, a5, bS, a6, bT, bU, B, o, p, q, r, s, a7, C, D, t int32
	var u, a8, a9, k, E, ba, bb, bc, bd, F, bV, bW, bX, be, bf, bg int32
	var v int32
	var bY int64
	_, _ = bn, bX
	G = 0
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	T = 1
	if T < l2 {
		goto x
	}
	U = T
y:
	f = m.Env.PyTuple_FromArray(m, l1+4, U+-1)
	a = m.M
	if f == 0 {
		v = G
		goto d
	}
	bi = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto l
	}
	if l2 == 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
z:
	W = 1
	if l2 < W {
		goto B
	}
	X = W
C:
	bj = m.G1
	Y = 0
	bk = Fn927(m, l3, l1+l2<<2, b+64, 0, b+76, X, H, bj+66844, Y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bk < Y {
		goto D
	}
	if 0 < l2 {
		d = h
		goto g
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto E
	}
	aa = l2
	ab = Z
F:
	if h == 0 {
		goto m
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto F
	}
	ae = ac
E:
	if uint32(l2+6) < 7 {
		d = h
		goto g
	}
	af = ae + -1
G:
	if h == 0 {
		goto m
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto G
	}
	d = h
g:
	bo = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if al == 0 {
		goto H
	}
	bq = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	l = bq
I:
	am = 170
	if l != 0 {
		goto J
	}
	aA = 0
	aB = am
K:
	J = 0
	o = J
	p = J
	q = J
	r = aA
	s = aB
b:
	Fn746(m, q)
	a = m.M
	Fn746(m, o)
	a = m.M
	Fn746(m, r)
	a = m.M
	a7 = m.G1
	Fn780(m, a7+66751, s, a7+2244)
	a = m.M
	C = p
	D = 0
n:
	if C == 0 {
		k = D
		goto c
	}
	t = C
	u = D
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		k = u
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		k = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		v = k
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = k
d:
	m.G0 = b + 80
	return v
x:
	U = l2
	goto y
a:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bg = m.G1
	Fn780(m, bg+66751, 169, bg+2244)
	a = m.M
	v = G
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 66844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107136
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, F+106516, b+32)
	a = m.M
	goto a
l:
	if l2 < 1 {
		goto L
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	d = w
	goto g
B:
	X = l2
	goto C
D:
	if h == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 66844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107136
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+106516, b)
	a = m.M
	goto a
H:
	br = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	l = br
	goto I
j:
	j = 0
	n = L
N:
	if z != 0 {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != bw {
		goto P
	}
	if aD <= n {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bx+n<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if aE < 1073741824 {
		aG = aE
		P = N
		goto p
	}
	Q = N
q:
	e = Q
	aP = n + 1
Q:
	if j == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bB = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[2])))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aT == 0 {
		goto R
	}
	bD = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, aS)
	a = m.M
	i = bD
S:
	R = 173
	A = 0
	if i != 0 {
		goto T
	}
	o = 0
	p = e
	q = c
	r = A
	s = R
	goto b
U:
	K = 0
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if aC == K {
		o = K
		p = K
		q = y
		r = az
		s = ay
		goto b
	}
	c = y
	L = -1
	z = aC
	goto j
J:
	an = 0
	ao = m.Env.PySequence_Contains(m, f, l)
	a = m.M
	if !(an <= ao) {
		ap = 0
		o = ap
		p = ap
		q = l
		r = an
		s = am
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao != 1 {
		goto V
	}
	as = m.G26
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		k = as
		goto c
	}
	au = m.G26
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	k = au
	goto c
V:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = m.G11
	if av == bs {
		goto W
	}
	bt = m.G13
	if av != bt {
		goto X
	}
W:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto Y
	}
	c = d
	L = 0
	z = 0
	goto j
X:
	ay = 172
	az = 0
	y = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if y != 0 {
		goto U
	}
	aA = az
	aB = ay
	goto K
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
	ax = 0
	c = d
	L = ax
	z = ax
	goto j
f:
	o = i
	p = e
	q = c
	r = B
	s = R
	goto b
Z:
	bQ = m.G26
	a4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < a4 {
		goto aa
	}
	bR = m.G26
	*(*int32)(unsafe.Add(a, uint32(bR))) = a4 + 1
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = m.G26
	if a5 <= 1073741823 {
		goto ab
	}
	t = e
	u = bS
	goto h
e:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aM = m.G14
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		C = j
		D = aM
		goto n
	}
	aO = m.G14
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	C = j
	D = aO
	goto n
O:
	aH = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aH != 0 {
		e = aH
		aP = n
		goto Q
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto e
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn804(m, aI, bz)
	a = m.M
	if bA != 0 {
		goto ac
	}
	aJ = 0
	o = aJ
	p = j
	q = c
	r = aJ
	s = 172
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
	Q = P
	goto q
P:
	if aD <= n {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		Q = O
		goto q
	}
	aG = aF
	P = O
	goto p
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
R:
	bE = m.Env.PyObject_GetAttr(m, e, aS)
	a = m.M
	i = bE
	goto S
T:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if aU == 0 {
		goto ad
	}
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+14034)
	a = m.M
	if bH != 0 {
		B = A
		goto f
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, i, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		g = aV
		goto t
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		B = A
		goto f
	}
	bJ = m.G1
	bK = m.G24
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+53068)
	a = m.M
	B = A
	goto f
t:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bM = m.G26
	if g == bM {
		goto v
	}
	bN = m.G14
	if g == bN {
		goto v
	}
	bO = m.G5
	if g != bO {
		goto ae
	}
v:
	bP = m.G26
	a1 = base.B2i32(g == bP)
af:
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
	if a1 == 0 {
		j = e
		n = aP
		goto N
	}
	goto Z
ad:
	S = 0
	aW = m.Env.PyObject_Call(m, i, f, S)
	a = m.M
	if aW == S {
		B = S
		goto f
	}
	g = aW
	goto t
ae:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aZ <= a0 {
		a1 = a0
		goto af
	}
	o = aZ
	p = e
	q = c
	r = g
	s = R
	goto b
ab:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	bT = m.G26
	if a6 != 0 {
		t = e
		u = bT
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bU = m.G26
	t = e
	u = bU
	goto h
}
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aU, c, aV, H, I, X, J, aW, aX, t, A, aY, aZ, a0, B int32
	var Y, r, Z, f, C, a1, a2, a3, aa, ab, ac, a4, a5, ad, ae, af int32
	var ag, D, a6, ah, K, e, E, h, g, a7, a8, ai, a9, L, aj, N int32
	var ak, O, al, P, am, an, ba, bb, bc, ao, ap, aq, ar, as, at, F int32
	var d, au, av, bd, aw, be, ax, bf, bg, b, Q, u, bh, v, bi, bj int32
	var R, bk, bl, bm, bn, i, bo, bp, bq, br, bs, S, ay, az, aA, bt int32
	var w, bu, bv, T, bw, bx, by, j, bz, bA, bB, bC, bD, U, aB, aC int32
	var bE, x, aD, aE, aF, aG, bF, V, aH, bG, bH, k, l, n, aI, aJ int32
	var o, p, q, aK, aL, aM, aN, aO, aP, y, aQ, s, G, aR, aS, aT int32
	var z int32
	var bI int64
	_, _ = a0, a3
	W = 0
	aU = m.G0
	c = aU - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = W
	aV = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bI
	if l3 == W {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 23617
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 107136
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, C+106516, c)
	a = m.M
b:
	aT = m.G1
	Fn780(m, aT+23378, 363, aT+2244)
	a = m.M
	z = 0
f:
	m.G0 = c + 80
	return z
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if G == 0 {
		z = s
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		z = s
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		z = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	z = s
	goto f
e:
	aQ = m.G1
	Fn780(m, aQ+23378, y, aQ+2244)
	a = m.M
	s = Z
	goto d
G:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = m.G11
	if ac == a4 {
		goto H
	}
	a5 = m.G13
	if ac != a5 {
		goto I
	}
H:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad <= 1073741823 {
		goto J
	}
	K = 0
	e = r
	E = 0
s:
	h = K
	g = 0
k:
	if E != 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G11
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 != a8 {
		goto L
	}
	if ai <= h {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a9+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if aj < 1073741824 {
		O = L
		al = aj
		goto t
	}
	P = L
u:
	F = h + 1
	d = P
M:
	if g == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bd = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ax == 0 {
		goto N
	}
	bf = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	b = bf
O:
	Q = 0
	u = 366
	if b == Q {
		k = d
		l = u
		n = Q
		goto a
	}
	bh = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	bi = m.G5
	if v != bi {
		goto P
	}
	bj = m.G5
	if b != bj {
		goto h
	}
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bF <= V {
		goto Q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
R:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V + 1
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bG+V<<2))) = d
	h = F
	g = d
	goto k
S:
	if t == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	Z = 0
	f = m.Env.PyList_New(m, Z)
	a = m.M
	if f != 0 {
		goto G
	}
	y = 365
	goto e
q:
	if l2 != 1 {
		goto F
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	r = B
	goto o
r:
	J = 0
	aW = m.G1
	aX = Fn927(m, l3, l1+l2<<2, c+64, J, c+76, l2, H, aW+23617, J)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aX < J {
		goto S
	}
	if l2 != 0 {
		r = t
		goto o
	}
	if t != 0 {
		r = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + 23617
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A + 107136
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, A+106516, c+32)
	a = m.M
	goto b
E:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	goto r
c:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if o == 0 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if q == 0 {
		y = p
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		y = p
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		y = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = p
	goto e
I:
	af = 365
	ag = 0
	D = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if D != 0 {
		goto V
	}
	o = 0
	p = af
	q = ag
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	ae = 0
	K = ae
	e = r
	E = ae
	goto s
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ah == 0 {
		o = D
		p = af
		q = ag
		goto c
	}
	K = -1
	e = D
	E = ah
	goto s
a:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		o = e
		p = l
		q = n
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		o = e
		p = l
		q = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = e
	p = l
	q = n
	goto c
w:
	k = d
	l = 365
	n = Q
	goto a
W:
	as = 365
	at = 0
	if g != 0 {
		k = g
		l = as
		n = at
		goto a
	}
	o = e
	p = as
	q = at
	goto c
g:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if g != 0 {
		goto X
	}
	s = f
	goto d
K:
	am = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if am != 0 {
		F = h
		d = am
		goto M
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto g
	}
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = Fn804(m, an, bb)
	a = m.M
	if bc == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
	P = O
	goto u
L:
	if ai <= h {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		P = N
		goto u
	}
	O = N
	al = ak
	goto t
X:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(aq <= 1073741823) {
		s = f
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		s = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = f
	goto d
N:
	bg = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	b = bg
	goto O
y:
	if aA != 0 {
		goto m
	}
	bt = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	bu = m.G5
	if w != bu {
		goto Y
	}
	bv = m.G5
	if b != bv {
		goto i
	}
	x = 1
j:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
z:
	if x == 0 {
		h = F
		g = d
		goto k
	}
	goto n
h:
	i = m.Env.PyObject_RichCompare(m, b, v, int32(2))
	a = m.M
	if i != 0 {
		goto Z
	}
	k = d
	l = u
	n = b
	goto a
P:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = m.G25
	if R == bk {
		goto h
	}
	bl = m.G27
	if R != bl {
		goto aa
	}
	if b == v {
		goto m
	}
	goto h
aa:
	bm = m.G33
	if R != bm {
		goto h
	}
	if b == v {
		goto m
	}
	bn = m.Env.PyUnicode_Equal(m, b, v)
	a = m.M
	aA = base.B2i32(bn != 0)
	goto y
Z:
	bo = m.G26
	if i == bo {
		goto A
	}
	bp = m.G14
	if i == bp {
		goto A
	}
	bq = m.G5
	if i != bq {
		goto ab
	}
A:
	br = m.G26
	S = base.B2i32(i == br)
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if 0 <= S {
		aA = S
		goto y
	}
	k = d
	l = u
	n = b
	goto a
ab:
	bs = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	S = bs
	goto ac
ad:
	bE = m.Env.PyUnicode_Equal(m, b, w)
	a = m.M
	x = base.B2i32(bE != 0)
	goto j
i:
	j = m.Env.PyObject_RichCompare(m, b, w, int32(2))
	a = m.M
	if j != 0 {
		goto ae
	}
	k = d
	l = u
	n = b
	goto a
Y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = m.G25
	if T == bw {
		goto i
	}
	bx = m.G27
	if T != bx {
		goto af
	}
	if b != w {
		goto i
	}
	x = 1
	goto j
af:
	by = m.G33
	if T != by {
		goto i
	}
	if b != w {
		goto ad
	}
	x = 1
	goto j
ae:
	bz = m.G26
	if j == bz {
		goto C
	}
	bA = m.G14
	if j == bA {
		goto C
	}
	bB = m.G5
	if j != bB {
		goto ag
	}
C:
	bC = m.G26
	U = base.B2i32(j == bC)
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if 0 <= U {
		x = U
		goto j
	}
	k = d
	l = u
	n = b
	goto a
ag:
	bD = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	U = bD
	goto ah
Q:
	bH = m.Env.PyList_Append(m, f, d)
	a = m.M
	if bH == 0 {
		h = F
		g = d
		goto k
	}
	goto w
	goto w
}
func Fn1049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aQ, b, R, q, S, A, T, B, U, C, V, D, aR, aS, E int32
	var W, F, X, G, Y, r, aT, aU, aV, H, aW, aX, Z, aa, I, J int32
	var aY, K, L, h, i, aZ, a0, a1, a2, ab, j, l, k, g, a3, a4 int32
	var a5, ac, ad, ae, s, N, a6, a7, a8, af, ag, a9, ba, d, ah, ai int32
	var aj, bb, bc, c, ak, O, al, am, an, bd, ao, be, ap, bf, bg, aq int32
	var ar, t, as, e, bh, at, bi, au, bj, bk, av, u, aw, ax, ay, az int32
	var n, aA, bl, P, v, aB, aC, f, aD, aE, aF, aG, aH, aI, o, w int32
	var bm, bn, bo, x, aJ, aK, y, aL, aM, z, aN, aO, aP, p int32
	var bp, bq int64
	_, _ = aV, bo
	Q = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == Q {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto m
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 81697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29060
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+106516, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aP = m.G1
	Fn780(m, aP+81521, 911, aP+2244)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 81697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29060
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+106516, b+32)
	a = m.M
	goto b
x:
	o = i + 2
	goto a
y:
	o = i + 3
	goto a
z:
	o = l2 + J
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto A
	}
	a3 = m.G1
	a4 = m.G6
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+52915)
	a = m.M
p:
	aC = m.G1
	Fn780(m, aC+81521, 912, aC+2244)
	a = m.M
	f = 0
f:
	if k == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if j == 0 {
		p = f
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		p = f
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = f
	goto d
q:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		L = l2
		goto B
	}
	I = b + 80 + l2<<2
	J = 0
C:
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if aY == 0 {
		goto z
	}
	K = J + 1
	if aa^K != 3 {
		I = I + 4
		J = K
		goto C
	}
	L = l2 + K
B:
	if uint32(l2) < 3 {
		goto e
	}
	h = b + 80 + L<<2
	i = L
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aZ == 0 {
		o = i
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a0 != 0 {
		goto E
	}
	o = i + 1
	goto a
u:
	H = 0
	aW = m.G1
	aX = Fn927(m, l3, S, b+64, H, b+80, l2, q, aW+81697, H)
	a = m.M
	if aX < H {
		goto b
	}
	goto q
m:
	if l2 != 3 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto e
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aR = m.G1
	aS = Fn927(m, l3, S, b+64, D, b+80, l2, q, aR+81697, D)
	a = m.M
	if aS < D {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a2 == 0 {
		goto y
	}
	ab = i + 4
	if ab != 3 {
		h = h + 16
		i = ab
		goto D
	}
	goto e
A:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7])))
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8])))
	if N != a6 {
		goto M
	}
	af = 24
N:
	ag = *(*int32)(unsafe.Add(a, uint32(s+af)))
	if ag == 0 {
		goto r
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, ad, -2147483646, 0)
	a = m.M
	d = a9
O:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if d == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto l
	}
	O = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		am = O
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto l
	}
	am = al
Q:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		goto p
	}
	bd = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if ap == 0 {
		goto R
	}
	bf = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, j)
	a = m.M
	aq = bf
S:
	ar = 0
	if ar <= aq {
		goto T
	}
	n = 913
g:
	aA = m.G1
	Fn780(m, aA+81521, n, aA+2244)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bl
	v = ar
U:
	if 1073741823 < P {
		f = v
		goto f
	}
	aB = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		f = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = v
	goto f
r:
	ba = m.Env.PyObject_VectorcallDict(m, s, ad, int32(-2147483646), int32(0))
	a = m.M
	d = ba
	goto O
M:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if a7&8 == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+28))
	af = a8
	goto N
R:
	bg = m.Env.PyObject_SetAttr(m, c, ao, j)
	a = m.M
	aq = bg
	goto S
T:
	t = 914
	as = 0
	e = m.Env.PyList_New(m, as)
	a = m.M
	if e == as {
		n = t
		goto g
	}
	bh = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[10])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if au == 0 {
		goto V
	}
	bj = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, c, at, e)
	a = m.M
	av = bj
W:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if av < 0 {
		goto X
	}
	if 1073741823 < u {
		goto t
	}
	aw = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax <= 1073741823 {
		goto Y
	}
	f = c
	goto f
V:
	bk = m.Env.PyObject_SetAttr(m, c, at, e)
	a = m.M
	av = bk
	goto W
X:
	if 1073741823 < u {
		n = t
		goto g
	}
	az = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		n = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = t
	goto g
Y:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	P = ay
	v = c
	goto U
}
func Fn2014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aP, b, aQ, u, v, C, aR, aS, i, l, aT, aU, aV, n, D int32
	var c, aW, E, aX, F, aY, o, aZ, a0, a1, G, H, a2, d, I, J int32
	var K, a3, a4, p, L, w, N, O, P, Q, R, S, a5, T, a6, U int32
	var a7, a8, e, V, W, a9, ba, j, X, x, Y, Z, aa, bb, bc, q int32
	var ab, ac, ad, ae, af, ag, bd, ah, be, ai, bf, bg, f, aj, ak, al int32
	var bh, bi, r, am, y, an, ao, ap, aq, ar, bj, as, bk, at, bl, bm int32
	var g, au, av, aw, bn, bo, s, ax, z, ay, az, aA, aB, aC, bp, aD int32
	var bq, aE, br, bs, bt, bu, aF, aG, aH, aI, A, aJ, aK, h, aL, k int32
	var aM, aN, aO, t int32
	var bv int64
	_, _ = aV, a1
	B = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	aQ = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == B {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, o+106516, b)
	a = m.M
b:
	aO = m.G1
	Fn1914(m, aO+65148, 71, aO+2217)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
k:
	I = 73
	if d == 0 {
		h = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
v:
	K = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, a4, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto e
	}
	w = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		O = w
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto e
	}
	O = N
w:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if p == 0 {
		h = I
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
x:
	a5 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[12])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if U == 0 {
		goto y
	}
	a7 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = a7
z:
	if e == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	j = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	x = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		Z = x
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if q != 0 {
		goto C
	}
	h = 74
a:
	aL = m.G1
	Fn1914(m, aL+65148, h, aL+2217)
	a = m.M
	k = 0
p:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		t = k
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = k
	goto d
D:
	a2 = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	d = a2
	goto k
E:
	if i == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
c:
	aW = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[12])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if F == 0 {
		goto D
	}
	aY = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	d = aY
	goto k
i:
	if l2 != 1 {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		c = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	c = n
	goto c
j:
	aR = m.G1
	aS = Fn2001(m, l3, l1+l2<<2, b+56, b+52, l2, u, aR+65181)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS < 0 {
		goto E
	}
	if l2 != 0 {
		c = i
		goto c
	}
	if i != 0 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 65181
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, l+106516, b+32)
	a = m.M
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
y:
	a8 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = a8
	goto z
m:
	A = 74
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		h = A
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
	goto a
C:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bd = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[12])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ai == 0 {
		goto G
	}
	bf = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bf
H:
	aj = 75
	if f == 0 {
		h = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
I:
	al = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	r = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto g
	}
	y = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		ao = y
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto g
	}
	ao = an
J:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if r == 0 {
		h = aj
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bj = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[12])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if at == 0 {
		goto K
	}
	bl = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	g = bl
L:
	au = 76
	if g == 0 {
		h = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = av + 1
M:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	s = m.Env.PyObject_VectorcallMethod(m, bo, b+56, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto h
	}
	z = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		az = z
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto h
	}
	az = ay
N:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if s == 0 {
		h = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bp = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[18])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if aE == 0 {
		goto O
	}
	br = m.G26
	bs = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, br)
	a = m.M
	aF = bs
P:
	if 0 <= aF {
		goto Q
	}
	h = 77
	goto a
G:
	bg = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = bg
	goto H
K:
	bm = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	g = bm
	goto L
O:
	bt = m.G26
	bu = m.Env.PyObject_SetAttr(m, c, aD, bt)
	a = m.M
	aF = bu
	goto P
Q:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		k = aG
		goto p
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	k = aI
	goto p
}
func Fn2725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bc, b, bd, L, N, ae, O, be, bf, g, A, bg, bh, bi, B int32
	var af, h, bj, bk, n, s, C, bl, bm, bn, ag, ah, ai, D, aj, bo int32
	var P, bp, t, ak, al, bq, br, bs, am, d, bt, an, bu, ao, bv, bw int32
	var c, ap, aq, ar, u, bx, by, Q, R, as, at, au, av, aw, o, v int32
	var ax, S, ay, az, aA, aB, aC, aD, T, w, aE, bz, U, bA, x, aF int32
	var aG, bB, bC, bD, aH, e, bE, aI, bF, aJ, bG, bH, f, V, aK, aL int32
	var bI, bJ, W, X, aM, aN, aO, aP, y, p, aQ, aR, aS, aT, aU, aV int32
	var aW, E, Y, Z, aa, ab, ac, aX, aY, aZ, F, G, H, I, J, a0 int32
	var a1, i, j, k, l, a2, a3, a4, a5, a6, a7, q, a8, r, K, a9 int32
	var ba, bb, z int32
	var bK int64
	_, _ = bi, bn
	ad = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bd = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == ad {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 60401
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107136
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+106516, b)
	a = m.M
a:
	bb = m.G1
	Fn2591(m, bb+60387, 99, bb+2886)
	a = m.M
	z = 0
c:
	m.G0 = b + 64
	return z
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		z = r
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		z = r
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		z = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = r
	goto c
b:
	a8 = m.G1
	Fn2591(m, a8+60387, q, a8+2886)
	a = m.M
	r = 0
	goto f
d:
	if k == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if i == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if l == 0 {
		q = j
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		q = j
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		q = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = j
	goto b
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		i = F
		j = H
		k = I
		l = J
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		i = F
		j = H
		k = I
		l = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = F
	j = H
	k = I
	l = J
	goto d
q:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aZ = 105
	if D == 0 {
		i = aa
		j = aZ
		k = ab
		l = ac
		goto d
	}
	F = aa
	G = D
	H = aZ
	I = ab
	J = ac
	goto p
i:
	aa = Y
	ab = 0
	ac = Z
	goto q
e:
	Y = 0
	Z = E
	goto i
D:
	aE = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[20])))
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[21])))
	bA = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, U, bA)
	a = m.M
	if x == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	e = x
s:
	bE = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[22])))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aJ == 0 {
		goto F
	}
	bG = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	f = bG
G:
	if f != 0 {
		goto H
	}
	V = 0
	F = V
	G = e
	H = 107
	I = V
	J = V
	goto p
I:
	ai = 0
	D = Fn2708(m, h, 1, ai)
	a = m.M
	if D == ai {
		E = n
		goto e
	}
	aj = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if t == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		d = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
	d = t
t:
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[22])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ao == 0 {
		goto K
	}
	bv = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	c = bv
L:
	if c == 0 {
		Y = d
		Z = n
		goto i
	}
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
	ar = 0
	u = Fn2708(m, h, 2, ar)
	a = m.M
	if u != 0 {
		goto M
	}
	Y = ar
	Z = c
	goto i
N:
	if g == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+87)))
	if bk&4 == 0 {
		goto D
	}
	n = 0
	s = Fn2708(m, h, n, n)
	a = m.M
	if s != 0 {
		goto I
	}
	q = 105
	goto b
n:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	h = B
	goto j
o:
	O = 0
	be = m.G1
	bf = Fn2694(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, be+60401, O)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < O {
		goto N
	}
	if l2 != 0 {
		h = g
		goto j
	}
	if g != 0 {
		h = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 60401
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 107136
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+106516, b+32)
	a = m.M
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto o
J:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bq = m.G20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, al, br)
	a = m.M
	if bs == 0 {
		E = n
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn2594(m, P)
	a = m.M
	if am == 0 {
		E = n
		goto e
	}
	d = am
	goto t
K:
	bw = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	c = bw
	goto L
M:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G32
	if bx == by {
		goto R
	}
	aw = b + 60
	o = 0
	v = c
	ax = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	S = Fn2583(m, v, aw, ax)
	a = m.M
	if o == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	T = 0
	if S == T {
		E = T
		goto e
	}
	w = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if w != 0 {
		goto T
	}
	aa = 0
	ab = S
	ac = T
	goto q
R:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
U:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
V:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aw = b + 56
	o = R
	v = Q
	ax = 2
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	r = w
	goto f
l:
	q = 107
	goto b
E:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto W
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aG, bC)
	a = m.M
	if bD == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aH = Fn2594(m, U)
	a = m.M
	if aH == 0 {
		goto l
	}
	e = aH
	goto s
F:
	bH = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	f = bH
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = m.G32
	if bI == bJ {
		goto X
	}
	y = f
	p = 0
	aQ = b + 60
	aR = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aS = Fn2583(m, y, aQ, aR)
	a = m.M
	if p == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if aS != 0 {
		r = aS
		goto f
	}
	goto l
X:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aM + 1
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aN {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	y = W
	p = X
	aQ = b + 56
	aR = 2
	goto Y
}
func Fn2786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, K, aV, z, A, L, B, N, C, aW, aX, O, aY, P, aZ int32
	var Q, D, a0, s, a1, a2, a3, t, R, S, u, T, E, F, U, a4 int32
	var V, a5, W, g, j, a6, a7, X, k, Y, Z, a8, a9, h, aa, ab int32
	var l, ba, ac, ad, ae, bb, bc, bd, v, af, ag, ah, ai, aj, be, G int32
	var bf, o, ak, al, bg, bh, bi, am, an, c, bj, ao, bk, ap, bl, bm int32
	var e, w, aq, bn, bo, H, I, ar, as, at, au, p, n, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, bp, bq, aE, aF, J, aG, aH, aI, q int32
	var aJ, aK, aL, i, aM, aN, aO, aP, f, x, aQ, aR, y, aS, aT, r int32
	var br int64
	_, _, _ = a3, ba, bd
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	br = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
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
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 724
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	ac = l + 7696
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 1 {
		goto C
	}
	ad = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	if l2 < 1 {
		goto E
	}
	ae = l + 29060
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, l+106516, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ah = m.G1
	Fn2591(m, ah+702, 866, ah+2886)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = f
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		r = f
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = f
	goto d
e:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		f = i
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		f = i
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = i
	goto a
q:
	i = 0
	goto e
G:
	if 1073741823 < w {
		goto r
	}
	aK = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aL = m.G1
	Fn2591(m, aL+702, 877, aL+2886)
	a = m.M
	goto q
b:
	aJ = m.G1
	Fn2591(m, aJ+702, q, aJ+2886)
	a = m.M
	goto q
j:
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[28])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ap == 0 {
		goto H
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = bl
I:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto G
	}
	if 1073741823 < w {
		goto s
	}
	aq = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G32
	if bn == bo {
		goto J
	}
	p = e
	n = 0
	av = X
	aw = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	d = Fn2583(m, p, av, aw)
	a = m.M
	if n == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aB = 877
	if d == 0 {
		q = aB
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
L:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aE = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483647), aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto l
	}
	J = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		aH = J
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG
M:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if aE != 0 {
		i = aE
		goto e
	}
	q = aB
	goto b
N:
	an = m.G1
	Fn2591(m, an+702, 872, an+2886)
	a = m.M
	f = 0
	goto a
O:
	if h != k {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		i = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	i = g
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[25])))
	X = b + 68
	k = Fn2583(m, a7, X, -2147483648)
	a = m.M
	if k == 0 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	h = m.Env.PyObject_VectorcallMethod(m, a9, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto u
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if h != 0 {
		goto O
	}
	q = 873
	goto b
m:
	switch l2 + -1 {
	case 0:
		E = 0
		goto v
	case 1:
		goto R
	default:
		goto z
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
n:
	C = 0
	aW = m.G1
	aX = Fn2694(m, l3, l1+l2<<2, b+64, C, b+56, l2, z, aW+724, C)
	a = m.M
	if aX < C {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O != 0 {
		D = O
		goto S
	}
	aY = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < P {
		goto T
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P + 1
T:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	D = Q
S:
	if l2 != 0 {
		g = D
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 != 0 {
		g = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107136
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+106516, b+32)
	a = m.M
	goto g
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto o
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	if E != 0 {
		g = E
		goto f
	}
	a4 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < V {
		goto X
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = V + 1
X:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	g = W
	goto f
R:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto v
A:
	ac = l + 8377
	goto B
C:
	ad = 1
	goto D
E:
	ae = l + 107136
	goto F
P:
	aj = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, be, G, bf)
	a = m.M
	if o == 0 {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	c = o
	goto j
Z:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto w
	}
	bg = m.G20
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, al, bh)
	a = m.M
	if bi != 0 {
		goto aa
	}
	q = 877
	goto b
w:
	am = Fn2594(m, G)
	a = m.M
	if am != 0 {
		c = am
		goto j
	}
	q = 877
	goto b
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
H:
	bm = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = bm
	goto I
J:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	p = H
	n = I
	av = b + 64
	aw = 2
	goto K
}
func Fn2789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, X, a3, F, G, Y, H, Z, I, a4, a5, aa, a6, ab, a7 int32
	var ac, J, a8, t, a9, ba, bb, u, ad, ae, v, af, K, L, ag, bc int32
	var ah, bd, ai, w, n, N, d, aj, O, be, bf, e, ak, al, o, bg int32
	var am, an, ao, bh, bi, bj, x, ap, aq, ar, as, bk, bl, at, au, av int32
	var y, bm, aw, bn, z, P, A, B, ax, C, c, p, j, f, bo, bp int32
	var ay, bq, Q, az, R, aA, S, aB, T, aC, aD, br, bs, bt, aE, aF int32
	var aG, aH, U, V, g, aI, aJ, aK, bu, bv, l, aL, aM, bw, W, bx int32
	var by, aN, aO, q, r, aP, aQ, h, i, aR, aS, aT, aU, aV, aW, aX int32
	var k, D, aY, aZ, E, a0, a1, s int32
	var bz int64
	_, _, _ = bb, bg, bj
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bz = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	if l3 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto h
	}
	if F == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 17867
	bg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	am = o + 7696
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto G
	}
	an = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto I
	}
	ao = o + 29060
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, o+106516, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	ar = m.G1
	Fn2591(m, ar+17845, 955, ar+2886)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		s = k
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		s = k
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		s = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = k
	goto e
c:
	aX = m.G1
	Fn2591(m, aX+17845, 971, aX+2886)
	a = m.M
	k = N
	goto b
a:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if i == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
K:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = m.G11
	if as == bk {
		goto L
	}
	bl = m.G13
	if as != bl {
		goto M
	}
L:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at <= 1073741823 {
		goto N
	}
	C = 0
	c = e
	p = 0
l:
	j = C
	f = 0
r:
	if p != 0 {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo != bp {
		goto P
	}
	if ay <= j {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bq+j<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if az < 1073741824 {
		S = Q
		aB = az
		goto s
	}
	T = Q
t:
	V = j + 1
	g = T
Q:
	if f == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l != 0 {
		goto S
	}
	q = g
	r = 0
v:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		h = c
		i = r
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		h = c
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = c
	i = r
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = 0
	d = m.Env.PyList_New(m, N)
	a = m.M
	if d == N {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
T:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	e = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), O)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if e != 0 {
		goto K
	}
	h = 0
	i = O
	goto a
n:
	switch l2 + -1 {
	case 0:
		K = 0
		goto x
	case 1:
		goto U
	default:
		goto D
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
o:
	I = 0
	a4 = m.G1
	a5 = Fn2694(m, l3, l1+l2<<2, b+56, I, b+72, l2, F, a4+17867, I)
	a = m.M
	if a5 < I {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa != 0 {
		J = aa
		goto V
	}
	a6 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ab {
		goto W
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = ab + 1
W:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	J = ac
V:
	if l2 != 0 {
		w = J
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 != 0 {
		w = J
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 17867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107136
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+106516, b+32)
	a = m.M
	goto h
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto o
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if K != 0 {
		w = K
		goto g
	}
	bc = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ah {
		goto aa
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ah + 1
aa:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	w = ai
	goto g
U:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	K = v
	goto x
E:
	am = o + 8377
	goto F
G:
	an = 1
	goto H
I:
	ao = o + 107136
	goto J
y:
	if 1073741823 < P {
		C = z
		c = A
		p = B
		goto l
	}
	ax = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		C = z
		c = A
		p = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = z
	c = A
	p = B
	goto l
M:
	y = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if y != 0 {
		goto ac
	}
	h = 0
	i = e
	goto a
N:
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = 0
	z = av
	P = au
	A = e
	B = av
	goto y
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+112))
	if aw == 0 {
		h = y
		i = e
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	z = -1
	P = bn
	A = y
	B = aw
	goto y
z:
	q = g
	r = l
	goto v
ad:
	U = 0
	if f == U {
		h = c
		i = U
		goto a
	}
	q = f
	r = U
	goto v
f:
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
	if f != 0 {
		goto ae
	}
	k = d
	goto b
O:
	aC = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aC != 0 {
		V = j
		g = aC
		goto Q
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto f
	}
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = Fn2615(m, aD, bs)
	a = m.M
	if bt == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
	T = S
	goto t
P:
	if ay <= j {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aA {
		T = R
		goto t
	}
	S = R
	aB = aA
	goto s
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(aG <= 1073741823) {
		k = d
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = d
	goto b
S:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(bw <= W) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = W + 1
		bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(bx+W<<2))) = l
		j = V
		f = g
		goto r
	}
	by = m.Env.PyList_Append(m, d, l)
	a = m.M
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
	if by == 0 {
		j = V
		f = g
		goto r
	}
	goto z
	goto z
}
func Fn2807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, a7, b, e, U, V, i, W, X, Y, a8, J, K, Z, aa, ab int32
	var a9, ba, ac, bb, ad, bc, ae, B, af, L, N, ag, bd, ah, ai, O int32
	var u, v, be, bf, bg, bh, aj, P, ak, bi, al, bj, am, q, w, an int32
	var bk, bl, ao, bm, ap, bn, C, bo, bp, bq, br, h, bs, aq, Q, bt int32
	var ar, bu, as, bv, bw, z, bx, at, au, by, av, bz, aw, bA, c, bB int32
	var ax, bC, ay, bD, bE, d, j, r, az, f, aA, aB, g, bF, aC, bG int32
	var bH, aD, bI, bJ, bK, bL, aE, D, aF, aG, aH, aI, aJ, aK, R, S int32
	var T, aL, k, l, n, o, p, aM, x, y, aN, aO, E, aP, aQ, F int32
	var aR, aS, aT, aU, aV, aW, aX, A, G, bM, bN, bO, H, aY, aZ, I int32
	var a0, a1, a2, a3, a4, a5, a6, s int32
	var bP int64
	_, _ = bq, bO
	t = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == t {
		s = t
		goto b
	}
	U = 1
	if U < l2 {
		goto y
	}
	V = U
z:
	i = m.Env.PyTuple_FromArray(m, l1+4, V+-1)
	a = m.M
	if i != 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		s = t
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X == 0 {
		aX = t
		goto m
	}
	s = t
b:
	m.G0 = b + 80
	return s
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a6 = m.G1
	Fn2591(m, a6+9880, 1137, a6+2886)
	a = m.M
	s = t
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 9951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 107136
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, G+106516, b+32)
	a = m.M
	goto i
B:
	A = v + 2
	goto d
C:
	A = v + 3
	goto d
m:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = aX
	goto b
A:
	Y = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bP = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto i
	}
	if J == 0 {
		goto p
	}
	if l2 == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
D:
	aa = 1
	if l2 < aa {
		goto F
	}
	ab = aa
G:
	a9 = m.G1
	ba = Fn2694(m, l3, l1+l2<<2, b+56, e, b+72, ab, J, a9+9951, 1)
	a = m.M
	if ba < 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		B = ac
		goto H
	}
	bb = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ad {
		goto I
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ad + 1
I:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	B = ae
H:
	if 0 < l2 {
		q = B
		goto e
	}
	af = (1 - l2) & 3
	if af == 0 {
		O = l2
		goto J
	}
	L = l2
	N = b + 72 + l2<<2
	ag = af
K:
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if bd == 0 {
		A = L
		goto d
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto K
	}
	O = ah
J:
	if uint32(l2+2) < 3 {
		q = B
		goto e
	}
	u = b + 72 + O<<2
	v = O
L:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if be == 0 {
		A = v
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bf != 0 {
		goto M
	}
	A = v + 1
	goto d
y:
	V = l2
	goto z
f:
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		s = y
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		s = y
		goto b
	}
	aX = y
	goto m
a:
	Fn2567(m, l)
	a = m.M
	Fn2567(m, n)
	a = m.M
	Fn2567(m, o)
	a = m.M
	aM = m.G1
	Fn2591(m, aM+9880, p, aM+2886)
	a = m.M
	x = k
	y = 0
	goto f
l:
	aL = 0
	k = R
	l = aL
	n = S
	o = aL
	p = T
	goto a
g:
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[34])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto N
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	d = bD
O:
	j = 1140
	if d != 0 {
		goto P
	}
	R = c
	S = 0
	T = j
	goto l
s:
	bs = m.G5
	aq = 1139
	Q = 0
	if h == Q {
		R = bs
		S = Q
		T = aq
		goto l
	}
	bt = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[35])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if as == 0 {
		goto Q
	}
	bv = m.T0[as].(func(*base.Module, int32, int32) int32)(m, h, ar)
	a = m.M
	z = bv
R:
	bx = m.G5
	if z != 0 {
		goto S
	}
	k = bx
	l = h
	n = Q
	o = 0
	p = aq
	goto a
T:
	br = m.Env.PyObject_GetAttr(m, w, ao)
	a = m.M
	h = br
	goto s
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 9951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107136
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, C+106516, b)
	a = m.M
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
V:
	bk = m.G5
	if q != bk {
		c = q
		goto g
	}
	bl = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36])))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ap == 0 {
		goto T
	}
	bn = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, w, ao)
	a = m.M
	h = bn
	goto s
p:
	if l2 < 1 {
		goto U
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bi = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < al {
		goto X
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = al + 1
X:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	q = am
	goto e
F:
	ab = l2
	goto G
M:
	bg = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bh == 0 {
		goto C
	}
	aj = v + 4
	if aj != 1 {
		u = u + 16
		v = aj
		goto L
	}
	q = B
	goto e
Q:
	bw = m.Env.PyObject_GetAttr(m, h, ar)
	a = m.M
	z = bw
	goto R
S:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	by = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < av {
		c = z
		goto g
	}
	bz = m.G5
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = aw
	if aw != 0 {
		c = z
		goto g
	}
	bA = m.G5
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	c = z
	goto g
N:
	bE = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	d = bE
	goto O
P:
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r == 0 {
		R = c
		S = d
		T = j
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = w
	f = m.Env.PyNumber_Add(m, r, i)
	a = m.M
	if f == 0 {
		k = c
		l = r
		n = d
		o = 0
		p = j
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		k = c
		l = 0
		n = d
		o = f
		p = j
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if aC == 0 {
		goto Z
	}
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+14034)
	a = m.M
	if bH != 0 {
		k = c
		l = g
		n = d
		o = f
		p = j
		goto a
	}
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		D = aD
		goto v
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		k = c
		l = g
		n = d
		o = f
		p = j
		goto a
	}
	bJ = m.G1
	bK = m.G24
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+53068)
	a = m.M
	k = c
	l = g
	n = d
	o = f
	p = j
	goto a
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		x = c
		y = D
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		x = c
		y = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = c
	y = D
	goto f
Z:
	aE = m.Env.PyObject_Call(m, d, f, g)
	a = m.M
	if aE == 0 {
		k = c
		l = g
		n = d
		o = f
		p = j
		goto a
	}
	D = aE
	goto v
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a8, b, a9, J, K, Y, ba, bb, p, A, bc, bd, be, B, Z int32
	var q, aa, d, ab, C, bf, bg, bh, ac, ad, ae, bi, bj, af, ag, D int32
	var bk, ah, ai, c, L, j, g, bl, bm, aj, bn, N, ak, O, al, am int32
	var P, Q, an, ao, bo, bp, bq, ap, aq, ar, as, R, h, at, au, av int32
	var br, S, bs, v, aw, ax, bt, bu, bv, ay, i, bw, bx, T, U, az int32
	var aA, aB, aC, w, aD, u, aE, e, aF, aG, aH, aI, aJ, aK, by, bz int32
	var bA, bB, aL, aM, aN, aO, bC, V, aP, bD, bE, E, aQ, aR, f, aS int32
	var F, aT, bF, bG, aU, aV, aW, k, l, r, n, aX, aY, aZ, a0, x int32
	var y, a1, bH, W, G, H, a2, s, t, a3, a4, o, I, a5, a6, a7 int32
	var z int32
	var bI int64
	_, _ = be, bh
	X = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	a9 = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == X {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 49377
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107136
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, C+106516, b)
	a = m.M
a:
	a7 = m.G1
	Fn3061(m, a7+49365, 208, a7+1860)
	a = m.M
	z = 0
c:
	m.G0 = b + 64
	return z
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		z = o
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		z = o
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		z = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = o
	goto c
D:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = m.G11
	if ae == bi {
		goto E
	}
	bj = m.G13
	if ae != bj {
		goto F
	}
E:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		ag = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = af + 1
	ag = 0
G:
	ai = 0
	c = q
	L = ag
H:
	j = ai
	g = 0
n:
	if L != 0 {
		goto I
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bl != bm {
		goto J
	}
	if aj <= j {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bn+j<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if ak < 1073741824 {
		am = ak
		P = N
		goto o
	}
	Q = N
p:
	R = j + 1
	h = Q
K:
	if g == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	av = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[38])))
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[39])))
	bs = *(*int32)(unsafe.Add(a, uint32(S)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, br, S, bs)
	a = m.M
	if v == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		i = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
	i = v
q:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bx = m.G32
	if bw == bx {
		goto M
	}
	w = i
	aD = -2147483647
	u = 0
	aE = b + 60
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	e = Fn3059(m, w, aE, aD)
	a = m.M
	if u == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	aJ = 211
	aK = 0
	if e != 0 {
		goto O
	}
	k = h
	l = aJ
	r = c
	n = aK
e:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if n == 0 {
		x = k
		y = l
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		x = k
		y = l
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		x = k
		y = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	x = k
	y = l
f:
	a1 = m.G1
	Fn3061(m, a1+49365, y, a1+1860)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	W = bH
	G = x
	H = 0
P:
	if 1073741823 < W {
		s = G
		t = H
		goto i
	}
	a2 = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		s = G
		t = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = G
	t = H
i:
	if s == 0 {
		o = t
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		o = t
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		o = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = t
	goto b
Q:
	if p == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
j:
	aa = 0
	d = m.Env.PyList_New(m, aa)
	a = m.M
	if d != 0 {
		goto D
	}
	ab = m.G1
	Fn3061(m, ab+49365, 209, ab+1860)
	a = m.M
	o = aa
	goto b
l:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	q = B
	goto j
m:
	ba = m.G1
	bb = Fn3150(m, l3, l1+l2<<2, b+56, b+52, l2, J, ba+49377)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb < 0 {
		goto Q
	}
	if l2 != 0 {
		q = p
		goto j
	}
	if p != 0 {
		q = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 49377
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 107136
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, A+106516, b+32)
	a = m.M
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto m
t:
	k = aU
	l = aV
	r = aW
	n = 0
	goto e
F:
	D = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if D == 0 {
		x = 0
		y = 210
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	if ah != 0 {
		ai = -1
		c = D
		L = ah
		goto H
	}
	aU = 0
	aV = 210
	aW = D
	goto t
u:
	k = h
	l = 211
	r = c
	n = 0
	goto e
v:
	k = f
	l = 213
	r = c
	n = aK
	goto e
d:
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
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar <= 1073741823 {
		goto T
	}
	s = g
	t = d
	goto i
I:
	an = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if an != 0 {
		R = j
		h = an
		goto K
	}
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto d
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = Fn3083(m, ao, bp)
	a = m.M
	if bq != 0 {
		goto U
	}
	aU = g
	aV = 210
	aW = c
	goto t
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
	Q = P
	goto p
J:
	if aj <= j {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		Q = O
		goto p
	}
	am = al
	P = O
	goto o
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
T:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	W = as
	G = g
	H = d
	goto P
L:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto V
	}
	bt = m.G20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ax, bu)
	a = m.M
	if bv == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ay = Fn3064(m, S)
	a = m.M
	if ay == 0 {
		goto u
	}
	i = ay
	goto q
M:
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
W:
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
X:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	w = T
	aD = 2
	u = U
	aE = b + 56
	goto N
O:
	by = m.G26
	if e == by {
		goto y
	}
	bz = m.G14
	if e == bz {
		goto y
	}
	bA = m.G5
	if e != bA {
		goto Y
	}
y:
	bB = m.G26
	aM = base.B2i32(e == bB)
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aM == 0 {
		goto aa
	}
	f = h
k:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS <= F {
		goto A
	}
	if F <= aS>>1 {
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F + 1
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bF+F<<2))) = f
	j = R
	g = f
	goto n
Y:
	aL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto Z
	}
	k = h
	l = aJ
	r = c
	n = e
	goto e
aa:
	bC = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[40])))
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		E = V
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aP + 1
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[40])))
	E = bE
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		f = E
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		f = E
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = E
	goto k
A:
	bG = m.Env.PyList_Append(m, d, f)
	a = m.M
	if bG != -1 {
		j = R
		g = f
		goto n
	}
	goto v
	goto v
}
func Fn3497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, W, aZ, u, X, F, Y, G, Z, a0, a1, H, aa, I, ab int32
	var v, a2, a3, a4, a5, a6, ac, J, K, ad, a7, ae, af, L, k, l int32
	var a8, a9, ba, bb, ag, q, n, g, bc, N, j, bd, ah, O, ai, P int32
	var aj, be, o, c, d, bf, bg, Q, ak, al, bh, bi, w, am, R, an int32
	var p, ao, x, ap, aq, ar, as, at, au, av, bj, bk, bl, S, bm, e int32
	var aw, ax, ay, bn, az, bo, T, aA, aB, U, aC, aD, V, aE, aF, bp int32
	var bq, br, bs, bt, y, z, aG, aH, h, i, A, aI, aJ, B, aK, aL int32
	var aM, aN, r, aO, f, aP, aQ, aR, aS, s, C, bu, bv, bw, D, aT int32
	var aU, E, aV, aW, aX, t int32
	var bx int64
	_, _ = a4, bw
	aY = m.G0
	b = aY - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	bx = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 18542
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+106516, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	aX = m.G1
	Fn3396(m, aX+18519, 47, aX+2957)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 18542
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29060
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+106516, b+32)
	a = m.M
	goto c
B:
	s = k + 2
	goto a
C:
	s = k + 3
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(g)+92))
	N = bc
D:
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	if j == 0 {
		goto E
	}
	bd = m.G5
	if j != bd {
		goto F
	}
E:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto D
	}
	O = 0
	o = O
	c = O
	d = O
G:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	if bg < 0 {
		goto H
	}
	Q = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ak < 1073741824 {
		R = Q
		an = ak
		goto p
	}
	p = Q
q:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+92))
	x = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = o
	if x == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		f = p
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		f = p
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = p
b:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if q == 0 {
		t = f
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		t = f
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		t = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = f
	goto e
s:
	ac = (2 - l2) & 3
	if ac == 0 {
		L = l2
		goto I
	}
	J = l2
	K = b + 80 + l2<<2
	ad = ac
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a7 == 0 {
		s = J
		goto a
	}
	ae = J + 1
	af = ad + -1
	if af != 0 {
		J = ae
		K = K + 4
		ad = af
		goto J
	}
	L = ae
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = L
	l = b + 80 + L<<2
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a8 == 0 {
		s = k
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a9 != 0 {
		goto L
	}
	s = k + 1
	goto a
y:
	a5 = m.G1
	a6 = Fn3498(m, l3, X, b+64, b+80, l2, u, a5+18542)
	a = m.M
	if a6 < 0 {
		goto c
	}
	goto s
n:
	if l2 != 2 {
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	a0 = m.G1
	a1 = Fn3498(m, l3, X, b+64, b+80, l2, u, a0+18542)
	a = m.M
	if a1 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
L:
	ba = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if ba == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bb == 0 {
		goto C
	}
	ag = k + 4
	if ag != 2 {
		k = ag
		l = l + 16
		goto K
	}
	goto f
F:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
Q:
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
R:
	be = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	o = j
	c = P
	d = be
	goto G
S:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn3499(m, g, bk)
	a = m.M
	if bl != 0 {
		goto T
	}
	Fn3500(m, g, c, o, d)
	a = m.M
	h = 51
	i = av
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if i == 0 {
		r = h
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		r = h
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		r = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = h
h:
	aO = m.G1
	Fn3396(m, aO+18519, r, aO+2957)
	a = m.M
	f = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
	p = R
	goto q
H:
	al = m.Env.PyObject_IsSubclass(m, n, q)
	a = m.M
	if al == -1 {
		goto S
	}
	bh = m.G14
	bi = m.G26
	if al != 0 {
		goto U
	}
	w = bh
V:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		p = w
		goto q
	}
	R = w
	an = am
	goto p
U:
	w = bi
	goto V
T:
	S = m.G1
	Fn3396(m, S+18519, 51, S+2957)
	a = m.M
	Fn3496(m, g, b+64, b+92, b+88)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[43])))
	e = Fn3392(m, bm)
	a = m.M
	if e == 0 {
		goto t
	}
	aw = m.Env.PyObject_IsInstance(m, n, e)
	a = m.M
	if aw == -1 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aw == 0 {
		goto W
	}
	bn = m.G14
	az = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < az {
		goto X
	}
	bo = m.G14
	*(*int32)(unsafe.Add(a, uint32(bo))) = az + 1
X:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	Fn3500(m, g, c, o, d)
	a = m.M
	bp = m.G14
	f = bp
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3500(m, g, c, o, d)
	a = m.M
	z = 53
	if y == 0 {
		h = z
		i = e
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		h = z
		i = e
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		h = z
		i = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = z
	i = e
	goto g
W:
	bq = m.Env.PyThreadState_Get(m)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3421(m, bq, br, bs, bt)
	a = m.M
	Fn3500(m, g, c, o, d)
	a = m.M
	r = 55
	goto h
}
func Fn4013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, a1, b, z, A, B, R, C, S, D, T, E, U, F, a2, a3 int32
	var V, a4, W, a5, X, h, Y, a6, Z, a7, aa, i, a8, G, a9, H int32
	var ba, p, ab, I, J, ac, K, ad, L, ae, bb, af, bc, ag, ah, bd int32
	var ai, be, aj, j, bf, ak, al, bg, bh, bi, d, k, bj, am, l, n int32
	var f, bk, an, bl, bm, c, N, ao, O, bn, e, ap, bo, bp, q, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, P, aB, aC, aD, aE, g int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, r, aN, aO, Q, s, bq, br, bs int32
	var t, aP, aQ, u, aR, aS, v, aT, aU, w, aV, aW, x, aX, aY, aZ int32
	var o int32
	var a0, bt, bu, bv int64
	_, _, _ = bf, bi, bs
	y = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	z = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == y {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 61564
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29060
	bf = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto B
	}
	ak = j + 7696
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 3 {
		goto D
	}
	al = 4
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, j+106516, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aZ = m.G1
	Fn3811(m, aZ+61535, 1513, aZ+1634)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 61564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, s+106516, b+32)
	a = m.M
	goto e
b:
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[47])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if an == 0 {
		goto F
	}
	bl = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	c = bl
G:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto H
	}
	ao = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	O = ao
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bn = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[48])))
	if e == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
J:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[49])))
	q = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483645), e)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if q == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		g = ay
		goto v
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	g = aA
v:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if n == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		o = g
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		o = g
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = g
	goto d
m:
	switch l2 + -3 {
	case 0:
		I = y
		goto y
	case 1:
		goto K
	default:
		goto A
	}
n:
	F = 0
	a2 = m.G1
	a3 = Fn3972(m, l3, l1+l2<<2, b+64, F, b+96, l2, A, a2+61564, F)
	a = m.M
	if a3 < F {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		h = V
		goto L
	}
	a4 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < W {
		goto M
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	h = X
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y != 0 {
		i = Y
		goto N
	}
	a6 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Z {
		goto O
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	i = aa
N:
	if 2 < uint32(l2) {
		d = h
		k = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a8 != 0 {
		goto P
	}
	Q = l2
	goto j
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto n
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
P:
	G = l2 + 1
	if G == 3 {
		d = h
		k = i
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if a9 == 0 {
		Q = G
		goto j
	}
	H = l2 + 2
	if H == 3 {
		d = h
		k = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if ba == 0 {
		Q = H
		goto j
	}
	d = h
	k = i
	goto b
y:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	if I != 0 {
		ah = I
		goto X
	}
	bb = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < af {
		goto Y
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = af + 1
Y:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	ah = ag
X:
	bd = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ai {
		goto Z
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ai + 1
Z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	d = ah
	k = aj
	goto b
K:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	I = p
	goto y
B:
	ak = j + 8377
	goto C
D:
	al = 3
	goto E
F:
	bm = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	c = bm
	goto G
a:
	aE = m.G1
	Fn3811(m, aE+61535, 1521, aE+1634)
	a = m.M
	g = 0
	goto v
I:
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		aC = P
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB
ab:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, G, a2, H, I, U, J, V, K, W, L, a3, a4, X, a5 int32
	var Y, a6, Z, s, aa, a7, ab, a8, ac, t, a9, N, ba, u, ad, O int32
	var P, ae, Q, af, bb, ag, bc, ah, ai, bd, aj, be, ak, n, bf, al int32
	var am, bg, bh, bi, h, i, an, v, R, S, ao, bj, ap, aq, j, bk int32
	var bl, ar, as, at, au, av, c, aw, ax, ay, az, w, d, aA, bm, bn int32
	var bo, aB, bp, bq, br, o, aC, bs, bt, bu, bv, e, p, q, aD, aE int32
	var k, l, aF, f, g, aG, aH, x, aI, aJ, y, aK, aL, z, aM, aN int32
	var A, aO, aP, aQ, B, bw, bx, by, C, aR, aS, D, aT, aU, E, aV int32
	var aW, F, aX, aY, aZ, r int32
	var a0, bz, bA, T int64
	_, _, _, _ = bf, bi, bk, by
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	G = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	bz = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 13114
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	bf = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	al = n + 7696
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 2 {
		goto A
	}
	am = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, n+106516, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aZ = m.G1
	Fn3811(m, aZ+13085, 1528, aZ+1634)
	a = m.M
	r = 0
c:
	m.G0 = b + 112
	return r
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 13114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29060
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+106516, b+32)
	a = m.M
	goto f
d:
	an = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[53])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[54])))
	if ao < 1 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bj != 24 {
		goto t
	}
	ap = m.G1
	aq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[54]))) = aq
	j = *(*int32)(unsafe.Add(a, uint32(ap+938036+aq<<2)+2564))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(j))) = T
	bk = m.Env.PyObject_Init(m, j, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ax {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
G:
	w = 1582
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		k = c
		l = w
		goto a
	}
	aA = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[55])))
	bn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[56])))
	bo = m.Env.PyDict_SetItem(m, d, bm, bn)
	a = m.M
	if bo < 0 {
		goto j
	}
	aB = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[56])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < 0 {
		goto j
	}
	o = m.G1
	aC = 0
	bs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	e = Fn3795(m, o+763604, aC, bs, c, bt, bu, bv)
	a = m.M
	if e == aC {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	if p == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= q {
		f = e
		g = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		f = e
		g = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		f = e
		g = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	g = c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		r = f
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		r = f
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		r = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = f
	goto c
o:
	switch l2 + -2 {
	case 0:
		O = 0
		goto v
	case 1:
		goto H
	default:
		goto x
	}
p:
	L = 0
	a3 = m.G1
	a4 = Fn3972(m, l3, l1+l2<<2, b+64, L, b+96, l2, H, a3+13114, L)
	a = m.M
	if a4 < L {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		s = X
		goto I
	}
	a5 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Y {
		goto J
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = Y + 1
J:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	s = Z
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa != 0 {
		t = aa
		goto K
	}
	a7 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ab {
		goto L
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = ab + 1
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	t = ac
K:
	if 1 < uint32(l2) {
		h = t
		i = s
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aQ = l2
		goto s
	}
	N = l2 + 1
	if N == 2 {
		h = t
		i = s
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if ba == 0 {
		aQ = N
		goto s
	}
	h = t
	i = s
	goto d
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto q
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto r
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	if O != 0 {
		ai = O
		goto R
	}
	bb = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ag {
		goto S
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ag + 1
S:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = ah
R:
	bd = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < aj {
		goto T
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = aj + 1
T:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	h = ak
	i = ai
	goto d
H:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	O = u
	goto v
y:
	al = n + 8377
	goto z
A:
	am = 2
	goto B
a:
	aF = m.G1
	Fn3811(m, aF+13085, l, aF+1634)
	a = m.M
	f = 0
	g = k
	goto e
t:
	bl = *(*int32)(unsafe.Add(a, uint32(v)+152))
	ar = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto C
	}
	as = 1528
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		k = at
		l = as
		goto a
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	k = av
	l = as
	goto a
j:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		k = c
		l = w
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		k = c
		l = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = c
	l = w
	goto a
}
func Fn4964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a3, b, a4, F, G, T, a5, a6, o, y, a7, a8, a9, z, U int32
	var A, V, ba, H, bb, r, W, B, bc, bd, be, X, Y, Z, bf, bg int32
	var bh, aa, k, bi, bj, I, J, ab, ac, ad, ae, p, af, s, ag, ah int32
	var c, ai, aj, ak, al, K, bk, am, bl, L, bm, t, an, ao, bn, bo int32
	var bp, ap, n, C, aq, D, ar, as, bq, N, br, u, at, au, bs, bt int32
	var bu, av, l, bv, bw, O, P, aw, ax, ay, az, v, aA, q, aB, aC int32
	var d, aD, aE, aF, aG, bx, by, bz, bA, aH, aI, aJ, aK, aL, Q, aM int32
	var aN, aO, aP, aQ, bB, R, bC, w, aR, aS, bD, bE, bF, aT, aU, e int32
	var f, g, aV, h, i, j, aW, aX, aY, aZ, E, a0, a1, a2, x int32
	var bG int64
	_, _ = a9, be
	S = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	a4 = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	if l3 == S {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 66891
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 107136
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, B+106516, b)
	a = m.M
c:
	a2 = m.G1
	Fn4659(m, a2+66864, 329, a2+1823)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
b:
	if i == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if j == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		x = h
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		x = h
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = h
	goto d
a:
	aV = m.G1
	Fn4659(m, aV+66864, g, aV+1823)
	a = m.M
	h = 0
	i = e
	j = f
	goto b
n:
	aU = 0
	e = aU
	f = aU
	g = 330
	goto a
g:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = m.G32
	if bi == bj {
		goto B
	}
	p = 0
	af = b + 60
	s = k
	ag = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	ah = 0
	c = Fn4655(m, s, af, ag, ah)
	a = m.M
	if p == ah {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	K = 0
	if c != 0 {
		goto D
	}
	e = 0
	f = K
	g = 330
	goto a
E:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto F
	}
	bf = m.G20
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, Z, bg)
	a = m.M
	if bh == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	aa = Fn4666(m, H)
	a = m.M
	if aa == 0 {
		goto n
	}
	k = aa
	goto g
G:
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
i:
	V = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[63])))
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[64])))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ba, H, bb)
	a = m.M
	if r == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		k = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 1
	k = r
	goto g
l:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	A = z
	goto i
m:
	a5 = m.G1
	a6 = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, F, a5+66891)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto G
	}
	if l2 != 0 {
		A = o
		goto i
	}
	if o != 0 {
		A = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 66891
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107136
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, y+106516, b+32)
	a = m.M
	goto c
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto m
B:
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
K:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	p = J
	af = b + 56
	s = I
	ag = 2
	goto C
D:
	bk = m.G5
	if c == bk {
		goto q
	}
	am = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	L = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[65])))
	bm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bl, L, bm)
	a = m.M
	if t == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		n = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	n = t
r:
	C = 0
	aq = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if aq < C {
		goto M
	}
	if 1073741823 < D {
		goto s
	}
	ar = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if aq != 1 {
		goto q
	}
	as = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[66])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if u == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		l = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	l = u
t:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = m.G32
	if bv == bw {
		goto O
	}
	v = l
	aA = b + 60
	q = 0
	aB = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aC = 0
	d = Fn4655(m, v, aA, aB, aC)
	a = m.M
	if q == aC {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if d == 0 {
		goto k
	}
	bx = m.G26
	if d == bx {
		goto v
	}
	by = m.G14
	if d == by {
		goto v
	}
	bz = m.G5
	if d != bz {
		goto Q
	}
v:
	bA = m.G26
	aN = base.B2i32(d == bA)
R:
	if aN == 0 {
		goto S
	}
	aO = 0
	aP = Fn4965(m, d, aO, aO)
	a = m.M
	if aP != 0 {
		h = aP
		i = c
		j = d
		goto b
	}
	e = c
	f = d
	g = 334
	goto a
k:
	e = c
	f = 0
	g = 332
	goto a
M:
	Q = 331
	if 1073741823 < D {
		e = c
		f = C
		g = Q
		goto a
	}
	aM = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		e = c
		f = C
		g = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = c
	f = C
	g = Q
	goto a
q:
	aI = 0
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		h = aJ
		i = c
		j = aI
		goto b
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	h = aL
	i = c
	j = aI
	goto b
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto w
	}
	bn = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ao, bo)
	a = m.M
	if bp != 0 {
		goto T
	}
	e = c
	f = K
	g = 331
	goto a
w:
	ap = Fn4666(m, L)
	a = m.M
	if ap != 0 {
		n = ap
		goto r
	}
	e = c
	f = K
	g = 331
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
N:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto U
	}
	bs = m.G20
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, au, bt)
	a = m.M
	if bu == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	av = Fn4666(m, N)
	a = m.M
	if av == 0 {
		goto k
	}
	l = av
	goto t
O:
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
V:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ax {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
W:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	v = O
	aA = b + 56
	q = P
	aB = 2
	goto P
Q:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aH {
		aN = aH
		goto R
	}
	e = c
	f = d
	g = 333
	goto a
S:
	aQ = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[63])))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[67])))
	bC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bB, R, bC)
	a = m.M
	if w == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		h = w
		i = c
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
	h = w
	i = c
	j = d
	goto b
X:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto y
	}
	bD = m.G20
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aS, bE)
	a = m.M
	if bF != 0 {
		goto Y
	}
	e = c
	f = d
	g = 335
	goto a
y:
	aT = Fn4666(m, R)
	a = m.M
	if aT != 0 {
		h = aT
		i = c
		j = d
		goto b
	}
	e = c
	f = d
	g = 335
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
}
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, C, aV, D, E, P, F, Q, aW, aX, R, aY, S, aZ, T int32
	var k, U, a0, V, a1, W, l, a2, G, a3, H, X, I, Y, a4, n int32
	var a5, Z, a6, J, o, a7, a8, a9, p, i, e, ba, bb, bc, q, aa int32
	var bd, ab, ac, r, K, be, bf, bg, ad, ae, bh, bi, c, af, ag, g int32
	var L, ah, N, bj, f, ai, bk, bl, s, aj, ak, al, am, an, ao, ap int32
	var aq, bm, ar, bn, as, bo, bp, at, au, av, aw, O, ax, ay, az, d int32
	var aA, h, t, aB, aC, u, aD, aE, v, aF, aG, w, aH, aI, aJ, x int32
	var bq, br, bs, y, aK, aL, z, aM, aN, A, aO, aP, B, aQ, aR, aS int32
	var j int32
	var aT, bt, bu int64
	_, _ = a9, bs
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	C = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bt = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29060
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, o+106516, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aS = m.G1
	Fn5307(m, aS+83963, 213, aS+1509)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29060
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, x+106516, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto z
	}
	ba = m.G1
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+52915)
	a = m.M
	d = 220
a:
	aA = m.G1
	Fn5307(m, aA+83963, d, aA+1509)
	a = m.M
	h = 0
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = h
	goto c
l:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	a4 = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(a4)))
	if n < 1073741824 {
		goto C
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
q:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	p = J
	i = J
	goto d
m:
	aW = m.G1
	aX = Fn5347(m, l3, l1+l2<<2, b+64, b+96, l2, D, aW+86993)
	a = m.M
	if aX < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		k = R
		goto D
	}
	aY = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < S {
		goto E
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S + 1
E:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	k = T
D:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		l = U
		goto F
	}
	a0 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < V {
		goto G
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = V + 1
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	l = W
F:
	if 1 < uint32(l2) {
		p = l
		i = k
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a2 == 0 {
		aJ = l2
		goto o
	}
	G = l2 + 1
	if G == 2 {
		p = l
		i = k
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if a3 == 0 {
		aJ = G
		goto o
	}
	p = l
	i = k
	goto d
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto n
C:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if n == 1073741823 {
		goto q
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = n + 2
	goto q
z:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
J:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = b + 68
	ac = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[71])))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[72])))
	if K != be {
		goto K
	}
	ad = 24
L:
	ae = *(*int32)(unsafe.Add(a, uint32(r+ad)))
	if ae == 0 {
		goto r
	}
	bh = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, ab, -2147483646, 0)
	a = m.M
	c = bh
M:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	g = 220
	if c == 0 {
		d = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		N = L
		goto N
	}
	ah = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	N = ah
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bj = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[73])))
	if f == 0 {
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
P:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[74])))
	s = m.Env.PyObject_VectorcallMethod(m, bl, b+64, int32(-2147483646), f)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if s == 0 {
		d = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[75])))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if as == 0 {
		goto Q
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, q, ar, i)
	a = m.M
	at = bo
R:
	if 0 <= at {
		goto S
	}
	d = 221
	goto a
r:
	bi = m.Env.PyObject_VectorcallDict(m, r, ab, int32(-2147483646), int32(0))
	a = m.M
	c = bi
	goto M
K:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ad = bg
	goto L
O:
	if 1073741823 < N {
		d = g
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		ay = O
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = g
		goto a
	}
	ay = ax
T:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = g
	goto a
Q:
	bp = m.Env.PyObject_SetAttr(m, q, ar, i)
	a = m.M
	at = bp
	goto R
S:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		h = au
		goto p
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	h = aw
	goto p
}
func Fn5364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, C, aV, D, E, P, F, Q, aW, aX, R, aY, S, aZ, T int32
	var k, U, a0, V, a1, W, l, a2, G, a3, H, X, I, Y, a4, n int32
	var a5, Z, a6, J, o, a7, a8, a9, p, i, e, ba, bb, bc, q, aa int32
	var bd, ab, ac, r, K, be, bf, bg, ad, ae, bh, bi, c, af, ag, g int32
	var L, ah, N, bj, f, ai, bk, bl, s, aj, ak, al, am, an, ao, ap int32
	var aq, bm, ar, bn, as, bo, bp, at, au, av, aw, O, ax, ay, az, d int32
	var aA, h, t, aB, aC, u, aD, aE, v, aF, aG, w, aH, aI, aJ, x int32
	var bq, br, bs, y, aK, aL, z, aM, aN, A, aO, aP, B, aQ, aR, aS int32
	var j int32
	var aT, bt, bu int64
	_, _ = a9, bs
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	C = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bt = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29060
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, o+106516, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aS = m.G1
	Fn5307(m, aS+84014, 235, aS+1509)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29060
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, x+106516, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto z
	}
	ba = m.G1
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+52915)
	a = m.M
	d = 242
a:
	aA = m.G1
	Fn5307(m, aA+84014, d, aA+1509)
	a = m.M
	h = 0
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = h
	goto c
l:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	a4 = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(a4)))
	if n < 1073741824 {
		goto C
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
q:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	p = J
	i = J
	goto d
m:
	aW = m.G1
	aX = Fn5347(m, l3, l1+l2<<2, b+64, b+96, l2, D, aW+86993)
	a = m.M
	if aX < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		k = R
		goto D
	}
	aY = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < S {
		goto E
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S + 1
E:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	k = T
D:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		l = U
		goto F
	}
	a0 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < V {
		goto G
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = V + 1
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	l = W
F:
	if 1 < uint32(l2) {
		p = l
		i = k
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a2 == 0 {
		aJ = l2
		goto o
	}
	G = l2 + 1
	if G == 2 {
		p = l
		i = k
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if a3 == 0 {
		aJ = G
		goto o
	}
	p = l
	i = k
	goto d
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto n
C:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if n == 1073741823 {
		goto q
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = n + 2
	goto q
z:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
J:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = b + 68
	ac = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[71])))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[72])))
	if K != be {
		goto K
	}
	ad = 24
L:
	ae = *(*int32)(unsafe.Add(a, uint32(r+ad)))
	if ae == 0 {
		goto r
	}
	bh = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, ab, -2147483646, 0)
	a = m.M
	c = bh
M:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	g = 242
	if c == 0 {
		d = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		N = L
		goto N
	}
	ah = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	N = ah
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bj = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[73])))
	if f == 0 {
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
P:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[74])))
	s = m.Env.PyObject_VectorcallMethod(m, bl, b+64, int32(-2147483646), f)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if s == 0 {
		d = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[75])))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if as == 0 {
		goto Q
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, q, ar, i)
	a = m.M
	at = bo
R:
	if 0 <= at {
		goto S
	}
	d = 243
	goto a
r:
	bi = m.Env.PyObject_VectorcallDict(m, r, ab, int32(-2147483646), int32(0))
	a = m.M
	c = bi
	goto M
K:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ad = bg
	goto L
O:
	if 1073741823 < N {
		d = g
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		ay = O
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = g
		goto a
	}
	ay = ax
T:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = g
	goto a
Q:
	bp = m.Env.PyObject_SetAttr(m, q, ar, i)
	a = m.M
	at = bp
	goto R
S:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		h = au
		goto p
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	h = aw
	goto p
}
func Fn6761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, a8, e, g, a9, ba, W, bb, bc, bd, be, o, J, bf, X, Y int32
	var Z, bg, bh, bi, bj, bk, aa, h, p, v, ab, w, bl, ac, bm, bn int32
	var bo, bp, bq, ad, k, D, ae, br, K, bs, x, af, ag, bt, bu, bv int32
	var ah, i, bw, ai, bx, aj, by, bz, j, L, ak, al, bA, bB, N, O int32
	var am, an, ao, ap, q, y, aq, ar, bC, bD, as, z, at, au, av, aw int32
	var P, ax, ay, az, Q, aA, aB, E, aC, aD, aE, aF, R, S, f, n int32
	var r, A, aG, aH, aI, bE, F, aJ, aK, T, U, G, aL, aM, V, aN int32
	var bF, B, H, aO, aP, bG, aQ, aR, aS, aT, aU, C, bH, aV, bI, bJ int32
	var bK, bL, bM, bN, bO, aW, aX, aY, b, c, d, aZ, a0, a1, a2, l int32
	var bP, a3, I, s, a4, a5, a6, a7, bQ, bR, t int32
	_ = bk
	u = 0
	a8 = m.G0
	e = a8 - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a9 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		t = u
	}
c:
	m.G0 = e + 16
	return t
g:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = bR
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto g
f:
	m.Env.PyErr_Clear(m)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		goto e
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = a7 + 1
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = B
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	t = I
	goto c
b:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bP == 0 {
		goto e
	}
	Fn6696(m, 1)
	a = m.M
	a3 = m.G1
	Fn6255(m, a3+16212, l, a3+2714)
	a = m.M
	goto e
a:
	if c == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if d == 0 {
		l = b
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		l = b
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		l = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = b
	goto b
C:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[77])))
	aW = m.Env.X_PyObject_GC_New(m, bO)
	a = m.M
	if aW != 0 {
		I = aW
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		t = u
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		t = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = u
	goto c
D:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == 0 {
		b = r
		c = f
		d = n
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if C == 0 {
		b = r
		c = f
		d = n
		goto a
	}
	bH = m.G63
	aV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if C == aV {
		s = f
		goto f
	}
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.G35
	if C == bJ {
		b = r
		c = f
		d = n
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if C == bL {
		b = r
		c = f
		d = n
		goto a
	}
	bM = Fn6292(m, C, aV)
	a = m.M
	if bM != 0 {
		s = f
		goto f
	}
	b = r
	c = f
	d = n
	goto a
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	if G == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aN {
		B = V
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = bF
E:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bG = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[78])))
	if aQ == 0 {
		goto C
	}
	aR = m.G1
	aS = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[78]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aR+960100+aS<<2)+uint32(_consts[79])))
	m.Env.X_Py_NewReference(m, aT)
	a = m.M
	I = aT
	goto q
d:
	n = 0
	r = 698
	A = Fn6774(m, f)
	a = m.M
	if A == n {
		b = r
		c = f
		d = n
		goto a
	}
	aG = Fn6701(m, l0, A, e+12)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if aG == 1 {
		goto F
	}
	if aG != 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = bE
	U = f
	goto i
l:
	b = 703
	c = R
	d = S
	goto a
B:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aF
	if l2 != 0 {
		f = aE
		goto d
	}
	R = aE
	S = aF
	goto l
A:
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	if l2 != 0 {
		goto G
	}
	b = 699
	c = k
	d = D
	goto a
z:
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	if l2 != 0 {
		goto H
	}
	v = 698
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ab == 0 {
		b = v
		c = h
		d = p
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if w == 0 {
		b = v
		c = h
		d = p
		goto a
	}
	bl = m.G63
	ac = *(*int32)(unsafe.Add(a, uint32(bl)))
	if w == ac {
		s = h
		goto f
	}
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.G35
	if w == bn {
		b = v
		c = h
		d = p
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if w == bp {
		b = v
		c = h
		d = p
		goto a
	}
	bq = Fn6292(m, w, ac)
	a = m.M
	if bq == 0 {
		b = v
		c = h
		d = p
		goto a
	}
	s = h
	goto f
y:
	ba = m.G5
	if l2 == ba {
		goto I
	}
	W = 695
	if l2 == 0 {
		l = W
		goto b
	}
	bb = m.G1
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+38893)
	a = m.M
	l = W
	goto b
I:
	be = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	if J != bf {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		f = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
	f = o
	goto d
J:
	Y = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if Y == 0 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z != 0 {
		goto L
	}
K:
	bg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, bh+28917, e)
	a = m.M
	l = 698
	goto b
L:
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aa != 0 {
		f = aa
		goto d
	}
	l = 698
	goto b
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		T = l2
		U = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
	T = l2
	U = h
	goto i
G:
	ae = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[80])))
	K = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[81])))
	bs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, br, K, bs)
	a = m.M
	if x == 0 {
		goto M
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		i = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
	i = x
s:
	bw = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[82])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aj == 0 {
		goto N
	}
	by = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, i, ai)
	a = m.M
	j = by
O:
	L = 703
	if j != 0 {
		goto P
	}
	b = L
	c = k
	d = i
	goto a
M:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto Q
	}
	bt = m.G20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ag, bu)
	a = m.M
	if bv == 0 {
		R = k
		S = D
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ah = Fn6258(m, K)
	a = m.M
	if ah == 0 {
		R = k
		S = D
		goto l
	}
	i = ah
	goto s
N:
	bz = m.Env.PyObject_GetAttr(m, i, ai)
	a = m.M
	j = bz
	goto O
P:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bB = m.G32
	if bA == bB {
		goto R
	}
	q = 0
	y = j
	aq = e + 8
	ar = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bD
	as = 0
	z = Fn6235(m, y, aq, ar, as)
	a = m.M
	if q == as {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	P = 0
	if z == P {
		b = L
		c = k
		d = P
		goto a
	}
	ax = Fn6701(m, l0, z, e+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if ax == 1 {
		goto T
	}
	if ax != 0 {
		b = L
		c = k
		d = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	f = k
	goto d
R:
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
U:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
V:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	q = O
	y = N
	aq = e + 4
	ar = 2
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn6764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, a8, e, g, a9, ba, W, bb, bc, bd, be, o, J, bf, X, Y int32
	var Z, bg, bh, bi, bj, bk, aa, h, p, v, ab, w, bl, ac, bm, bn int32
	var bo, bp, bq, ad, k, D, ae, br, K, bs, x, af, ag, bt, bu, bv int32
	var ah, i, bw, ai, bx, aj, by, bz, j, L, ak, al, bA, bB, N, O int32
	var am, an, ao, ap, q, y, aq, ar, bC, bD, as, z, at, au, av, aw int32
	var P, ax, ay, az, Q, aA, aB, E, aC, aD, aE, aF, R, S, f, n int32
	var r, A, aG, aH, aI, bE, F, aJ, aK, T, U, G, aL, aM, V, aN int32
	var bF, B, H, aO, aP, bG, aQ, aR, aS, aT, aU, C, bH, aV, bI, bJ int32
	var bK, bL, bM, bN, bO, aW, aX, aY, b, c, d, aZ, a0, a1, a2, l int32
	var bP, a3, I, s, a4, a5, a6, a7, bQ, bR, t int32
	_ = bk
	u = 0
	a8 = m.G0
	e = a8 - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a9 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		t = u
	}
c:
	m.G0 = e + 16
	return t
g:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = bR
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto g
f:
	m.Env.PyErr_Clear(m)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		goto e
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = a7 + 1
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = B
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	t = I
	goto c
b:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bP == 0 {
		goto e
	}
	Fn6696(m, 1)
	a = m.M
	a3 = m.G1
	Fn6255(m, a3+5677, l, a3+2714)
	a = m.M
	goto e
a:
	if c == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if d == 0 {
		l = b
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		l = b
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		l = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = b
	goto b
C:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[77])))
	aW = m.Env.X_PyObject_GC_New(m, bO)
	a = m.M
	if aW != 0 {
		I = aW
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		t = u
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		t = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = u
	goto c
D:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == 0 {
		b = r
		c = f
		d = n
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if C == 0 {
		b = r
		c = f
		d = n
		goto a
	}
	bH = m.G63
	aV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if C == aV {
		s = f
		goto f
	}
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.G35
	if C == bJ {
		b = r
		c = f
		d = n
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if C == bL {
		b = r
		c = f
		d = n
		goto a
	}
	bM = Fn6292(m, C, aV)
	a = m.M
	if bM != 0 {
		s = f
		goto f
	}
	b = r
	c = f
	d = n
	goto a
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	if G == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aN {
		B = V
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = bF
E:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bG = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[78])))
	if aQ == 0 {
		goto C
	}
	aR = m.G1
	aS = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[78]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aR+960100+aS<<2)+uint32(_consts[79])))
	m.Env.X_Py_NewReference(m, aT)
	a = m.M
	I = aT
	goto q
d:
	n = 0
	r = 776
	A = Fn6774(m, f)
	a = m.M
	if A == n {
		b = r
		c = f
		d = n
		goto a
	}
	aG = Fn6701(m, l0, A, e+12)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if aG == 1 {
		goto F
	}
	if aG != 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = bE
	U = f
	goto i
l:
	b = 780
	c = R
	d = S
	goto a
B:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aF
	if l2 != 0 {
		f = aE
		goto d
	}
	R = aE
	S = aF
	goto l
A:
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	if l2 != 0 {
		goto G
	}
	b = 777
	c = k
	d = D
	goto a
z:
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	if l2 != 0 {
		goto H
	}
	v = 776
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ab == 0 {
		b = v
		c = h
		d = p
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if w == 0 {
		b = v
		c = h
		d = p
		goto a
	}
	bl = m.G63
	ac = *(*int32)(unsafe.Add(a, uint32(bl)))
	if w == ac {
		s = h
		goto f
	}
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.G35
	if w == bn {
		b = v
		c = h
		d = p
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if w == bp {
		b = v
		c = h
		d = p
		goto a
	}
	bq = Fn6292(m, w, ac)
	a = m.M
	if bq == 0 {
		b = v
		c = h
		d = p
		goto a
	}
	s = h
	goto f
y:
	ba = m.G5
	if l2 == ba {
		goto I
	}
	W = 773
	if l2 == 0 {
		l = W
		goto b
	}
	bb = m.G1
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+38893)
	a = m.M
	l = W
	goto b
I:
	be = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	if J != bf {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		f = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
	f = o
	goto d
J:
	Y = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if Y == 0 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z != 0 {
		goto L
	}
K:
	bg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, bh+28917, e)
	a = m.M
	l = 776
	goto b
L:
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aa != 0 {
		f = aa
		goto d
	}
	l = 776
	goto b
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		T = l2
		U = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
	T = l2
	U = h
	goto i
G:
	ae = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[80])))
	K = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[81])))
	bs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, br, K, bs)
	a = m.M
	if x == 0 {
		goto M
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		i = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
	i = x
s:
	bw = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[82])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aj == 0 {
		goto N
	}
	by = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, i, ai)
	a = m.M
	j = by
O:
	L = 780
	if j != 0 {
		goto P
	}
	b = L
	c = k
	d = i
	goto a
M:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto Q
	}
	bt = m.G20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ag, bu)
	a = m.M
	if bv == 0 {
		R = k
		S = D
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ah = Fn6258(m, K)
	a = m.M
	if ah == 0 {
		R = k
		S = D
		goto l
	}
	i = ah
	goto s
N:
	bz = m.Env.PyObject_GetAttr(m, i, ai)
	a = m.M
	j = bz
	goto O
P:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bB = m.G32
	if bA == bB {
		goto R
	}
	q = 0
	y = j
	aq = e + 8
	ar = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bD
	as = 0
	z = Fn6235(m, y, aq, ar, as)
	a = m.M
	if q == as {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	P = 0
	if z == P {
		b = L
		c = k
		d = P
		goto a
	}
	ax = Fn6701(m, l0, z, e+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if ax == 1 {
		goto T
	}
	if ax != 0 {
		b = L
		c = k
		d = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	f = k
	goto d
R:
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
U:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
V:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	q = O
	y = N
	aq = e + 4
	ar = 2
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn6961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, G, a2, H, I, U, J, V, K, W, L, a3, a4, X, a5 int32
	var Y, a6, Z, s, aa, a7, ab, a8, ac, t, a9, N, ba, u, ad, O int32
	var P, ae, Q, af, bb, ag, bc, ah, ai, bd, aj, be, ak, n, bf, al int32
	var am, bg, bh, bi, h, i, an, v, R, S, ao, bj, ap, aq, j, bk int32
	var bl, ar, as, at, au, av, c, aw, ax, ay, az, w, d, aA, bm, bn int32
	var bo, aB, bp, bq, br, o, aC, bs, bt, bu, bv, e, p, q, aD, aE int32
	var k, l, aF, f, g, aG, aH, x, aI, aJ, y, aK, aL, z, aM, aN int32
	var A, aO, aP, aQ, B, bw, bx, by, C, aR, aS, D, aT, aU, E, aV int32
	var aW, F, aX, aY, aZ, r int32
	var a0, bz, bA, T int64
	_, _, _, _ = bf, bi, bk, by
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	G = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	bz = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 13114
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	bf = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	al = n + 7696
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 2 {
		goto A
	}
	am = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, n+106516, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aZ = m.G1
	Fn6255(m, aZ+13049, 3625, aZ+2714)
	a = m.M
	r = 0
c:
	m.G0 = b + 112
	return r
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 13114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29060
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+106516, b+32)
	a = m.M
	goto f
d:
	an = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[87])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[88])))
	if ao < 1 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bj != 24 {
		goto t
	}
	ap = m.G1
	aq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[88]))) = aq
	j = *(*int32)(unsafe.Add(a, uint32(ap+960100+aq<<2)+uint32(_consts[91])))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(j))) = T
	bk = m.Env.PyObject_Init(m, j, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ax {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
G:
	w = 3684
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		k = c
		l = w
		goto a
	}
	aA = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[89])))
	bn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[90])))
	bo = m.Env.PyDict_SetItem(m, d, bm, bn)
	a = m.M
	if bo < 0 {
		goto j
	}
	aB = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[92])))
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[90])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < 0 {
		goto j
	}
	o = m.G1
	aC = 0
	bs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	e = Fn6233(m, o+819140, aC, bs, c, bt, bu, bv)
	a = m.M
	if e == aC {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	if p == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= q {
		f = e
		g = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		f = e
		g = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		f = e
		g = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	g = c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		r = f
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		r = f
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		r = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = f
	goto c
o:
	switch l2 + -2 {
	case 0:
		O = 0
		goto v
	case 1:
		goto H
	default:
		goto x
	}
p:
	L = 0
	a3 = m.G1
	a4 = Fn6687(m, l3, l1+l2<<2, b+64, L, b+96, l2, H, a3+13114, L)
	a = m.M
	if a4 < L {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		s = X
		goto I
	}
	a5 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Y {
		goto J
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = Y + 1
J:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	s = Z
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa != 0 {
		t = aa
		goto K
	}
	a7 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ab {
		goto L
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = ab + 1
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	t = ac
K:
	if 1 < uint32(l2) {
		h = t
		i = s
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aQ = l2
		goto s
	}
	N = l2 + 1
	if N == 2 {
		h = t
		i = s
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if ba == 0 {
		aQ = N
		goto s
	}
	h = t
	i = s
	goto d
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto q
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto r
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	if O != 0 {
		ai = O
		goto R
	}
	bb = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ag {
		goto S
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ag + 1
S:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = ah
R:
	bd = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < aj {
		goto T
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = aj + 1
T:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	h = ak
	i = ai
	goto d
H:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	O = u
	goto v
y:
	al = n + 8377
	goto z
A:
	am = 2
	goto B
a:
	aF = m.G1
	Fn6255(m, aF+13049, l, aF+2714)
	a = m.M
	f = 0
	g = k
	goto e
t:
	bl = *(*int32)(unsafe.Add(a, uint32(v)+152))
	ar = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto C
	}
	as = 3625
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		k = at
		l = as
		goto a
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	k = av
	l = as
	goto a
j:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		k = c
		l = w
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		k = c
		l = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = c
	l = w
	goto a
}
func Fn7141(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, e, K, L, N, O, P, Q, R, S, T, t, d int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, u, f int32
	var ai, aj, ak, al, am, an, ao, ap, aq, v, g, ar, as, at, au, av int32
	var aw, ax, ay, az, w, j, aA, aB, aC, aD, aE, aF, aG, x, l, aH int32
	var aI, aJ, aK, aL, y, n, aM, aN, aO, aP, aQ, z, h, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, A, o, a0, a1, a2, a3, a4, B, i, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, C, k, be, bf, bg, bh, bi, bj int32
	var bk, bl, D, E, F, q, G, r, H, I, p int32
	var bm int64
	J = m.G0
	b = J - 96
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	e = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	t = Fn7156(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	u = Fn7156(m, b+40, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	v = Fn7156(m, b+36, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	w = Fn7156(m, b+32, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	bm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bm
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	x = Fn7156(m, b+28, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	y = Fn7156(m, b+24, b+48, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	z = Fn7156(m, b+20, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	A = Fn7156(m, b+16, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136]))) = A
	if A == 0 {
		goto a
	}
	o = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	B = Fn7156(m, b+12, b+48, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	C = Fn7156(m, b+8, b+48, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143]))) = C
	if C == 0 {
		goto a
	}
	k = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	D = Fn7156(m, b+4, b+48, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 96
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn7276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aX, b, aY, H, I, X, aZ, a0, p, x, a1, a2, a3, y, Y int32
	var l, a4, Z, a5, aa, a6, z, a7, a8, a9, ab, ac, ba, g, bb, bc int32
	var bd, be, ad, ae, af, ag, ah, d, bf, ai, bg, aj, bh, bi, f, q int32
	var J, bj, ak, al, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, A int32
	var bv, B, K, am, c, an, L, t, u, bw, ao, ap, aq, N, bx, e int32
	var r, ar, as, by, C, D, O, h, P, at, bz, au, av, Q, bA, v int32
	var R, aw, bB, ax, ay, bC, az, E, F, S, aA, bD, aB, aC, bE, aD int32
	var bF, bG, bH, aE, aF, aG, bI, bJ, bK, aH, T, U, V, aI, aJ, aK int32
	var bL, bM, bN, aL, aM, i, j, n, k, aN, aO, aP, aQ, aR, aS, s int32
	var aT, o, G, aU, aV, aW, w int32
	var bO int64
	_, _ = a3, a9
	W = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	aY = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == W {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 19611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107136
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, z+106516, b)
	a = m.M
a:
	aW = m.G1
	Fn7155(m, aW+19579, 199, aW+2472)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
q:
	if g != 0 {
		goto B
	}
	s = 200
b:
	aT = m.G1
	Fn7155(m, aT+19579, s, aT+2472)
	a = m.M
	o = 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		w = o
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		w = o
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		w = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = o
	goto d
C:
	ba = m.Env.PyObject_GetAttr(m, l, Z)
	a = m.M
	g = ba
	goto q
D:
	if p == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
h:
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[133])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if aa == 0 {
		goto C
	}
	a6 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	g = a6
	goto q
o:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	l = y
	goto h
p:
	aZ = m.G1
	a0 = Fn7261(m, l3, l1+l2<<2, b+64, b+76, l2, H, aZ+19611)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a0 < 0 {
		goto D
	}
	if l2 != 0 {
		l = p
		goto h
	}
	if p != 0 {
		l = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 19611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107136
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+106516, b+32)
	a = m.M
	goto a
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto p
B:
	bb = m.G26
	if g == bb {
		goto r
	}
	bc = m.G14
	if g == bc {
		goto r
	}
	bd = m.G5
	if g != bd {
		goto G
	}
r:
	be = m.G26
	af = base.B2i32(g == be)
H:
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
	d = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto I
	}
	if d != 0 {
		goto J
	}
	s = 201
	goto b
c:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if j == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		s = k
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		s = k
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		s = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = k
	goto b
f:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aK = 0
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[148])))
	bN = m.Env.PyDict_SetItem(m, d, bM, e)
	a = m.M
	if bN < aK {
		i = aK
		j = e
		n = d
		k = q
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		o = d
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		o = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = d
	goto e
j:
	i = 0
	j = T
	n = U
	k = V
	goto c
G:
	ad = 0
	ae = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ad <= ae {
		af = ae
		goto H
	}
	T = ad
	U = g
	V = 200
	goto j
v:
	T = 0
	U = d
	V = aH
	goto j
I:
	if d != 0 {
		goto K
	}
	s = 202
	goto b
J:
	bf = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[133])))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aj == 0 {
		goto L
	}
	bh = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	f = bh
M:
	q = 201
	if f == 0 {
		aH = q
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bj = m.G33
	if J != bj {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak <= 1073741823 {
		goto O
	}
	c = f
k:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[150])))
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[151])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = bw + 14
	ap = an<<25>>31 + int32(uint32(an)>>2)&7
	aq = 4
	if ap < aq {
		goto P
	}
	N = aq
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(L+424992+N<<2)))
	e = m.Env.PyUnicode_New(m, ao, bx)
	a = m.M
	if e != 0 {
		goto R
	}
	i = c
	j = 0
	n = d
	k = q
	goto c
L:
	bi = m.Env.PyObject_GetAttr(m, l, ai)
	a = m.M
	f = bi
	goto M
w:
	if 1073741823 < K {
		c = B
		goto k
	}
	am = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		c = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = B
	goto k
N:
	bk = m.G27
	if J != bk {
		goto S
	}
	bl = m.G27
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = bn
x:
	if A == 0 {
		T = f
		U = d
		V = q
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	B = A
	K = bv
	goto w
O:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	B = f
	K = al
	goto w
S:
	bo = m.G25
	if J == bo {
		bp = m.G25
		bq = *(*int32)(unsafe.Add(a, uint32(bp)+44))
		br = m.T0[bq].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		A = br
		goto x
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[152])))
	bu = m.Env.PyObject_Format(m, f, bt)
	a = m.M
	A = bu
	goto x
R:
	r = N >> 1
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ar&32 == 0 {
		goto T
	}
	if ar&64 != 0 {
		goto U
	}
	as = 28
V:
	C = e + as
W:
	D = int32(base.Ui32(int32(2147483647)) >> (uint(r) % 32))
	if D < ao {
		goto g
	}
	O = int32(1) << (uint(r) % 32)
	h = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if h == 0 {
		goto l
	}
	if D < h {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if P&32 == 0 {
		goto X
	}
	if P&64 != 0 {
		goto Y
	}
	at = 28
Z:
	au = u + at
aa:
	if int32(uint32(P)>>2)&7 != O {
		goto ab
	}
	av = h << (uint(r) % 32)
	if av == 0 {
		goto l
	}
	base.MemoryCopy(m, C, au, av)
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		E = h
		goto y
	}
	if D-v < h {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R&32 == 0 {
		goto ac
	}
	if R&64 != 0 {
		goto ad
	}
	aw = 28
ae:
	ax = c + aw
af:
	if int32(uint32(R)>>2)&7 == O {
		goto ag
	}
	ay = 0
	bC = m.Env.PyUnicode_CopyCharacters(m, e, h, c, ay, v)
	a = m.M
	if ay <= bC {
		goto m
	}
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aE <= 1073741823 {
		goto ah
	}
	i = c
	j = 0
	n = d
	k = q
	goto c
P:
	N = ap
	goto Q
T:
	by = *(*int32)(unsafe.Add(a, uint32(e)+28))
	C = by
	goto W
U:
	as = 20
	goto V
g:
	bF = m.G1
	bG = m.G40
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+58795)
	a = m.M
	goto n
X:
	bz = *(*int32)(unsafe.Add(a, uint32(u)+28))
	au = bz
	goto aa
Y:
	at = 20
	goto Z
ab:
	Q = 0
	bA = m.Env.PyUnicode_CopyCharacters(m, e, Q, u, Q, h)
	a = m.M
	if bA < Q {
		goto n
	}
	goto l
y:
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if F == 0 {
		goto f
	}
	if D-F < E {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if S&32 == 0 {
		goto ai
	}
	if S&64 != 0 {
		goto aj
	}
	aA = 28
ak:
	aB = t + aA
al:
	if int32(uint32(S)>>2)&7 == O {
		goto am
	}
	aC = 0
	bE = m.Env.PyUnicode_CopyCharacters(m, e, E, t, aC, F)
	a = m.M
	if bE < aC {
		goto n
	}
	goto f
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = bB
	goto af
ad:
	aw = 20
	goto ae
m:
	E = v + h
	goto y
ag:
	az = v << (uint(r) % 32)
	if az == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(C)+int64(h<<(uint(r)%32))), ax, az)
	goto m
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aB = bD
	goto al
aj:
	aA = 20
	goto ak
am:
	aD = F << (uint(r) % 32)
	if aD == 0 {
		goto f
	}
	base.MemoryCopy(m, int32(int64(C)+int64(E<<(uint(r)%32))), aB, aD)
	goto f
ah:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		i = c
		j = 0
		n = d
		k = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	j = 0
	n = d
	k = q
	goto c
K:
	aG = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[148])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[149])))
	bK = m.Env.PyDict_SetItem(m, d, bI, bJ)
	a = m.M
	if -1 < bK {
		o = d
		goto e
	}
	aH = 202
	goto v
}
func Fn7791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, K, aY, A, L, aZ, a0, N, a1, O, a2, P, Q, R, S int32
	var a3, a4, a5, a6, a7, B, a8, a9, ba, bb, u, T, U, V, bc, C int32
	var bd, p, W, X, be, bf, bg, Y, g, bh, bi, D, E, Z, aa, ab int32
	var ac, ad, ae, q, n, F, c, af, ag, ah, ai, bj, bk, aj, bl, ak int32
	var bm, bn, o, al, am, bo, an, bp, G, bq, r, ao, ap, br, bs, bt int32
	var aq, ar, bu, H, bv, s, as, at, bw, bx, by, au, v, bz, bA, bB int32
	var h, bC, bD, I, J, av, aw, ax, ay, az, i, f, aA, bE, l, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, w, aL, aM, d, e, aN, j int32
	var k, aO, aP, x, aQ, aR, y, aS, aT, z, aU, aV, aW, t int32
	var bF int64
	_, _, _ = a7, bb, bB
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bF = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	L = 0
	aZ = m.G1
	a0 = Fn7780(m, l3, l1+l2<<2, b+64, b+56, L, A, aZ+49319)
	a = m.M
	if a0 < L {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N != 0 {
		Q = N
		goto z
	}
	a1 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < O {
		goto A
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = O + 1
A:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	Q = P
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R != 0 {
		goto B
	}
	S = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 49319
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, S+96628, b+48)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	aW = m.G1
	Fn7703(m, aW+49296, 197, aW+2629)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
c:
	if j == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = k
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		t = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = k
	goto d
a:
	aN = m.G1
	Fn7703(m, aN+49296, e, aN+2629)
	a = m.M
	j = d
	k = 0
	goto c
h:
	d = 0
	e = 200
	goto a
i:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = m.G32
	if bC == bD {
		goto C
	}
	az = b + 64 | 4
	i = h
	f = 0
	aA = -2147483648
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bE = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[156])))
	if l == 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aB + 1
F:
	aC = m.Env.PyObject_Vectorcall(m, i, az, aA, l)
	a = m.M
	if f == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if aC != 0 {
		j = c
		k = aC
		goto c
	}
	d = c
	e = 203
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 49319
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 29060
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, v+106516, b+16)
	a = m.M
	goto b
B:
	V = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[157])))
	C = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[158])))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, C, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		g = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
	g = p
p:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G32
	if bh == bi {
		goto H
	}
	ad = -2147483648
	ae = b + 68
	q = g
	n = 0
I:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c = Fn7697(m, q, ae, ad, F)
	a = m.M
	if n == F {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if c == 0 {
		goto h
	}
	bj = m.G5
	if c == bj {
		goto r
	}
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[159])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ak == 0 {
		goto J
	}
	bm = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	o = bm
K:
	if o != 0 {
		goto L
	}
	d = c
	e = 201
	goto a
y:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
l:
	if l2 != 0 {
		goto m
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 49319
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, B+96628, b)
	a = m.M
	goto b
G:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto M
	}
	be = m.G20
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, X, bf)
	a = m.M
	if bg == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Y = Fn7705(m, C)
	a = m.M
	if Y == 0 {
		goto h
	}
	g = Y
	goto p
H:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ad = 1
	ae = b + 64
	q = D
	n = E
	goto I
P:
	ar = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[157])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[160])))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, H, bv)
	a = m.M
	if s == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		h = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	h = s
	goto i
r:
	an = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[157])))
	G = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[161])))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bp, G, bq)
	a = m.M
	if r == 0 {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		j = c
		k = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
	j = c
	k = r
	goto c
J:
	bn = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	o = bn
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	bo = m.G5
	if o != bo {
		goto P
	}
	goto r
R:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto u
	}
	br = m.G20
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ap, bs)
	a = m.M
	if bt != 0 {
		goto S
	}
	d = c
	e = 202
	goto a
u:
	aq = Fn7705(m, G)
	a = m.M
	if aq != 0 {
		j = c
		k = aq
		goto c
	}
	d = c
	e = 202
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Q:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto v
	}
	bw = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, at, bx)
	a = m.M
	if by != 0 {
		goto T
	}
	d = c
	e = 203
	goto a
v:
	au = Fn7705(m, H)
	a = m.M
	if au != 0 {
		h = au
		goto i
	}
	d = c
	e = 203
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
C:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
V:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	az = b + 64
	i = I
	f = J
	aA = 1
	goto D
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	w = 203
	if f == 0 {
		d = c
		e = w
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		d = c
		e = w
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		d = c
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = w
	goto a
}
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a5, b, S, T, d, G, a6, H, I, U, V, W, a7, a8, X int32
	var a9, Y, ba, Z, q, aa, bb, ab, bc, ac, r, ad, bd, ae, be, af int32
	var s, ag, J, K, ah, bf, ai, aj, L, g, h, bg, bh, bi, bj, ak int32
	var N, al, bk, am, bl, bm, bn, t, bo, an, bp, O, bq, i, j, k int32
	var ao, u, P, ap, br, aq, ar, e, bs, v, bt, bu, bv, bw, as, at int32
	var au, av, c, aw, ax, ay, az, aA, bx, l, by, bz, bA, bB, bC, w int32
	var aB, aC, n, aD, aE, aF, aG, aH, aI, f, x, aJ, aK, y, aL, aM int32
	var z, aN, aO, A, aP, aQ, aR, aS, o, B, bD, bE, bF, C, aT, aU int32
	var D, aV, aW, E, aX, aY, F, aZ, a0, a1, a2, a3, p int32
	var a4, bG, bH, Q int64
	_, _, _ = bs, bv, bF
	R = 0
	a5 = m.G0
	b = a5 - 112
	m.G0 = b
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	S = 1
	if S < l2 {
		goto u
	}
	T = S
v:
	d = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if d == 0 {
		p = R
		goto b
	}
	G = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	bG = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto o
	}
	if H == 0 {
		goto n
	}
	if l2 == 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
w:
	V = 1
	if l2 < V {
		goto y
	}
	W = V
z:
	a7 = m.G1
	a8 = Fn8339(m, l3, l1+l2<<2, b+64, b+96, W, H, a7+79544)
	a = m.M
	if a8 < 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X != 0 {
		q = X
		goto A
	}
	a9 = m.G14
	Y = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Y {
		goto B
	}
	ba = m.G14
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y + 1
B:
	Z = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	q = Z
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa != 0 {
		r = aa
		goto C
	}
	bb = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ab {
		goto D
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab + 1
D:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	r = ac
C:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad != 0 {
		s = ad
		goto E
	}
	bd = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ae {
		goto F
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ae + 1
F:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	s = af
E:
	if 0 < l2 {
		i = s
		j = q
		k = r
		goto c
	}
	ag = (1 - l2) & 3
	if ag == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 96 + l2<<2
	ah = ag
H:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if bf == 0 {
		o = J
		goto d
	}
	ai = J + 1
	aj = ah + -1
	if aj != 0 {
		J = ai
		K = K + 4
		ah = aj
		goto H
	}
	L = ai
G:
	if uint32(l2+2) < 3 {
		i = s
		j = q
		k = r
		goto c
	}
	g = L
	h = b + 96 + L<<2
I:
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if bg == 0 {
		o = g
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bh != 0 {
		goto J
	}
	o = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 79544
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107136
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, B+106516, b+32)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a3 = m.G1
	Fn8161(m, a3+79515, 93, a3+1010)
	a = m.M
	p = R
b:
	m.G0 = b + 112
	return p
u:
	T = l2
	goto v
K:
	o = g + 2
	goto d
L:
	o = g + 3
	goto d
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aR {
		p = f
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		p = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = f
	goto b
q:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	f = aI
	goto a
m:
	aD = m.G1
	Fn8161(m, aD+79515, 93, aD+1010)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		f = 0
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	aG = 0
	if aF != 0 {
		f = aG
		goto a
	}
	aH = n
	aI = aG
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
Q:
	bx = m.G2
	l = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	w = Fn8362(m, by, bx+4669, bz, c, bA, bB, bC)
	a = m.M
	if w == 0 {
		n = c
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		f = w
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aH = c
		aI = w
		goto q
	}
	f = w
	goto a
s:
	bw = *(*int32)(unsafe.Add(a, uint32(u)+152))
	as = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if as != 0 {
		c = as
		goto r
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		n = at
		goto m
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	n = av
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 79544
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107136
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, v+106516, b)
	a = m.M
	goto e
c:
	ao = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[170])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[171])))
	if ap < 1 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if br != 28 {
		goto s
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[171]))) = ar
	e = *(*int32)(unsafe.Add(a, uint32(aq+978452+ar<<2)+2160))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	bs = m.Env.PyObject_Init(m, e, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto r
n:
	if l2 < 1 {
		goto R
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	bk = m.G14
	am = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < am {
		goto T
	}
	bl = m.G14
	*(*int32)(unsafe.Add(a, uint32(bl))) = am + 1
T:
	bm = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	if t < 1073741824 {
		goto U
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
t:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	bq = m.G14
	i = O
	j = bq
	k = O
	goto c
y:
	W = l2
	goto z
J:
	bi = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bi == 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bj == 0 {
		goto L
	}
	ak = g + 4
	if ak != 1 {
		g = ak
		h = h + 16
		goto I
	}
	i = s
	j = q
	k = r
	goto c
U:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	if t == 1073741823 {
		goto t
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = t + 2
	goto t
}
func Fn8366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aZ, b, a0, C, D, Q, a1, a2, i, u, a3, a4, a5, v, R int32
	var h, S, a6, E, a7, p, T, w, a8, a9, ba, U, V, W, bb, bc int32
	var bd, X, Y, d, be, Z, bf, aa, bg, bh, f, x, ab, bi, bj, F int32
	var G, ac, ad, ae, af, q, ag, l, ah, H, j, ai, aj, ak, al, bk int32
	var am, bl, an, bm, bn, ao, ap, aq, ar, bo, I, bp, r, as, at, bq int32
	var br, bs, au, av, aw, e, bt, ax, bu, ay, bv, bw, g, y, az, bx int32
	var by, J, K, aA, aB, aC, aD, s, aE, n, aF, L, k, aG, aH, aI int32
	var aJ, bz, aK, bA, aL, bB, bC, aM, aN, aO, aP, aQ, aR, aS, aT, z int32
	var A, aU, aV, N, O, c, aW, o, B, aX, aY, t int32
	var bD int64
	_, _ = a5, ba
	P = 0
	aZ = m.G0
	b = aZ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == P {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107136
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+106516, b)
	a = m.M
b:
	Y = m.G1
	Fn8161(m, Y+83089, 101, Y+1010)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = o
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		t = o
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = o
	goto c
a:
	aW = m.G1
	Fn8161(m, aW+83089, c, aW+1010)
	a = m.M
	o = 0
	goto d
e:
	be = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[175])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aa == 0 {
		goto z
	}
	bg = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = bg
A:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto B
	}
	if 1073741823 < x {
		goto m
	}
	ab = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bj = m.G32
	if bi == bj {
		goto C
	}
	q = f
	ag = b + 60
	l = 0
	ah = -2147483648
D:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	j = Fn8154(m, q, ag, ah, H)
	a = m.M
	if l == H {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if j != 0 {
		goto E
	}
	c = 102
	goto a
F:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto o
	}
	bb = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, W, bc)
	a = m.M
	if bd != 0 {
		goto G
	}
	c = 102
	goto a
H:
	if i == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	S = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[173])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[174])))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a6, E, a7)
	a = m.M
	if p == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		d = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = T + 1
	d = p
	goto e
k:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	h = v
	goto g
l:
	a1 = m.G1
	a2 = Fn8339(m, l3, l1+l2<<2, b+56, b+52, l2, C, a1+86993)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a2 < 0 {
		goto H
	}
	if l2 != 0 {
		h = i
		goto g
	}
	if i != 0 {
		h = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107136
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+106516, b+32)
	a = m.M
	goto b
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto l
o:
	X = Fn8164(m, E)
	a = m.M
	if X != 0 {
		d = X
		goto e
	}
	c = 102
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
z:
	bh = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	f = bh
	goto A
h:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = N
	goto a
p:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		c = z
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		c = z
		goto a
	}
	N = z
	O = A
	goto h
i:
	bt = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[177])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ay == 0 {
		goto K
	}
	bv = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	g = bv
L:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto M
	}
	if 1073741823 < y {
		goto q
	}
	az = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	by = m.G32
	if bx == by {
		goto N
	}
	s = g
	aE = b + 60
	n = 0
	aF = -2147483648
O:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	k = Fn8154(m, s, aE, aF, L)
	a = m.M
	if n == L {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if k != 0 {
		goto P
	}
	c = 103
	goto a
B:
	if x <= 1073741823 {
		goto Q
	}
	c = 102
	goto a
C:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	q = F
	ag = b + 56
	l = G
	ah = 1
	goto D
E:
	bk = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[176])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if an == 0 {
		goto T
	}
	bm = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, h, am, j)
	a = m.M
	ao = bm
U:
	if 0 <= ao {
		goto V
	}
	z = 102
	A = j
	goto p
T:
	bn = m.Env.PyObject_SetAttr(m, h, am, j)
	a = m.M
	ao = bn
	goto U
V:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	ar = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[173])))
	I = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[174])))
	bp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bo, I, bp)
	a = m.M
	if r == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		e = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	e = r
	goto i
W:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto u
	}
	bq = m.G20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, at, br)
	a = m.M
	if bs != 0 {
		goto X
	}
	c = 103
	goto a
u:
	au = Fn8164(m, I)
	a = m.M
	if au != 0 {
		e = au
		goto i
	}
	c = 103
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Q:
	av = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 102
	if av != 0 {
		c = aw
		goto a
	}
	N = aw
	O = d
	goto h
K:
	bw = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	g = bw
	goto L
M:
	if y <= 1073741823 {
		goto Y
	}
	c = 103
	goto a
N:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB + 1
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	s = J
	aE = b + 56
	n = K
	aF = 1
	goto O
P:
	bz = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[178])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bA)+76))
	if aL == 0 {
		goto ab
	}
	bB = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, h, aK, k)
	a = m.M
	aM = bB
ac:
	if 0 <= aM {
		goto ad
	}
	z = 103
	A = k
	goto p
ab:
	bC = m.Env.PyObject_SetAttr(m, h, aK, k)
	a = m.M
	aM = bC
	goto ac
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		o = aP
		goto d
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	o = aR
	goto d
Y:
	aS = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 103
	if aS == 0 {
		N = aT
		O = e
		goto h
	}
	c = aT
	goto a
}
func Fn9411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bE = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[181])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 86993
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
	bk = m.Env.PyErr_Format(m, bj, i+106516, b)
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
	Fn9206(m, a1+85989, 347, a1+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, u+106516, b+32)
	a = m.M
	goto d
a:
	bl = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[182])))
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
	Fn9206(m, aG+85989, o, aG+3054)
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
	a5 = Fn9357(m, l3, l1+l2<<2, b+64, b+96, l2, B, a4+86993)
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
	au = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[183])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[184])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[185])))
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
func Fn10156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, L, aW, N, z, A, O, B, P, C, aX, aY, Q, p, R int32
	var D, aZ, q, a0, a1, a2, r, S, T, s, U, E, t, V, u, W int32
	var F, a3, i, j, a4, a5, d, a6, X, a7, a8, a9, k, ba, Y, Z int32
	var aa, bb, bc, bd, v, ab, ac, ad, ae, be, w, af, ag, ah, l, ai int32
	var aj, ak, bf, G, bg, n, al, am, bh, bi, bj, an, e, bk, ao, bl int32
	var ap, bm, bn, c, x, aq, H, ar, I, bo, h, as, bp, bq, f, at int32
	var au, av, aw, ax, ay, az, br, bs, aA, aB, J, aC, aD, aE, K, aF int32
	var aG, aH, aI, aJ, aK, y, aL, aM, aN, aO, aP, aQ, g, aR, aS, aT int32
	var aU, o int32
	var bt int64
	_, _, _, _ = a2, a9, ba, bd
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	L = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bt = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 25902
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	Y = k + 7696
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto C
	}
	Z = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto E
	}
	aa = k + 29060
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, k+106516, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	ad = m.G1
	Fn10030(m, ad+25890, 244, ad+1036)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
b:
	if j == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if i == 0 {
		o = g
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		o = g
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = g
	goto d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aQ = m.G1
	Fn10030(m, aQ+25890, 255, aQ+1036)
	a = m.M
	g = 0
	goto b
G:
	aN = m.G1
	Fn10030(m, aN+25890, 255, aN+1036)
	a = m.M
	g = 0
	goto b
H:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < ae {
		goto I
	}
	be = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[192])))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		l = w
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
	l = w
o:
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
	ak = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[189])))
	G = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[190])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if n == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		e = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	e = n
q:
	bk = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[191])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ap == 0 {
		goto K
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	c = bm
L:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto M
	}
	if 1073741823 < x {
		goto r
	}
	aq = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		I = H
		goto N
	}
	ar = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	I = ar
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bo = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[193])))
	if h == 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
P:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[194])))
	f = m.Env.PyObject_VectorcallMethod(m, bq, b+72, int32(-2147483647), h)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if f == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aA = m.Env.PyObject_VectorcallMethod(m, bs, b+72, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto h
	}
	J = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		aD = J
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC
R:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if aA == 0 {
		goto a
	}
	y = aA
S:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		g = y
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		g = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = y
	goto b
v:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[188])))
	d = m.Env.PyBytes_Join(m, a5, j)
	a = m.M
	if d == 0 {
		goto G
	}
	a6 = m.G5
	if d != a6 {
		goto H
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 73381
	a7 = m.G4
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, X+106776, b+32)
	a = m.M
	goto m
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = F
	j = a3
	goto v
j:
	switch l2 + -1 {
	case 0:
		E = 0
		goto w
	case 1:
		goto T
	default:
		goto z
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
k:
	C = 0
	aX = m.G1
	aY = Fn10131(m, l3, l1+l2<<2, b+72, C, b+88, l2, z, aX+25902, C)
	a = m.M
	if aY < C {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q != 0 {
		D = Q
		goto U
	}
	p = *(*int32)(unsafe.Add(a, uint32(N)+8))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	D = p
U:
	if l2 != 0 {
		F = D
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ != 0 {
		F = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 25902
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 107136
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+106516, b+48)
	a = m.M
	goto e
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto k
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	goto l
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	if E != 0 {
		i = E
		j = t
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(N)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	F = u
	goto i
T:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	E = s
	goto w
A:
	Y = k + 8377
	goto B
C:
	Z = 1
	goto D
E:
	aa = k + 107136
	goto F
I:
	ag = 0
	ah = m.Env.PyUnicode_DecodeLatin1(m, d+16, ae, ag)
	a = m.M
	if ah == ag {
		goto m
	}
	l = ah
	goto o
a:
	aK = m.G1
	Fn10030(m, aK+25890, 256, aK+1036)
	a = m.M
	y = 0
	goto S
J:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto ab
	}
	bh = m.G20
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, am, bi)
	a = m.M
	if bj == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	an = Fn10033(m, G)
	a = m.M
	if an == 0 {
		goto a
	}
	e = an
	goto q
K:
	bn = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	c = bn
	goto L
x:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto a
M:
	if 1073741823 < x {
		goto a
	}
	aI = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto a
	}
	aJ = e
	goto x
O:
	if 1073741823 < I {
		goto a
	}
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aG = K
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF
ac:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH == 0 {
		aJ = c
		goto x
	}
	goto a
	goto a
}
func Fn10157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, a6, b, S, T, B, C, U, D, V, E, a7, a8, W, p, X int32
	var F, Y, a9, Z, ba, aa, G, bb, q, bc, bd, be, r, ab, ac, s int32
	var ad, H, I, ae, t, af, ag, bf, ah, bg, ai, J, K, aj, bh, bi int32
	var L, bj, i, ak, f, bk, al, am, an, bl, bm, bn, u, ao, ap, v int32
	var aq, ar, as, at, bo, bp, bq, au, c, br, bs, N, O, av, aw, ax int32
	var ay, j, g, az, aA, aB, k, aC, aD, aE, aF, aG, bt, P, bu, l int32
	var aH, aI, bv, bw, bx, aJ, d, by, bz, Q, R, aK, aL, aM, aN, h int32
	var aO, n, aP, aQ, aR, aS, aT, aU, aV, aW, w, aX, aY, aZ, e, x int32
	var a0, a1, y, a2, a3, z, a4, a5, o int32
	var bA, bB int64
	_, _, _ = be, bk, bn
	A = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == A {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 19692
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	al = f + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 1 {
		goto B
	}
	am = 2
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	if l2 < 1 {
		goto D
	}
	an = f + 29060
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, f+106516, b)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	as = m.G1
	Fn10030(m, as+19680, 258, as+1036)
	a = m.M
	o = 0
b:
	m.G0 = b + 96
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		o = e
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		o = e
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = e
	goto b
i:
	aZ = m.G1
	Fn10030(m, aZ+19680, 261, aZ+1036)
	a = m.M
	e = 0
	goto c
j:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G32
	if br == bs {
		goto F
	}
	j = c
	g = 0
	az = b + 68
	aA = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aB = 0
	k = Fn10014(m, j, az, aA, aB)
	a = m.M
	if g == aB {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if k == 0 {
		goto i
	}
	aG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[189])))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[199])))
	bu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bt, P, bu)
	a = m.M
	if l == 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
	d = l
r:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G32
	if by == bz {
		goto I
	}
	h = 0
	aO = b + 68
	n = d
	aP = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aQ = 0
	aR = Fn10014(m, n, aO, aP, aQ)
	a = m.M
	if h == aQ {
		goto l
	}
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
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if aR != 0 {
		w = aR
		goto K
	}
t:
	aW = m.G1
	Fn10030(m, aW+19680, 262, aW+1036)
	a = m.M
	w = 0
K:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		e = w
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		e = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = w
	goto c
L:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto M
	}
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, at, bp)
	a = m.M
	if bq == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	au = Fn10033(m, L)
	a = m.M
	if au == 0 {
		goto i
	}
	c = au
	goto j
m:
	aj = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[189])))
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[198])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bi, L, bj)
	a = m.M
	if i == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
	c = i
	goto j
n:
	switch l2 + -1 {
	case 0:
		H = A
		goto u
	case 1:
		goto N
	default:
		goto y
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
o:
	E = 0
	a7 = m.G1
	a8 = Fn10131(m, l3, l1+l2<<2, b+64, E, b+80, l2, B, a7+19692, E)
	a = m.M
	if a8 < E {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W != 0 {
		F = W
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(T)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	F = p
O:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != 0 {
		G = Y
		goto Q
	}
	a9 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Z {
		goto R
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z + 1
R:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	G = aa
Q:
	if l2 != 0 {
		J = G
		K = F
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bb != 0 {
		J = G
		K = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 19692
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107136
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, q+106516, b+32)
	a = m.M
	goto d
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto o
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if H != 0 {
		ag = H
		goto V
	}
	t = *(*int32)(unsafe.Add(a, uint32(T)+8))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	ag = t
V:
	bf = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ah {
		goto X
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ah + 1
X:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	J = ai
	K = ag
	goto m
N:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	H = s
	goto u
z:
	al = f + 8377
	goto A
B:
	am = 1
	goto C
D:
	an = f + 107136
	goto E
F:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	j = N
	g = O
	az = b + 64
	aA = 3
	goto G
H:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ab
	}
	bv = m.G20
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aI, bw)
	a = m.M
	if bx == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aJ = Fn10033(m, P)
	a = m.M
	if aJ == 0 {
		goto t
	}
	d = aJ
	goto r
I:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL + 1
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	h = R
	aO = b + 64
	n = Q
	aP = 3
	goto J
}
func Fn11438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aW, b, aX, H, I, S, J, aY, aZ, l, B, a0, a1, a2, C int32
	var T, s, U, D, V, a3, W, X, t, a4, E, a5, a6, a7, Y, Z int32
	var a8, aa, ab, ac, ad, ae, af, c, ag, ah, a9, K, ba, u, ai, aj int32
	var bb, bc, bd, ak, h, be, al, bf, am, bg, bh, i, F, an, bi, bj int32
	var L, N, ao, ap, aq, ar, o, v, as, at, bk, g, au, av, aw, ax int32
	var p, f, ay, bl, bm, bn, az, bo, bp, bq, w, br, bs, bt, bu, q int32
	var x, bv, bw, O, P, aA, aB, aC, aD, aE, y, r, aF, j, aG, aH int32
	var aI, aJ, aK, aL, z, aM, aN, aO, aP, Q, aQ, d, e, aR, k, n int32
	var aS, aT, G, aU, aV, A int32
	var bx int64
	_, _, _ = a2, a4, a7
	R = 0
	aW = m.G0
	b = aW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aX = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	if l3 == R {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 57412
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 107136
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, E+106516, b)
	a = m.M
b:
	af = m.G1
	Fn11366(m, af+57382, 122, af+1730)
	a = m.M
	A = 0
d:
	m.G0 = b + 64
	return A
c:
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
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		A = k
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		A = k
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		A = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = k
	goto d
a:
	aR = m.G1
	Fn11366(m, aR+57382, d, aR+1730)
	a = m.M
	k = 0
	n = e
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
z:
	ah = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[203])))
	K = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[204])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, a9, K, ba)
	a = m.M
	if u == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		h = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	h = u
n:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[205])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if am == 0 {
		goto B
	}
	bg = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, al)
	a = m.M
	i = bg
C:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto D
	}
	if 1073741823 < F {
		goto o
	}
	an = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = m.G32
	if bi == bj {
		goto E
	}
	o = 0
	v = i
	as = b + 60
	at = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	g = Fn11365(m, v, as, at)
	a = m.M
	if o == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	p = 131
	if g == 0 {
		d = p
		e = c
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto e
	}
	ay = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[206])))
	bm = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[207])))
	bn = m.Env.PyDict_SetItem(m, f, bl, bm)
	a = m.M
	if bn < 0 {
		goto e
	}
	az = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[208])))
	bp = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[207])))
	bq = m.Env.PyDict_SetItem(m, f, bo, bp)
	a = m.M
	if bq < 0 {
		goto e
	}
	w = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[209])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[210])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211])))
	q = Fn11363(m, w+889664, br, c, bs, bt, bu)
	a = m.M
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = f
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	if x == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = m.G32
	if bv == bw {
		goto G
	}
	aE = b + 60
	y = g
	r = 0
	aF = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	j = Fn11365(m, y, aE, aF)
	a = m.M
	if r == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if j == 0 {
		d = p
		e = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= z {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	if z == 1073741823 {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		k = j
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = j
	n = c
	goto c
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+152))
	aa = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if aa != 0 {
		c = aa
		goto m
	}
	ab = 122
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		d = ab
		e = ac
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	d = ab
	e = ae
	goto a
I:
	if l == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	U = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[201])))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[202])))
	if V < 1 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if a3 != 12 {
		goto s
	}
	W = m.G1
	X = V + -1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[202]))) = X
	t = *(*int32)(unsafe.Add(a, uint32(W+1023524+X<<2)+516))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	a4 = m.Env.PyObject_Init(m, t, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	c = t
	goto m
j:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	s = C
	goto i
k:
	J = 0
	aY = m.G1
	aZ = Fn11427(m, l3, l1+l2<<2, b+56, J, b+52, l2, H, aY+57412, J)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ < J {
		goto I
	}
	if l2 != 0 {
		s = l
		goto i
	}
	if l != 0 {
		s = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 57412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107136
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, B+106516, b+32)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto k
A:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto t
	}
	bb = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, aj, bc)
	a = m.M
	if bd != 0 {
		goto L
	}
	d = 131
	e = c
	goto a
t:
	ak = Fn11373(m, K)
	a = m.M
	if ak != 0 {
		h = ak
		goto n
	}
	d = 131
	e = c
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
B:
	bh = m.Env.PyObject_GetAttr(m, h, al)
	a = m.M
	i = bh
	goto C
D:
	Q = 131
	if 1073741823 < F {
		d = Q
		e = c
		goto a
	}
	aQ = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		d = Q
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = Q
	e = c
	goto a
E:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
M:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
N:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	o = N
	v = L
	as = b + 56
	at = 2
	goto F
e:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if f == 0 {
		d = p
		e = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		d = p
		e = c
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		d = p
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = p
	e = c
	goto a
G:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
O:
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
P:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aE = b + 56
	y = O
	r = P
	aF = 2
	goto H
}
func Fn11563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, Y, a4, Z, I, J, aa, K, ab, a5, a6, ac, s, ad, L int32
	var a7, t, a8, a9, ba, u, ae, af, v, ag, N, w, ah, x, ai, O int32
	var bb, e, P, y, bc, bd, be, Q, n, bf, aj, ak, al, bg, bh, bi int32
	var z, am, an, ao, bj, ap, bk, f, aq, o, ar, as, k, bl, R, l int32
	var bm, at, S, au, T, av, bn, g, p, h, q, U, bo, bp, bq, aw int32
	var A, ax, ay, az, aA, aB, aC, aD, i, aE, aF, aG, aH, V, aI, aJ int32
	var W, aK, aL, X, aM, aN, aO, aP, B, C, D, aQ, aR, j, d, E int32
	var aS, aT, F, aU, aV, aW, aX, aY, c, G, aZ, a0, H, a1, a2, r int32
	var br int64
	_, _, _ = ba, bf, bi
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	br = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71338
	bf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aj = n + 7696
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto D
	}
	ak = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto F
	}
	al = n + 29060
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, n+106516, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	ao = m.G1
	Fn11457(m, ao+71308, 24, ao+1690)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		r = c
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		r = c
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		r = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = c
	goto d
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if E == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aY = m.G1
	Fn11457(m, aY+71308, j, aY+1690)
	a = m.M
	c = 0
	goto a
H:
	bj = m.G5
	if P == bj {
		goto q
	}
	ap = 0
	bk = m.Env.PyObject_IsInstance(m, e, P)
	a = m.M
	switch bk + 1 {
	case 0:
		j = 68
		d = ap
		goto b
	case 1:
		goto q
	default:
	}
	f = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	if f != 0 {
		goto I
	}
	j = 69
	d = ap
	goto b
r:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	bc = m.G5
	if e != bc {
		goto H
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[214])))
	Q = m.Env.PyObject_GetIter(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if Q != 0 {
		c = Q
		goto a
	}
	j = 66
	d = y
	goto b
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = bb
	P = O
	goto r
n:
	switch l2 + -1 {
	case 0:
		N = 0
		goto s
	case 1:
		goto J
	default:
		goto A
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
o:
	a5 = m.G1
	a6 = Fn11553(m, l3, l1+l2<<2, b+64, b+80, l2, I, a5+71338)
	a = m.M
	if a6 < 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac != 0 {
		L = ac
		goto K
	}
	s = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	L = s
K:
	if l2 != 0 {
		O = L
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a7 != 0 {
		O = L
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 71338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107136
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, t+106516, b+32)
	a = m.M
	goto e
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	goto o
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if N != 0 {
		e = w
		P = N
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	O = x
	goto k
J:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	N = v
	goto s
B:
	aj = n + 8377
	goto C
D:
	ak = 1
	goto E
F:
	al = n + 107136
	goto G
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		j = B
		d = C
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		j = B
		d = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = B
	d = C
	goto b
q:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(k)+92))
	R = bl
R:
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	if l == 0 {
		goto S
	}
	bm = m.G5
	if l != bm {
		goto T
	}
S:
	at = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if at != 0 {
		R = at
		goto R
	}
	S = 0
	g = S
	p = S
	h = S
U:
	q = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if q != 0 {
		goto V
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = Fn11564(m, k, bp)
	a = m.M
	if bq != 0 {
		goto W
	}
	Fn11565(m, k, g, p, h)
	a = m.M
	j = 72
	d = U
	goto b
I:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if o == 0 {
		B = 69
		C = 0
		D = f
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		c = o
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	goto a
T:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
Y:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
Z:
	bn = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	g = T
	p = l
	h = bn
	goto U
W:
	aD = m.G1
	Fn11457(m, aD+71308, 72, aD+1690)
	a = m.M
	Fn11562(m, k, b+92, b+64, b+88)
	a = m.M
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	aF = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aF == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	Fn11565(m, k, g, p, h)
	a = m.M
	c = aF
	goto a
V:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = p
	if A == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		c = q
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		c = q
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = q
	goto a
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn11565(m, k, g, p, h)
	a = m.M
	aP = 74
	if aO == 0 {
		j = aP
		d = i
		goto b
	}
	B = aP
	C = i
	D = aO
	goto t
}
func Fn12080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, V, a5, u, W, F, X, G, Y, a6, a7, H, Z, I, aa int32
	var v, a8, a9, ba, bb, bc, ab, J, K, ac, bd, ad, ae, L, j, k int32
	var be, bf, bg, bh, af, c, ag, l, bi, ah, bj, ai, bk, aj, bl, bm int32
	var n, ak, w, al, am, bn, N, bo, p, an, ao, bp, bq, br, ap, aq int32
	var ar, as, g, bs, bt, O, P, at, au, av, aw, o, q, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, d, aG, aH, aI, Q, R, r, bu, aJ, bv int32
	var aK, bw, bx, h, x, aL, aM, aN, aO, aP, aQ, aR, aS, e, f, aT int32
	var S, y, by, z, T, U, aU, i, A, aV, aW, B, aX, aY, s, C int32
	var bz, bA, bB, D, aZ, a0, E, a1, a2, a3, t int32
	var bC int64
	_, _ = ba, bB
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bC = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 4832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+106516, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	a3 = m.G1
	Fn11799(m, a3+4807, 525, a3+1278)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 4832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29060
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, C+106516, b+32)
	a = m.M
	goto c
A:
	s = j + 2
	goto b
B:
	s = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
C:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	if ah&150994944 == 0 {
		goto D
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[217])))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto E
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	n = bl
F:
	ak = 537
	if n == 0 {
		e = ak
		f = c
		goto a
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
H:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	S = w
	y = c
n:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	z = S
	T = y
	U = by
I:
	if 1073741823 < U {
		i = z
		goto h
	}
	aU = U + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aU
	if aU != 0 {
		i = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	i = z
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		t = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		t = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = i
	goto e
o:
	ab = (2 - l2) & 3
	if ab == 0 {
		L = l2
		goto J
	}
	J = l2
	K = b + 72 + l2<<2
	ac = ab
K:
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if bd == 0 {
		s = J
		goto b
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		J = ad
		K = K + 4
		ac = ae
		goto K
	}
	L = ad
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = L
	k = b + 72 + L<<2
L:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		s = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto M
	}
	s = j + 1
	goto b
x:
	bb = m.G1
	bc = Fn11985(m, l3, W, b+56, b+72, l2, u, bb+4832)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a6 = m.G1
	a7 = Fn11985(m, l3, W, b+56, b+72, l2, u, a6+4832)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto m
M:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto B
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto L
	}
	goto f
a:
	aT = m.G1
	Fn11799(m, aT+4807, e, aT+1278)
	a = m.M
	S = 0
	y = f
	goto n
p:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	e = aQ
	f = aR
	goto a
q:
	aG = m.Env.PyObject_Size(m, d)
	a = m.M
	if aG != -1 {
		goto R
	}
	e = 545
	f = d
	goto a
j:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G32
	if bs == bt {
		goto S
	}
	o = 0
	q = g
	ax = b + 60
	ay = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	az = Fn11792(m, q, ax, ay)
	a = m.M
	if o == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if az != 0 {
		goto U
	}
	e = 542
	f = c
	goto a
G:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = ak
		f = c
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = 537
	if ar == 0 {
		aQ = as
		aR = c
		aS = n
		goto p
	}
	e = as
	f = c
	goto a
D:
	if ah&67108864 != 0 {
		d = c
		goto q
	}
	am = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	N = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[219])))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bn, N, bo)
	a = m.M
	if p == 0 {
		goto V
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto j
E:
	bm = m.Env.PyObject_GetAttr(m, l, ai)
	a = m.M
	n = bm
	goto F
V:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto s
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ao, bq)
	a = m.M
	if br != 0 {
		goto W
	}
	e = 542
	f = c
	goto a
s:
	ap = Fn11806(m, N)
	a = m.M
	if ap != 0 {
		g = ap
		goto j
	}
	e = 542
	f = c
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
S:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
X:
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
Y:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	o = P
	q = O
	ax = b + 56
	ay = 2
	goto T
U:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	d = az
	goto q
R:
	if aG < 2 {
		goto Z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH <= 1073741823 {
		goto aa
	}
	i = d
	goto h
Z:
	Q = 547
	R = 0
	r = Fn12081(m, d, R, R)
	a = m.M
	if r == R {
		e = Q
		f = d
		goto a
	}
	bu = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[217])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aK == 0 {
		goto ab
	}
	bw = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l, aJ)
	a = m.M
	h = bw
ac:
	if h == 0 {
		goto v
	}
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	S = x
	y = d
	goto n
aa:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	z = d
	T = d
	U = aI
	goto I
ab:
	bx = m.Env.PyObject_GetAttr(m, l, aJ)
	a = m.M
	h = bx
	goto ac
v:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if h == 0 {
		e = Q
		f = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		e = Q
		f = d
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = 547
	if aO != 0 {
		e = aP
		f = d
		goto a
	}
	aQ = aP
	aR = d
	aS = h
	goto p
}
func Fn12216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, Q, aV, q, R, G, S, H, T, aW, aX, I, U, J, V int32
	var r, aY, aZ, a0, a1, a2, W, K, L, X, a3, Y, Z, N, h, i int32
	var a4, a5, a6, a7, aa, f, a8, a9, ba, s, ab, ac, ad, ae, t, O int32
	var bb, bc, bd, af, ag, be, bf, d, ah, ai, aj, ak, bg, bh, al, c int32
	var am, P, an, ao, ap, bi, u, aq, bj, bk, bl, bm, ar, as, at, au int32
	var av, bn, aw, bo, ax, bp, bq, e, br, bs, bt, bu, ay, bv, bw, az int32
	var j, v, aA, aB, aC, aD, w, k, aE, aF, aG, aH, l, n, aI, x int32
	var y, z, A, aJ, aK, g, B, aL, aM, C, aN, aO, o, D, bx, by int32
	var bz, E, aP, aQ, F, aR, aS, aT, p int32
	var bA int64
	_, _ = a0, bz
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 91780
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29060
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+106516, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aT = m.G1
	Fn11799(m, aT+91394, 2009, aT+1278)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 91780
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29060
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, D+106516, b+32)
	a = m.M
	goto c
z:
	o = h + 2
	goto a
A:
	o = h + 3
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto B
	}
	a8 = m.G1
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+52915)
	a = m.M
	l = 0
	n = 2010
g:
	aI = m.G1
	Fn11799(m, aI+91394, n, aI+1278)
	a = m.M
	x = 0
	y = l
o:
	if y == 0 {
		g = x
		goto j
	}
	z = x
	A = y
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		g = z
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		g = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = z
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		p = g
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		p = g
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = g
	goto e
p:
	W = (2 - l2) & 3
	if W == 0 {
		N = l2
		goto D
	}
	K = l2
	L = b + 56 + l2<<2
	X = W
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a3 == 0 {
		o = K
		goto a
	}
	Y = K + 1
	Z = X + -1
	if Z != 0 {
		K = Y
		L = L + 4
		X = Z
		goto E
	}
	N = Y
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = N
	i = b + 56 + N<<2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a4 == 0 {
		o = h
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a5 != 0 {
		goto G
	}
	o = h + 1
	goto a
w:
	a1 = m.G1
	a2 = Fn11985(m, l3, R, b+64, b+56, l2, q, a1+91780)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aW = m.G1
	aX = Fn11985(m, l3, R, b+64, b+56, l2, q, aW+91780)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto n
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a6 == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a7 == 0 {
		goto A
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto F
	}
	goto f
B:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
L:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[222])))
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[223])))
	if O != bb {
		goto M
	}
	af = 24
N:
	ag = *(*int32)(unsafe.Add(a, uint32(t+af)))
	if ag == 0 {
		goto q
	}
	be = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ad, -2147483646, 0)
	a = m.M
	d = be
O:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aj = 2010
	if d != 0 {
		goto P
	}
	l = 0
	n = aj
	goto g
q:
	bf = m.Env.PyObject_VectorcallDict(m, t, ad, int32(-2147483646), int32(0))
	a = m.M
	d = bf
	goto O
M:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bc&8 == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)+28))
	af = bd
	goto N
P:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	al = 0
	c = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483646), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto l
	}
	P = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		ao = P
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto l
	}
	ao = an
R:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		l = al
		n = aj
		goto g
	}
	bi = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[225])))
	if c != u {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
T:
	z = u
	A = c
	goto C
S:
	bj = m.G26
	if c == bj {
		goto s
	}
	bk = m.G14
	if c == bk {
		goto s
	}
	bl = m.G5
	if c != bl {
		goto U
	}
s:
	bm = m.G26
	as = base.B2i32(c == bm)
V:
	if as != 0 {
		goto W
	}
	at = m.G14
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		w = at
		goto h
	}
	av = m.G14
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	x = av
	y = c
	goto o
U:
	ar = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ar {
		as = ar
		goto V
	}
	l = c
	n = 2013
	goto g
b:
	l = c
	n = 2015
	goto g
t:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
h:
	x = w
	y = c
	goto o
W:
	bn = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[226])))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ax == 0 {
		goto X
	}
	bp = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, s, aw)
	a = m.M
	e = bp
Y:
	if e == 0 {
		goto b
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[226])))
	bt = m.Env.PyObject_GetOptionalAttr(m, ac, bs, b+64)
	a = m.M
	if bt != 0 {
		goto Z
	}
	bu = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ay {
		goto aa
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay + 1
aa:
	bw = m.G5
	j = bw
ab:
	v = Fn12087(m, e, j)
	a = m.M
	if v == 0 {
		k = j
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		w = v
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		w = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = v
	goto h
X:
	bq = m.Env.PyObject_GetAttr(m, s, aw)
	a = m.M
	e = bq
	goto Y
Z:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az != 0 {
		j = az
		goto ab
	}
	k = 0
	goto t
}
