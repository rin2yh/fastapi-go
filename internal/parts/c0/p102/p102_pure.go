//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p101"
	"unsafe"
)

func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a4, b, a5, J, K, X, L, a6, a7, l, v, a8, a9, ba, w int32
	var Y, e, bb, Z, bc, aa, bd, x, be, bf, bg, ab, ac, bh, f, ad int32
	var bi, ae, af, bj, bk, bl, ag, bm, ah, y, ai, aj, bn, ak, bo, al int32
	var bp, bq, g, am, br, an, ao, bs, bt, bu, ap, bv, aq, z, ar, as int32
	var bw, at, bx, au, by, bz, d, N, A, av, aw, bA, bB, ax, ay, az int32
	var B, bC, aA, bD, C, O, D, E, aB, F, c, t, k, h, bE, bF int32
	var aC, bG, P, aD, Q, aE, aF, R, S, aG, aH, bH, bI, bJ, aI, aJ int32
	var aK, aL, aM, T, i, aN, aO, bK, aP, aQ, aR, bL, aS, bM, aT, bN int32
	var aU, bO, bP, U, V, n, o, p, q, aV, G, H, r, s, aW, aX int32
	var aY, aZ, a0, j, I, a1, a2, a3, u int32
	var bQ int64
	var bR, bS float64
	_, _ = ba, bg
	W = 0
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	a5 = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == W {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 57466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, x+123345, b)
	a = m.M
a:
	a3 = m.G1
	Fn388(m, a3+57447, 3418, a3+2422)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
n:
	ad = 0
	if f == ad {
		goto A
	}
	bi = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	if f != ae {
		goto B
	}
	y = 0
f:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if y != 0 {
		goto p
	}
	bn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if al == 0 {
		goto C
	}
	bp = m.T0[al].(func(*base.Module, int32, int32) int32)(m, e, ak)
	a = m.M
	g = bp
D:
	if g != 0 {
		goto E
	}
A:
	am = 0
	U = am
	V = am
q:
	n = U
	o = 0
	p = V
	q = 3425
b:
	Fn368(m, n)
	a = m.M
	Fn368(m, p)
	a = m.M
	aV = m.G1
	Fn388(m, aV+57447, q, aV+2422)
	a = m.M
	G = o
	H = ad
r:
	if G == 0 {
		j = H
		goto c
	}
	r = G
	s = H
g:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		j = s
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		j = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = s
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		u = j
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		u = j
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = j
	goto d
F:
	bh = m.Env.PyObject_GetAttr(m, e, Z)
	a = m.M
	f = bh
	goto n
G:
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
h:
	bb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if aa == 0 {
		goto F
	}
	bd = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, e, Z)
	a = m.M
	f = bd
	goto n
l:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	e = w
	goto h
m:
	L = 0
	a6 = m.G1
	a7 = Fn524(m, l3, l1+l2<<2, b+64, L, b+76, l2, J, a6+57466, L)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a7 < L {
		goto G
	}
	if l2 != 0 {
		e = l
		goto h
	}
	if l != 0 {
		e = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 57466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+123345, b+32)
	a = m.M
	goto a
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto m
p:
	aY = m.G30
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		j = aY
		goto c
	}
	a0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	j = a0
	goto c
E:
	br = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	if g != an {
		goto J
	}
	z = 0
i:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if z != 0 {
		goto p
	}
	bw = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[4])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if au == 0 {
		goto K
	}
	by = m.T0[au].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	d = by
L:
	N = 0
	A = 3427
	if d != 0 {
		goto M
	}
	av = 0
	n = av
	o = N
	p = av
	q = A
	goto b
B:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bj = m.G36
	if af == bj {
		bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
		y = (bk ^ -1) & 1
		goto f
	}
	bl = m.G35
	if af == bl {
		bR = *(*float64)(unsafe.Add(a, uint32(f)+8))
		y = base.F64_ne(bR, float64(0))
		goto f
	}
	ag = 0
	bm = m.Env.PyObject_RichCompare(m, f, ae, int32(3))
	a = m.M
	ah = Fn423(m, bm)
	a = m.M
	if ah < ag {
		U = f
		V = ag
		goto q
	}
	y = ah
	goto f
C:
	bq = m.Env.PyObject_GetAttr(m, e, ak)
	a = m.M
	g = bq
	goto D
J:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = m.G36
	if ao == bs {
		bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
		z = (bt ^ -1) & 1
		goto i
	}
	bu = m.G35
	if ao == bu {
		bS = *(*float64)(unsafe.Add(a, uint32(g)+8))
		z = base.F64_ne(bS, float64(0))
		goto i
	}
	ap = 0
	bv = m.Env.PyObject_RichCompare(m, g, an, int32(3))
	a = m.M
	aq = Fn423(m, bv)
	a = m.M
	if aq < ap {
		U = g
		V = ap
		goto q
	}
	z = aq
	goto i
K:
	bz = m.Env.PyObject_GetAttr(m, e, at)
	a = m.M
	d = bz
	goto L
M:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G20
	if aw == bA {
		goto N
	}
	bB = m.G21
	if aw != bB {
		goto O
	}
N:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto P
	}
	F = 0
	c = d
	t = 0
j:
	k = F
	h = 0
t:
	if t != 0 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G20
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE != bF {
		goto R
	}
	if aC <= k {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bG+k<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if aD < 1073741824 {
		aF = aD
		R = P
		goto u
	}
	S = P
v:
	T = k + 1
	i = S
S:
	if h == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	bK = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[5])))
	if i == aP {
		k = T
		h = i
		goto t
	}
	aQ = 0
	aR = m.Env.PyUnicode_Contains(m, aP, i)
	a = m.M
	if aQ <= aR {
		goto T
	}
	n = aQ
	o = i
	p = c
	q = 3428
	goto b
w:
	if 1073741823 < O {
		F = C
		c = D
		t = E
		goto j
	}
	aB = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		F = C
		c = D
		t = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = C
	c = D
	t = E
	goto j
O:
	B = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if B != 0 {
		goto U
	}
	n = d
	o = N
	p = 0
	q = A
	goto b
P:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	az = 0
	C = az
	O = ay
	D = d
	E = az
	goto w
U:
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	if aA == 0 {
		n = d
		o = N
		p = B
		q = A
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	C = -1
	O = bD
	D = B
	E = aA
	goto w
V:
	bL = m.G30
	aS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aS {
		goto W
	}
	bM = m.G30
	*(*int32)(unsafe.Add(a, uint32(bM))) = aS + 1
W:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = m.G30
	if aT <= 1073741823 {
		goto X
	}
	r = i
	s = bN
	goto g
e:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aK = m.G31
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		G = h
		H = aK
		goto r
	}
	aM = m.G31
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	G = h
	H = aM
	goto r
Q:
	aG = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aG != 0 {
		T = k
		i = aG
		goto S
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto e
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn440(m, aH, bI)
	a = m.M
	if bJ != 0 {
		goto Y
	}
	n = 0
	o = h
	p = c
	q = A
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
	S = R
	goto v
R:
	if aC <= k {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aE {
		S = Q
		goto v
	}
	aF = aE
	R = Q
	goto u
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
T:
	if aR != 0 {
		k = T
		h = i
		goto t
	}
	goto V
X:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	bO = m.G30
	if aU != 0 {
		r = i
		s = bO
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bP = m.G30
	r = i
	s = bP
	goto g
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, X, aW, Y, K, L, Z, N, aa, O, aX, aY, ab, y, ac int32
	var P, aZ, z, a0, a1, a2, A, ad, ae, B, af, Q, R, ag, C, ah int32
	var j, a3, S, g, a4, ai, k, a5, aj, ak, al, a6, a7, a8, D, am int32
	var an, ao, T, a9, ba, E, bb, bc, p, q, ap, aq, bd, be, ar, as int32
	var d, F, at, c, bf, r, U, au, bg, av, bh, bi, bj, aw, bk, bl int32
	var bm, bn, ax, ay, bo, bp, s, h, az, bq, br, bs, bt, e, aA, aB int32
	var bu, bv, bw, aC, aD, bx, aE, aF, by, bz, bA, aG, bB, aH, aI, bC int32
	var bD, bE, bF, f, aJ, aK, aL, aM, aN, V, l, n, W, t, o, u int32
	var v, w, aO, G, H, aP, aQ, i, I, aR, aS, J, aT, aU, x int32
	var bG int64
	_, _, _ = a2, a5, a8
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bG = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto i
	}
	if K == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 92675
	a5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	aj = k + 6331
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto C
	}
	ak = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto E
	}
	al = k + 30434
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, k+123345, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	ao = m.G1
	Fn388(m, ao+92664, 6085, ao+2422)
	a = m.M
	x = 0
f:
	m.G0 = b + 80
	return x
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		x = i
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		x = i
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	if aU != 0 {
		x = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = i
	goto f
p:
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		i = G
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ
	if aQ != 0 {
		i = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = G
	goto g
c:
	Fn368(m, t)
	a = m.M
	Fn368(m, v)
	a = m.M
	Fn368(m, u)
	a = m.M
	aO = m.G1
	Fn388(m, aO+92664, w, aO+2422)
	a = m.M
	if o == 0 {
		i = S
		goto g
	}
	G = S
	H = o
	goto p
b:
	W = 0
	t = W
	o = W
	u = W
	v = l
	w = n
	goto c
G:
	if ai == 0 {
		goto H
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	E = 6090
	bb = m.G25
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	p = Fn399(m, bc, b+60, -2147483647)
	a = m.M
	if p == T {
		l = T
		n = E
		goto b
	}
	q = 0
	Fn401(m, p, q, q)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		l = q
		n = E
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		l = q
		n = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = q
	n = E
	goto b
h:
	a3 = m.G1
	S = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	ai = Fn558(m, g, a4)
	a = m.M
	if S <= ai {
		goto G
	}
	l = 0
	n = 6089
	goto b
m:
	switch l2 + -1 {
	case 0:
		Q = 0
		goto q
	case 1:
		goto I
	default:
		goto z
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
n:
	O = 0
	aX = m.G1
	aY = Fn524(m, l3, l1+l2<<2, b+56, O, b+72, l2, K, aX+92675, O)
	a = m.M
	if aY < O {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab != 0 {
		P = ab
		goto J
	}
	y = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	P = y
J:
	if l2 != 0 {
		j = P
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ != 0 {
		j = P
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 92675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 123923
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, z+123345, b+32)
	a = m.M
	goto i
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	goto n
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto o
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	if Q != 0 {
		j = Q
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	j = C
	goto h
I:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	Q = B
	goto q
A:
	aj = k + 7301
	goto B
C:
	ak = 1
	goto D
E:
	al = k + 123923
	goto F
H:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = m.G17
	if bd != be {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		d = g
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
	d = g
r:
	F = 6092
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at == -1 {
		goto s
	}
	c = m.Env.PyLong_FromSsize_t(m, at*100)
	a = m.M
	if c == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bf == 0 {
		goto R
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = r & 32
	switch int32(uint32(r)>>2)&7 + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	if U == 0 {
		goto U
	}
	if r&64 != 0 {
		goto V
	}
	aw = 28
W:
	ax = d + aw
X:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != -1 {
		s = ay
		goto d
	}
t:
	aN = 0
	t = c
	o = d
	u = aN
	v = aN
	w = F
	goto c
Q:
	as = m.Env.PyObject_Str(m, g)
	a = m.M
	if as != 0 {
		d = as
		goto r
	}
	l = 0
	n = 6091
	goto b
s:
	V = 0
	t = V
	o = d
	u = V
	v = V
	w = F
	goto c
d:
	h = m.Env.PyUnicode_FromOrdinal(m, s)
	a = m.M
	if h == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bq = m.G9
	if az == bq {
		goto Y
	}
	br = m.G28
	if az != br {
		goto Z
	}
Y:
	bs = Fn782(m, j, h)
	a = m.M
	e = bs
aa:
	if e != 0 {
		goto ab
	}
	t = c
	o = d
	u = 0
	v = h
	w = F
	goto c
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	s = bp
	goto d
U:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ax = bn
	goto X
R:
	bk = m.G1
	bl = m.G45
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+82153)
	a = m.M
	goto t
T:
	if U == 0 {
		goto ad
	}
	if r&64 != 0 {
		goto ae
	}
	av = 28
af:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d+av))))
	s = bh
	goto d
S:
	if U == 0 {
		goto ac
	}
	if r&64 != 0 {
		goto ag
	}
	au = 28
ah:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	s = bg
	goto d
ag:
	au = 20
	goto ah
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	s = bj
	goto d
ae:
	av = 20
	goto af
V:
	aw = 20
	goto W
Z:
	bt = m.Env.PyObject_GetItem(m, j, h)
	a = m.M
	e = bt
	goto aa
ab:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bu = m.G5
	if c == bu {
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G36
	if bv != bw {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aC) {
		goto aj
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aD) {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = bx * (1 - aD&3)
	if aE != 0 {
		goto ak
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
	f = c
a:
	if f != 0 {
		goto al
	}
	t = c
	o = d
	u = e
	v = 0
	w = F
	goto c
ai:
	bE = m.G5
	bF = m.Env.PyNumber_Subtract(m, bE, e)
	a = m.M
	f = bF
	goto a
l:
	bD = Fn421(m, c, e, 0)
	a = m.M
	f = bD
	goto a
v:
	bB = m.G36
	aH = *(*int32)(unsafe.Add(a, uint32(bB)+48))
	if aH == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto l
	}
	bC = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	f = bC
	goto a
aj:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bA&1 == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
	f = c
	goto a
ak:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = m.Env.PyLong_FromSsize_t(m, by*(1-aC&3)-aE)
	a = m.M
	f = bz
	goto a
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	G = f
	H = d
	goto p
}
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, I, aK, o, J, y, K, z, L, aL, aM, A, N, B, O int32
	var p, aN, aO, aP, aQ, aR, P, C, D, Q, aS, R, S, E, g, h int32
	var aT, aU, aV, aW, T, f, aX, aY, aZ, a0, U, e, V, W, q, F int32
	var a1, a2, a3, X, Y, a4, a5, c, Z, aa, ab, G, a6, ac, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, r, ad, d, ae, bi, bj, bk int32
	var af, j, k, ag, H, ah, ai, aj, ak, al, am, an, bl, bm, s, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, i, t, aA, aB, u int32
	var aC, aD, l, v, bn, bo, bp, w, aE, aF, x, aG, aH, aI, n int32
	var bq int64
	_, _ = aP, bp
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	I = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	bq = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+123345, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aI = m.G1
	Fn2182(m, aI+100000, 67, aI+1291)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, v+123345, b+32)
	a = m.M
	goto c
z:
	l = g + 2
	goto b
A:
	l = g + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto B
	}
	aX = m.G1
	aY = m.G6
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+54851)
	a = m.M
a:
	az = m.G1
	Fn2182(m, az+100000, 68, az+1291)
	a = m.M
	i = 0
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		n = i
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		n = i
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = i
	goto e
m:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 64 + l2<<2
	Q = P
D:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if aS == 0 {
		l = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto D
	}
	E = R
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 64 + E<<2
E:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT == 0 {
		l = g
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU != 0 {
		goto F
	}
	l = g + 1
	goto b
w:
	aQ = m.G1
	aR = Fn2258(m, l3, J, b+80, b+64, l2, o, aQ+103078)
	a = m.M
	if aR < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	aL = m.G1
	aM = Fn2258(m, l3, J, b+80, b+64, l2, o, aL+103078)
	a = m.M
	if aM < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto k
F:
	aV = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aV == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto A
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto E
	}
	goto f
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
K:
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	V = b + 84
	W = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[11])))
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	if F != a1 {
		goto L
	}
	X = 24
M:
	Y = *(*int32)(unsafe.Add(a, uint32(q+X)))
	if Y == 0 {
		goto n
	}
	a4 = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, V, -2147483646, 0)
	a = m.M
	c = a4
N:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
O:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = m.G17
	if G != a6 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		d = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
	d = e
p:
	ae = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = Fn2259(m, b+80, 3, bk+38, af<<25>>31+int32(uint32(af)>>2)&7)
	a = m.M
	if j != 0 {
		goto Q
	}
	k = d
R:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto i
	}
	H = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ai = H
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah
S:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if k == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
n:
	a5 = m.Env.PyObject_VectorcallDict(m, q, V, int32(-2147483646), int32(0))
	a = m.M
	c = a5
	goto N
L:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if a2&8 == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	X = a3
	goto M
Q:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bm, b+72, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if s == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		i = aw
		goto l
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	i = ay
	goto l
P:
	a7 = m.G36
	if G != a7 {
		goto T
	}
	a8 = m.G36
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	r = ba
v:
	ad = 0
	if r == ad {
		k = ad
		goto R
	}
	d = r
	goto p
T:
	bb = m.G35
	if G == bb {
		bc = m.G35
		bd = *(*int32)(unsafe.Add(a, uint32(bc)+44))
		be = m.T0[bd].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		r = be
		goto v
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[16])))
	bh = m.Env.PyObject_Format(m, e, bg)
	a = m.M
	r = bh
	goto v
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, K, aN, p, L, A, N, B, O, aO, aP, C, P, D, Q int32
	var q, aQ, aR, aS, aT, aU, R, E, F, S, aV, T, U, G, h, i int32
	var aW, aX, aY, aZ, V, f, a0, a1, a2, a3, W, e, X, Y, r, H int32
	var a4, a5, a6, Z, aa, a7, a8, c, ab, ac, ad, ae, I, a9, af, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, s, ag, d, ah, bl, bm int32
	var bn, ai, k, l, aj, J, ak, al, am, t, an, ao, ap, aq, bo, bp int32
	var u, ar, as, at, au, av, aw, ax, ay, az, aA, aB, g, aC, j, v int32
	var aD, aE, w, aF, aG, n, x, bq, br, bs, y, aH, aI, z, aJ, aK int32
	var aL, o int32
	var bt int64
	_, _ = aS, bs
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	bt = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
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
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30434
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+123345, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aL = m.G1
	Fn2182(m, aL+102907, 100, aL+1291)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30434
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, x+123345, b+32)
	a = m.M
	goto c
z:
	n = h + 2
	goto b
A:
	n = h + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto B
	}
	a0 = m.G1
	a1 = m.G6
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.Env.PyErr_SetString(m, a2, a0+54851)
	a = m.M
	g = 101
a:
	aC = m.G1
	Fn2182(m, aC+102907, g, aC+1291)
	a = m.M
	j = 0
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		o = j
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		o = j
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = j
	goto e
m:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto C
	}
	E = l2
	F = b + 64 + l2<<2
	S = R
D:
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if aV == 0 {
		n = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto D
	}
	G = T
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 64 + G<<2
E:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if aW == 0 {
		n = h
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aX != 0 {
		goto F
	}
	n = h + 1
	goto b
w:
	aT = m.G1
	aU = Fn2258(m, l3, L, b+80, b+64, l2, p, aT+103078)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto f
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aO = m.G1
	aP = Fn2258(m, l3, L, b+80, b+64, l2, p, aO+103078)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto k
F:
	aY = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aY == 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aZ == 0 {
		goto A
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto E
	}
	goto f
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
K:
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	X = b + 84
	Y = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	H = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	if H != a4 {
		goto L
	}
	Z = 24
M:
	aa = *(*int32)(unsafe.Add(a, uint32(r+Z)))
	if aa == 0 {
		goto n
	}
	a7 = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, X, -2147483646, 0)
	a = m.M
	c = a7
N:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ad = 101
	if c == 0 {
		g = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
O:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = m.G17
	if I != a9 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		d = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
	d = e
p:
	ah = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Fn2259(m, b+80, 3, bn+50, ai<<25>>31+int32(uint32(ai)>>2)&7)
	a = m.M
	if k != 0 {
		goto Q
	}
	l = d
R:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto i
	}
	J = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		al = J
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
S:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	t = 102
	if l == 0 {
		g = t
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		g = t
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = t
	goto a
n:
	a8 = m.Env.PyObject_VectorcallDict(m, r, X, int32(-2147483646), int32(0))
	a = m.M
	c = a8
	goto N
L:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+85)))
	if a5&8 == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	Z = a6
	goto M
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if u == 0 {
		g = ad
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		j = az
		goto l
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	j = aB
	goto l
P:
	ba = m.G36
	if I != ba {
		goto T
	}
	bb = m.G36
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	s = bd
v:
	ag = 0
	if s == ag {
		l = ag
		goto R
	}
	d = s
	goto p
T:
	be = m.G35
	if I == be {
		bf = m.G35
		bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
		bh = m.T0[bg].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		s = bh
		goto v
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[16])))
	bk = m.Env.PyObject_Format(m, e, bj)
	a = m.M
	s = bk
	goto v
}
func Fn3022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aW, b, G, H, i, aX, A, B, I, J, K, aY, aZ, j, L int32
	var N, O, P, Q, R, S, T, t, U, h, C, V, a0, c, a1, W int32
	var X, a2, u, a3, a4, a5, Y, Z, a6, k, aa, a7, ab, a8, ac, a9 int32
	var ba, d, ad, ae, bb, af, bc, bd, D, ag, be, bf, bg, bh, E, ah int32
	var l, ai, aj, bi, ak, bj, al, bk, bl, n, bm, bn, v, o, am, an int32
	var ao, ap, bo, aq, F, bp, ar, p, q, r, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, e, f, g, aI, aJ, aK int32
	var aL, aM, aN, aO, w, x, aP, aQ, aR, aS, y, bq, br, bs, aT, aU int32
	var aV, s int32
	var bt int64
	_, _ = a5, bs
	z = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	G = 1
	if G < l2 {
		goto v
	}
	H = G
w:
	i = m.Env.PyTuple_FromArray(m, l1+4, H+-1)
	a = m.M
	if i == 0 {
		s = z
		goto c
	}
	aX = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	if l2 == 0 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
x:
	J = 1
	if l2 < J {
		goto z
	}
	K = J
A:
	aY = m.G1
	aZ = Fn2868(m, l3, l1+l2<<2, b+64, b+60, K, A, aY+60692)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < 0 {
		goto B
	}
	if 0 < l2 {
		h = j
		goto e
	}
	L = (1 - l2) & 7
	if L == 0 {
		R = l2
		goto C
	}
	N = l2
	O = L
D:
	if j == 0 {
		goto j
	}
	P = N + 1
	Q = O + -1
	if Q != 0 {
		N = P
		O = Q
		goto D
	}
	R = P
C:
	if uint32(l2+6) < 7 {
		h = j
		goto e
	}
	S = R + -1
E:
	if j == 0 {
		goto j
	}
	T = S + 8
	if T != 0 {
		S = T
		goto E
	}
	h = j
e:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		c = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a0
F:
	a1 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[22])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if X == 0 {
		goto G
	}
	a2 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	k = a2
H:
	if k != 0 {
		goto I
	}
	aa = 0
	e = aa
	f = aa
	g = c
a:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if f == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if e == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	aO = m.G1
	Fn2373(m, aO+60667, 756, aO+2299)
	a = m.M
	w = 0
J:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		s = w
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		s = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = w
c:
	m.G0 = b + 80
	return s
v:
	H = l2
	goto w
b:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aV = m.G1
	Fn2373(m, aV+60667, 755, aV+2299)
	a = m.M
	s = z
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 60692
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 123923
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, y+123345, b+32)
	a = m.M
	goto b
G:
	a6 = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	k = a6
	goto H
B:
	if j == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 60692
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 123923
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+123345, b)
	a = m.M
	goto b
i:
	if l2 < 1 {
		goto K
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	h = t
	goto e
z:
	K = l2
	goto A
I:
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[23])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ac == 0 {
		goto M
	}
	a9 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, k, ab)
	a = m.M
	d = a9
N:
	if d != 0 {
		goto O
	}
	e = 0
	f = k
	g = c
	goto a
M:
	ba = m.Env.PyObject_GetAttr(m, k, ab)
	a = m.M
	d = ba
	goto N
O:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	if af == 0 {
		goto P
	}
	bc = m.G1
	bd = m.Env.Py_EnterRecursiveCall(m, bc+19374)
	a = m.M
	if bd == 0 {
		goto Q
	}
	e = d
	f = 0
	g = c
	goto a
n:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bi = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[24])))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if al == 0 {
		goto R
	}
	bk = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	n = bk
S:
	if n != 0 {
		goto T
	}
	e = 0
	f = l
	g = c
	goto a
P:
	E = 0
	ah = m.Env.PyObject_Call(m, d, i, E)
	a = m.M
	if ah == E {
		e = d
		f = E
		g = c
		goto a
	}
	l = ah
	goto n
Q:
	D = 0
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, d, i, D)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ag != 0 {
		l = ag
		goto n
	}
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be != 0 {
		e = d
		f = D
		g = c
		goto a
	}
	bf = m.G1
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.Env.PyErr_SetString(m, bh, bf+55649)
	a = m.M
	e = d
	f = D
	g = c
	goto a
R:
	bl = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	n = bl
	goto S
T:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G43
	if bm != bn {
		goto U
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bo = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[25])))
	if aq == 0 {
		goto X
	}
	p = aq
	q = o
	r = v
	as = b + 64
	at = 2
Y:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
Z:
	av = m.Env.PyObject_Vectorcall(m, r, as, at, p)
	a = m.M
	if q == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if av == 0 {
		goto d
	}
	w = av
	goto J
aa:
	e = n
	f = l
	g = c
	goto a
X:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	e = n
	f = l
	g = v
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bp = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[25])))
	if ar == F {
		goto aa
	}
	p = ar
	q = F
	r = c
	as = b + 68
	at = -2147483647
	goto Y
}
func Fn3046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aW, b, G, H, i, aX, A, B, I, J, K, aY, aZ, j, L int32
	var N, O, P, Q, R, S, T, t, U, h, C, V, a0, c, a1, W int32
	var X, a2, u, a3, a4, a5, Y, Z, a6, k, aa, a7, ab, a8, ac, a9 int32
	var ba, d, ad, ae, bb, af, bc, bd, D, ag, be, bf, bg, bh, E, ah int32
	var l, ai, aj, bi, ak, bj, al, bk, bl, n, bm, bn, v, o, am, an int32
	var ao, ap, bo, aq, F, bp, ar, p, q, r, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, e, f, g, aI, aJ, aK int32
	var aL, aM, aN, aO, w, x, aP, aQ, aR, aS, y, bq, br, bs, aT, aU int32
	var aV, s int32
	var bt int64
	_, _ = a5, bs
	z = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	G = 1
	if G < l2 {
		goto v
	}
	H = G
w:
	i = m.Env.PyTuple_FromArray(m, l1+4, H+-1)
	a = m.M
	if i == 0 {
		s = z
		goto c
	}
	aX = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	if l2 == 0 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
x:
	J = 1
	if l2 < J {
		goto z
	}
	K = J
A:
	aY = m.G1
	aZ = Fn2868(m, l3, l1+l2<<2, b+64, b+60, K, A, aY+46948)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < 0 {
		goto B
	}
	if 0 < l2 {
		h = j
		goto e
	}
	L = (1 - l2) & 7
	if L == 0 {
		R = l2
		goto C
	}
	N = l2
	O = L
D:
	if j == 0 {
		goto j
	}
	P = N + 1
	Q = O + -1
	if Q != 0 {
		N = P
		O = Q
		goto D
	}
	R = P
C:
	if uint32(l2+6) < 7 {
		h = j
		goto e
	}
	S = R + -1
E:
	if j == 0 {
		goto j
	}
	T = S + 8
	if T != 0 {
		S = T
		goto E
	}
	h = j
e:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		c = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a0
F:
	a1 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[22])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if X == 0 {
		goto G
	}
	a2 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	k = a2
H:
	if k != 0 {
		goto I
	}
	aa = 0
	e = aa
	f = aa
	g = c
a:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if f == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if e == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	aO = m.G1
	Fn2373(m, aO+46923, 870, aO+2299)
	a = m.M
	w = 0
J:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		s = w
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		s = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = w
c:
	m.G0 = b + 80
	return s
v:
	H = l2
	goto w
b:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aV = m.G1
	Fn2373(m, aV+46923, 869, aV+2299)
	a = m.M
	s = z
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 46948
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 123923
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, y+123345, b+32)
	a = m.M
	goto b
G:
	a6 = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	k = a6
	goto H
B:
	if j == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 46948
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 123923
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+123345, b)
	a = m.M
	goto b
i:
	if l2 < 1 {
		goto K
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	h = t
	goto e
z:
	K = l2
	goto A
I:
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[26])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ac == 0 {
		goto M
	}
	a9 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, k, ab)
	a = m.M
	d = a9
N:
	if d != 0 {
		goto O
	}
	e = 0
	f = k
	g = c
	goto a
M:
	ba = m.Env.PyObject_GetAttr(m, k, ab)
	a = m.M
	d = ba
	goto N
O:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	if af == 0 {
		goto P
	}
	bc = m.G1
	bd = m.Env.Py_EnterRecursiveCall(m, bc+19374)
	a = m.M
	if bd == 0 {
		goto Q
	}
	e = d
	f = 0
	g = c
	goto a
n:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bi = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[24])))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if al == 0 {
		goto R
	}
	bk = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	n = bk
S:
	if n != 0 {
		goto T
	}
	e = 0
	f = l
	g = c
	goto a
P:
	E = 0
	ah = m.Env.PyObject_Call(m, d, i, E)
	a = m.M
	if ah == E {
		e = d
		f = E
		g = c
		goto a
	}
	l = ah
	goto n
Q:
	D = 0
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, d, i, D)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ag != 0 {
		l = ag
		goto n
	}
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be != 0 {
		e = d
		f = D
		g = c
		goto a
	}
	bf = m.G1
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.Env.PyErr_SetString(m, bh, bf+55649)
	a = m.M
	e = d
	f = D
	g = c
	goto a
R:
	bl = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	n = bl
	goto S
T:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G43
	if bm != bn {
		goto U
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bo = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[25])))
	if aq == 0 {
		goto X
	}
	p = aq
	q = o
	r = v
	as = b + 64
	at = 2
Y:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
Z:
	av = m.Env.PyObject_Vectorcall(m, r, as, at, p)
	a = m.M
	if q == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if av == 0 {
		goto d
	}
	w = av
	goto J
aa:
	e = n
	f = l
	g = c
	goto a
X:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	e = n
	f = l
	g = v
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bp = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[25])))
	if ar == F {
		goto aa
	}
	p = ar
	q = F
	r = c
	as = b + 68
	at = -2147483647
	goto Y
}
func Fn3061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, a0, c, n, a1, a2, P, a3, a4, a5, Q, a6, D, a7, u, R int32
	var S, a8, a9, ba, T, U, k, bb, V, B, W, bc, X, E, bd, Y int32
	var be, bf, F, G, Z, aa, ab, bg, H, bh, v, ac, ad, bi, bj, bk int32
	var ae, I, af, h, bl, ag, bm, ah, bn, bo, d, w, ai, aj, ak, bp int32
	var al, J, bq, am, br, bs, i, bt, an, bu, ao, bv, bw, e, ap, aq int32
	var bx, ar, K, by, as, bz, bA, f, bB, bC, L, N, at, au, av, aw int32
	var j, ax, g, ay, bD, bE, bF, o, az, x, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, C, aO, aP, aQ, aR, p, l, q int32
	var r, aS, aT, y, z, A, aU, aV, s, t, aW, aX, b, bG, aY, bH int32
	var aZ int32
	O = 0
	a0 = m.G0
	c = a0 - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		aZ = O
	}
z:
	m.G0 = c + 32
	return aZ
j:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aZ = bH
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto j
a:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bG == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aY = m.G1
	Fn2373(m, aY+80008, b, aY+2299)
	a = m.M
	goto c
e:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	V = m.Env.PyObject_IsInstance(m, bb, k)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == -1 {
		goto A
	}
	if 1073741823 < B {
		goto k
	}
	W = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if V == 0 {
		goto d
	}
	bc = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[22])))
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if Y == 0 {
		goto B
	}
	be = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, E, X)
	a = m.M
	F = be
C:
	if F != 0 {
		goto D
	}
	b = 937
	goto a
y:
	if l2 != 0 {
		goto E
	}
	b = 939
	goto a
x:
	a2 = m.G5
	if l2 == a2 {
		goto F
	}
	P = 935
	if l2 == 0 {
		b = P
		goto a
	}
	a3 = m.G1
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+78268)
	a = m.M
	b = P
	goto a
F:
	Q = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	D = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, a6, D, a7)
	a = m.M
	if u == 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		k = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
	k = u
	goto e
G:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto l
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, S, a9)
	a = m.M
	if ba != 0 {
		goto H
	}
	b = 936
	goto a
l:
	T = Fn2376(m, D)
	a = m.M
	if T != 0 {
		k = T
		goto e
	}
	b = 936
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
E:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	goto c
f:
	bl = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[30])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ah == 0 {
		goto J
	}
	bn = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	d = bn
K:
	w = 939
	if d != 0 {
		goto L
	}
	ai = 0
	p = ai
	l = h
	q = w
	r = ai
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if p == 0 {
		s = q
		t = r
		goto g
	}
	y = p
	z = q
	A = r
n:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		s = z
		t = A
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		s = z
		t = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = z
	t = A
g:
	if t == 0 {
		b = s
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		b = s
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		b = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = s
	goto a
A:
	I = 936
	if 1073741823 < B {
		b = I
		goto a
	}
	af = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		b = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = I
	goto a
d:
	ab = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[27])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[29])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bg, H, bh)
	a = m.M
	if v == 0 {
		goto M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		h = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
	h = v
	goto f
B:
	bf = m.Env.PyObject_GetAttr(m, E, X)
	a = m.M
	F = bf
	goto C
D:
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
M:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto o
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ad, bj)
	a = m.M
	if bk != 0 {
		goto N
	}
	b = 939
	goto a
o:
	ae = Fn2376(m, H)
	a = m.M
	if ae != 0 {
		h = ae
		goto f
	}
	b = 939
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
J:
	bo = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	d = bo
	goto K
L:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[22])))
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if am == 0 {
		goto O
	}
	br = m.T0[am].(func(*base.Module, int32, int32) int32)(m, J, al)
	a = m.M
	i = br
P:
	if i != 0 {
		goto Q
	}
	y = d
	z = 940
	A = 0
	goto n
O:
	bs = m.Env.PyObject_GetAttr(m, J, al)
	a = m.M
	i = bs
	goto P
Q:
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[31])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ao == 0 {
		goto R
	}
	bv = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	e = bv
S:
	if e != 0 {
		goto T
	}
	p = d
	l = i
	q = 940
	r = 0
	goto b
R:
	bw = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	e = bw
	goto S
T:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bx = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[24])))
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	as = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if as == 0 {
		goto U
	}
	bz = m.T0[as].(func(*base.Module, int32, int32) int32)(m, K, ar)
	a = m.M
	f = bz
V:
	if f != 0 {
		goto W
	}
	y = d
	z = 943
	A = e
	goto n
U:
	bA = m.Env.PyObject_GetAttr(m, K, ar)
	a = m.M
	f = bA
	goto V
W:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = m.G43
	if bB == bC {
		goto X
	}
	j = d
	ax = c | 4
	g = 0
	ay = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	bE = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bF = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[32])))
	if o == 0 {
		goto Z
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = az + 1
aa:
	x = m.Env.PyObject_Vectorcall(m, j, ax, ay, o)
	a = m.M
	if g == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aK = 939
	if x == 0 {
		b = aK
		goto a
	}
	aL = Fn2879(m, l0, x, c+28)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if aL == 1 {
		goto ab
	}
	if aL != 0 {
		b = aK
		goto a
	}
	goto c
X:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ad:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	j = L
	ax = c
	g = N
	ay = 3
	goto Y
Z:
	if g == 0 {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = j
	l = f
	q = w
	r = e
	goto b
ab:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
}
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, a4, c, n, a5, a6, Q, a7, a8, a9, R, ba, D, bb, u, S int32
	var T, bc, bd, be, U, k, bf, V, B, W, bg, X, E, bh, Y, bi int32
	var bj, F, G, Z, aa, ab, bk, H, bl, v, ac, ad, bm, bn, bo, ae int32
	var I, af, h, bp, ag, bq, ah, br, bs, d, w, ai, aj, ak, bt, al int32
	var J, bu, am, bv, bw, i, bx, an, by, ao, bz, bA, e, ap, aq, bB int32
	var ar, K, bC, as, bD, bE, f, bF, bG, L, N, at, au, av, aw, j int32
	var ax, g, ay, bH, o, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, O, aO, aP, aQ, aR, bI, C, aS, aT, aU, aV int32
	var p, l, q, r, aW, aX, y, z, A, aY, aZ, s, t, a0, a1, b int32
	var bJ, a2, bK, a3 int32
	var bL int64
	P = 0
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a5 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		a3 = P
	}
A:
	m.G0 = c + 32
	return a3
l:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = bK
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto l
a:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bJ == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	a2 = m.G1
	Fn2373(m, a2+46781, b, a2+2299)
	a = m.M
	goto c
d:
	if t == 0 {
		b = s
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		b = s
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		b = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = s
	goto a
g:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		s = z
		t = A
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		s = z
		t = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = z
	t = A
	goto d
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if p == 0 {
		s = q
		t = r
		goto d
	}
	y = p
	z = q
	A = r
	goto g
B:
	if g == 0 {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = j
	l = f
	q = w
	r = e
	goto b
C:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
e:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		goto c
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aR + 1
	goto c
i:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = m.Env.PyObject_IsInstance(m, bf, k)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == -1 {
		goto D
	}
	if 1073741823 < B {
		goto n
	}
	W = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if V == 0 {
		goto f
	}
	bg = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if Y == 0 {
		goto E
	}
	bi = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, E, X)
	a = m.M
	F = bi
F:
	if F != 0 {
		goto G
	}
	b = 958
	goto a
z:
	if l2 != 0 {
		goto e
	}
	b = 960
	goto a
y:
	a6 = m.G5
	if l2 == a6 {
		goto H
	}
	Q = 952
	if l2 == 0 {
		b = Q
		goto a
	}
	a7 = m.G1
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+78268)
	a = m.M
	b = Q
	goto a
H:
	R = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[27])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[28])))
	bb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ba, D, bb)
	a = m.M
	if u == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		k = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
	k = u
	goto i
I:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto o
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, T, bd)
	a = m.M
	if be != 0 {
		goto J
	}
	b = 957
	goto a
o:
	U = Fn2376(m, D)
	a = m.M
	if U != 0 {
		k = U
		goto i
	}
	b = 957
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
j:
	bp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[30])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ah == 0 {
		goto K
	}
	br = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	d = br
L:
	w = 960
	if d != 0 {
		goto M
	}
	ai = 0
	p = ai
	l = h
	q = w
	r = ai
	goto b
D:
	I = 957
	if 1073741823 < B {
		b = I
		goto a
	}
	af = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		b = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = I
	goto a
f:
	ab = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[27])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[29])))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bk, H, bl)
	a = m.M
	if v == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		h = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
	h = v
	goto j
E:
	bj = m.Env.PyObject_GetAttr(m, E, X)
	a = m.M
	F = bj
	goto F
G:
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto f
N:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto p
	}
	bm = m.G11
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ad, bn)
	a = m.M
	if bo != 0 {
		goto O
	}
	b = 960
	goto a
p:
	ae = Fn2376(m, H)
	a = m.M
	if ae != 0 {
		h = ae
		goto j
	}
	b = 960
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
K:
	bs = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	d = bs
	goto L
M:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bt = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[22])))
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if am == 0 {
		goto P
	}
	bv = m.T0[am].(func(*base.Module, int32, int32) int32)(m, J, al)
	a = m.M
	i = bv
Q:
	if i != 0 {
		goto R
	}
	y = d
	z = 961
	A = 0
	goto g
P:
	bw = m.Env.PyObject_GetAttr(m, J, al)
	a = m.M
	i = bw
	goto Q
R:
	bx = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[33])))
	by = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ao == 0 {
		goto S
	}
	bz = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	e = bz
T:
	if e != 0 {
		goto U
	}
	p = d
	l = i
	q = 961
	r = 0
	goto b
S:
	bA = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	e = bA
	goto T
U:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bB = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[24])))
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if as == 0 {
		goto V
	}
	bD = m.T0[as].(func(*base.Module, int32, int32) int32)(m, K, ar)
	a = m.M
	f = bD
W:
	if f != 0 {
		goto X
	}
	y = d
	z = 961
	A = e
	goto g
V:
	bE = m.Env.PyObject_GetAttr(m, K, ar)
	a = m.M
	f = bE
	goto W
X:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G43
	if bF == bG {
		goto Y
	}
	j = d
	ax = c | 4
	g = 0
	ay = -2147483645
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	bL = *(*int64)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bL
	bH = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[25])))
	if o == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = az + 1
aa:
	x = m.Env.PyObject_Vectorcall(m, j, ax, ay, o)
	a = m.M
	if g == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aK = 960
	if x == 0 {
		b = aK
		goto a
	}
	aL = Fn2879(m, l0, x, c+28)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if aL == 1 {
		goto C
	}
	if aL != 0 {
		b = aK
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
Y:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ab:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ac:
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
	j = L
	ax = c
	g = N
	ay = 4
	goto Z
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aZ, b, F, G, H, R, I, S, a0, a1, T, a2, U, a3, V int32
	var l, W, a4, X, a5, Y, n, Z, a6, aa, a7, ab, o, a8, J, a9 int32
	var K, ac, L, ad, ba, f, bb, ae, bc, af, bd, p, q, be, bf, bg int32
	var g, h, i, ag, r, N, O, ah, bh, ai, aj, e, bi, bj, ak, al int32
	var am, an, c, ao, ap, aq, ar, as, bk, s, bl, bm, at, bn, t, au int32
	var av, j, aw, ax, ay, az, aA, aB, d, u, aC, aD, v, aE, aF, w int32
	var aG, aH, x, aI, aJ, y, aK, aL, aM, z, bo, bp, bq, A, aN, aO int32
	var B, aP, aQ, C, aR, aS, D, aT, aU, E, aV, aW, aX, k int32
	var aY, br, bs, bt, P int64
	_, _, _ = bg, bi, bq
	Q = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	F = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == Q {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 44857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30434
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, q+123345, b)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	Fn3437(m, aX+44790, 134, aX+1025)
	a = m.M
	k = 0
b:
	m.G0 = b + 128
	return k
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 44857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30434
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, z+123345, b+32)
	a = m.M
	goto e
c:
	ag = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	if ah < 1 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bh != 28 {
		goto s
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[38]))) = aj
	e = *(*int32)(unsafe.Add(a, uint32(ai+926020+aj<<2)+2024))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(e))) = P
	bi = m.Env.PyObject_Init(m, e, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
C:
	bk = m.G2
	s = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	t = Fn3643(m, bl, bk+2099, bm, c, at, at, bn)
	a = m.M
	if t == 0 {
		j = c
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = t
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av == 0 {
		aA = c
		aB = t
		goto t
	}
	d = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		k = d
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		k = d
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = d
	goto b
o:
	if l2 != 2 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	ba = m.G61
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	if f < 1073741824 {
		goto F
	}
	bb = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
G:
	bc = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
u:
	p = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	g = p
	h = p
	i = p
	goto c
p:
	a0 = m.G1
	a1 = Fn3632(m, l3, l1+l2<<2, b+64, b+96, l2, G, a0+44857)
	a = m.M
	if a1 < 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T != 0 {
		l = T
		goto H
	}
	a2 = m.G61
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < U {
		goto I
	}
	a3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(a3))) = U + 1
I:
	V = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	l = V
H:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		n = W
		goto J
	}
	a4 = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < X {
		goto K
	}
	a5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(a5))) = X + 1
K:
	Y = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	n = Y
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		o = Z
		goto L
	}
	a6 = m.G61
	aa = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aa {
		goto M
	}
	a7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa + 1
M:
	ab = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	o = ab
L:
	if 1 < uint32(l2) {
		g = n
		h = l
		i = o
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a8 == 0 {
		aM = l2
		goto r
	}
	J = l2 + 1
	if J == 2 {
		g = n
		h = l
		i = o
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if a9 == 0 {
		aM = J
		goto r
	}
	g = n
	h = l
	i = o
	goto c
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto p
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto q
P:
	af = m.G61
	*(*int32)(unsafe.Add(a, uint32(af))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	if 1073741821 < f {
		goto u
	}
	bd = m.G61
	*(*int32)(unsafe.Add(a, uint32(bd))) = f + 3
	goto u
F:
	ae = m.G61
	*(*int32)(unsafe.Add(a, uint32(ae))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	if f != 1073741823 {
		goto P
	}
	goto G
t:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	d = aB
	goto d
j:
	aw = m.G1
	Fn3437(m, aw+44790, 134, aw+1025)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		d = 0
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	az = 0
	if ay != 0 {
		d = az
		goto d
	}
	aA = j
	aB = az
	goto t
s:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ak = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto x
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		j = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	j = an
	goto j
}
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, N, bm, O, P, Z, Q, aa, R, ab, S, ac, bn, bo, e int32
	var bp, ad, bq, ae, q, af, br, ag, bs, ah, r, ai, bt, aj, bu, ak int32
	var s, al, bv, am, bw, f, t, an, ao, u, ap, aq, ar, v, as, T int32
	var U, V, h, at, bx, au, by, av, aw, ax, ay, az, bz, aA, bA, aB int32
	var w, W, x, X, bB, aC, bC, aD, y, bD, aE, bE, i, bF, aF, aG int32
	var bG, bH, bI, aH, aI, z, aJ, aK, A, aL, aM, B, aN, aO, aP, C int32
	var D, E, aQ, j, k, l, n, aR, F, aS, bJ, aT, aU, g, bK, bL int32
	var aV, aW, aX, aY, c, aZ, a0, a1, a2, bM, G, bN, bO, a3, bP, H int32
	var a4, a5, o, a6, a7, a8, a9, ba, bb, d, I, bc, bd, J, be, bf int32
	var K, bg, bh, L, bi, bj, p int32
	var bk, bQ, bR, Y int64
	_, _, _ = bF, bI, bK
	bl = m.G0
	b = bl - 80
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	N = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	if l3 == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O <= -1 {
		goto a
	}
	if O == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 43909
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	bF = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto A
	}
	aF = i + 6331
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 0 {
		goto C
	}
	aG = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, i+123345, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aP = m.G1
	Fn4407(m, aP+43887, 527, aP+2647)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	aR = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[46])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[47])))
	if aS < 1 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bJ != 24 {
		goto r
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47]))) = aU
	g = *(*int32)(unsafe.Add(a, uint32(aT+932916+aU<<2)+2516))
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	bK = m.Env.PyObject_Init(m, g, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
I:
	bM = m.G2
	G = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	bO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	H = Fn4676(m, bN, bM+2784, bO, c, a3, a3, bP)
	a = m.M
	if H == 0 {
		o = c
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		d = H
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 == 0 {
		ba = c
		bb = H
		goto s
	}
	d = H
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		p = d
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		p = d
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = d
	goto b
d:
	aQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	j = C
	k = D
	l = E
	n = aQ
	goto h
J:
	if e == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
m:
	f = 0
	switch l2 {
	case 0:
		goto K
	case 1:
		T = f
		U = f
		V = f
		goto t
	case 2:
		aq = f
		ar = f
		goto u
	case 3:
		ao = f
		goto v
	case 4:
		goto L
	default:
		goto z
	}
n:
	bn = m.G1
	bo = Fn4667(m, l3, l1+l2<<2, b+32, b+64, l2, O, bn+43909)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo < 0 {
		goto J
	}
	if e != 0 {
		q = e
		goto M
	}
	bp = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ad {
		goto N
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	q = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af != 0 {
		r = af
		goto O
	}
	br = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ag {
		goto P
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ag + 1
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	r = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		s = ai
		goto Q
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto R
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
R:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	s = ak
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		j = q
		k = s
		l = r
		n = al
		goto h
	}
	bv = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < am {
		C = q
		D = s
		E = r
		goto d
	}
	bw = m.G30
	*(*int32)(unsafe.Add(a, uint32(bw))) = am + 1
	C = q
	D = s
	E = r
	goto d
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto n
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto p
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
w:
	if W != 0 {
		y = W
		goto W
	}
	bB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aC {
		goto X
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aC + 1
X:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	y = aD
W:
	if X != 0 {
		j = w
		k = y
		l = x
		n = X
		goto h
	}
	bD = m.G30
	aE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aE {
		C = w
		D = y
		E = x
		goto d
	}
	bE = m.G30
	*(*int32)(unsafe.Add(a, uint32(bE))) = aE + 1
	C = w
	D = y
	E = x
	goto d
x:
	bz = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aA {
		goto Y
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aA + 1
Y:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	w = ax
	W = ay
	x = aB
	X = az
	goto w
K:
	bx = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < au {
		goto Z
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = au + 1
Z:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = 0
	ax = av
	ay = aw
	az = aw
	goto x
t:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if U == 0 {
		ax = h
		ay = T
		az = V
		goto x
	}
	w = h
	W = T
	x = U
	X = V
	goto w
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	T = ar
	U = v
	V = aq
	goto t
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aq = ao
	ar = u
	goto u
L:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	ao = t
	goto v
A:
	aF = i + 7301
	goto B
C:
	aG = 0
	goto D
s:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	d = bb
	goto c
i:
	a6 = m.G1
	Fn4407(m, a6+43887, 527, a6+2647)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		d = 0
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	a9 = 0
	if a8 != 0 {
		d = a9
		goto c
	}
	ba = o
	bb = a9
	goto s
r:
	bL = *(*int32)(unsafe.Add(a, uint32(F)+152))
	aV = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto E
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		o = aW
		goto i
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	o = aY
	goto i
}
func Fn4749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, N, bm, O, P, Z, Q, aa, R, ab, S, ac, bn, bo, e int32
	var bp, ad, bq, ae, q, af, br, ag, bs, ah, r, ai, bt, aj, bu, ak int32
	var s, al, bv, am, bw, f, t, an, ao, u, ap, aq, ar, v, as, T int32
	var U, V, h, at, bx, au, by, av, aw, ax, ay, az, bz, aA, bA, aB int32
	var w, W, x, X, bB, aC, bC, aD, y, bD, aE, bE, i, bF, aF, aG int32
	var bG, bH, bI, aH, aI, z, aJ, aK, A, aL, aM, B, aN, aO, aP, C int32
	var D, E, aQ, j, k, l, n, aR, F, aS, bJ, aT, aU, g, bK, bL int32
	var aV, aW, aX, aY, c, aZ, a0, a1, a2, bM, G, bN, bO, a3, bP, H int32
	var a4, a5, o, a6, a7, a8, a9, ba, bb, d, I, bc, bd, J, be, bf int32
	var K, bg, bh, L, bi, bj, p int32
	var bk, bQ, bR, Y int64
	_, _, _ = bF, bI, bK
	bl = m.G0
	b = bl - 80
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	N = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	if l3 == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O <= -1 {
		goto a
	}
	if O == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 43909
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	bF = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto A
	}
	aF = i + 6331
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 0 {
		goto C
	}
	aG = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, i+123345, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aP = m.G1
	Fn4407(m, aP+43887, 536, aP+2647)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	aR = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[52])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[53])))
	if aS < 1 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bJ != 24 {
		goto r
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[53]))) = aU
	g = *(*int32)(unsafe.Add(a, uint32(aT+932916+aU<<2)+2552))
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	bK = m.Env.PyObject_Init(m, g, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
I:
	bM = m.G2
	G = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	bO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[54])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	H = Fn4676(m, bN, bM+2785, bO, c, a3, a3, bP)
	a = m.M
	if H == 0 {
		o = c
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		d = H
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 == 0 {
		ba = c
		bb = H
		goto s
	}
	d = H
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		p = d
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		p = d
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = d
	goto b
d:
	aQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	j = C
	k = D
	l = E
	n = aQ
	goto h
J:
	if e == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
m:
	f = 0
	switch l2 {
	case 0:
		goto K
	case 1:
		T = f
		U = f
		V = f
		goto t
	case 2:
		aq = f
		ar = f
		goto u
	case 3:
		ao = f
		goto v
	case 4:
		goto L
	default:
		goto z
	}
n:
	bn = m.G1
	bo = Fn4667(m, l3, l1+l2<<2, b+32, b+64, l2, O, bn+43909)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo < 0 {
		goto J
	}
	if e != 0 {
		q = e
		goto M
	}
	bp = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ad {
		goto N
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	q = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af != 0 {
		r = af
		goto O
	}
	br = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ag {
		goto P
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ag + 1
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	r = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		s = ai
		goto Q
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto R
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
R:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	s = ak
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		j = q
		k = s
		l = r
		n = al
		goto h
	}
	bv = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < am {
		C = q
		D = s
		E = r
		goto d
	}
	bw = m.G30
	*(*int32)(unsafe.Add(a, uint32(bw))) = am + 1
	C = q
	D = s
	E = r
	goto d
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto n
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto p
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
w:
	if W != 0 {
		y = W
		goto W
	}
	bB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aC {
		goto X
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aC + 1
X:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	y = aD
W:
	if X != 0 {
		j = w
		k = y
		l = x
		n = X
		goto h
	}
	bD = m.G30
	aE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aE {
		C = w
		D = y
		E = x
		goto d
	}
	bE = m.G30
	*(*int32)(unsafe.Add(a, uint32(bE))) = aE + 1
	C = w
	D = y
	E = x
	goto d
x:
	bz = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aA {
		goto Y
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aA + 1
Y:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	w = ax
	W = ay
	x = aB
	X = az
	goto w
K:
	bx = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < au {
		goto Z
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = au + 1
Z:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = 0
	ax = av
	ay = aw
	az = aw
	goto x
t:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if U == 0 {
		ax = h
		ay = T
		az = V
		goto x
	}
	w = h
	W = T
	x = U
	X = V
	goto w
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	T = ar
	U = v
	V = aq
	goto t
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aq = ao
	ar = u
	goto u
L:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	ao = t
	goto v
A:
	aF = i + 7301
	goto B
C:
	aG = 0
	goto D
s:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	d = bb
	goto c
i:
	a6 = m.G1
	Fn4407(m, a6+43887, 536, a6+2647)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		d = 0
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	a9 = 0
	if a8 != 0 {
		d = a9
		goto c
	}
	ba = o
	bb = a9
	goto s
r:
	bL = *(*int32)(unsafe.Add(a, uint32(F)+152))
	aV = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto E
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		o = aW
		goto i
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	o = aY
	goto i
}
func Fn4751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, N, bm, O, P, Z, Q, aa, R, ab, S, ac, bn, bo, e int32
	var bp, ad, bq, ae, q, af, br, ag, bs, ah, r, ai, bt, aj, bu, ak int32
	var s, al, bv, am, bw, f, t, an, ao, u, ap, aq, ar, v, as, T int32
	var U, V, h, at, bx, au, by, av, aw, ax, ay, az, bz, aA, bA, aB int32
	var w, W, x, X, bB, aC, bC, aD, y, bD, aE, bE, i, bF, aF, aG int32
	var bG, bH, bI, aH, aI, z, aJ, aK, A, aL, aM, B, aN, aO, aP, C int32
	var D, E, aQ, j, k, l, n, aR, F, aS, bJ, aT, aU, g, bK, bL int32
	var aV, aW, aX, aY, c, aZ, a0, a1, a2, bM, G, bN, bO, a3, bP, H int32
	var a4, a5, o, a6, a7, a8, a9, ba, bb, d, I, bc, bd, J, be, bf int32
	var K, bg, bh, L, bi, bj, p int32
	var bk, bQ, bR, Y int64
	_, _, _ = bF, bI, bK
	bl = m.G0
	b = bl - 80
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	N = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	if l3 == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O <= -1 {
		goto a
	}
	if O == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 43909
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	bF = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto A
	}
	aF = i + 6331
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 0 {
		goto C
	}
	aG = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, i+123345, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aP = m.G1
	Fn4407(m, aP+43887, 545, aP+2647)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	aR = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[55])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[56])))
	if aS < 1 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bJ != 24 {
		goto r
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[56]))) = aU
	g = *(*int32)(unsafe.Add(a, uint32(aT+932916+aU<<2)+2588))
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	bK = m.Env.PyObject_Init(m, g, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
I:
	bM = m.G2
	G = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	bO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[57])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	H = Fn4676(m, bN, bM+2786, bO, c, a3, a3, bP)
	a = m.M
	if H == 0 {
		o = c
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		d = H
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 == 0 {
		ba = c
		bb = H
		goto s
	}
	d = H
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		p = d
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		p = d
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = d
	goto b
d:
	aQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	j = C
	k = D
	l = E
	n = aQ
	goto h
J:
	if e == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
m:
	f = 0
	switch l2 {
	case 0:
		goto K
	case 1:
		T = f
		U = f
		V = f
		goto t
	case 2:
		aq = f
		ar = f
		goto u
	case 3:
		ao = f
		goto v
	case 4:
		goto L
	default:
		goto z
	}
n:
	bn = m.G1
	bo = Fn4667(m, l3, l1+l2<<2, b+32, b+64, l2, O, bn+43909)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo < 0 {
		goto J
	}
	if e != 0 {
		q = e
		goto M
	}
	bp = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ad {
		goto N
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	q = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af != 0 {
		r = af
		goto O
	}
	br = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ag {
		goto P
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ag + 1
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	r = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		s = ai
		goto Q
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto R
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
R:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	s = ak
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		j = q
		k = s
		l = r
		n = al
		goto h
	}
	bv = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < am {
		C = q
		D = s
		E = r
		goto d
	}
	bw = m.G30
	*(*int32)(unsafe.Add(a, uint32(bw))) = am + 1
	C = q
	D = s
	E = r
	goto d
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto n
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto p
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
w:
	if W != 0 {
		y = W
		goto W
	}
	bB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aC {
		goto X
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aC + 1
X:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	y = aD
W:
	if X != 0 {
		j = w
		k = y
		l = x
		n = X
		goto h
	}
	bD = m.G30
	aE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aE {
		C = w
		D = y
		E = x
		goto d
	}
	bE = m.G30
	*(*int32)(unsafe.Add(a, uint32(bE))) = aE + 1
	C = w
	D = y
	E = x
	goto d
x:
	bz = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aA {
		goto Y
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aA + 1
Y:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	w = ax
	W = ay
	x = aB
	X = az
	goto w
K:
	bx = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < au {
		goto Z
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = au + 1
Z:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = 0
	ax = av
	ay = aw
	az = aw
	goto x
t:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if U == 0 {
		ax = h
		ay = T
		az = V
		goto x
	}
	w = h
	W = T
	x = U
	X = V
	goto w
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	T = ar
	U = v
	V = aq
	goto t
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aq = ao
	ar = u
	goto u
L:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	ao = t
	goto v
A:
	aF = i + 7301
	goto B
C:
	aG = 0
	goto D
s:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	d = bb
	goto c
i:
	a6 = m.G1
	Fn4407(m, a6+43887, 545, a6+2647)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		d = 0
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	a9 = 0
	if a8 != 0 {
		d = a9
		goto c
	}
	ba = o
	bb = a9
	goto s
r:
	bL = *(*int32)(unsafe.Add(a, uint32(F)+152))
	aV = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto E
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		o = aW
		goto i
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	o = aY
	goto i
}
func Fn5716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aZ, b, z, a0, a1, K, a2, a3, a4, L, a5, A, a6, r, N int32
	var O, a7, a8, a9, P, Q, d, R, ba, B, bb, s, S, T, bc, bd int32
	var be, U, h, bf, V, bg, W, bh, bi, e, X, Y, bj, bk, C, D int32
	var Z, aa, ab, ac, i, ad, f, ae, bl, bm, bn, p, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, bo, E, bp, t, aq, ar, bq, br, bs int32
	var as, u, x, at, au, j, bt, bu, F, G, av, aw, ax, ay, az, v int32
	var q, aA, aB, g, aC, aD, aE, aF, H, aG, bv, bw, bx, w, aH, I int32
	var aI, aJ, aK, aL, aM, aN, y, aO, aP, aQ, o, k, l, n, aR, aS int32
	var aT, aU, aV, aW, c, by, aX, bz, aY int32
	J = 0
	aZ = m.G0
	b = aZ - 32
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a0 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		aY = J
	}
A:
	m.G0 = b + 32
	return aY
k:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aY = bz
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5508(m, l0)
	a = m.M
	goto k
a:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if by == 0 {
		goto c
	}
	aX = m.G1
	Fn5697(m)
	a = m.M
	Fn5495(m, aX+16541, c, aX+1056)
	a = m.M
	goto c
d:
	R = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[58])))
	B = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[60])))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, ba, B, bb)
	a = m.M
	if s == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		h = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	h = s
l:
	bf = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[61])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if W == 0 {
		goto C
	}
	bh = m.T0[W].(func(*base.Module, int32, int32) int32)(m, h, V)
	a = m.M
	e = bh
D:
	if e != 0 {
		goto E
	}
	o = d
	k = h
	l = 337
	n = 0
b:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if k == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	if n == 0 {
		c = l
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		c = l
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = l
	goto a
z:
	if l2 != 0 {
		goto F
	}
	c = 340
	goto a
y:
	a1 = m.G5
	if l2 == a1 {
		goto G
	}
	K = 323
	if l2 == 0 {
		c = K
		goto a
	}
	a2 = m.G1
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+78268)
	a = m.M
	c = K
	goto a
G:
	L = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[59])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a5, A, a6)
	a = m.M
	if r == 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		d = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	d = r
	goto d
H:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto n
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, O, a8)
	a = m.M
	if a9 != 0 {
		goto I
	}
	c = 335
	goto a
n:
	P = Fn5498(m, A)
	a = m.M
	if P != 0 {
		d = P
		goto d
	}
	c = 335
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
o:
	aQ = 0
	o = d
	k = aQ
	l = 337
	n = aQ
	goto b
B:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, T, bd)
	a = m.M
	if be == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn5498(m, B)
	a = m.M
	if U == 0 {
		goto o
	}
	h = U
	goto l
C:
	bi = m.Env.PyObject_GetAttr(m, h, V)
	a = m.M
	e = bi
	goto D
E:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G43
	if bj == bk {
		goto L
	}
	i = d
	ad = b | 4
	f = 0
	ae = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bl = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	bm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[62])))
	if p == 0 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
O:
	ag = m.Env.PyObject_Vectorcall(m, i, ad, ae, p)
	a = m.M
	if f == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if ag != 0 {
		goto P
	}
	c = 335
	goto a
L:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
R:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	i = C
	ad = b
	f = D
	ae = 3
	goto M
g:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bu = m.G43
	if bt == bu {
		goto S
	}
	az = b + 4
	v = j
	q = 0
	aA = -2147483648
T:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = Fn5487(m, v, az, aA)
	a = m.M
	if q == aB {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	H = 340
	if g == 0 {
		c = H
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
U:
	bv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	w = m.Env.PyObject_VectorcallMethod(m, bx, b, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto i
	}
	I = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		aJ = I
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI
V:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if w == 0 {
		c = H
		goto a
	}
	aL = Fn5696(m, l0, w, b+28)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if aL == 1 {
		goto W
	}
	if aL != 0 {
		c = H
		goto a
	}
	goto c
N:
	u = 0
	x = 335
	if f == u {
		o = i
		k = u
		l = x
		n = e
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		o = i
		k = u
		l = x
		n = e
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		o = i
		k = u
		l = x
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = i
	k = u
	l = x
	n = e
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ag
	ap = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[58])))
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[64])))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bo, E, bp)
	a = m.M
	if t == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		j = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
	j = t
	goto g
X:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto w
	}
	bq = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ar, br)
	a = m.M
	if bs != 0 {
		goto Y
	}
	c = 340
	goto a
w:
	as = Fn5498(m, E)
	a = m.M
	if as != 0 {
		j = as
		goto g
	}
	c = 340
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	az = b
	v = F
	q = G
	aA = 1
	goto T
W:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
}
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aS, b, aT, y, z, G, aU, aV, h, r, aW, aX, aY, s, H int32
	var c, I, aZ, A, a0, n, J, t, a1, a2, a3, K, L, N, a4, a5 int32
	var a6, O, P, g, a7, a8, B, C, Q, R, S, T, o, U, k, V int32
	var W, i, X, Y, Z, aa, a9, ab, ba, ac, bb, bc, ad, ae, af, bd int32
	var ag, be, ah, bf, bg, d, u, ai, bh, aj, bi, ak, bj, bk, l, bl int32
	var bm, j, al, am, an, ao, ap, aq, bn, ar, bo, as, bp, bq, at, au int32
	var av, br, aw, bs, ax, bt, bu, f, ay, az, aA, bv, bw, aB, aC, D int32
	var aD, aE, aF, aG, E, aH, aI, aJ, aK, v, w, aL, aM, aN, aO, e int32
	var aP, p, x, aQ, aR, q int32
	var bx int64
	_, _ = aY, a3
	F = 0
	aS = m.G0
	b = aS - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aT = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	if l3 == F {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 109839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+123345, b)
	a = m.M
b:
	P = m.G1
	Fn6319(m, P+109347, 162, P+2770)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		q = p
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		q = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = p
	goto c
a:
	aP = m.G1
	Fn6319(m, aP+109347, e, aP+2770)
	a = m.M
	p = 0
	goto j
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G43
	if a7 == a8 {
		goto u
	}
	o = g
	U = b + 60
	k = 0
	V = -2147483648
v:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = Fn6312(m, o, U, V)
	a = m.M
	if k == W {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if i != 0 {
		goto w
	}
	e = 163
	goto a
x:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto l
	}
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, N, a5)
	a = m.M
	if a6 != 0 {
		goto y
	}
	e = 163
	goto a
z:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	I = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, A, a0)
	a = m.M
	if n == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		g = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	g = n
	goto d
h:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
i:
	aU = m.G1
	aV = Fn6475(m, l3, l1+l2<<2, b+56, b+52, l2, y, aU+109839)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV < 0 {
		goto z
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 109839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+123345, b+32)
	a = m.M
	goto b
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto i
l:
	O = Fn6322(m, A)
	a = m.M
	if O != 0 {
		g = O
		goto d
	}
	e = 163
	goto a
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
u:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	o = B
	U = b + 56
	k = C
	V = 1
	goto v
w:
	a9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[68])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+76))
	if ac == 0 {
		goto E
	}
	bb = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, i)
	a = m.M
	ad = bb
F:
	if 0 <= ad {
		goto G
	}
	v = 163
	w = i
H:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		e = v
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		e = v
		goto a
	}
	aN = v
	aO = w
I:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	e = aN
	goto a
E:
	bc = m.Env.PyObject_SetAttr(m, c, ab, i)
	a = m.M
	ad = bc
	goto F
G:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	bd = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[69])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ah == 0 {
		goto J
	}
	bf = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = bf
K:
	u = 164
	if d == 0 {
		e = u
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
L:
	bh = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[70])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ak == 0 {
		goto M
	}
	bj = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	l = bj
N:
	if l == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	j = m.Env.PyObject_VectorcallMethod(m, bm, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if j == 0 {
		e = u
		goto a
	}
	bn = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[72])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if as == 0 {
		goto P
	}
	bp = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, j)
	a = m.M
	at = bp
Q:
	if 0 <= at {
		goto R
	}
	v = 164
	w = j
	goto H
J:
	bg = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = bg
	goto K
M:
	bk = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	l = bk
	goto N
O:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		e = u
		goto a
	}
	E = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		aI = E
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		e = u
		goto a
	}
	aI = aH
S:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	aK = 164
	if aJ != 0 {
		e = aK
		goto a
	}
	aN = aK
	aO = d
	goto I
P:
	bq = m.Env.PyObject_SetAttr(m, c, ar, j)
	a = m.M
	at = bq
	goto Q
R:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	br = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[68])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ax == 0 {
		goto T
	}
	bt = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	f = bt
U:
	ay = 165
	if f == 0 {
		e = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
V:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aB = m.Env.PyObject_VectorcallMethod(m, bw, b+56, int32(-2147483647), aA)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto g
	}
	D = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		aE = D
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD
W:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if aB == 0 {
		e = ay
		goto a
	}
	p = aB
	goto j
T:
	bu = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	f = bu
	goto U
}
func Fn6742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aP, b, aQ, v, w, G, x, aR, aS, g, o, aT, aU, aV, p int32
	var H, d, I, aW, y, aX, k, J, q, aY, aZ, a0, K, L, N, a1 int32
	var a2, a3, O, e, a4, P, a5, Q, a6, a7, f, r, R, a8, a9, z int32
	var A, S, T, U, V, l, W, i, X, ba, c, Y, Z, aa, ab, B int32
	var ac, ad, bb, bc, bd, be, ae, C, D, af, ag, ah, bf, bg, bh, s int32
	var ai, aj, ak, al, am, an, ao, bi, ap, bj, bk, aq, E, ar, as, at int32
	var bl, au, bm, bn, av, aw, ax, ay, bo, az, bp, bq, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, t, aJ, j, aK, aL, h, u, aM, aN, aO, n int32
	var br int64
	_, _ = aV, a0
	F = 0
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aQ = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == F {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 42038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+123345, b)
	a = m.M
a:
	aO = m.G1
	Fn6585(m, aO+41955, 132, aO+1532)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		n = h
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		n = h
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		n = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = h
	goto b
d:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		h = j
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		h = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = j
	goto c
e:
	aJ = m.G1
	Fn6585(m, aJ+41955, t, aJ+1532)
	a = m.M
	j = 0
	goto d
l:
	h = 0
	goto c
f:
	aI = m.G1
	Fn6585(m, aI+41955, 133, aI+1532)
	a = m.M
	goto l
g:
	a4 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[77])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Q == 0 {
		goto y
	}
	a6 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	f = a6
z:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto A
	}
	if 1073741823 < r {
		goto m
	}
	R = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = m.G43
	if a8 == a9 {
		goto B
	}
	l = f
	W = b + 68
	i = 0
	X = -2147483647
C:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = Fn6577(m, l, W, X)
	a = m.M
	if i == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		ad = B
		goto D
	}
	ac = B + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	ad = ac
D:
	bb = m.G31
	if c == bb {
		goto o
	}
	bc = m.G30
	if c == bc {
		goto o
	}
	bd = m.G5
	if c != bd {
		goto E
	}
o:
	be = m.G31
	D = ad
	af = base.B2i32(c == be)
F:
	if 1073741823 < D {
		goto p
	}
	ag = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if af == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
G:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if s != 0 {
		goto H
	}
	t = 134
	goto e
I:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto J
	}
	a1 = m.G11
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, N, a2)
	a = m.M
	if a3 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	O = Fn6588(m, y)
	a = m.M
	if O == 0 {
		goto f
	}
	e = O
	goto g
K:
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	I = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aW, y, aX)
	a = m.M
	if k == 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		e = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	e = k
	goto g
j:
	if l2 != 1 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	d = p
	goto i
k:
	x = 0
	aR = m.G1
	aS = Fn6721(m, l3, l1+l2<<2, b+64, x, b+60, l2, v, aR+42038, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < x {
		goto K
	}
	if l2 != 0 {
		d = g
		goto i
	}
	if g != 0 {
		d = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 42038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, o+123345, b+32)
	a = m.M
	goto a
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
y:
	a7 = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	f = a7
	goto z
A:
	if 1073741823 < r {
		goto s
	}
	aG = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aH = m.G1
	Fn6585(m, aH+41955, 133, aH+1532)
	a = m.M
	goto l
B:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
O:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto t
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	l = z
	W = b + 64
	i = A
	X = 2
	goto C
P:
	if 1073741823 < C {
		goto u
	}
	aE = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aF = m.G1
	Fn6585(m, aF+41955, 133, aF+1532)
	a = m.M
	j = 0
	goto d
E:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae < 0 {
		goto P
	}
	D = C
	af = ae
	goto F
q:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		j = aB
		goto d
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	j = aD
	goto d
H:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[79])))
	ao = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[80])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if ap == 0 {
		goto Q
	}
	bj = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, ao, an)
	a = m.M
	aq = bj
R:
	E = 135
	if aq < 0 {
		t = E
		goto e
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[79])))
	at = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[81])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if au == 0 {
		goto S
	}
	bm = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, d, at, as)
	a = m.M
	av = bm
T:
	if av < 0 {
		t = E
		goto e
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[79])))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[82])))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if az == 0 {
		goto U
	}
	bp = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d, ay, ax)
	a = m.M
	aA = bp
V:
	if aA < 0 {
		t = E
		goto e
	}
	goto q
Q:
	bk = m.Env.PyObject_SetAttr(m, d, ao, an)
	a = m.M
	aq = bk
	goto R
S:
	bn = m.Env.PyObject_SetAttr(m, d, at, as)
	a = m.M
	av = bn
	goto T
U:
	bq = m.Env.PyObject_SetAttr(m, d, ay, ax)
	a = m.M
	aA = bq
	goto V
}
func Fn6765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aR, b, w, n, O, x, P, y, Q, z, R, A, S, B, T int32
	var C, aS, aT, D, U, E, V, F, W, G, X, H, Y, o, aU, aV int32
	var aW, I, aX, aY, Z, J, aa, K, aZ, ab, ac, L, d, e, a0, a1 int32
	var a2, a3, ad, a4, ae, f, g, h, i, c, a5, af, a6, a7, ag, ah int32
	var a8, ai, a9, aj, ba, bb, ak, bc, al, bd, am, be, bf, an, bg, ao int32
	var bh, ap, bi, bj, aq, ar, as, at, p, au, j, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, k, q, bk, bl, bm, r, aF, aG, s, aH, aI int32
	var t, aJ, aK, u, aL, aM, v, aN, aO, aP, l int32
	var aQ, bn, bo, bp int64
	_, _ = aW, bm
	N = 0
	aR = m.G0
	b = aR - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	w = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == N {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto n
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, o+123345, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aP = m.G1
	Fn6585(m, aP+100719, 227, aP+1532)
	a = m.M
	l = 0
d:
	m.G0 = b + 128
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, q+123345, b+32)
	a = m.M
	goto b
y:
	k = e + 2
	goto a
z:
	k = e + 3
	goto a
e:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[86])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if af == 0 {
		goto A
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, i)
	a = m.M
	ag = a6
B:
	ah = 0
	if ah <= ag {
		goto C
	}
	p = 230
j:
	au = m.G1
	Fn6585(m, au+100719, p, au+1532)
	a = m.M
	j = ah
s:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if i == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if f == 0 {
		l = j
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		l = j
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	goto d
u:
	Z = (1 - l2) & 3
	if Z == 0 {
		L = l2
		goto D
	}
	J = b + 96 + l2<<2
	aa = Z
	K = l2
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if aZ == 0 {
		k = K
		goto a
	}
	ab = K + 1
	ac = aa + -1
	if ac != 0 {
		J = J + 4
		aa = ac
		K = ab
		goto E
	}
	L = ab
D:
	if uint32(l2+-2) < 3 {
		goto e
	}
	d = b + 96 + L<<2
	e = L
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 == 0 {
		k = e
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a1 != 0 {
		goto G
	}
	k = e + 1
	goto a
v:
	I = 0
	aX = m.G1
	aY = Fn6721(m, l3, O, b+64, I, b+96, l2, n, aX+103078, I)
	a = m.M
	if aY < I {
		goto b
	}
	goto u
n:
	if l2 != 5 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	goto e
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	C = 0
	aS = m.G1
	aT = Fn6721(m, l3, O, b+64, C, b+96, l2, n, aS+103078, C)
	a = m.M
	if aT < C {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto p
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto q
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	goto r
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a2 == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a3 == 0 {
		goto z
	}
	ad = e + 4
	if ad != 5 {
		d = d + 16
		e = ad
		goto F
	}
	goto e
A:
	a7 = m.Env.PyObject_SetAttr(m, c, ae, i)
	a = m.M
	ag = a7
	goto B
C:
	a8 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if aj == 0 {
		goto R
	}
	ba = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, h)
	a = m.M
	ak = ba
S:
	if 0 <= ak {
		goto T
	}
	p = 231
	goto j
R:
	bb = m.Env.PyObject_SetAttr(m, c, ai, h)
	a = m.M
	ak = bb
	goto S
T:
	bc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[88])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if am == 0 {
		goto U
	}
	be = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	an = be
V:
	if 0 <= an {
		goto W
	}
	p = 232
	goto j
U:
	bf = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	an = bf
	goto V
W:
	bg = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+76))
	if ap == 0 {
		goto X
	}
	bi = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, f)
	a = m.M
	aq = bi
Y:
	if 0 <= aq {
		goto Z
	}
	p = 233
	goto j
X:
	bj = m.Env.PyObject_SetAttr(m, c, ao, f)
	a = m.M
	aq = bj
	goto Y
Z:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto s
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto s
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, b, d, a2, a3, L, a4, a5, a6, N, a7, v, a8, h, a9, ba int32
	var i, O, P, Q, R, S, z, T, bb, e, j, A, U, bc, V, bd int32
	var be, bf, B, C, W, X, Y, Z, r, aa, k, ab, ac, D, ad, ae int32
	var af, ag, ah, ai, bg, aj, ak, al, l, bh, bi, bj, bk, am, an, n int32
	var ao, ap, bl, bm, aq, ar, as, E, at, au, f, av, aw, bn, F, bo int32
	var s, ax, ay, bp, bq, br, az, aA, aB, aC, g, bs, bt, G, H, aD int32
	var aE, aF, aG, t, o, aH, aI, bu, aJ, u, aK, aL, aM, aN, bv, bw int32
	var w, aO, aP, aQ, aR, aS, aT, I, aU, bx, aV, x, aW, aX, p, q int32
	var aY, aZ, c, J, by, a0, y, K int32
	a1 = m.G0
	b = a1 - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		K = 0
	}
h:
	m.G0 = b + 16
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8639(m, l0)
	a = m.M
	K = y
	goto h
a:
	J = 0
	by = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if by == J {
		y = J
		goto b
	}
	a0 = m.G1
	Fn8789(m)
	a = m.M
	Fn8628(m, a0+58644, c, a0+775)
	a = m.M
	y = J
	goto b
c:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		c = q
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = q
	goto a
i:
	bh = m.G31
	if l == bh {
		goto j
	}
	bi = m.G30
	if l == bi {
		goto j
	}
	bj = m.G5
	if l != bj {
		goto z
	}
j:
	bk = m.G31
	an = base.B2i32(l == bk)
A:
	if an == 0 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
C:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	aq = m.Env.PyObject_VectorcallMethod(m, bm, b+8, int32(-2147483647), ap)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if aq != 0 {
		goto D
	}
	c = 431
	goto a
E:
	al = 429
	if e == 0 {
		c = al
		goto a
	}
	p = e
	q = al
	goto c
F:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		c = v
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = v
	goto a
y:
	if l2 != 0 {
		goto G
	}
	c = 433
	goto a
x:
	a3 = m.G5
	if l2 == a3 {
		goto H
	}
	L = 422
	if l2 == 0 {
		c = L
		goto a
	}
	a4 = m.G1
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+34336)
	a = m.M
	c = L
	goto a
H:
	N = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	v = 428
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[91])))
	h = Fn8617(m, a8, b+8, 1)
	a = m.M
	if h == 0 {
		c = v
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[90])))
	i = Fn8772(m, h, ba)
	a = m.M
	if i == 0 {
		goto F
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		e = z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = bb
J:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		V = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = bc
K:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(bd))) = V
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G43
	if be == bf {
		goto L
	}
	r = e
	aa = b + 12
	k = 0
	ab = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	ac = 0
	D = Fn8626(m, r, aa, ab, ac)
	a = m.M
	if k == ac {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if D != 0 {
		goto N
	}
	c = 429
	goto a
L:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
O:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
P:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	r = B
	aa = b + 8
	k = C
	ab = 2
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	l = D
	goto i
G:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = bg
	goto i
z:
	am = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= am {
		an = am
		goto A
	}
	c = 430
	goto a
e:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G43
	if bs == bt {
		goto Q
	}
	t = g
	o = 0
	aH = b + 12
	aI = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	aJ = 0
	u = Fn8626(m, t, aH, aI, aJ)
	a = m.M
	if o == aJ {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u != 0 {
		goto S
	}
	p = f
	q = 432
	goto c
B:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		y = aA
		goto b
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	y = aC
	goto b
D:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av + 1
T:
	aw = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[93])))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[94])))
	bo = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, F, bo)
	a = m.M
	if s == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		g = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
	g = s
	goto e
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto s
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ay, bq)
	a = m.M
	if br != 0 {
		goto V
	}
	p = f
	q = 432
	goto c
s:
	az = Fn8635(m, F)
	a = m.M
	if az != 0 {
		g = az
		goto e
	}
	p = f
	q = 432
	goto c
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
Q:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aD + 1
W:
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	t = G
	o = H
	aH = b + 8
	aI = 2
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	w = m.Env.PyObject_VectorcallMethod(m, bw, b+8, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if w == 0 {
		c = 432
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		aV = I
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aU + 1
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = bx
Y:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = aV
	goto h
}
func Fn8814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bQ, c, bR, as, aa, bS, at, bT, bU, l, bV, au, bW, av, bX, bY int32
	var q, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, bZ, aH, b0, aI int32
	var b1, b2, d, aJ, b3, b4, aK, aL, aM, J, K, b5, aN, b6, ab, L int32
	var N, O, aO, b, P, I, ac, n, o, h, e, b7, b8, aP, b9, ad int32
	var aQ, ae, aR, aS, af, ag, aT, aU, ca, cb, cc, aV, aW, aX, aY, aZ int32
	var a0, a1, ah, f, a2, a3, i, a4, cd, a5, a6, g, a7, a8, a9, ba int32
	var j, bb, ce, bc, bd, k, be, bf, bg, bh, ai, bi, bj, cf, bk, cg int32
	var bl, ch, bm, ci, cj, aj, ak, al, bn, ck, cl, cm, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, am, r, s, p, t, u, v, w, by, bz int32
	var Q, R, S, T, U, V, bA, bB, x, W, X, Y, Z, bC, bD, bE int32
	var an, bF, bG, bH, bI, bJ, ao, ap, aq, ar, C, D, E, F, bK, bL int32
	var y, z, A, B, bM, bN, bO, bP, G, H int32
	_ = cm
	bQ = m.G0
	c = bQ - 16
	m.G0 = c
	bR = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[96])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if at == 0 {
		goto z
	}
	bT = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l1, as)
	a = m.M
	l = bT
A:
	if l != 0 {
		goto B
	}
	bE = 495
C:
	an = 0
	bF = bE
	bG = an
	bH = an
	bI = an
D:
	bJ = m.G1
	Fn8628(m, bJ+26863, bF, bJ+775)
	a = m.M
	ao = 0
	ap = bG
	aq = bH
	ar = bI
E:
	if ap == 0 {
		y = c
		z = ao
		A = aq
		B = ar
		goto d
	}
	C = ao
	D = ap
	E = aq
	F = ar
e:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		y = c
		z = C
		A = E
		B = F
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		y = c
		z = C
		A = E
		B = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = c
	z = C
	A = E
	B = F
d:
	if A == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	if B == 0 {
		G = y
		H = z
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		G = y
		H = z
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	if bP != 0 {
		G = y
		H = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	G = y
	H = z
a:
	m.G0 = G + 16
	return H
z:
	bU = m.Env.PyObject_GetAttr(m, l1, as)
	a = m.M
	l = bU
	goto A
B:
	bV = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[96])))
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if av == 0 {
		goto F
	}
	bX = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l2, au)
	a = m.M
	q = bX
G:
	aw = 495
	ax = 0
	if q != 0 {
		goto H
	}
	ay = 0
	bo = l
	bp = aw
	bq = ax
	br = ay
	bs = ay
I:
	bt = 0
	r = bt
	s = bt
	p = bo
	t = bp
	u = bq
	v = br
	w = bs
b:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if r == 0 {
		x = s
		W = t
		X = u
		Y = v
		Z = w
		goto g
	}
	Q = r
	R = s
	S = t
	T = u
	U = v
	V = w
J:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bA {
		x = R
		W = S
		X = T
		Y = U
		Z = V
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bB
	if bB != 0 {
		x = R
		W = S
		X = T
		Y = U
		Z = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	x = R
	W = S
	X = T
	Y = U
	Z = V
g:
	if x == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	bF = W
	bG = X
	bH = Y
	bI = Z
	goto D
F:
	bY = m.Env.PyObject_GetAttr(m, l2, au)
	a = m.M
	q = bY
	goto G
n:
	am = 0
	r = bu
	s = am
	p = bv
	t = bw
	u = bx
	v = am
	w = am
	goto b
H:
	az = Fn8815(m, l, q)
	a = m.M
	if az < 0 {
		bu = q
		bv = l
		bw = aw
		bx = ax
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if az == 0 {
		goto K
	}
	aE = m.G30
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		G = c
		H = aE
		goto a
	}
	aG = m.G30
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	G = c
	H = aG
	goto a
K:
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[96])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto L
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l1, aH)
	a = m.M
	d = b1
M:
	if d != 0 {
		goto N
	}
	bE = 498
	goto C
L:
	b2 = m.Env.PyObject_GetAttr(m, l1, aH)
	a = m.M
	d = b2
	goto M
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G20
	if aJ == b3 {
		goto O
	}
	b4 = m.G21
	if aJ != b4 {
		goto P
	}
O:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK <= 1073741823 {
		goto Q
	}
	b = d
	P = 0
	I = 0
i:
	ac = 0
	n = ac
	o = P
	h = ac
	e = ac
q:
	if I != 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b7 != b8 {
		goto S
	}
	if aP <= o {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b9+o<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aQ < 1073741824 {
		aS = aQ
		af = ad
		goto r
	}
	ag = ad
s:
	ah = o + 1
	f = ag
T:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	i = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if i != 0 {
		goto U
	}
	aj = 499
	ak = h
	al = e
t:
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 55924
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, bn+76954, c)
	a = m.M
	bo = b
	bp = aj
	bq = f
	br = ak
	bs = al
	goto I
u:
	if 1073741823 < ab {
		b = L
		P = N
		I = O
		goto i
	}
	aO = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		b = L
		P = N
		I = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = L
	P = N
	I = O
	goto i
P:
	J = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if J != 0 {
		goto V
	}
	K = 0
	Q = d
	R = K
	S = 498
	T = K
	U = K
	V = K
	goto J
Q:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	aM = 0
	ab = aL
	L = d
	N = aM
	O = aM
	goto u
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b5)+112))
	if aN == 0 {
		bu = d
		bv = J
		bw = 498
		bx = 0
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = b6
	L = J
	N = -1
	O = aN
	goto u
v:
	cf = m.G30
	bk = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < bk {
		goto W
	}
	cg = m.G30
	*(*int32)(unsafe.Add(a, uint32(cg))) = bk + 1
W:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = m.G30
	if 1073741823 < bl {
		C = ch
		D = f
		E = g
		F = k
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	ci = m.G30
	if bm != 0 {
		C = ci
		D = f
		E = g
		F = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	cj = m.G30
	C = cj
	D = f
	E = g
	F = k
	goto e
c:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	aY = m.G31
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		a1 = aY
		goto X
	}
	a0 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	a1 = a0
X:
	ao = a1
	ap = n
	aq = h
	ar = e
	goto E
R:
	aT = m.T0[I].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aT != 0 {
		ah = o
		f = aT
		goto T
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto c
	}
	ca = m.G22
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = Fn8650(m, aU, cb)
	a = m.M
	if cc != 0 {
		goto Y
	}
	aV = 0
	r = aV
	s = aV
	p = b
	t = 498
	u = n
	v = h
	w = e
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
	ag = af
	goto s
S:
	if aP <= o {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+16+o<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aR {
		ag = ae
		goto s
	}
	aS = aR
	af = ae
	goto r
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
Z:
	cd = m.Env.PyObject_GetOptionalAttr(m, l1, f, c+8)
	a = m.M
	if cd != 0 {
		goto aa
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a5 + 1
ab:
	g = i
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if h == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if j != 0 {
		goto ad
	}
	aj = 500
	ak = g
	al = e
	goto t
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 != 0 {
		g = a6
		goto ac
	}
	r = i
	s = 0
	p = b
	t = 499
	u = f
	v = h
	w = e
	goto b
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
ae:
	ce = m.Env.PyObject_GetOptionalAttr(m, l2, f, c+12)
	a = m.M
	if ce != 0 {
		goto af
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bc + 1
ag:
	k = j
ah:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if e == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ai != 0 {
		goto ai
	}
	aj = 501
	ak = g
	al = k
	goto t
af:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bd != 0 {
		k = bd
		goto ah
	}
	r = 0
	s = j
	p = b
	t = 500
	u = f
	v = g
	w = e
	goto b
ai:
	if g != ai {
		goto aj
	}
	if k == ai {
		n = f
		o = ah
		h = g
		e = k
		goto q
	}
aj:
	bi = 0
	bj = Fn8815(m, g, k)
	a = m.M
	if !(bi <= bj) {
		r = bi
		s = 0
		p = b
		t = 504
		u = f
		v = g
		w = k
		goto b
	}
	if bj == 0 {
		n = f
		o = ah
		h = g
		e = k
		goto q
	}
	goto v
	goto v
}
func Fn9337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, g, aT, w, x, Q, y, R, z, S, A, T, B, U, C int32
	var V, D, aU, aV, W, aW, X, aX, Y, d, aY, aZ, Z, a0, a1, a2 int32
	var a3, aa, a4, a5, a6, E, a7, F, a8, e, G, ab, ac, H, ad, ae int32
	var af, h, ag, ah, I, ai, J, aj, K, ak, L, al, a9, am, ba, an int32
	var N, bb, ao, bc, bd, be, ap, bf, bg, f, bh, aq, ar, bi, bj, bk int32
	var c, bl, bm, i, as, j, at, au, k, av, aw, l, ax, ay, az, aA int32
	var n, aB, aC, o, aD, aE, O, p, bn, bo, bp, q, aF, aG, r, aH int32
	var aI, s, aJ, aK, t, aL, aM, u, aN, aO, v, aP, aQ, aR int32
	var P, bq, br, bs int64
	_, _, _ = bh, bk, bp
	aS = m.G0
	b = aS - 128
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	g = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	bq = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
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
		goto u
	case 6:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 8228
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30434
	bh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto B
	}
	aq = f + 6331
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 3 {
		goto D
	}
	ar = 6
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, f+123345, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aR = m.G1
	Fn8947(m, aR+8194, 519, aR+967)
	a = m.M
c:
	m.G0 = b + 128
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 8228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, p+123345, b+32)
	a = m.M
	goto d
a:
	bl = m.G57
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	i = 0
	Fn8996(m, bm, i, i, i)
	a = m.M
	as = m.G1
	Fn8947(m, as+8194, 522, as+967)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == i {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
o:
	e = 1
	switch l2 + -3 {
	case 0:
		ah = e
		I = 0
		ai = e
		goto w
	case 1:
		ae = e
		af = e
		goto x
	case 2:
		ac = e
		goto y
	case 3:
		goto F
	default:
		goto A
	}
p:
	D = 0
	aU = m.G1
	aV = Fn9245(m, l3, l1+l2<<2, b+64, D, b+96, l2, w, aU+8228, D)
	a = m.M
	if aV < D {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		d = W
		goto G
	}
	aW = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < X {
		goto H
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = X + 1
H:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	d = Y
G:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY != 0 {
		goto I
	}
	aZ = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Z {
		goto J
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = Z + 1
J:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a2 != 0 {
		goto K
	}
	a3 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < aa {
		goto L
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = aa + 1
L:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
K:
	if 2 < uint32(l2) {
		c = d
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 != 0 {
		goto M
	}
	O = l2
	goto j
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto q
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto r
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto s
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	goto t
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	goto u
M:
	E = l2 + 1
	if E == 3 {
		c = d
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if a7 == 0 {
		O = E
		goto j
	}
	F = l2 + 2
	if F == 3 {
		c = d
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a8 == 0 {
		O = F
		goto j
	}
	c = d
	goto a
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	if I != 0 {
		N = I
		goto W
	}
	a9 = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < am {
		goto X
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = am + 1
X:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	N = an
W:
	if ah == 0 {
		goto Y
	}
	bb = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ao {
		goto Z
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ao + 1
Z:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
Y:
	if ai == 0 {
		c = N
		goto a
	}
	be = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ap {
		goto aa
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap + 1
aa:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	c = N
	goto a
x:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	ah = af
	I = h
	ai = ae
	goto w
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	ae = ac
	af = 0
	goto x
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	ac = 0
	goto y
B:
	aq = f + 7301
	goto C
D:
	ar = 3
	goto E
}
func Fn9896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aO, b, aP, A, B, O, aQ, aR, g, r, aS, aT, aU, s, P int32
	var C, Q, aV, aW, c, R, t, aX, aY, aZ, S, T, U, a0, V, a1 int32
	var W, a2, a3, d, D, E, F, a4, X, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, u, Y, Z, bg, bh, k, G, aa, ab, H, bi, bj int32
	var l, ac, bk, ad, bl, bm, v, ae, af, ag, ah, I, ai, aj, ak, al int32
	var am, an, bn, J, bo, n, ao, ap, bp, bq, br, aq, h, i, ar, as int32
	var at, au, f, bs, bt, K, L, av, aw, ax, ay, az, o, aA, bu, aB int32
	var w, aC, aD, aE, aF, e, x, aG, aH, p, aI, y, aJ, aK, j, z int32
	var aL, aM, aN, q int32
	var bv int64
	_, _ = aU, aZ
	N = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aP = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == N {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 50090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+123345, b)
	a = m.M
b:
	aN = m.G1
	Fn9856(m, aN+50071, 20, aN+1961)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		q = j
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		q = j
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		q = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = j
	goto c
y:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
z:
	a0 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[103])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if W == 0 {
		goto A
	}
	a2 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = a2
B:
	D = 0
	E = 24
	if d == D {
		h = E
		i = D
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G17
	if F != a4 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[105])))
	k = Fn9898(m, b+92, bh)
	a = m.M
	if k == 0 {
		h = E
		i = D
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	H = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l == 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		ad = l
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ad = bk
G:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[109])))
	v = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483645), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if v != 0 {
		goto H
	}
	p = 23
f:
	aI = m.G1
	Fn9856(m, aI+50071, p, aI+1961)
	a = m.M
	y = 0
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		j = y
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		j = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = y
	goto d
J:
	if g == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[102])))
	c = Fn9852(m, aW)
	a = m.M
	if c != 0 {
		goto y
	}
	R = m.G1
	Fn9856(m, R+50071, 22, R+1961)
	a = m.M
	j = Q
	goto d
j:
	if l2 != 1 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	C = s
	goto g
k:
	aQ = m.G1
	aR = Fn9897(m, l3, l1+l2<<2, b+64, b+60, l2, A, aQ+50090)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR < 0 {
		goto J
	}
	if l2 != 0 {
		C = g
		goto g
	}
	if g != 0 {
		C = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 50090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, r+123345, b+32)
	a = m.M
	goto b
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto k
A:
	a3 = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = a3
	goto B
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		p = e
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		p = e
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		p = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = e
	goto f
h:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bt = m.G43
	if bs == bt {
		goto M
	}
	az = b + 68
	o = f
	aA = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	bu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	aB = Fn9854(m, o, az, aA)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if aB != 0 {
		y = aB
		goto I
	}
	e = 27
	goto a
e:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if i == 0 {
		e = h
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		e = h
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = h
	goto a
C:
	a5 = m.G36
	if F != a5 {
		goto O
	}
	a6 = m.G36
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = a8
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if u != 0 {
		goto E
	}
	h = E
	i = d
	goto e
O:
	a9 = m.G35
	if F == a9 {
		ba = m.G35
		bb = *(*int32)(unsafe.Add(a, uint32(ba)+44))
		bc = m.T0[bb].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = bc
		goto s
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[104])))
	bf = m.Env.PyObject_Format(m, d, be)
	a = m.M
	u = bf
	goto s
F:
	h = 23
	i = k
	goto e
H:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[110])))
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[111])))
	bo = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bn, J, bo)
	a = m.M
	if n == am {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
	f = n
	goto h
P:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto u
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ap, bq)
	a = m.M
	if br != 0 {
		goto Q
	}
	e = 27
	goto a
u:
	aq = Fn9862(m, J)
	a = m.M
	if aq != 0 {
		f = aq
		goto h
	}
	e = 27
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
M:
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
R:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
S:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	az = b + 64
	o = L
	aA = 2
	goto N
}
func Fn9904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aW, b, aX, B, C, K, aY, aZ, g, v, a0, a1, a2, w, L int32
	var l, N, a3, D, a4, n, O, x, a5, a6, a7, P, Q, R, a8, a9 int32
	var ba, S, T, h, bb, U, V, W, X, Y, Z, aa, bc, E, bd, o int32
	var ab, ac, be, bf, bg, ad, i, ae, af, ag, ah, bh, F, bi, p, ai int32
	var aj, bj, bk, bl, ak, al, am, an, j, ao, ap, aq, ar, bm, G, bn int32
	var q, as, at, bo, bp, bq, au, d, br, av, bs, aw, bt, bu, f, y int32
	var ax, bv, bw, H, I, ay, az, aA, aB, r, k, aC, aD, bx, z, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, s, t, aP, aQ, aR, aS int32
	var c, aT, e, A, aU, aV, u int32
	var by int64
	_, _ = a2, a7
	J = 0
	aW = m.G0
	b = aW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aX = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == J {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 78104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, x+123345, b)
	a = m.M
c:
	T = m.G1
	Fn9856(m, T+78085, 41, T+1961)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		u = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		u = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		u = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = e
	goto d
a:
	aT = m.G1
	Fn9856(m, aT+78085, c, aT+1961)
	a = m.M
	e = 0
	goto b
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	U = m.Env.PySequence_Contains(m, h, bb)
	a = m.M
	if 0 <= U {
		goto A
	}
	s = 43
	t = h
k:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		c = s
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		c = s
		goto a
	}
	aR = s
	aS = t
B:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = aR
	goto a
C:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto l
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, R, a9)
	a = m.M
	if ba != 0 {
		goto D
	}
	c = 43
	goto a
E:
	if g == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
g:
	N = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[110])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a3, D, a4)
	a = m.M
	if n == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		h = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	h = n
	goto f
i:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	l = w
	goto g
j:
	aY = m.G1
	aZ = Fn9897(m, l3, l1+l2<<2, b+56, b+52, l2, B, aY+78104)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ < 0 {
		goto E
	}
	if l2 != 0 {
		l = g
		goto g
	}
	if g != 0 {
		l = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 78104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+123345, b+32)
	a = m.M
	goto c
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto j
l:
	S = Fn9862(m, D)
	a = m.M
	if S != 0 {
		h = S
		goto f
	}
	c = 43
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
A:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if U != 1 {
		goto H
	}
	X = m.G31
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		e = X
		goto b
	}
	Z = m.G31
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	e = Z
	goto b
H:
	aa = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[110])))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[114])))
	bd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bc, E, bd)
	a = m.M
	if o == 0 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		i = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	i = o
n:
	ae = m.Env.PyObject_IsInstance(m, l, i)
	a = m.M
	if ae != -1 {
		goto J
	}
	s = 46
	t = i
	goto k
I:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto o
	}
	be = m.G11
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ac, bf)
	a = m.M
	if bg != 0 {
		goto K
	}
	c = 46
	goto a
o:
	ad = Fn9862(m, E)
	a = m.M
	if ad != 0 {
		i = ad
		goto n
	}
	c = 46
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
J:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if ae == 0 {
		goto L
	}
	ah = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[110])))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[113])))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bh, F, bi)
	a = m.M
	if p == 0 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		j = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
	j = p
q:
	ao = m.Env.PyObject_Size(m, j)
	a = m.M
	if ao != -1 {
		goto N
	}
	s = 50
	t = j
	goto k
L:
	al = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		e = al
		goto b
	}
	an = m.G30
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	e = an
	goto b
M:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto r
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aj, bk)
	a = m.M
	if bl != 0 {
		goto O
	}
	c = 50
	goto a
r:
	ak = Fn9862(m, F)
	a = m.M
	if ak != 0 {
		j = ak
		goto q
	}
	c = 50
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
N:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if 99 < ao {
		goto e
	}
	ar = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[110])))
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[113])))
	bn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bm, G, bn)
	a = m.M
	if q == 0 {
		goto P
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		d = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	d = q
t:
	br = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[115])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aw == 0 {
		goto Q
	}
	bt = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	f = bt
R:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto S
	}
	if 1073741823 < y {
		goto u
	}
	ax = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = m.G43
	if bv == bw {
		goto T
	}
	r = f
	k = 0
	aC = b + 60
	aD = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	z = Fn9854(m, r, aC, aD)
	a = m.M
	if k == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if z != 0 {
		goto V
	}
	c = 51
	goto a
S:
	if y <= 1073741823 {
		goto W
	}
	c = 51
	goto a
e:
	aK = m.G31
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		e = aK
		goto b
	}
	aM = m.G31
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	e = aM
	goto b
P:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bo = m.G11
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, at, bp)
	a = m.M
	if bq != 0 {
		goto X
	}
	c = 51
	goto a
w:
	au = Fn9862(m, G)
	a = m.M
	if au != 0 {
		d = au
		goto t
	}
	c = 51
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
Q:
	bu = m.Env.PyObject_GetAttr(m, d, av)
	a = m.M
	f = bu
	goto R
T:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
Z:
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
	r = H
	k = I
	aC = b + 56
	aD = 2
	goto U
V:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
W:
	aN = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	aO = 51
	if aN != 0 {
		c = aO
		goto a
	}
	aR = aO
	aS = d
	goto B
}
func Fn10604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aK, b, aL, w, x, B, aM, aN, i, p, aO, aP, aQ, q, C int32
	var c, D, E, aR, aS, f, F, G, r, aT, aU, aV, H, I, aW, aX int32
	var aY, aZ, J, K, L, N, a0, O, a1, P, a2, a3, d, a4, a5, a6 int32
	var a7, Q, R, S, a8, a9, g, T, U, V, ba, W, bb, X, bc, bd int32
	var j, be, bf, s, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, bg int32
	var y, t, aj, ak, al, am, an, bh, bi, l, ao, ap, aq, ar, as, bj int32
	var z, bk, n, at, au, bl, bm, bn, av, k, aw, ax, ay, az, aA, aB int32
	var e, aC, u, aD, aE, aF, aG, h, v, aH, aI, aJ, o int32
	var bo int64
	_, _ = aQ, aV
	A = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	aL = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == A {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 12462
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 123923
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+123345, b)
	a = m.M
b:
	aJ = m.G1
	Fn10459(m, aJ+12441, 203, aJ+1804)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		o = h
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		o = h
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = h
	goto d
i:
	h = 0
	goto c
j:
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	aG = m.G1
	Fn10459(m, aG+12441, aD, aG+1804)
	a = m.M
	goto i
a:
	aC = m.G1
	Fn10459(m, aC+12441, e, aC+1804)
	a = m.M
	goto i
B:
	aW = m.G31
	if f == aW {
		goto l
	}
	aX = m.G30
	if f == aX {
		goto l
	}
	aY = m.G5
	if f != aY {
		goto C
	}
l:
	aZ = m.G31
	K = base.B2i32(f == aZ)
D:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if K == 0 {
		goto E
	}
	a0 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[121])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if P == 0 {
		goto F
	}
	a2 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	d = a2
G:
	if d != 0 {
		goto H
	}
	e = 213
	goto a
I:
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
J:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483647), E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto n
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f != 0 {
		goto B
	}
	e = 212
	goto a
g:
	if l2 != 1 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto f
h:
	aM = m.G1
	aN = Fn10565(m, l3, l1+l2<<2, b+56, b+52, l2, w, aM+12462)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto I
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 12462
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 123923
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+123345, b+32)
	a = m.M
	goto b
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < B {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = B + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
C:
	J = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= J {
		K = J
		goto D
	}
	u = f
	aD = 212
	goto j
o:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if ak == 0 {
		goto M
	}
	an = 214
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[122])))
	l = Fn10453(m, bi)
	a = m.M
	if l == 0 {
		e = an
		goto a
	}
	ao = 0
	Fn10491(m, l, ao, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		e = an
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	ar = 214
	if aq == 0 {
		aA = ar
		aB = l
		goto q
	}
	e = ar
	goto a
E:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
N:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto r
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g != 0 {
		goto O
	}
	e = 216
	goto a
F:
	a3 = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	d = a3
	goto G
H:
	a4 = m.G31
	if d == a4 {
		goto s
	}
	a5 = m.G30
	if d == a5 {
		goto s
	}
	a6 = m.G5
	if d != a6 {
		goto P
	}
s:
	a7 = m.G31
	ak = base.B2i32(d == a7)
	goto o
P:
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= Q {
		ak = Q
		goto o
	}
	u = d
	aD = 213
	goto j
O:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
Q:
	ba = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[119])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if X == 0 {
		goto R
	}
	bc = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	j = bc
S:
	if j == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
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
	if s == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto v
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae <= 1073741823 {
		goto U
	}
	h = g
	goto c
R:
	bd = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	j = bd
	goto S
w:
	if 1073741823 < y {
		h = t
		goto c
	}
	aj = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		h = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = t
	goto c
e:
	ai = m.G1
	Fn10459(m, ai+12441, 217, ai+1804)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	y = bg
	t = 0
	goto w
T:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
U:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	y = af
	t = g
	goto w
q:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	e = aA
	goto a
M:
	as = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[123])))
	z = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[124])))
	bk = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bj, z, bk)
	a = m.M
	if n == 0 {
		goto V
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		k = n
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	k = n
x:
	aw = 0
	Fn10491(m, k, aw, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if ax <= 1073741823 {
		goto W
	}
	e = 215
	goto a
V:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto y
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, au, bm)
	a = m.M
	if bn != 0 {
		goto X
	}
	e = 215
	goto a
y:
	av = Fn10462(m, z)
	a = m.M
	if av != 0 {
		k = av
		goto x
	}
	e = 215
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
W:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	az = 215
	if ay != 0 {
		e = az
		goto a
	}
	aA = az
	aB = k
	goto q
}
func Fn11224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aL, b, aM, x, y, G, aN, aO, g, r, aP, aQ, aR, s, H int32
	var c, aS, I, aT, J, aU, t, aV, aW, aX, K, L, aY, i, N, O int32
	var aZ, a0, P, a1, Q, a2, a3, f, a4, a5, a6, a7, R, S, T, U int32
	var V, a8, a9, W, ba, bb, l, X, Y, Z, aa, bc, z, bd, n, ab int32
	var ac, be, bf, bg, ad, e, bh, ae, bi, af, bj, bk, j, bl, bm, A int32
	var B, ag, ah, ai, aj, o, k, ak, al, h, am, an, ao, ap, aq, ar int32
	var bn, as, bo, at, bp, bq, au, av, aw, br, ax, bs, ay, bt, bu, bv int32
	var bw, az, bx, aA, by, aB, bz, bA, C, aC, aD, aE, u, v, aF, aG int32
	var D, E, d, aH, p, w, aI, aJ, aK, q int32
	var bB int64
	_, _ = aR, aX
	F = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aM = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == F {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 7900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+123345, b)
	a = m.M
b:
	aK = m.G1
	Fn11106(m, aK+7871, 374, aK+2272)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
i:
	if i != 0 {
		goto w
	}
	d = 375
a:
	aH = m.G1
	Fn11106(m, aH+7871, d, aH+2272)
	a = m.M
	p = 0
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		q = p
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		q = p
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
y:
	aY = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	i = aY
	goto i
z:
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	aS = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[126])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if J == 0 {
		goto y
	}
	aU = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	i = aU
	goto i
g:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	c = s
	goto d
h:
	aN = m.G1
	aO = Fn11177(m, l3, l1+l2<<2, b+64, b+60, l2, x, aN+7900)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO < 0 {
		goto z
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 7900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+123345, b+32)
	a = m.M
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
w:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aZ = m.G5
	if i != aZ {
		goto k
	}
	a0 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[127])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Q == 0 {
		goto C
	}
	a2 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = a2
D:
	if f != 0 {
		goto E
	}
	d = 376
	goto a
e:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = E
	goto a
l:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		d = v
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		d = v
		goto a
	}
	D = u
	E = v
	goto e
F:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC <= 1073741823 {
		goto G
	}
	d = 378
	goto a
k:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[126])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aB == 0 {
		goto H
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	C = bz
I:
	if C != 0 {
		p = C
		goto x
	}
	d = 380
	goto a
C:
	a3 = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = a3
	goto D
E:
	a4 = m.G31
	if f == a4 {
		goto m
	}
	a5 = m.G30
	if f == a5 {
		goto m
	}
	a6 = m.G5
	if f != a6 {
		goto J
	}
m:
	a7 = m.G31
	S = base.B2i32(f == a7)
K:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if S == 0 {
		goto L
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	W = 377
	ba = m.G6
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	l = Fn11117(m, bb, b+68, -2147483647)
	a = m.M
	if l == V {
		d = W
		goto a
	}
	Fn11178(m, l)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		d = W
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	Z = 377
	if Y == 0 {
		D = l
		E = Z
		goto e
	}
	d = Z
	goto a
J:
	R = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= R {
		S = R
		goto K
	}
	u = f
	v = 376
	goto l
L:
	aa = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[128])))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[129])))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bc, z, bd)
	a = m.M
	if n == 0 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		e = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	e = n
o:
	bh = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[130])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if af == 0 {
		goto N
	}
	bj = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	j = bj
O:
	if j == 0 {
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = m.G43
	if bl == bm {
		goto P
	}
	o = e
	k = 0
	ak = b + 68
	al = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = Fn11117(m, o, ak, al)
	a = m.M
	if k == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if h != 0 {
		goto R
	}
	d = 378
	goto a
M:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto r
	}
	be = m.G11
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ac, bf)
	a = m.M
	if bg != 0 {
		goto S
	}
	d = 378
	goto a
r:
	ad = Fn11122(m, z)
	a = m.M
	if ad != 0 {
		e = ad
		goto o
	}
	d = 378
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
N:
	bk = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	j = bk
	goto O
P:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
U:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	o = A
	k = B
	ak = b + 64
	al = 3
	goto Q
R:
	bn = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[126])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if at == 0 {
		goto V
	}
	bp = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, h)
	a = m.M
	au = bp
W:
	if 0 <= au {
		goto X
	}
	u = h
	v = 378
	goto l
V:
	bq = m.Env.PyObject_SetAttr(m, c, as, h)
	a = m.M
	au = bq
	goto W
X:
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
	br = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[127])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if ay == 0 {
		goto Y
	}
	bt = m.G31
	bu = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, bt)
	a = m.M
	az = bu
Z:
	if 0 <= az {
		goto k
	}
	d = 379
	goto a
Y:
	bv = m.G31
	bw = m.Env.PyObject_SetAttr(m, c, ax, bv)
	a = m.M
	az = bw
	goto Z
H:
	bA = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	C = bA
	goto I
G:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 378
	if aD != 0 {
		d = aE
		goto a
	}
	D = e
	E = aE
	goto e
}
func Fn11247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aQ, b, L, C, D, N, E, O, F, P, aR, aS, Q, aT, R int32
	var aU, S, p, aV, G, aW, q, T, H, I, U, J, V, aX, W, aY int32
	var X, l, aZ, Y, Z, a0, a1, a2, g, a3, aa, n, c, a4, ab, a5 int32
	var a6, i, ac, ad, ae, a7, r, a8, af, a9, ba, e, ag, ah, ai, aj int32
	var bb, bc, bd, be, j, ak, al, bf, am, bg, bh, k, an, ao, bi, bj int32
	var ap, bk, aq, bl, bm, d, ar, as, bn, bo, at, au, K, av, aw, ax int32
	var ay, s, t, az, aA, h, aB, f, u, aC, aD, v, aE, aF, w, aG int32
	var aH, aI, x, bp, bq, br, y, aJ, aK, z, aL, aM, A, aN, aO, aP int32
	var o int32
	var bs, bt int64
	_, _, _ = aZ, a2, br
	B = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == B {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto f
	}
	if C == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 48191
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	aZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	Y = l + 6331
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto z
	}
	Z = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, l+123345, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aP = m.G1
	Fn11106(m, aP+48162, 488, aP+2272)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 48191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+123345, b+32)
	a = m.M
	goto f
c:
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[134])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ab == 0 {
		goto B
	}
	a5 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	i = a5
C:
	if i != 0 {
		goto D
	}
	h = 489
a:
	aB = m.G1
	Fn11106(m, aB+48162, h, aB+2272)
	a = m.M
	f = 0
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		o = f
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		o = f
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = f
	goto e
l:
	switch l2 + -2 {
	case 0:
		H = B
		goto q
	case 1:
		goto E
	default:
		goto w
	}
m:
	aR = m.G1
	aS = Fn11177(m, l3, l1+l2<<2, b+64, b+80, l2, C, aR+48191)
	a = m.M
	if aS < 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		p = Q
		goto F
	}
	aT = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < R {
		goto G
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = R + 1
G:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	p = S
F:
	if 1 < uint32(l2) {
		g = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aV == 0 {
		aI = l2
		goto p
	}
	G = l2 + 1
	if G == 2 {
		g = p
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+80+G<<2)))
	if aW == 0 {
		aI = G
		goto p
	}
	g = p
	goto c
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	goto m
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto n
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if H != 0 {
		g = H
		goto c
	}
	aX = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < W {
		goto M
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = W + 1
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	g = X
	goto c
E:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	H = q
	goto q
x:
	Y = l + 7301
	goto y
z:
	Z = 2
	goto A
B:
	a6 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	i = a6
	goto C
D:
	ac = m.Env.PySequence_Contains(m, i, n)
	a = m.M
	if 0 <= ac {
		goto O
	}
	s = i
	t = 489
P:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		h = t
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = t
	goto a
O:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ac != 1 {
		goto Q
	}
	a8 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[134])))
	if r == 0 {
		goto R
	}
	a9 = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	e = a9
S:
	if e != 0 {
		goto T
	}
	h = 490
	goto a
Q:
	bf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[135])))
	if r == 0 {
		goto U
	}
	bg = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	k = bg
V:
	if k != 0 {
		goto W
	}
	h = 491
	goto a
R:
	ba = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	e = ba
	goto S
T:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ai == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto s
	}
	bb = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, n)
	a = m.M
	j = bb
t:
	if j != 0 {
		goto X
	}
	s = e
	t = 490
	goto P
s:
	if ah == 0 {
		goto Y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if bc != 0 {
		bd = Fn11248(m, e, n)
		a = m.M
		j = bd
		goto t
	}
Y:
	be = Fn11249(m, e, n)
	a = m.M
	j = be
	goto t
X:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		f = j
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
	goto b
U:
	bh = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	k = bh
	goto V
W:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bi = m.G5
	if k == bi {
		goto Z
	}
	bj = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[135])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aq == 0 {
		goto aa
	}
	bl = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bl
ab:
	ar = 492
	if d == 0 {
		h = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	at = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483645), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto k
	}
	K = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		aw = K
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto k
	}
	aw = av
ad:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if at != 0 {
		f = at
		goto b
	}
	h = ar
	goto a
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
	f = g
	goto b
aa:
	bm = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bm
	goto ab
}
func Fn11257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aX, b, aY, F, G, S, aZ, a0, h, u, a1, a2, a3, v, T int32
	var c, a4, U, a5, V, a6, w, a7, a8, a9, W, X, ba, f, Y, bb int32
	var H, bc, p, Z, aa, bd, be, bf, ab, g, bg, ac, bh, ad, bi, bj int32
	var i, ae, af, ag, ah, ai, aj, ak, al, am, bk, an, bl, ao, bm, bn int32
	var d, I, bo, ap, aq, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var x, bA, J, y, ar, e, as, bB, bC, bD, at, j, au, av, aw, ax int32
	var bE, bF, q, bG, bH, z, ay, az, aA, aB, aC, aD, r, aE, aF, aG int32
	var K, L, N, aH, aI, aJ, aK, s, A, O, P, Q, aL, aM, aN, aO int32
	var B, C, D, aP, aQ, k, l, aR, n, o, aS, aT, E, aU, aV, aW int32
	var t int32
	var bI int64
	_, _ = a3, a9
	R = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aY = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == R {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 6208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 123923
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+123345, b)
	a = m.M
a:
	aW = m.G1
	Fn11106(m, aW+6179, 552, aW+2272)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
l:
	if f != 0 {
		goto D
	}
	k = 0
	l = 553
b:
	aR = m.G1
	Fn11106(m, aR+6179, l, aR+2272)
	a = m.M
	n = k
	o = 0
m:
	if n == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		t = o
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		t = o
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = o
	goto c
E:
	ba = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	f = ba
	goto l
F:
	if h == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	a4 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[137])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if V == 0 {
		goto E
	}
	a6 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	f = a6
	goto l
j:
	if l2 != 1 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = v
	goto e
k:
	aZ = m.G1
	a0 = Fn11177(m, l3, l1+l2<<2, b+64, b+52, l2, F, aZ+6208)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < 0 {
		goto F
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 6208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 123923
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+123345, b+32)
	a = m.M
	goto a
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
D:
	Y = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[128])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	bc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bb, H, bc)
	a = m.M
	if p == 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		g = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	g = p
n:
	bg = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[139])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ad == 0 {
		goto J
	}
	bi = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	i = bi
K:
	ae = 553
	if i == 0 {
		K = g
		L = f
		N = ae
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ah = 0
	ai = Fn11229(m, f, i)
	a = m.M
	if ai < ah {
		aH = ah
		aI = f
		aJ = i
		aK = ae
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ai != 0 {
		goto L
	}
	r = 0
g:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		n = r
		o = aE
		goto m
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	n = r
	o = aG
	goto m
s:
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		k = C
		l = D
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		k = C
		l = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = C
	l = D
	goto b
t:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if s == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	if O == 0 {
		k = P
		l = Q
		goto b
	}
	B = O
	C = P
	D = Q
	goto s
p:
	s = aH
	A = aI
	O = aJ
	P = 0
	Q = aK
	goto t
f:
	aH = K
	aI = L
	aJ = 0
	aK = N
	goto p
v:
	K = 0
	L = f
	N = 553
	goto f
I:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto M
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, aa, be)
	a = m.M
	if bf == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ab = Fn11122(m, H)
	a = m.M
	if ab == 0 {
		goto v
	}
	g = ab
	goto n
J:
	bj = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	i = bj
	goto K
L:
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[140])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ao == 0 {
		goto N
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	d = bm
O:
	if d != 0 {
		goto P
	}
	k = 0
	l = 556
	goto b
N:
	bn = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	d = bn
	goto O
P:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G17
	if I != bo {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto R
	}
	e = d
i:
	as = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = Fn11188(m, b+64, 3, bD+69, at<<25>>31+int32(uint32(at)>>2)&7)
	a = m.M
	if j != 0 {
		goto S
	}
	K = 0
	L = e
	N = 555
	goto f
w:
	if 1073741823 < J {
		e = y
		goto i
	}
	ar = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		e = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = y
	goto i
Q:
	bp = m.G36
	if I != bp {
		goto T
	}
	bq = m.G36
	br = *(*int32)(unsafe.Add(a, uint32(bq)+44))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = bs
x:
	if x != 0 {
		goto U
	}
	B = d
	C = 0
	D = 556
	goto s
R:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	J = aq
	y = d
	goto w
T:
	bt = m.G35
	if I == bt {
		bu = m.G35
		bv = *(*int32)(unsafe.Add(a, uint32(bu)+44))
		bw = m.T0[bv].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		x = bw
		goto x
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[143])))
	bz = m.Env.PyObject_Format(m, d, by)
	a = m.M
	x = bz
	goto x
U:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	J = bA
	y = x
	goto w
S:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	bE = m.G81
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	q = Fn11117(m, bF, b+60, -2147483647)
	a = m.M
	if q == 0 {
		s = ax
		A = c
		O = 0
		P = j
		Q = 559
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, bH, b+56, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if z == 0 {
		k = j
		l = 559
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		r = j
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		r = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = j
	goto g
}
func Fn11270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, L, aT, s, N, B, O, C, P, aU, aV, D, Q, E, R int32
	var t, aW, aX, aY, aZ, a0, S, F, G, T, a1, U, V, H, h, i int32
	var a2, a3, a4, a5, W, c, X, a6, Y, a7, I, a8, l, Z, aa, a9 int32
	var ba, bb, ab, e, bc, ac, bd, ad, be, bf, j, ae, af, bg, bh, u int32
	var ag, ah, ai, aj, ak, al, bi, am, bj, an, bk, bl, k, ao, ap, bm int32
	var bn, aq, bo, ar, bp, bq, d, as, at, br, bs, v, au, J, av, aw int32
	var ax, ay, az, aA, aB, aC, n, aD, aE, w, aF, aG, f, aH, K, aI int32
	var o, p, aJ, aK, g, x, aL, aM, q, y, bt, bu, bv, z, aN, aO int32
	var A, aP, aQ, aR, r int32
	var bw int64
	_, _ = aY, bv
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bw = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto k
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 8990
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+123345, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aR = m.G1
	Fn11106(m, aR+8961, 679, aR+2272)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 8990
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30434
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+123345, b+32)
	a = m.M
	goto c
A:
	q = h + 2
	goto b
B:
	q = h + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[128])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a7, I, a8)
	a = m.M
	if l == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		e = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	e = l
m:
	bc = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[147])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ad == 0 {
		goto E
	}
	be = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	j = be
F:
	if j == 0 {
		n = e
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bh, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if u != 0 {
		goto G
	}
	f = 680
a:
	aH = m.G1
	Fn11106(m, aH+8961, f, aH+2272)
	a = m.M
	K = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == K {
		g = K
		goto h
	}
	o = K
	p = aI
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		g = o
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		g = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = o
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = g
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		r = g
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = g
	goto e
s:
	S = (2 - l2) & 3
	if S == 0 {
		H = l2
		goto H
	}
	F = l2
	G = b + 72 + l2<<2
	T = S
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		q = F
		goto b
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		F = U
		G = G + 4
		T = V
		goto I
	}
	H = U
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 72 + H<<2
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a2 == 0 {
		q = h
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a3 != 0 {
		goto K
	}
	q = h + 1
	goto b
x:
	aZ = m.G1
	a0 = Fn11177(m, l3, N, b+56, b+72, l2, s, aZ+8990)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aU = m.G1
	aV = Fn11177(m, l3, N, b+56, b+72, l2, s, aU+8990)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto l
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a5 == 0 {
		goto B
	}
	W = h + 4
	if W != 2 {
		h = W
		i = i + 16
		goto J
	}
	goto f
n:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	w = 680
	if n == 0 {
		f = w
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		f = w
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		f = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = w
	goto a
u:
	n = 0
	goto n
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto P
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, aa, ba)
	a = m.M
	if bb == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ab = Fn11122(m, I)
	a = m.M
	if ab == 0 {
		goto u
	}
	e = ab
	goto m
E:
	bf = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	j = bf
	goto F
G:
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	bi = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[135])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if an == 0 {
		goto Q
	}
	bk = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	k = bk
R:
	if k != 0 {
		goto S
	}
	f = 681
	goto a
Q:
	bl = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	k = bl
	goto R
S:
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
	bm = m.G5
	if k == bm {
		goto i
	}
	bn = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[135])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ar == 0 {
		goto T
	}
	bp = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	d = bp
U:
	as = 682
	if d == 0 {
		f = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	v = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	J = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		aw = J
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto j
	}
	aw = av
W:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if v == 0 {
		f = as
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		o = aA
		p = c
		goto r
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	o = aC
	p = c
	goto r
T:
	bq = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	d = bq
	goto U
}
func Fn12590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, R, aV, o, S, B, T, C, U, D, aW, aX, E, V, F int32
	var W, p, aY, aZ, a0, G, a1, a2, X, H, I, Y, a3, Z, aa, J int32
	var h, i, a4, a5, a6, a7, ab, a8, ac, ad, c, a9, ae, ba, bb, e int32
	var af, ag, bc, bd, ah, f, ai, K, aj, ak, al, be, am, an, L, ao int32
	var bf, ap, bg, aq, bh, bi, d, q, bj, bk, bl, bm, ar, as, at, au int32
	var r, bn, bo, s, av, aw, ax, ay, bp, bq, t, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, j, N, O, aJ, k, u, br, P, Q, v, aK int32
	var g, w, aL, aM, x, aN, aO, l, y, bs, bt, bu, z, aP, aQ, A int32
	var aR, aS, aT, n int32
	var bv int64
	_, _ = a0, bu
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto d
	}
	if o == 0 {
		goto l
	}
	S = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56861
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30434
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, p+123345, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aT = m.G1
	Fn12445(m, aT+56818, 136, aT+903)
	a = m.M
	n = 0
f:
	m.G0 = b + 80
	return n
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 56861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+123345, b+32)
	a = m.M
	goto d
y:
	l = h + 2
	goto a
z:
	l = h + 3
	goto a
g:
	a8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[152])))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto A
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	e = ba
B:
	af = 138
	if e != 0 {
		goto C
	}
	N = 0
	O = af
n:
	aJ = m.G1
	Fn12445(m, aJ+56818, O, aJ+903)
	a = m.M
	k = N
	u = 0
o:
	if k == 0 {
		g = u
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	P = k
	Q = br
	v = u
D:
	if 1073741823 < Q {
		g = v
		goto h
	}
	aK = Q + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aK
	if aK != 0 {
		g = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	g = v
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		n = g
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		n = g
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		n = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = g
	goto f
p:
	X = (2 - l2) & 3
	if X == 0 {
		J = l2
		goto E
	}
	H = l2
	I = b + 72 + l2<<2
	Y = X
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a3 == 0 {
		l = H
		goto a
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		H = Z
		I = I + 4
		Y = aa
		goto F
	}
	J = Z
E:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = J
	i = b + 72 + J<<2
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a4 == 0 {
		l = h
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a5 != 0 {
		goto H
	}
	l = h + 1
	goto a
v:
	G = 0
	a1 = m.G1
	a2 = Fn12564(m, l3, S, b+56, G, b+72, l2, o, a1+56861, G)
	a = m.M
	if a2 < G {
		goto d
	}
	goto p
l:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aW = m.G1
	aX = Fn12564(m, l3, S, b+56, D, b+72, l2, o, aW+56861, D)
	a = m.M
	if aX < D {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a6 == 0 {
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a7 == 0 {
		goto z
	}
	ab = h + 4
	if ab != 2 {
		h = ab
		i = i + 16
		goto G
	}
	goto g
A:
	bb = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	e = bb
	goto B
C:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ah = 0
	f = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto k
	}
	K = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		ak = K
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj
N:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if f == 0 {
		N = ah
		O = af
		goto n
	}
	be = m.G5
	if f != be {
		goto O
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		g = am
		goto h
	}
	L = m.G5
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ao
	P = L
	Q = ao
	v = L
	goto D
O:
	bf = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[154])))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aq == 0 {
		goto P
	}
	bh = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	d = bh
Q:
	q = 141
	if d == 0 {
		j = q
		goto b
	}
	bj = m.G31
	if d == bj {
		goto q
	}
	bk = m.G30
	if d == bk {
		goto q
	}
	bl = m.G5
	if d != bl {
		goto R
	}
q:
	bm = m.G31
	as = base.B2i32(d == bm)
S:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if as == 0 {
		goto T
	}
	if 1073741823 < r {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bo, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if s != 0 {
		goto V
	}
	j = 142
b:
	N = f
	O = j
	goto n
P:
	bi = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	d = bi
	goto Q
W:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		j = q
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = q
	goto b
R:
	ar = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ar < 0 {
		goto W
	}
	as = ar
	goto S
c:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF <= 1073741823 {
		goto X
	}
	k = f
	u = aE
	goto o
t:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto c
T:
	if 1073741823 < r {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if t != 0 {
		goto Z
	}
	j = 144
	goto b
V:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay == 0 {
		aD = s
		goto t
	}
	goto c
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto c
	}
	aD = t
	goto t
X:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	k = f
	u = aG
	goto o
}
func Fn13158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aU, b, aV, A, B, F, C, aW, aX, k, r, aY, aZ, a0, s int32
	var G, c, a1, H, a2, I, a3, t, a4, a5, a6, J, K, a7, f, L int32
	var N, O, a8, a9, u, P, D, Q, R, S, T, U, ba, V, bb, W int32
	var bc, bd, be, bf, X, Y, Z, aa, bg, ab, bh, bi, ac, bj, ad, bk int32
	var ae, bl, bm, g, p, bn, af, bo, ag, bp, bq, d, ah, br, ai, bs int32
	var bt, bu, bv, v, aj, ak, bw, w, al, am, an, e, bx, ao, by, ap int32
	var bz, bA, aq, bB, ar, bC, bD, as, l, at, au, av, aw, bE, ax, bF int32
	var ay, bG, bH, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, bI, i int32
	var j, aK, aL, x, y, aM, aN, n, aO, aP, h, aQ, o, z, aR, aS int32
	var aT, q int32
	var bJ int64
	_, _ = a0, a6
	E = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aV = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == E {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 85419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+123345, b)
	a = m.M
b:
	aT = m.G1
	Fn13086(m, aT+85373, 124, aT+1379)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
k:
	L = 125
	if f == 0 {
		h = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
v:
	O = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	u = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto f
	}
	D = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		R = D
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
w:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if u == 0 {
		h = L
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	ba = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[161])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if W == 0 {
		goto x
	}
	bc = m.G30
	bd = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, bc)
	a = m.M
	X = bd
y:
	if 0 <= X {
		goto z
	}
	h = 126
a:
	aQ = m.G1
	Fn13086(m, aQ+85373, h, aQ+1379)
	a = m.M
	o = 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		q = o
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		q = o
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		q = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = o
	goto e
A:
	a7 = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	f = a7
	goto k
B:
	if k == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
g:
	a1 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[158])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if I == 0 {
		goto A
	}
	a3 = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	f = a3
	goto k
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto g
j:
	C = 0
	aW = m.G1
	aX = Fn13133(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aW+85419, C)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX < C {
		goto B
	}
	if l2 != 0 {
		c = k
		goto g
	}
	if k != 0 {
		c = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 85419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+123345, b+32)
	a = m.M
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
x:
	be = m.G30
	bf = m.Env.PyObject_SetAttr(m, c, V, be)
	a = m.M
	X = bf
	goto y
z:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[162])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+76))
	if ab == 0 {
		goto E
	}
	bh = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, Z)
	a = m.M
	ac = bh
F:
	if 0 <= ac {
		goto G
	}
	h = 127
	goto a
E:
	bi = m.Env.PyObject_SetAttr(m, c, aa, Z)
	a = m.M
	ac = bi
	goto F
G:
	bj = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[163])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ae == 0 {
		goto H
	}
	bl = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	g = bl
I:
	p = 128
	if g == 0 {
		h = p
		goto a
	}
	bn = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[164])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ag == 0 {
		goto J
	}
	bp = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = bp
K:
	if d != 0 {
		goto L
	}
	ah = 0
	i = ah
	j = ah
c:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if i == 0 {
		n = j
		goto h
	}
	x = i
	y = j
M:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		n = y
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		n = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = y
h:
	if n == 0 {
		h = p
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		h = p
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		h = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = p
	goto a
H:
	bm = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	g = bm
	goto I
J:
	bq = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = bq
	goto K
L:
	br = m.G1
	ai = m.G5
	bs = m.G10
	if d != ai {
		goto N
	}
	aG = ai
	aH = br + 76850
	aI = 0
	aJ = bs
O:
	bI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, bI, aH)
	a = m.M
	i = aG
	j = aI
	goto c
N:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G9
	if bt != bu {
		goto P
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv != 1 {
		goto Q
	}
	e = d
d:
	bx = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[165])))
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(by)+64))
	if ap == 0 {
		goto R
	}
	bz = m.G1
	bA = m.Env.Py_EnterRecursiveCall(m, bz+19374)
	a = m.M
	if bA == 0 {
		goto S
	}
	i = 0
	j = e
	goto c
o:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = an
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bw = m.G9
	w = Fn13089(m, bw, b+60, -2147483647)
	a = m.M
	if w != 0 {
		goto T
	}
	i = d
	j = 0
	goto c
Q:
	v = m.Env.PyDict_Copy(m, d)
	a = m.M
	if v == 0 {
		i = d
		j = 0
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		e = v
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak == 0 {
		an = v
		goto o
	}
	e = v
	goto d
T:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = w
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		e = w
		goto d
	}
	an = w
	goto o
p:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bE = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[166])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if ay == 0 {
		goto U
	}
	bG = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, l)
	a = m.M
	az = bG
V:
	aA = 0
	if az < aA {
		x = l
		y = aA
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		o = aD
		goto m
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	o = aF
	goto m
R:
	as = m.Env.PyObject_Call(m, g, ao, e)
	a = m.M
	if as != 0 {
		l = as
		goto p
	}
	i = 0
	j = e
	goto c
S:
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, g, ao, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		l = aq
		goto p
	}
	bB = m.G1
	ar = 0
	bC = m.G12
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD != 0 {
		i = ar
		j = e
		goto c
	}
	aG = ar
	aH = bB + 55649
	aI = e
	aJ = bC
	goto O
U:
	bH = m.Env.PyObject_SetAttr(m, c, ax, l)
	a = m.M
	az = bH
	goto V
}
func Fn13530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, an, b, ao, x, y, H, z, ap, aq, g, l, ar, as, at, n int32
	var I, h, au, J, A, av, K, aw, o, ax, ay, az, L, N, aA, c int32
	var i, B, aB, O, P, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var p, Q, aN, q, C, R, e, aO, S, aP, T, aQ, aR, d, D, aS int32
	var U, V, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, r, a4, s int32
	var E, W, f, X, a5, a6, Y, a7, a8, F, Z, aa, ab, ac, ad, ae int32
	var t, u, v, af, ag, ah, ai, aj, j, w, ak, al, am, k int32
	var a9 int64
	_, _ = at, az
	G = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	ao = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == G {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+123345, b)
	a = m.M
a:
	am = m.G1
	Fn13446(m, am+105708, 145, am+2870)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
i:
	i = 0
	if c == i {
		t = i
		u = i
		v = i
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G17
	if B != aB {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto s
	}
	e = c
d:
	aO = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[170])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if T == 0 {
		goto t
	}
	aQ = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	d = aQ
u:
	if d != 0 {
		goto v
	}
	ae = 0
w:
	t = ae
	u = e
	v = 0
c:
	Fn13425(m, v)
	a = m.M
	Fn13425(m, u)
	a = m.M
	Fn13425(m, t)
	a = m.M
	af = m.G1
	Fn13446(m, af+105708, 146, af+2870)
	a = m.M
	j = i
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		k = j
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		k = j
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = j
	goto b
y:
	aA = m.Env.PyObject_GetAttr(m, A, J)
	a = m.M
	c = aA
	goto i
z:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	au = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[168])))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(A)+4))
	K = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if K == 0 {
		goto y
	}
	aw = m.T0[K].(func(*base.Module, int32, int32) int32)(m, A, J)
	a = m.M
	c = aw
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	h = n
	goto e
h:
	z = 0
	ap = m.G1
	aq = Fn13492(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, ap+106629, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq < z {
		goto z
	}
	if l2 != 0 {
		h = g
		goto e
	}
	if g != 0 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+123345, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
C:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	j = ad
	goto x
l:
	if 1073741823 < C {
		e = q
		goto d
	}
	R = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
	goto d
r:
	aC = m.G36
	if B != aC {
		goto D
	}
	aD = m.G36
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aF
m:
	if p != 0 {
		goto E
	}
	Q = 0
	t = Q
	u = Q
	v = c
	goto c
s:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	q = c
	C = P
	goto l
D:
	aG = m.G35
	if B == aG {
		aH = m.G35
		aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
		aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aJ
		goto m
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[169])))
	aM = m.Env.PyObject_Format(m, c, aL)
	a = m.M
	p = aM
	goto m
E:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	C = aN
	goto l
t:
	aR = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	d = aR
	goto u
v:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G17
	if D != aS {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= 1073741823 {
		goto G
	}
	f = d
f:
	X = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = 2
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = 25
	ab = 31
	ac = 7
	ad = Fn13493(m, b+64, 4, a7+a8+F, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(F)%32))&ac|(Y<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Y)>>(uint(F)%32))&ac))
	a = m.M
	if ad != 0 {
		goto C
	}
	ae = f
	goto w
n:
	if 1073741823 < E {
		f = s
		goto f
	}
	W = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		f = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = s
	goto f
F:
	aT = m.G36
	if D != aT {
		goto H
	}
	aU = m.G36
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aW
o:
	if r != 0 {
		goto I
	}
	t = 0
	u = e
	v = d
	goto c
G:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	s = d
	E = V
	goto n
H:
	aX = m.G35
	if D == aX {
		aY = m.G35
		aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
		a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = a0
		goto o
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[169])))
	a3 = m.Env.PyObject_Format(m, d, a2)
	a = m.M
	r = a3
	goto o
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	s = r
	E = a4
	goto n
}
func Fn13540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, H, I, J, aX, aY, aZ, K, L, a0, a1, u, N, a2, q int32
	var O, a3, a4, a5, z, P, Q, h, R, n, S, T, a6, A, a7, r int32
	var U, v, a8, a9, ba, V, W, bb, bc, bd, X, f, be, Y, bf, Z int32
	var bg, bh, c, aa, ab, bi, ac, bj, ad, bk, bl, d, bm, bn, B, C int32
	var ae, af, ag, ah, g, ai, e, aj, bo, bp, j, ak, o, al, am, an int32
	var ao, ap, aq, ar, as, at, bq, br, bs, i, bt, bu, D, E, au, av int32
	var aw, ax, s, ay, F, az, t, aA, aB, aC, aD, aE, bv, aF, aG, aH int32
	var aI, aJ, aK, k, p, aL, aM, w, aN, aO, aP, aQ, x, G, aR, l int32
	var aS, aT, aU, aV, y int32
	_, _ = a5, ba
	aW = m.G0
	b = aW - 64
	m.G0 = b
	if l3 == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto k
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if aX&4 == I {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	K = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	q = K
e:
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 92505
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, O+123879, b+32)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a:
	V = m.G1
	Fn13446(m, V+92469, 203, V+2870)
	a = m.M
	y = 0
f:
	m.G0 = b + 64
	return y
b:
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
		y = l
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		y = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = l
	goto f
m:
	if 1073741823 < G {
		l = x
		goto b
	}
	aR = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		l = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = x
	goto b
g:
	l = 0
	goto b
n:
	aQ = m.G1
	Fn13446(m, aQ+92469, 221, aQ+2870)
	a = m.M
	goto g
h:
	be = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[175])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if Z == 0 {
		goto x
	}
	bg = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, f, Y)
	a = m.M
	c = bg
y:
	if c != 0 {
		goto z
	}
	k = f
	p = 0
c:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if p == 0 {
		goto i
	}
	w = p
A:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aP = m.G1
	Fn13446(m, aP+92469, 221, aP+2870)
	a = m.M
	goto g
B:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto C
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, W, bc)
	a = m.M
	if bd == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	X = Fn13448(m, A)
	a = m.M
	if X == 0 {
		goto n
	}
	f = X
	goto h
k:
	if l2 != 2 {
		goto D
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
F:
	T = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[173])))
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[174])))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a6, A, a7)
	a = m.M
	if r == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		f = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
	f = r
	goto h
w:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	a0 = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if a0 == L {
		goto a
	}
	a1 = m.Env.PyDict_Next(m, l3, b+44, b+48, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a1 != 1 {
		q = u
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		q = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = a2
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 92505
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30434
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+123345, b)
	a = m.M
	goto a
x:
	bh = m.Env.PyObject_GetAttr(m, f, Y)
	a = m.M
	c = bh
	goto y
z:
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
	bi = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[176])))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ad == 0 {
		goto G
	}
	bk = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, h, ac)
	a = m.M
	d = bk
H:
	if d == 0 {
		w = c
		goto A
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G43
	if bm == bn {
		goto I
	}
	g = c
	ai = b + 48 | 4
	e = 0
	aj = -2147483646
J:
	bo = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	bp = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[177])))
	if j == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
L:
	o = m.Env.PyObject_Vectorcall(m, g, ai, aj, j)
	a = m.M
	if e == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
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
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if o != 0 {
		goto M
	}
	at = m.G1
	Fn13446(m, at+92469, 221, at+2870)
	a = m.M
	goto g
G:
	bl = m.Env.PyObject_GetAttr(m, h, ac)
	a = m.M
	d = bl
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
N:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
O:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	g = B
	ai = b + 48
	e = C
	aj = 3
	goto J
K:
	if e == 0 {
		k = d
		p = g
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		k = d
		p = g
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		k = d
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = d
	p = g
	goto c
M:
	bq = m.G5
	if o == bq {
		goto P
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[178])))
	i = Fn13436(m, bs)
	a = m.M
	if i == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bu = m.G43
	if bt == bu {
		goto Q
	}
	s = i
	ay = b + 52
	F = 0
	az = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	t = Fn13443(m, s, ay, az, 0)
	a = m.M
	Fn13425(m, F)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if t == 0 {
		goto d
	}
	Fn13514(m, t, 0)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	aE = m.G1
	Fn13446(m, aE+92469, 223, aE+2870)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	x = 0
	G = bv
	goto m
P:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		l = aF
		goto b
	}
	aH = m.G5
	aI = aG + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	x = aH
	G = aI
	goto m
Q:
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
S:
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
T:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	s = D
	ay = b + 48
	F = E
	az = 2
	goto R
}
func Fn14381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aS, b, S, v, T, G, U, H, V, I, W, aT, aU, J, X int32
	var K, Y, L, Z, w, aV, aW, aX, aY, aZ, aa, ab, N, O, a0, P int32
	var Q, n, o, a1, a2, a3, a4, ac, a5, ad, x, p, e, a6, ae, a7 int32
	var a8, f, q, y, j, af, a9, ba, ag, ah, ai, k, c, aj, ak, al int32
	var am, bb, bc, bd, be, bf, an, ao, bg, ap, d, bh, aq, bi, bj, ar int32
	var bk, bl, bm, as, z, at, au, av, aw, ax, ay, az, aA, aB, bn, aC int32
	var g, h, i, aD, aE, r, s, aF, aG, l, A, aH, aI, B, aJ, aK int32
	var t, C, bo, bp, bq, D, aL, aM, E, aN, aO, F, aP, aQ, aR, u int32
	var br, bs int64
	_, _ = aX, bq
	R = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == R {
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
		goto x
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 93919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, w+123345, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aR = m.G1
	Fn14309(m, aR+93911, 106, aR+2550)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	if aM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 93919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, C+123345, b+32)
	a = m.M
	goto c
A:
	t = o + 2
	goto b
B:
	t = o + 3
	goto b
C:
	t = l2 + O
	goto b
f:
	a5 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[181])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ae == 0 {
		goto D
	}
	a7 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	f = a7
E:
	q = 0
	if f == q {
		g = q
		h = q
		i = q
		goto a
	}
	y = 0
	j = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if j == y {
		g = y
		h = y
		i = y
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
F:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ba = m.G21
	if a9 != ba {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		k = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	k = p
o:
	c = m.Env.PyNumber_Add(m, j, k)
	a = m.M
	if c != 0 {
		goto H
	}
	g = 0
	h = k
	i = j
a:
	Fn14299(m, f)
	a = m.M
	Fn14299(m, i)
	a = m.M
	Fn14299(m, h)
	a = m.M
	Fn14299(m, g)
	a = m.M
	aD = m.G1
	Fn14309(m, aD+93911, 110, aD+2550)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		l = q
		goto i
	}
	r = aE
	s = q
j:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		l = s
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		l = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = s
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		u = l
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		u = l
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		u = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = l
	goto e
p:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		Q = l2
		goto I
	}
	N = b + 80 + l2<<2
	O = 0
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a0 == 0 {
		goto C
	}
	P = O + 1
	if ab^P != 3 {
		N = N + 4
		O = P
		goto J
	}
	Q = l2 + P
I:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + Q<<2
	o = Q
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1 == 0 {
		t = o
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a2 != 0 {
		goto L
	}
	t = o + 1
	goto b
x:
	aY = m.G1
	aZ = Fn14349(m, l3, T, b+64, b+80, l2, v, aY+93919)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto p
l:
	if l2 != 3 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	aT = m.G1
	aU = Fn14349(m, l3, T, b+64, b+80, l2, v, aT+93919)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto p
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto m
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto n
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a3 == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a4 == 0 {
		goto B
	}
	ac = o + 4
	if ac != 3 {
		n = n + 16
		o = ac
		goto K
	}
	goto f
D:
	a8 = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	f = a8
	goto E
G:
	ah = m.Env.PySequence_Tuple(m, p)
	a = m.M
	if ah != 0 {
		k = ah
		goto o
	}
	ai = 0
	g = ai
	h = ai
	i = j
	goto a
H:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bb = m.G1
	bc = m.G5
	bd = m.G10
	if x != bc {
		goto S
	}
	az = bb + 76850
	aA = 0
	aB = bd
T:
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, bn, az)
	a = m.M
	g = c
	h = aA
	i = 0
	goto a
s:
	aC = 0
	g = c
	h = aC
	i = aC
	goto a
S:
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bf = m.G9
	if be != bf {
		goto U
	}
	an = m.Env.PyDict_Copy(m, x)
	a = m.M
	if an != 0 {
		d = an
		goto t
	}
	goto s
t:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+64))
	if aq == 0 {
		goto V
	}
	bi = m.G1
	bj = m.Env.Py_EnterRecursiveCall(m, bi+19374)
	a = m.M
	if bj == 0 {
		goto W
	}
	g = c
	h = d
	i = 0
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	bg = m.G9
	ap = Fn14308(m, bg, b+68, -2147483647)
	a = m.M
	if ap == ao {
		goto s
	}
	d = ap
	goto t
X:
	az = bk + 55649
	aA = d
	aB = bl
	goto T
u:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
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
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto Y
	}
	r = e
	s = z
	goto j
V:
	as = m.Env.PyObject_Call(m, f, c, d)
	a = m.M
	if as != 0 {
		z = as
		goto u
	}
	g = c
	h = d
	i = 0
	goto a
W:
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, f, c, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ar != 0 {
		z = ar
		goto u
	}
	bk = m.G1
	bl = m.G12
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto X
	}
	g = c
	h = d
	i = 0
	goto a
Y:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		r = e
		s = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = e
	s = z
	goto j
}
