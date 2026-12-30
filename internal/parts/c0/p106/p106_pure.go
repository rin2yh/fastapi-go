//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p105"
	"unsafe"
)

func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ax, c, ay, w, x, F, y, az, aA, h, p, aB, aC, aD, q int32
	var G, g, aE, H, aF, I, aG, r, aH, aI, aJ, J, K, aK, d, L int32
	var aL, aM, aN, aO, N, O, P, Q, R, aP, S, aQ, T, aR, aS, b int32
	var U, V, aT, W, aU, aV, aW, aX, i, z, X, Y, aY, Z, aZ, a0 int32
	var a1, a2, a3, aa, a4, ab, a5, j, ac, a6, ad, a7, A, ae, a8, a9 int32
	var ba, bb, af, bc, ag, bd, be, bf, k, B, ah, ai, bg, aj, bh, bi int32
	var bj, bk, bl, ak, bm, al, bn, l, am, bo, an, n, bp, C, ao, bq int32
	var br, ap, bs, D, aq, bt, bu, s, t, u, ar, e, f, as, at, v int32
	var au, av, aw, o int32
	var bv int64
	_, _ = aD, aJ
	E = 0
	ax = m.G0
	c = ax - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	ay = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bv
	if l3 == E {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 51605
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 122975
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+122397, c)
	a = m.M
a:
	aw = m.G1
	Fn388(m, aw+51586, 762, aw+2351)
	a = m.M
	o = 0
d:
	m.G0 = c + 80
	return o
n:
	L = 769
	if d != 0 {
		goto t
	}
	U = 0
	V = L
u:
	s = 0
	t = U
	u = V
h:
	Fn368(m, t)
	a = m.M
	ar = m.G1
	Fn388(m, ar+51586, u, ar+2351)
	a = m.M
	e = s
	f = 0
b:
	if e == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if v == 0 {
		o = f
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		o = f
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = f
	goto d
v:
	aK = m.Env.PyObject_GetAttr(m, g, H)
	a = m.M
	d = aK
	goto n
w:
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
j:
	aE = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[1])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if I == 0 {
		goto v
	}
	aG = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	d = aG
	goto n
l:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	g = q
	goto j
m:
	y = 0
	az = m.G1
	aA = Fn524(m, l3, l1+l2<<2, c+64, y, c+76, l2, w, az+51605, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aA < y {
		goto w
	}
	if l2 != 0 {
		g = h
		goto j
	}
	if h != 0 {
		g = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 51605
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 122975
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+122397, c+32)
	a = m.M
	goto a
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = x
	goto m
e:
	bs = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		e = b
		f = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aq + 1
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[6])))
	e = b
	f = bu
	goto b
c:
	bp = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[7])))
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ao {
		ap = C
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ao + 1
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[7])))
	ap = br
z:
	e = n
	f = ap
	goto b
A:
	aT = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	if b == W {
		goto k
	}
	aU = m.G5
	if b == aU {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G17
	if aV != aW {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aX != 1 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = i & 32
	X = int32(uint32(i)>>2) & 7
	if X == 1 {
		goto D
	}
	if X != 2 {
		goto E
	}
	if z == 0 {
		goto F
	}
	if i&64 != 0 {
		goto G
	}
	Y = 28
H:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b+Y))))
	j = aY
f:
	if j == 110 {
		goto k
	}
o:
	bc = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[5])))
	if b == ag {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G17
	if bd != be {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf == 1 {
		goto J
	}
	n = b
	goto c
t:
	aL = m.G31
	if d == aL {
		goto p
	}
	aM = m.G30
	if d == aM {
		goto p
	}
	aN = m.G5
	if d != aN {
		goto K
	}
p:
	aO = m.G31
	P = base.B2i32(d == aO)
L:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto q
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if P != 0 {
		goto M
	}
	n = 0
	goto c
K:
	N = 0
	O = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if O < N {
		s = N
		t = d
		u = L
		goto h
	}
	P = O
	goto L
M:
	aP = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if T == 0 {
		goto N
	}
	aR = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	b = aR
O:
	if b != 0 {
		goto A
	}
	U = 0
	V = 770
	goto u
N:
	aS = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	b = aS
	goto O
B:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[5])))
	af = m.G5
	if bb == af {
		goto e
	}
	n = af
	goto c
k:
	a7 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[4])))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		e = b
		f = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	e = b
	f = a9
	goto b
C:
	ac = 0
	a6 = m.Env.PyObject_RichCompare(m, b, W, int32(2))
	a = m.M
	ad = Fn423(m, a6)
	a = m.M
	if ac <= ad {
		goto P
	}
	s = b
	t = ac
	u = 771
	goto h
E:
	if z == 0 {
		goto Q
	}
	if i&64 != 0 {
		goto R
	}
	aa = 28
S:
	ab = b + aa
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	j = a5
	goto f
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	j = a3
	goto f
D:
	if z == 0 {
		goto U
	}
	if i&64 != 0 {
		goto V
	}
	Z = 28
W:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+Z))))
	j = aZ
	goto f
G:
	Y = 20
	goto H
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	j = a1
	goto f
V:
	Z = 20
	goto W
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = a4
	goto T
R:
	aa = 20
	goto S
P:
	if ad == 0 {
		goto o
	}
	goto k
I:
	am = 0
	bo = m.Env.PyObject_RichCompare(m, b, ag, int32(2))
	a = m.M
	an = Fn423(m, bo)
	a = m.M
	if am <= an {
		goto X
	}
	s = b
	t = am
	u = 773
	goto h
J:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = k & 32
	ah = int32(uint32(k)>>2) & 7
	if ah == 1 {
		goto Y
	}
	if ah != 2 {
		goto Z
	}
	if B == 0 {
		goto aa
	}
	if k&64 != 0 {
		goto ab
	}
	ai = 28
ac:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b+ai))))
	l = bg
g:
	if l == 78 {
		goto e
	}
	n = b
	goto c
Z:
	if B == 0 {
		goto ad
	}
	if k&64 != 0 {
		goto ae
	}
	ak = 28
af:
	al = b + ak
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	l = bn
	goto g
aa:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	l = bl
	goto g
Y:
	if B == 0 {
		goto ah
	}
	if k&64 != 0 {
		goto ai
	}
	aj = 28
aj:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+aj))))
	l = bh
	goto g
ab:
	ai = 20
	goto ac
ah:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	l = bj
	goto g
ai:
	aj = 20
	goto aj
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = bm
	goto ag
ae:
	ak = 20
	goto af
X:
	if an != 0 {
		goto e
	}
	n = b
	goto c
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aI, b, aJ, y, z, H, A, aK, aL, i, u, aM, aN, aO, v int32
	var I, c, aP, aQ, aR, aS, w, aT, aU, aV, J, K, L, N, O, P int32
	var aW, Q, aX, R, aY, aZ, j, S, T, U, a0, a1, V, B, C, D int32
	var W, X, Y, Z, aa, a2, ab, a3, ac, a4, a5, e, r, E, ad, a6 int32
	var ae, a7, af, a8, a9, d, ag, ba, bb, k, F, ah, ai, aj, bc, bd int32
	var be, bf, bg, bh, bi, bj, ak, al, bk, l, f, am, an, ao, ap, aq int32
	var ar, bl, bm, bn, bo, g, as, at, au, av, bp, aw, ax, ay, az, aA int32
	var aB, bq, br, s, aC, n, o, p, q, aD, h, x, aE, aF, t int32
	var bs, bt, bu, aG, aH int64
	var bv float64
	_, _ = aO, aV
	G = 0
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aJ = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == G {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 51197
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122975
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+122397, b)
	a = m.M
a:
	O = m.G1
	Fn388(m, O+51178, 2965, O+2351)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		t = h
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		t = h
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = h
	goto e
b:
	Fn368(m, o)
	a = m.M
	Fn368(m, n)
	a = m.M
	Fn368(m, q)
	a = m.M
	aD = m.G1
	Fn388(m, aD+51178, p, aD+2351)
	a = m.M
	h = 0
	goto c
w:
	a2 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[8])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ac == 0 {
		goto x
	}
	a4 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	e = a4
y:
	r = 2969
	E = 0
	if e != 0 {
		goto z
	}
	ad = 0
	n = ad
	o = ad
	p = r
	q = E
	goto b
j:
	Y = m.G31
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		h = Y
		goto c
	}
	aa = m.G31
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	h = aa
	goto c
A:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if V == 0 {
		goto w
	}
	goto j
f:
	n = B
	o = C
	p = D
	q = 0
	goto b
l:
	if P == 0 {
		goto j
	}
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto B
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	j = aY
C:
	S = 2967
	if j != 0 {
		goto D
	}
	T = 0
	B = T
	C = T
	D = S
	goto f
E:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if L <= N {
		P = N
		goto l
	}
	B = 0
	C = L
	D = 2967
	goto f
F:
	if i == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	aP = m.G31
	if c == aP {
		goto m
	}
	aQ = m.G30
	if c == aQ {
		goto m
	}
	aR = m.G5
	if c != aR {
		goto E
	}
m:
	aS = m.G31
	P = base.B2i32(c == aS)
	goto l
h:
	if l2 != 1 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	c = v
	goto g
i:
	A = 0
	aK = m.G1
	aL = Fn524(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, aK+51197, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL < A {
		goto F
	}
	if l2 != 0 {
		c = i
		goto g
	}
	if i != 0 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 51197
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+122397, b+32)
	a = m.M
	goto a
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto i
B:
	aZ = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	j = aZ
	goto C
D:
	U = 0
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
	V = Fn402(m, j, a1)
	a = m.M
	if U <= V {
		goto A
	}
	B = U
	C = j
	D = S
	goto f
x:
	a5 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	e = a5
	goto y
z:
	a6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if af == 0 {
		goto I
	}
	a8 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = a8
J:
	if d != 0 {
		goto K
	}
	n = 0
	o = e
	p = r
	q = E
	goto b
I:
	a9 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a9
	goto J
K:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G36
	bb = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[9])))
	if ag != ba {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F&1 == 0 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		f = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	f = k
n:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if aq == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto p
	}
	bl = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	g = bl
q:
	if g != 0 {
		goto N
	}
	n = 0
	o = e
	p = r
	q = f
	goto b
d:
	if l == 0 {
		n = d
		o = e
		p = r
		q = E
		goto b
	}
	f = l
	goto n
O:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ai != 0 {
		goto P
	}
	al = ak
Q:
	bk = m.Env.PyLong_FromLong(m, al+-1)
	a = m.M
	l = bk
	goto d
L:
	bh = m.G35
	if ag != bh {
		goto R
	}
	bv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bi = m.Env.PyFloat_FromDouble(m, base.F64_add(bv, float64(-1)))
	a = m.M
	l = bi
	goto d
M:
	ai = F & 2
	aj = int32(uint32(F) >> 3)
	if aj == 1 {
		goto O
	}
	if aj != 2 {
		goto S
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aG = bt<<30 | bu
	if ai != 0 {
		goto T
	}
	aH = aG
U:
	bc = m.Env.PyLong_FromLongLong(m, aH+-1)
	a = m.M
	l = bc
	goto d
S:
	bd = m.G36
	be = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	l = bg
	goto d
T:
	aH = 0 - aG
	goto U
R:
	bj = m.Env.PyNumber_Add(m, k, d)
	a = m.M
	l = bj
	goto d
P:
	al = 0 - ak
	goto Q
p:
	if ap == 0 {
		goto V
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if bm != 0 {
		bn = Fn534(m, e, f)
		a = m.M
		g = bn
		goto q
	}
V:
	bo = Fn535(m, e, f)
	a = m.M
	g = bo
	goto q
N:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bp = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[10])))
	if g != aw {
		goto W
	}
	az = 0
X:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bq = m.G31
	br = m.G30
	if az != 0 {
		goto Y
	}
	s = bq
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		h = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aC + 1
	h = s
	goto c
W:
	ax = 0
	ay = m.Env.PyUnicode_Contains(m, aw, g)
	a = m.M
	if !(ax <= ay) {
		n = g
		o = 0
		p = r
		q = ax
		goto b
	}
	az = base.B2i32(ay != 1)
	goto X
Y:
	s = br
	goto Z
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aE, b, aF, A, B, K, C, aG, aH, h, t, aI, aJ, aK, u int32
	var L, g, i, aL, D, j, aM, N, E, v, aN, aO, aP, O, P, Q int32
	var F, R, aQ, w, k, l, aR, S, aS, T, aT, aU, d, G, aV, U int32
	var aW, V, aX, aY, n, W, X, Y, o, c, Z, aa, ab, ac, ad, aZ int32
	var a0, ae, H, a1, af, ag, a2, a3, a4, a5, a6, a7, a8, a9, ah, ai int32
	var ba, e, aj, ak, al, x, am, an, ao, ap, aq, ar, as, p, q, r int32
	var bb, bc, bd, y, at, au, av, be, I, aw, bf, bg, ax, ay, f, z int32
	var az, aA, aB, s int32
	var bh, bi, bj, aC, aD int64
	var bk float64
	_, _ = aK, aP
	J = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aF = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == J {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 87149
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122975
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+122397, b)
	a = m.M
a:
	aB = m.G1
	Fn388(m, aB+87130, 2971, aB+2351)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
l:
	aR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if T == 0 {
		goto s
	}
	aT = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	d = aT
t:
	G = 0
	if d != 0 {
		goto u
	}
	as = 0
v:
	p = as
	q = 0
	r = G
e:
	Fn368(m, q)
	a = m.M
	Fn368(m, r)
	a = m.M
	Fn368(m, p)
	a = m.M
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn387(m, i, bc)
	a = m.M
	if bd == 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+88))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = at
	if y == at {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	be = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7])))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		ax = I
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[7])))
	ax = bg
x:
	Fn391(m, i, k, w, l)
	a = m.M
	f = ax
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		s = f
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		s = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		s = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = f
	goto d
y:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
z:
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
A:
	aQ = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	w = j
	k = F
	l = aQ
	goto l
B:
	if h == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
g:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(i)+92))
	D = aL
C:
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	if j == 0 {
		goto D
	}
	aM = m.G5
	if j != aM {
		goto y
	}
D:
	N = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if N != 0 {
		D = N
		goto C
	}
	E = 0
	w = E
	k = E
	l = E
	goto l
j:
	if l2 != 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	g = u
	goto g
k:
	C = 0
	aG = m.G1
	aH = Fn524(m, l3, l1+l2<<2, b+64, C, b+76, l2, A, aG+87149, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH < C {
		goto B
	}
	if l2 != 0 {
		g = h
		goto g
	}
	if h != 0 {
		g = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 87149
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+122397, b+32)
	a = m.M
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto k
s:
	aU = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	d = aU
	goto t
u:
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[8])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if V == 0 {
		goto G
	}
	aX = m.T0[V].(func(*base.Module, int32, int32) int32)(m, g, U)
	a = m.M
	n = aX
H:
	if n != 0 {
		goto I
	}
	p = 0
	q = d
	r = G
	goto e
G:
	aY = m.Env.PyObject_GetAttr(m, g, U)
	a = m.M
	n = aY
	goto H
I:
	W = m.Env.PyObject_Size(m, n)
	a = m.M
	if W == -1 {
		p = 0
		q = d
		r = n
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = m.Env.PyLong_FromSsize_t(m, W)
	a = m.M
	if o == 0 {
		p = 0
		q = d
		r = G
		goto e
	}
	c = Fn625(m, d, o)
	a = m.M
	if c == 0 {
		p = 0
		q = d
		r = o
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G36
	a0 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4])))
	if ad != aZ {
		goto J
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H&1 == 0 {
		goto K
	}
	a1 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = a1
c:
	if e == 0 {
		as = c
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(i)+92))
	x = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = w
	if x == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		f = e
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		f = e
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = e
	goto b
L:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto M
	}
	ai = ah
N:
	ba = m.Env.PyLong_FromLong(m, ai+-1)
	a = m.M
	e = ba
	goto c
J:
	a7 = m.G35
	if ad != a7 {
		goto O
	}
	bk = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a8 = m.Env.PyFloat_FromDouble(m, base.F64_add(bk, float64(-1)))
	a = m.M
	e = a8
	goto c
K:
	af = H & 2
	ag = int32(uint32(H) >> 3)
	if ag == 1 {
		goto L
	}
	if ag != 2 {
		goto P
	}
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aC = bi<<30 | bj
	if af != 0 {
		goto Q
	}
	aD = aC
R:
	a2 = m.Env.PyLong_FromLongLong(m, aD+-1)
	a = m.M
	e = a2
	goto c
P:
	a3 = m.G36
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = a6
	goto c
Q:
	aD = 0 - aC
	goto R
O:
	a9 = m.Env.PyNumber_Subtract(m, c, ae)
	a = m.M
	e = a9
	goto c
M:
	ai = 0 - ah
	goto N
w:
	Fn391(m, i, k, w, l)
	a = m.M
	ay = m.G1
	Fn388(m, ay+87130, 2974, ay+2351)
	a = m.M
	f = 0
	goto b
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, R, aO, s, S, E, T, F, U, aP, aQ, G, V, H, W int32
	var t, aR, aS, aT, aU, aV, X, I, J, Y, aW, Z, aa, K, f, g int32
	var aX, aY, aZ, a0, ab, h, l, ac, a1, a2, ad, ae, u, a3, af, ag int32
	var c, L, d, e, a4, a5, ah, a6, N, ai, O, aj, P, ak, Q, al int32
	var am, a7, a8, a9, an, ao, ap, aq, ar, i, v, as, at, au, ba, bb int32
	var w, av, aw, ax, ay, n, o, p, az, aA, x, y, aB, j, k, aC int32
	var aD, z, aE, aF, A, aG, aH, q, B, bc, bd, be, C, aI, aJ, D int32
	var aK, aL, aM, r int32
	var bf int64
	_, _ = aT, be
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bf = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto m
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 71256
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+122397, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	aM = m.G1
	Fn936(m, aM+71236, 70, aM+740)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 71256
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30144
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, B+122397, b+32)
	a = m.M
	goto b
y:
	q = f + 2
	goto a
z:
	q = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a1 = m.G20
	if ac == a1 {
		goto A
	}
	a2 = m.G21
	if ac != a2 {
		goto B
	}
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		ae = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	ae = 0
C:
	ag = 0
	c = l
	L = ae
D:
	d = 0
	e = ag
h:
	if L != 0 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G20
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 != a5 {
		goto F
	}
	if ah <= e {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a6+e<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if ai < 1073741824 {
		P = N
		ak = ai
		goto o
	}
	Q = N
p:
	i = Q
	v = e + 1
G:
	if d == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	w = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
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
	if w != 0 {
		goto I
	}
	n = i
	o = 72
	p = c
r:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		x = n
		y = o
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		x = n
		y = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	x = n
	y = o
j:
	aB = m.G1
	Fn936(m, aB+71236, y, aB+740)
	a = m.M
	j = x
	k = 0
s:
	if j == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		r = k
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		r = k
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = k
	goto d
t:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto J
	}
	I = l2
	J = b + 72 + l2<<2
	Y = X
K:
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if aW == 0 {
		q = I
		goto a
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto K
	}
	K = Z
J:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = K
	g = b + 72 + K<<2
L:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aX == 0 {
		q = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aY != 0 {
		goto M
	}
	q = f + 1
	goto a
v:
	aU = m.G1
	aV = Fn1068(m, l3, S, b+56, b+72, l2, s, aU+71256)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto t
m:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto e
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aP = m.G1
	aQ = Fn1068(m, l3, S, b+56, b+72, l2, s, aP+71256)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto n
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aZ == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a0 == 0 {
		goto z
	}
	ab = f + 4
	if ab != 2 {
		f = ab
		g = g + 16
		goto L
	}
	goto e
B:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u == 0 {
		x = 0
		y = 71
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	if af != 0 {
		ag = -1
		c = u
		L = af
		goto D
	}
	n = 0
	o = 71
	p = u
	goto r
f:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		j = d
		k = ap
		goto s
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	j = d
	k = ar
	goto s
E:
	al = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if al != 0 {
		i = al
		v = e
		goto G
	}
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto f
	}
	a7 = m.G22
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn958(m, am, a8)
	a = m.M
	if a9 != 0 {
		goto R
	}
	n = d
	o = 71
	p = c
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
	Q = P
	goto p
F:
	if ah <= e {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16+e<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		Q = O
		goto p
	}
	P = O
	ak = aj
	goto o
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
I:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		d = i
		e = v
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		d = i
		e = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = i
	e = v
	goto h
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, K, aI, s, L, A, N, B, O, aJ, aK, C, P, D, Q int32
	var t, aL, aM, aN, aO, aP, R, E, F, S, aQ, T, U, G, h, i int32
	var aR, aS, aT, aU, V, aV, W, aW, j, aX, X, aY, aZ, c, Y, a0 int32
	var H, a1, p, Z, aa, a2, a3, a4, ab, k, ac, ad, u, I, a5, a6 int32
	var a7, ae, af, a8, a9, d, ag, ah, ai, l, aj, ak, v, al, am, an int32
	var ao, ap, e, f, aq, ar, as, at, au, av, aw, J, ax, n, o, ay int32
	var az, g, w, aA, aB, q, x, ba, bb, bc, y, aC, aD, z, aE, aF int32
	var aG, r int32
	var bd int64
	_, _ = aN, bc
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	bd = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 102700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+122397, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aG = m.G1
	Fn936(m, aG+102588, 114, aG+740)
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
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 102700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30144
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, x+122397, b+32)
	a = m.M
	goto b
y:
	q = h + 2
	goto a
z:
	q = h + 3
	goto a
e:
	aV = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto A
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, j, W)
	a = m.M
	c = aY
B:
	if c == 0 {
		goto f
	}
	Y = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[16])))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a0, H, a1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[17])))
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[18])))
	if I != a5 {
		goto D
	}
	ae = 24
E:
	af = *(*int32)(unsafe.Add(a, uint32(u+ae)))
	if af == 0 {
		goto o
	}
	a8 = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, ac, -2147483646, 0)
	a = m.M
	d = a8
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
	e = 0
	f = ai
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if e == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	aw = m.G1
	Fn936(m, aw+102588, 115, aw+740)
	a = m.M
	J = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ax == J {
		g = J
		goto j
	}
	n = ax
	o = J
k:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		g = o
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		g = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = g
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		r = g
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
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
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aQ == 0 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		q = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto K
	}
	q = h + 1
	goto a
v:
	aO = m.G1
	aP = Fn1068(m, l3, L, b+64, b+56, l2, s, aO+102700)
	a = m.M
	if aP < 0 {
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
	aJ = m.G1
	aK = Fn1068(m, l3, L, b+64, b+56, l2, s, aJ+102700)
	a = m.M
	if aK < 0 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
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
	aZ = m.Env.PyObject_GetAttr(m, j, W)
	a = m.M
	c = aZ
	goto B
s:
	ap = 0
	e = ap
	f = ap
	goto h
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto P
	}
	a2 = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, aa, a3)
	a = m.M
	if a4 == 0 {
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
	a9 = m.Env.PyObject_VectorcallDict(m, u, ac, int32(-2147483646), int32(0))
	a = m.M
	d = a9
	goto F
D:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if a6&8 == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ae = a7
	goto E
G:
	l = m.Env.PySet_New(m, d)
	a = m.M
	if l == 0 {
		e = d
		f = ai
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
	v = m.Env.PyObject_RichCompare(m, c, l, int32(4))
	a = m.M
	if v == 0 {
		e = 0
		f = l
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		n = j
		o = v
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		n = j
		o = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = j
	o = v
	goto k
}
func Fn1848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aG, b, O, n, P, y, Q, z, R, A, S, aH, aI, B, T int32
	var C, U, D, V, o, aJ, aK, aL, aM, aN, W, X, E, F, aO, G int32
	var H, g, h, aP, aQ, aR, aS, Y, Z, p, I, J, K, aa, aT, ab int32
	var ac, c, aU, aV, ad, ae, af, ag, d, L, ah, ai, aj, ak, aW, i int32
	var aX, aY, aZ, a0, a1, q, al, am, j, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, k, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, l int32
	var a5, a6, f int64
	_, _, _ = aL, aU, a4
	N = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == N {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 38239
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+122397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn1633(m, aF+38195, 114, aF+1515)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 38239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+122397, b+32)
	a = m.M
	goto b
u:
	k = h + 2
	goto a
v:
	k = h + 3
	goto a
w:
	k = l2 + F
	goto a
e:
	Z = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[21])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	if aa < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 56 {
		goto o
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[22]))) = ac
	c = *(*int32)(unsafe.Add(a, uint32(ab+901460+ac<<2)+1212))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + 1
B:
	aW = m.G2
	i = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	q = Fn1815(m, aX, aW+853, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		j = d
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ar = d
		as = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		l = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		l = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = e
	goto d
q:
	W = 3
	X = l2 & W
	if X == W {
		H = l2
		goto C
	}
	E = b + 80 + l2<<2
	F = 0
D:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if aO == 0 {
		goto w
	}
	G = F + 1
	if X^G != 3 {
		E = E + 4
		F = G
		goto D
	}
	H = l2 + G
C:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + H<<2
	h = H
E:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if aP == 0 {
		k = h
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aQ != 0 {
		goto F
	}
	k = h + 1
	goto a
r:
	aM = m.G1
	aN = Fn1849(m, l3, P, b+64, b+80, l2, n, aM+38239)
	a = m.M
	if aN < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aH = m.G1
	aI = Fn1849(m, l3, P, b+64, b+80, l2, n, aH+38239)
	a = m.M
	if aI < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
F:
	aR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aS == 0 {
		goto v
	}
	Y = h + 4
	if Y != 3 {
		g = g + 16
		h = Y
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn1633(m, an+38195, 114, an+1515)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = j
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ad = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ad != 0 {
		d = ad
		goto x
	}
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ae
		goto i
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ag
	goto i
}
func Fn2936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, G, aB, n, H, w, I, x, J, aC, aD, y, K, z, L int32
	var o, aE, aF, aG, aH, aI, N, A, B, O, aJ, P, Q, C, h, i int32
	var aK, aL, aM, aN, R, S, d, D, aO, E, aP, j, T, U, aQ, aR int32
	var aS, V, e, W, p, X, aT, Y, aU, Z, aa, ab, ac, ad, ae, af int32
	var f, aV, ag, aW, ah, aX, aY, c, ai, aZ, a0, aj, ak, F, al, am int32
	var an, ao, q, ap, aq, g, r, ar, as, s, at, au, k, t, a1, a2 int32
	var a3, u, av, aw, v, ax, ay, az, l int32
	var a4 int64
	_, _ = aG, a3
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 110344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	az = m.G1
	Fn2373(m, az+110257, 397, az+2228)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 110344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+122397, b+32)
	a = m.M
	goto b
u:
	k = h + 2
	goto a
v:
	k = h + 3
	goto a
e:
	S = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[30])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aO, E, aP)
	a = m.M
	if j == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	e = j
n:
	W = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if W == -1 {
		goto x
	}
	if 1073741823 < p {
		goto o
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if W == 0 {
		goto y
	}
	aT = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[32])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Z == 0 {
		goto z
	}
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	if aa != 0 {
		f = aa
		goto f
	}
h:
	af = m.G1
	Fn2373(m, af+110257, 398, af+2228)
	a = m.M
A:
	g = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = g
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		l = g
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = g
	goto d
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto B
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto C
	}
	C = P
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 72 + C<<2
D:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		k = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto E
	}
	k = h + 1
	goto a
r:
	aH = m.G1
	aI = Fn2868(m, l3, H, b+56, b+72, l2, n, aH+110344)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto p
l:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aC = m.G1
	aD = Fn2868(m, l3, H, b+56, b+72, l2, n, aC+110344)
	a = m.M
	if aD < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto m
E:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto v
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto D
	}
	goto e
f:
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[32])))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ah == 0 {
		goto J
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, D, ag)
	a = m.M
	c = aX
K:
	if c == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto k
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		am = F
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto k
	}
	am = al
N:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if aj != 0 {
		q = aj
		goto O
	}
L:
	ao = m.G1
	Fn2373(m, ao+110257, 399, ao+2228)
	a = m.M
	q = 0
O:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		g = q
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		g = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	goto i
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto P
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, U, aR)
	a = m.M
	if aS == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	V = Fn2376(m, E)
	a = m.M
	if V == 0 {
		goto h
	}
	e = V
	goto n
z:
	ae = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	if ae != 0 {
		f = ae
		goto f
	}
	goto h
x:
	if 1073741823 < p {
		goto q
	}
	ac = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ad = m.G1
	Fn2373(m, ad+110257, 398, ad+2228)
	a = m.M
	goto A
y:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		f = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	f = d
	goto f
J:
	aY = m.Env.PyObject_GetAttr(m, D, ag)
	a = m.M
	c = aY
	goto K
}
func Fn2937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, G, aB, n, H, w, I, x, J, aC, aD, y, K, z, L int32
	var o, aE, aF, aG, aH, aI, N, A, B, O, aJ, P, Q, C, h, i int32
	var aK, aL, aM, aN, R, S, d, D, aO, E, aP, j, T, U, aQ, aR int32
	var aS, V, e, W, p, X, aT, Y, aU, Z, aa, ab, ac, ad, ae, af int32
	var f, aV, ag, aW, ah, aX, aY, c, ai, aZ, a0, aj, ak, F, al, am int32
	var an, ao, q, ap, aq, g, r, ar, as, s, at, au, k, t, a1, a2 int32
	var a3, u, av, aw, v, ax, ay, az, l int32
	var a4 int64
	_, _ = aG, a3
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 95080
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	az = m.G1
	Fn2373(m, az+95055, 401, az+2228)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 95080
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+122397, b+32)
	a = m.M
	goto b
u:
	k = h + 2
	goto a
v:
	k = h + 3
	goto a
e:
	S = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[30])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aO, E, aP)
	a = m.M
	if j == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	e = j
n:
	W = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if W == -1 {
		goto x
	}
	if 1073741823 < p {
		goto o
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if W == 0 {
		goto y
	}
	aT = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[32])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Z == 0 {
		goto z
	}
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	if aa != 0 {
		f = aa
		goto f
	}
h:
	af = m.G1
	Fn2373(m, af+95055, 402, af+2228)
	a = m.M
A:
	g = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = g
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		l = g
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = g
	goto d
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto B
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto C
	}
	C = P
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 72 + C<<2
D:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		k = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto E
	}
	k = h + 1
	goto a
r:
	aH = m.G1
	aI = Fn2868(m, l3, H, b+56, b+72, l2, n, aH+95080)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto p
l:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aC = m.G1
	aD = Fn2868(m, l3, H, b+56, b+72, l2, n, aC+95080)
	a = m.M
	if aD < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto m
E:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto v
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto D
	}
	goto e
f:
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[32])))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ah == 0 {
		goto J
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, D, ag)
	a = m.M
	c = aX
K:
	if c == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto k
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		am = F
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto k
	}
	am = al
N:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if aj != 0 {
		q = aj
		goto O
	}
L:
	ao = m.G1
	Fn2373(m, ao+95055, 403, ao+2228)
	a = m.M
	q = 0
O:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		g = q
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		g = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	goto i
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto P
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, U, aR)
	a = m.M
	if aS == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	V = Fn2376(m, E)
	a = m.M
	if V == 0 {
		goto h
	}
	e = V
	goto n
z:
	ae = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	if ae != 0 {
		f = ae
		goto f
	}
	goto h
x:
	if 1073741823 < p {
		goto q
	}
	ac = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ad = m.G1
	Fn2373(m, ad+95055, 402, ad+2228)
	a = m.M
	goto A
y:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		f = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	f = d
	goto f
J:
	aY = m.Env.PyObject_GetAttr(m, D, ag)
	a = m.M
	c = aY
	goto K
}
func Fn2938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, G, aB, n, H, w, I, x, J, aC, aD, y, K, z, L int32
	var o, aE, aF, aG, aH, aI, N, A, B, O, aJ, P, Q, C, h, i int32
	var aK, aL, aM, aN, R, S, d, D, aO, E, aP, j, T, U, aQ, aR int32
	var aS, V, e, W, p, X, aT, Y, aU, Z, aa, ab, ac, ad, ae, af int32
	var f, aV, ag, aW, ah, aX, aY, c, ai, aZ, a0, aj, ak, F, al, am int32
	var an, ao, q, ap, aq, g, r, ar, as, s, at, au, k, t, a1, a2 int32
	var a3, u, av, aw, v, ax, ay, az, l int32
	var a4 int64
	_, _ = aG, a3
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 112558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	az = m.G1
	Fn2373(m, az+112499, 405, az+2228)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 112558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+122397, b+32)
	a = m.M
	goto b
u:
	k = h + 2
	goto a
v:
	k = h + 3
	goto a
e:
	S = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[30])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aO, E, aP)
	a = m.M
	if j == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	e = j
n:
	W = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if W == -1 {
		goto x
	}
	if 1073741823 < p {
		goto o
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if W == 0 {
		goto y
	}
	aT = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[32])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Z == 0 {
		goto z
	}
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	if aa != 0 {
		f = aa
		goto f
	}
h:
	af = m.G1
	Fn2373(m, af+112499, 406, af+2228)
	a = m.M
A:
	g = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = g
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		l = g
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = g
	goto d
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto B
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto C
	}
	C = P
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 72 + C<<2
D:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		k = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto E
	}
	k = h + 1
	goto a
r:
	aH = m.G1
	aI = Fn2868(m, l3, H, b+56, b+72, l2, n, aH+112558)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto p
l:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aC = m.G1
	aD = Fn2868(m, l3, H, b+56, b+72, l2, n, aC+112558)
	a = m.M
	if aD < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto m
E:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto v
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto D
	}
	goto e
f:
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[32])))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ah == 0 {
		goto J
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, D, ag)
	a = m.M
	c = aX
K:
	if c == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto k
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		am = F
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto k
	}
	am = al
N:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if aj != 0 {
		q = aj
		goto O
	}
L:
	ao = m.G1
	Fn2373(m, ao+112499, 407, ao+2228)
	a = m.M
	q = 0
O:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		g = q
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		g = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	goto i
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto P
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, U, aR)
	a = m.M
	if aS == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	V = Fn2376(m, E)
	a = m.M
	if V == 0 {
		goto h
	}
	e = V
	goto n
z:
	ae = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	if ae != 0 {
		f = ae
		goto f
	}
	goto h
x:
	if 1073741823 < p {
		goto q
	}
	ac = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ad = m.G1
	Fn2373(m, ad+112499, 406, ad+2228)
	a = m.M
	goto A
y:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		f = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	f = d
	goto f
J:
	aY = m.Env.PyObject_GetAttr(m, D, ag)
	a = m.M
	c = aY
	goto K
}
func Fn2939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, G, aB, n, H, w, I, x, J, aC, aD, y, K, z, L int32
	var o, aE, aF, aG, aH, aI, N, A, B, O, aJ, P, Q, C, h, i int32
	var aK, aL, aM, aN, R, S, d, D, aO, E, aP, j, T, U, aQ, aR int32
	var aS, V, e, W, p, X, aT, Y, aU, Z, aa, ab, ac, ad, ae, af int32
	var f, aV, ag, aW, ah, aX, aY, c, ai, aZ, a0, aj, ak, F, al, am int32
	var an, ao, q, ap, aq, g, r, ar, as, s, at, au, k, t, a1, a2 int32
	var a3, u, av, aw, v, ax, ay, az, l int32
	var a4 int64
	_, _ = aG, a3
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 102700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	az = m.G1
	Fn2373(m, az+102675, 409, az+2228)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 102700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+122397, b+32)
	a = m.M
	goto b
u:
	k = h + 2
	goto a
v:
	k = h + 3
	goto a
e:
	S = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[30])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aO, E, aP)
	a = m.M
	if j == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	e = j
n:
	W = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if W == -1 {
		goto x
	}
	if 1073741823 < p {
		goto o
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if W == 0 {
		goto y
	}
	aT = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[32])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Z == 0 {
		goto z
	}
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	if aa != 0 {
		f = aa
		goto f
	}
h:
	af = m.G1
	Fn2373(m, af+102675, 410, af+2228)
	a = m.M
A:
	g = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = g
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		l = g
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = g
	goto d
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto B
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto C
	}
	C = P
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 72 + C<<2
D:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		k = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto E
	}
	k = h + 1
	goto a
r:
	aH = m.G1
	aI = Fn2868(m, l3, H, b+56, b+72, l2, n, aH+102700)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto p
l:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aC = m.G1
	aD = Fn2868(m, l3, H, b+56, b+72, l2, n, aC+102700)
	a = m.M
	if aD < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto m
E:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto v
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto D
	}
	goto e
f:
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[32])))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ah == 0 {
		goto J
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, D, ag)
	a = m.M
	c = aX
K:
	if c == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto k
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		am = F
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto k
	}
	am = al
N:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if aj != 0 {
		q = aj
		goto O
	}
L:
	ao = m.G1
	Fn2373(m, ao+102675, 411, ao+2228)
	a = m.M
	q = 0
O:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		g = q
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		g = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	goto i
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto P
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, U, aR)
	a = m.M
	if aS == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	V = Fn2376(m, E)
	a = m.M
	if V == 0 {
		goto h
	}
	e = V
	goto n
z:
	ae = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	if ae != 0 {
		f = ae
		goto f
	}
	goto h
x:
	if 1073741823 < p {
		goto q
	}
	ac = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ad = m.G1
	Fn2373(m, ad+102675, 410, ad+2228)
	a = m.M
	goto A
y:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		f = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	f = d
	goto f
J:
	aY = m.Env.PyObject_GetAttr(m, D, ag)
	a = m.M
	c = aY
	goto K
}
func Fn2940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, G, aB, n, H, w, I, x, J, aC, aD, y, K, z, L int32
	var o, aE, aF, aG, aH, aI, N, A, B, O, aJ, P, Q, C, h, i int32
	var aK, aL, aM, aN, R, S, d, D, aO, E, aP, j, T, U, aQ, aR int32
	var aS, V, e, W, p, X, aT, Y, aU, Z, aa, ab, ac, ad, ae, af int32
	var f, aV, ag, aW, ah, aX, aY, c, ai, aZ, a0, aj, ak, F, al, am int32
	var an, ao, q, ap, aq, g, r, ar, as, s, at, au, k, t, a1, a2 int32
	var a3, u, av, aw, v, ax, ay, az, l int32
	var a4 int64
	_, _ = aG, a3
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 112662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	az = m.G1
	Fn2373(m, az+112603, 413, az+2228)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 112662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+122397, b+32)
	a = m.M
	goto b
u:
	k = h + 2
	goto a
v:
	k = h + 3
	goto a
e:
	S = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[30])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aO, E, aP)
	a = m.M
	if j == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	e = j
n:
	W = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if W == -1 {
		goto x
	}
	if 1073741823 < p {
		goto o
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if W == 0 {
		goto y
	}
	aT = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[32])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Z == 0 {
		goto z
	}
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	if aa != 0 {
		f = aa
		goto f
	}
h:
	af = m.G1
	Fn2373(m, af+112603, 414, af+2228)
	a = m.M
A:
	g = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = g
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		l = g
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = g
	goto d
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto B
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto C
	}
	C = P
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 72 + C<<2
D:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		k = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto E
	}
	k = h + 1
	goto a
r:
	aH = m.G1
	aI = Fn2868(m, l3, H, b+56, b+72, l2, n, aH+112662)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto p
l:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aC = m.G1
	aD = Fn2868(m, l3, H, b+56, b+72, l2, n, aC+112662)
	a = m.M
	if aD < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto m
E:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto v
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto D
	}
	goto e
f:
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[32])))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ah == 0 {
		goto J
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, D, ag)
	a = m.M
	c = aX
K:
	if c == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto k
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		am = F
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto k
	}
	am = al
N:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if aj != 0 {
		q = aj
		goto O
	}
L:
	ao = m.G1
	Fn2373(m, ao+112603, 415, ao+2228)
	a = m.M
	q = 0
O:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		g = q
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		g = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	goto i
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto P
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, U, aR)
	a = m.M
	if aS == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	V = Fn2376(m, E)
	a = m.M
	if V == 0 {
		goto h
	}
	e = V
	goto n
z:
	ae = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	if ae != 0 {
		f = ae
		goto f
	}
	goto h
x:
	if 1073741823 < p {
		goto q
	}
	ac = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ad = m.G1
	Fn2373(m, ad+112603, 414, ad+2228)
	a = m.M
	goto A
y:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		f = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	f = d
	goto f
J:
	aY = m.Env.PyObject_GetAttr(m, D, ag)
	a = m.M
	c = aY
	goto K
}
func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, A, aL, B, C, J, D, K, aM, aN, L, aO, N, aP, O int32
	var l, P, aQ, Q, aR, R, n, aS, E, aT, F, S, G, T, aU, U int32
	var aV, aW, aX, V, aY, W, aZ, o, a0, a1, a2, f, g, X, p, H int32
	var I, Y, a3, Z, aa, d, a4, a5, ab, ac, ad, ae, c, af, ag, ah int32
	var ai, a6, h, a7, a8, a9, ba, bb, q, aj, ak, i, al, am, an, ao int32
	var ap, aq, e, r, ar, as, s, at, au, t, av, aw, u, ax, ay, az int32
	var v, bc, bd, be, w, aA, aB, x, aC, aD, y, aE, aF, z, aG, aH int32
	var aI, j int32
	var aJ, bf, bg, k int64
	_, _, _ = a2, a4, be
	aK = m.G0
	b = aK - 112
	m.G0 = b
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	A = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 690
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, o+122397, b)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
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
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aI = m.G1
	Fn2373(m, aI+665, 505, aI+2228)
	a = m.M
	j = 0
b:
	m.G0 = b + 112
	return j
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+122397, b+32)
	a = m.M
	goto e
c:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[41])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[42])))
	if Y < 1 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a3 != 40 {
		goto q
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[42]))) = aa
	d = *(*int32)(unsafe.Add(a, uint32(Z+905908+aa<<2)+uint32(_consts[48])))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	a4 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
y:
	a6 = m.G2
	h = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	q = Fn2885(m, a7, a6+1390, a8, c, a9, ba, bb)
	a = m.M
	if q == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = q
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = q
		goto r
	}
	e = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		j = e
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		j = e
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = e
	goto b
m:
	if l2 != 2 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	aU = m.G31
	U = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < U {
		goto B
	}
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(aV))) = U + 1
B:
	aW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = m.G30
	V = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < V {
		goto C
	}
	aY = m.G30
	*(*int32)(unsafe.Add(a, uint32(aY))) = V + 1
C:
	W = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	aZ = m.G31
	f = W
	g = aZ
	goto c
n:
	aM = m.G1
	aN = Fn2868(m, l3, l1+l2<<2, b+64, b+96, l2, B, aM+690)
	a = m.M
	if aN < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L != 0 {
		l = L
		goto D
	}
	aO = m.G31
	N = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < N {
		goto E
	}
	aP = m.G31
	*(*int32)(unsafe.Add(a, uint32(aP))) = N + 1
E:
	O = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	l = O
D:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P != 0 {
		n = P
		goto F
	}
	aQ = m.G30
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto G
	}
	aR = m.G30
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
G:
	R = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	n = R
F:
	if 1 < uint32(l2) {
		f = n
		g = l
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aS == 0 {
		az = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		f = n
		g = l
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aT == 0 {
		az = E
		goto p
	}
	f = n
	g = l
	goto c
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
r:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto d
i:
	al = m.G1
	Fn2373(m, al+665, 505, al+2228)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		e = 0
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto d
	}
	ap = i
	aq = ao
	goto r
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ab = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto u
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto i
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, A, aL, B, C, J, D, K, aM, aN, L, aO, N, aP, O int32
	var l, P, aQ, Q, aR, R, n, aS, E, aT, F, S, G, T, aU, U int32
	var aV, aW, aX, V, aY, W, aZ, o, a0, a1, a2, f, g, X, p, H int32
	var I, Y, a3, Z, aa, d, a4, a5, ab, ac, ad, ae, c, af, ag, ah int32
	var ai, a6, h, a7, a8, a9, ba, bb, q, aj, ak, i, al, am, an, ao int32
	var ap, aq, e, r, ar, as, s, at, au, t, av, aw, u, ax, ay, az int32
	var v, bc, bd, be, w, aA, aB, x, aC, aD, y, aE, aF, z, aG, aH int32
	var aI, j int32
	var aJ, bf, bg, k int64
	_, _, _ = a2, a4, be
	aK = m.G0
	b = aK - 112
	m.G0 = b
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	A = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 45404
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, o+122397, b)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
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
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aI = m.G1
	Fn2373(m, aI+45379, 524, aI+2228)
	a = m.M
	j = 0
b:
	m.G0 = b + 112
	return j
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 45404
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+122397, b+32)
	a = m.M
	goto e
c:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[52])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[53])))
	if Y < 1 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a3 != 40 {
		goto q
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[53]))) = aa
	d = *(*int32)(unsafe.Add(a, uint32(Z+905908+aa<<2)+uint32(_consts[57])))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	a4 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
y:
	a6 = m.G2
	h = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	q = Fn2885(m, a7, a6+1391, a8, c, a9, ba, bb)
	a = m.M
	if q == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = q
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = q
		goto r
	}
	e = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		j = e
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		j = e
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = e
	goto b
m:
	if l2 != 2 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	aU = m.G31
	U = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < U {
		goto B
	}
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(aV))) = U + 1
B:
	aW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = m.G30
	V = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < V {
		goto C
	}
	aY = m.G30
	*(*int32)(unsafe.Add(a, uint32(aY))) = V + 1
C:
	W = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	aZ = m.G31
	f = W
	g = aZ
	goto c
n:
	aM = m.G1
	aN = Fn2868(m, l3, l1+l2<<2, b+64, b+96, l2, B, aM+45404)
	a = m.M
	if aN < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L != 0 {
		l = L
		goto D
	}
	aO = m.G31
	N = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < N {
		goto E
	}
	aP = m.G31
	*(*int32)(unsafe.Add(a, uint32(aP))) = N + 1
E:
	O = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	l = O
D:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P != 0 {
		n = P
		goto F
	}
	aQ = m.G30
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto G
	}
	aR = m.G30
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
G:
	R = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	n = R
F:
	if 1 < uint32(l2) {
		f = n
		g = l
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aS == 0 {
		az = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		f = n
		g = l
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aT == 0 {
		az = E
		goto p
	}
	f = n
	g = l
	goto c
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
r:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto d
i:
	al = m.G1
	Fn2373(m, al+45379, 524, al+2228)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		e = 0
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto d
	}
	ap = i
	aq = ao
	goto r
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ab = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto u
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto i
}
func Fn3682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, C, aN, L, D, E, N, aO, aP, O, aQ, P, aR, Q, F int32
	var R, aS, k, S, G, T, l, U, H, aT, n, aU, aV, aW, o, V int32
	var W, I, X, aX, Y, aY, aZ, a0, p, Z, q, aa, a1, f, g, h int32
	var ab, r, J, ac, a2, ad, ae, e, a3, s, a4, a5, a6, t, af, ag int32
	var u, ah, ai, v, aj, ak, al, a7, am, an, ao, ap, c, aq, ar, as int32
	var at, a8, w, a9, ba, au, bb, x, av, aw, i, ax, ay, az, aA, aB int32
	var aC, d, y, aD, aE, z, aF, aG, A, aH, aI, B, aJ, aK, j int32
	var aL, bc, bd, K int64
	_, _, _ = aW, a3, a6
	aM = m.G0
	b = aM - 112
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	C = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bc = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 39093
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122975
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, s+122397, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	al = m.G1
	Fn3437(m, al+39017, 448, al+976)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		j = d
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		j = d
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = d
	goto c
o:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = aB
	goto a
k:
	ax = m.G1
	Fn3437(m, ax+39017, 448, ax+976)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto a
	}
	aB = aA
	aC = i
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
w:
	a8 = m.G2
	w = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	au = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	x = Fn3643(m, a9, a8+2105, ba, c, au, au, bb)
	a = m.M
	if x == 0 {
		i = c
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = x
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = x
		aC = c
		goto o
	}
	d = x
	goto a
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	am = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if am != 0 {
		c = am
		goto p
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		i = an
		goto k
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	i = ap
	goto k
l:
	ab = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[62])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	if ac < 1 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a2 != 28 {
		goto q
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[63]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+914116+ae<<2)+2240))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = K
	a3 = m.Env.PyObject_Init(m, e, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto p
m:
	if l2 != 1 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	aX = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < Y {
		goto y
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = Y + 1
y:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[61])))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	q = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	a1 = m.G5
	f = a1
	g = q
	h = p
	goto l
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
n:
	aO = m.G1
	aP = Fn3632(m, l3, l1+l2<<2, b+64, b+96, l2, D, aO+39093)
	a = m.M
	if aP < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O != 0 {
		F = O
		goto B
	}
	aQ = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < P {
		goto C
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = P + 1
C:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	F = Q
B:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		G = R
		goto D
	}
	aS = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[61])))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	G = k
D:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T != 0 {
		H = T
		goto F
	}
	l = *(*int32)(unsafe.Add(a, uint32(L)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	H = l
F:
	if l2 != 0 {
		f = F
		g = H
		h = G
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aT != 0 {
		f = F
		g = H
		h = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 39093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122975
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, n+122397, b+32)
	a = m.M
	goto d
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto n
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, D, aV, N, E, F, O, aW, aX, f, o, P, G, Q, aY int32
	var R, aZ, S, H, T, a0, p, U, I, V, a1, W, a2, X, J, Y int32
	var K, Z, aa, L, q, a3, ab, a4, a5, a6, r, ac, a7, ad, a8, ae int32
	var a9, g, ba, af, ag, bb, bc, bd, ah, ai, s, aj, ak, t, al, am int32
	var u, an, ao, ap, h, i, j, k, aq, v, ar, be, as, at, d, bf int32
	var bg, au, av, aw, ax, c, ay, az, aA, aB, bh, w, bi, bj, aC, bk int32
	var x, aD, aE, l, aF, aG, aH, aI, aJ, aK, e, y, aL, aM, z, aN int32
	var aO, A, aP, aQ, B, aR, aS, n int32
	var aT, bl, bm, C int64
	_, _ = bd, bf
	aU = m.G0
	b = aU - 80
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	D = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	bl = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E <= -1 {
		goto a
	}
	if E == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 15411
	ba = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	if -1 < l2 {
		goto t
	}
	af = g + 7131
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if -1 < l2 {
		goto v
	}
	ag = g + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, g+122397, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	ap = m.G1
	Fn3437(m, ap+15338, 484, ap+976)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
g:
	aq = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[72])))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[73])))
	if ar < 1 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if be != 36 {
		goto o
	}
	as = m.G1
	at = ar + -1
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73]))) = at
	d = *(*int32)(unsafe.Add(a, uint32(as+914116+at<<2)+2276))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	bf = m.Env.PyObject_Init(m, d, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
B:
	bh = m.G2
	w = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75])))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	x = Fn3643(m, bi, bh+2106, bj, c, aC, aC, bk)
	a = m.M
	if x == 0 {
		l = c
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		e = x
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE == 0 {
		aJ = c
		aK = x
		goto p
	}
	e = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		n = e
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		n = e
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	n = e
	goto b
C:
	if f == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
m:
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		goto s
	}
n:
	aW = m.G1
	aX = Fn3632(m, l3, l1+l2<<2, b+32, b+64, l2, E, aW+15411)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX < 0 {
		goto C
	}
	if f != 0 {
		G = f
		goto F
	}
	o = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	G = o
F:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q != 0 {
		H = Q
		goto H
	}
	aY = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < R {
		goto I
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	H = S
H:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T != 0 {
		I = T
		goto J
	}
	a0 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[71])))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	I = p
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V != 0 {
		h = V
		i = H
		j = I
		k = G
		goto g
	}
	a1 = m.G30
	W = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < W {
		goto L
	}
	a2 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a2))) = W + 1
L:
	X = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	h = X
	i = H
	j = I
	k = G
	goto g
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	a3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ab {
		goto N
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ab + 1
N:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[71])))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	a7 = m.G30
	ad = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ad {
		goto P
	}
	a8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a8))) = ad + 1
P:
	ae = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	a9 = m.G5
	h = ae
	i = a9
	j = r
	k = q
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
	q = L
	goto l
D:
	K = *(*int32)(unsafe.Add(a, uint32(N)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		q = K
		goto l
	}
	aa = Z
	L = K
	goto q
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if Y < 1073741824 {
		aa = Y
		L = J
		goto q
	}
	q = J
	goto l
t:
	af = g + 6181
	goto u
v:
	ag = g + 122975
	goto w
p:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	e = aK
	goto c
h:
	aF = m.G1
	Fn3437(m, aF+15338, 484, aF+976)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		e = 0
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	aI = 0
	if aH != 0 {
		e = aI
		goto c
	}
	aJ = l
	aK = aI
	goto p
o:
	bg = *(*int32)(unsafe.Add(a, uint32(v)+152))
	au = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if au != 0 {
		c = au
		goto x
	}
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		l = av
		goto h
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	l = ax
	goto h
}
func Fn4331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aF, b, aG, v, w, E, aH, aI, h, q, aJ, aK, aL, r, F int32
	var d, aM, G, aN, H, aO, s, aP, aQ, aR, I, J, aS, i, K, L int32
	var aT, N, aU, x, aV, l, O, P, aW, aX, aY, Q, f, aZ, a0, y int32
	var z, R, S, T, U, V, n, j, W, X, c, Y, Z, aa, ab, A int32
	var ac, a1, ad, a2, ae, a3, a4, k, a5, a6, g, af, ag, ah, ai, aj int32
	var ak, a7, al, a8, am, a9, ba, an, t, ao, bb, ap, bc, aq, bd, be int32
	var B, ar, as, at, au, C, av, aw, ax, ay, az, aA, e, aB, o, u int32
	var aC, aD, aE, p int32
	var bf int64
	_, _ = aL, aR
	D = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aG = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == D {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 36854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122975
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+122397, b)
	a = m.M
b:
	aE = m.G1
	Fn3995(m, aE+36802, 664, aE+2258)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
i:
	if i != 0 {
		goto u
	}
	e = 666
a:
	aB = m.G1
	Fn3995(m, aB+36802, e, aB+2258)
	a = m.M
	o = 0
v:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = o
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		p = o
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = o
	goto c
w:
	aS = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	i = aS
	goto i
x:
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	aM = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[77])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if H == 0 {
		goto w
	}
	aO = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	i = aO
	goto i
g:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	d = r
	goto d
h:
	aH = m.G1
	aI = Fn4207(m, l3, l1+l2<<2, b+56, b+52, l2, v, aH+36854)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI < 0 {
		goto x
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 36854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122975
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+122397, b+32)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto h
u:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aT = m.G5
	if i != aT {
		goto e
	}
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, x, aV)
	a = m.M
	if l == 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		f = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	f = l
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = m.G43
	if aZ == a0 {
		goto B
	}
	V = b + 60
	n = f
	j = 0
	W = -2147483648
C:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = Fn3987(m, n, V, W)
	a = m.M
	if j == X {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	A = 667
	if c == 0 {
		e = A
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
D:
	a1 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[80])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ae == 0 {
		goto E
	}
	a3 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	k = a3
F:
	if k == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if g == 0 {
		e = A
		goto a
	}
	a7 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[77])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if am == 0 {
		goto H
	}
	a9 = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, d, al, g)
	a = m.M
	an = a9
I:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if an < 0 {
		goto J
	}
	if 1073741823 < t {
		goto e
	}
	ao = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	bb = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[77])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if aq == 0 {
		goto K
	}
	bd = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	B = bd
L:
	if B != 0 {
		o = B
		goto v
	}
	e = 671
	goto a
p:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = aA
	goto a
G:
	at = 668
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		e = at
		goto a
	}
	C = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		aw = C
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		e = at
		goto a
	}
	aw = av
M:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = 668
	if ax != 0 {
		e = ay
		goto a
	}
	az = c
	aA = ay
	goto p
J:
	if 1073741823 < t {
		e = A
		goto a
	}
	ar = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	as = 667
	if ar == 0 {
		az = g
		aA = as
		goto p
	}
	e = as
	goto a
A:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto q
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY != 0 {
		goto N
	}
	e = 667
	goto a
q:
	Q = Fn3998(m, x)
	a = m.M
	if Q != 0 {
		f = Q
		goto k
	}
	e = 667
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
B:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto r
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	V = b + 56
	n = y
	j = z
	W = 1
	goto C
E:
	a4 = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	k = a4
	goto F
H:
	ba = m.Env.PyObject_SetAttr(m, d, al, g)
	a = m.M
	an = ba
	goto I
K:
	be = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	B = be
	goto L
}
func Fn4876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aD, b, aE, B, C, Q, aF, aG, j, t, aH, aI, aJ, u, R int32
	var e, aK, S, aL, T, aM, v, aN, aO, aP, U, V, aQ, g, q, aR int32
	var W, aS, X, aT, aU, c, D, Y, Z, E, aV, aa, ab, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, w, F, a7, G, x, ac, d, a8 int32
	var ad, a9, ae, ba, bb, k, af, bc, y, bd, be, bf, ag, f, ah, ai int32
	var bg, aj, bh, ak, bi, bj, h, bk, z, bl, bm, bn, al, i, am, an int32
	var H, bo, bp, bq, ao, br, bs, bt, I, J, K, L, ap, aq, ar, N int32
	var O, as, at, au, av, aw, ax, ay, l, n, o, p, az, r, A, aA int32
	var aB, aC, s int32
	var bu int64
	_, _ = aJ, aP
	P = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aE = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == P {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122975
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+122397, b)
	a = m.M
a:
	aC = m.G1
	Fn4778(m, aC+105412, 45, aC+2419)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
h:
	q = 0
	if g == q {
		l = q
		n = q
		o = q
		p = q
		goto b
	}
	aR = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[84])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if X == 0 {
		goto v
	}
	aT = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = aT
w:
	if c != 0 {
		goto x
	}
	D = 0
	l = D
	n = D
	o = D
	p = g
b:
	Fn4765(m, p)
	a = m.M
	Fn4765(m, n)
	a = m.M
	Fn4765(m, l)
	a = m.M
	Fn4765(m, o)
	a = m.M
	az = m.G1
	Fn4778(m, az+105412, 46, az+2419)
	a = m.M
	r = q
y:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		s = r
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
z:
	aQ = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	g = aQ
	goto h
A:
	if j == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[83])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto z
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	g = aM
	goto h
f:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	e = u
	goto d
g:
	aF = m.G1
	aG = Fn4864(m, l3, l1+l2<<2, b+64, b+60, l2, B, aF+106022)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto d
	}
	if j != 0 {
		e = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+122397, b+32)
	a = m.M
	goto a
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto g
v:
	aU = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = aU
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G17
	if E != aV {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa <= 1073741823 {
		goto E
	}
	d = c
e:
	a8 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[86])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto F
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	k = ba
G:
	if k != 0 {
		goto H
	}
	af = 0
	N = af
	O = af
j:
	l = N
	n = 0
	o = O
	p = d
	goto b
k:
	if 1073741823 < G {
		d = x
		goto e
	}
	ac = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		d = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	goto e
D:
	aW = m.G36
	if E != aW {
		goto I
	}
	aX = m.G36
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = aZ
l:
	if w != 0 {
		goto J
	}
	F = 0
	l = F
	n = c
	o = F
	p = F
	goto b
E:
	ab = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	G = ab
	x = c
	goto k
I:
	a0 = m.G35
	if E == a0 {
		a1 = m.G35
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
		a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = a3
		goto l
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	a6 = m.Env.PyObject_Format(m, c, a5)
	a = m.M
	w = a6
	goto l
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a7
	x = w
	goto k
F:
	bb = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	k = bb
	goto G
m:
	ay = 0
	l = ay
	n = k
	o = ay
	p = d
	goto b
K:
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
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	r = ar
	goto y
H:
	bc = m.G1
	y = m.Env.PyObject_Repr(m, k)
	a = m.M
	if y == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[85])))
	be = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bf = m.G17
	if be == bf {
		f = y
		goto L
	}
	ag = Fn4877(m, y, bd)
	a = m.M
	if ag == 0 {
		goto m
	}
	f = ag
L:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[87])))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto M
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	h = bi
N:
	if h != 0 {
		goto O
	}
	N = f
	O = 0
	goto j
M:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	h = bj
	goto N
O:
	bk = m.G1
	z = m.Env.PyObject_Repr(m, h)
	a = m.M
	if z == 0 {
		l = f
		n = h
		o = 0
		p = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[85])))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = m.G17
	if bm == bn {
		i = z
		goto r
	}
	al = Fn4877(m, z, bl)
	a = m.M
	if al != 0 {
		i = al
		goto r
	}
	l = f
	n = h
	o = 0
	p = d
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	H = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = 25
	J = 31
	K = 2
	L = 7
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ar = Fn4865(m, b+64, 6, br+bs+bt+12, ao<<(uint(I)%32)>>(uint(J)%32)+int32(uint32(ao)>>(uint(K)%32))&L|(ap<<(uint(I)%32)>>(uint(J)%32)+int32(uint32(ap)>>(uint(K)%32))&L)|(aq<<(uint(I)%32)>>(uint(J)%32)+int32(uint32(aq)>>(uint(K)%32))&L))
	a = m.M
	if ar != 0 {
		goto K
	}
	N = f
	O = i
	goto j
}
func Fn6056(m *base.Module) int32 {
	a := m.M
	var Q, b, v, c, e, R, S, T, U, V, W, X, Y, Z, w, f int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, x, g, aj, ak, al, am, an int32
	var ao, ap, aq, ar, y, q, as, at, au, av, aw, z, l, ax, ay, az int32
	var aA, aB, aC, A, d, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, B int32
	var h, aN, aO, aP, aQ, aR, aS, aT, aU, aV, C, i, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, D, r, a5, a6, a7, a8, a9, E, n, ba, bb int32
	var bc, bd, be, bf, F, o, bg, bh, bi, bj, bk, bl, G, p, bm, bn int32
	var bo, bp, bq, br, H, k, bs, bt, bu, bv, bw, bx, by, bz, I, j int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, J, K, L, t, N, u, O int32
	var P, s int32
	var bJ int64
	Q = m.G0
	b = Q - 96
	m.G0 = b
	v = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		s = v
		goto b
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	w = Fn6075(m, b+60, b+64, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	x = Fn6075(m, b+56, b+64, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	y = Fn6075(m, b+52, b+64, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))) = y
	if y == 0 {
		goto a
	}
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	z = Fn6075(m, b+48, b+64, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109]))) = z
	if z == 0 {
		goto a
	}
	l = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	bJ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bJ
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	A = Fn6075(m, b+44, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	B = Fn6075(m, b+40, b+64, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125]))) = B
	if B == 0 {
		goto a
	}
	h = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	C = Fn6075(m, b+36, b+64, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))) = C
	if C == 0 {
		goto a
	}
	i = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	D = Fn6075(m, b+32, b+64, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	E = Fn6075(m, b+28, b+64, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139]))) = E
	if E == 0 {
		goto a
	}
	n = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	F = Fn6075(m, b+24, b+64, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	G = Fn6075(m, b+20, b+64, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146]))) = G
	if G == 0 {
		goto a
	}
	p = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	H = Fn6075(m, b+16, b+64, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151]))) = H
	if H == 0 {
		goto a
	}
	k = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	I = Fn6075(m, b+12, b+64, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156]))) = I
	if I == 0 {
		goto a
	}
	j = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	J = Fn6075(m, b+8, b+64, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161]))) = J
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		s = 0
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	t = 0
	if L == t {
		P = t
		goto c
	}
	s = t
b:
	m.G0 = b + 96
	return s
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = P
	goto b
a:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		s = v
		goto b
	}
	u = -1
	O = N + u
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		s = u
		goto b
	}
	P = u
	goto c
}
func Fn6529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aP, b, K, L, c, N, A, B, O, C, P, Q, R, aQ, aR int32
	var S, aS, T, aT, U, n, V, D, E, W, aU, X, Y, F, f, g int32
	var aV, aW, aX, aY, Z, G, aa, H, ab, aZ, ac, a0, ad, h, ae, o int32
	var I, J, af, a1, ag, ah, p, a2, q, a3, a4, a5, a6, ai, aj, ak int32
	var al, d, am, an, ao, ap, a7, i, a8, a9, ba, bb, bc, r, aq, ar int32
	var j, as, at, au, av, aw, ax, e, s, ay, az, t, aA, aB, u, aC int32
	var aD, aE, aF, k, v, bd, be, bf, w, aG, aH, x, aI, aJ, y, aK int32
	var aL, aM, aN, aO, l int32
	var bg, bh int64
	_, _, _ = a2, a5, bf
	z = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = 2
	if K < l2 {
		goto r
	}
	L = K
s:
	c = m.Env.PyTuple_FromArray(m, l1+8, L+-2)
	a = m.M
	if c == 0 {
		l = z
		goto b
	}
	N = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto m
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
t:
	Q = 2
	if l2 < Q {
		goto x
	}
	R = Q
y:
	aQ = m.G1
	aR = Fn6475(m, l3, l1+l2<<2, b+64, b+80, R, A, aQ+91335)
	a = m.M
	if aR < 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		n = S
		goto z
	}
	aS = m.G30
	T = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < T {
		goto A
	}
	aT = m.G30
	*(*int32)(unsafe.Add(a, uint32(aT))) = T + 1
A:
	U = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	n = U
z:
	if 1 < l2 {
		h = n
		goto c
	}
	V = (2 - l2) & 3
	if V == 0 {
		F = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = l2
	W = V
C:
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if aU == 0 {
		k = E
		goto d
	}
	X = E + 1
	Y = W + -1
	if Y != 0 {
		D = D + 4
		E = X
		W = Y
		goto C
	}
	F = X
B:
	if uint32(l2+1) < 3 {
		h = n
		goto c
	}
	f = b + 80 + F<<2
	g = F
D:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV == 0 {
		k = g
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aW != 0 {
		goto E
	}
	k = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 91335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+122397, b+32)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aO = m.G1
	Fn6319(m, aO+91302, 365, aO+2662)
	a = m.M
	l = z
b:
	m.G0 = b + 96
	return l
r:
	L = l2
	goto s
F:
	k = g + 2
	goto d
G:
	k = g + 3
	goto d
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aE {
		l = e
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = e
	goto b
o:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	e = ax
	goto a
k:
	as = m.G1
	Fn6319(m, as+91302, 365, as+2662)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		e = 0
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	av = 0
	if au != 0 {
		e = av
		goto a
	}
	aw = j
	ax = av
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = J
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ao + 1
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
K:
	a7 = m.G2
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	r = Fn6493(m, a8, a7+3996, a9, d, ba, bb, bc)
	a = m.M
	if r == 0 {
		j = d
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		e = r
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar == 0 {
		aw = d
		ax = r
		goto o
	}
	e = r
	goto a
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ai = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ai != 0 {
		d = ai
		goto p
	}
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		j = aj
		goto k
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	j = al
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 91335
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, q+122397, b)
	a = m.M
	goto e
c:
	ae = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[169])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[170])))
	if af < 1 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a1 != 92 {
		goto q
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[170]))) = ah
	p = *(*int32)(unsafe.Add(a, uint32(ag+933348+ah<<2)+2040))
	base.MemoryFill(m, p, int32(0), int32(92))
	a2 = m.Env.PyObject_Init(m, p, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	d = p
	goto p
l:
	if l2 < 2 {
		goto L
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	aZ = m.G30
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ac {
		goto O
	}
	a0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a0))) = ac + 1
O:
	ad = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	h = ad
	goto c
x:
	R = l2
	goto y
E:
	aX = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aX == 0 {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aY == 0 {
		goto G
	}
	Z = g + 4
	if Z != 2 {
		f = f + 16
		g = Z
		goto D
	}
	h = n
	goto c
}
func Fn9443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aK, b, d, aL, aM, F, aN, aO, aP, f, G, y, H, e, z int32
	var I, aQ, J, A, K, aR, L, N, aS, B, aT, n, O, P, aU, aV int32
	var aW, Q, g, aX, R, aY, S, aZ, a0, j, T, U, a1, a2, a3, a4 int32
	var k, V, a5, a6, o, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, a7, t, ai, aj, ak, h, a8, a9, ba, bb, al, am, bc, an, bd int32
	var u, be, bf, bg, ao, i, ap, bh, bi, bj, aq, p, ar, as, at, bk int32
	var bl, q, au, av, v, C, aw, ax, D, ay, bm, az, l, r, s, aA int32
	var aB, aC, aD, aE, aF, w, x, aG, aH, c, bn, aI, bo, aJ int32
	E = 0
	aK = m.G0
	b = aK - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto w
	case 1:
		goto x
	default:
		aJ = E
	}
y:
	m.G0 = b + 48
	return aJ
h:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJ = bo
	goto y
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	goto h
a:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bn == 0 {
		goto c
	}
	aI = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, aI+47058, c, aI+918)
	a = m.M
	goto c
i:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		c = w
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		c = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = w
	goto a
b:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if l == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if s == 0 {
		c = r
		goto a
	}
	w = r
	x = s
	goto i
k:
	l = 0
	r = 1534
	s = y
	goto b
l:
	if am != 0 {
		goto z
	}
	bc = m.G1
	an = 1537
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = m.Env.PyObject_Repr(m, bd)
	a = m.M
	if u == 0 {
		c = an
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[175])))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bg = m.G17
	if bf == bg {
		i = u
		goto A
	}
	ao = Fn9299(m, u, be)
	a = m.M
	if ao == 0 {
		c = an
		goto a
	}
	i = ao
A:
	ap = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = Fn9300(m, b+16, 3, bj+33, aq<<25>>31+int32(uint32(aq)>>2)&7)
	a = m.M
	if p != 0 {
		goto B
	}
	w = 1537
	x = i
	goto i
C:
	l = 0
	r = H
	s = j
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	a8 = m.G31
	if h == a8 {
		goto m
	}
	a9 = m.G30
	if h == a9 {
		goto m
	}
	ba = m.G5
	if h != ba {
		goto D
	}
m:
	bb = m.G31
	am = base.B2i32(h == bb)
	goto l
x:
	if l2 != 0 {
		goto E
	}
	c = 1533
	goto a
w:
	aM = m.G5
	if l2 == aM {
		goto F
	}
	F = 1532
	if l2 == 0 {
		c = F
		goto a
	}
	aN = m.G1
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+77816)
	a = m.M
	c = F
	goto a
F:
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
G:
	y = 0
	H = 1533
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		l = 0
		r = H
		s = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		J = z
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = aQ
H:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		L = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = aR
I:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	N = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[171])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[172])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if n == 0 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		g = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	g = n
n:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[173])))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if S == 0 {
		goto K
	}
	aZ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, g, R)
	a = m.M
	j = aZ
L:
	if j != 0 {
		goto M
	}
	l = g
	r = 1534
	s = y
	goto b
J:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto N
	}
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, P, aV)
	a = m.M
	if aW == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Q = Fn8967(m, B)
	a = m.M
	if Q == 0 {
		goto k
	}
	g = Q
	goto n
K:
	a0 = m.Env.PyObject_GetAttr(m, g, R)
	a = m.M
	j = a0
	goto L
M:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	a4 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[174])))
	if k == 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
O:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[178])))
	o = m.Env.PyObject_VectorcallMethod(m, a6, b+16, int32(-2147483646), k)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	ae = 1533
	if o == 0 {
		c = ae
		goto a
	}
	af = Fn9287(m, l0, o, b+44)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if af == 1 {
		goto P
	}
	if af != 0 {
		c = ae
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	h = a7
	goto f
P:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ak {
		h = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + 1
	h = l2
	goto f
D:
	al = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= al {
		am = al
		goto l
	}
	c = 1536
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		az = D
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ay + 1
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = bm
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	goto c
B:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	bk = m.G67
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	q = Fn8957(m, bl, b+12, -2147483647, at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	v = 1537
	if q == 0 {
		c = v
		goto a
	}
	C = 0
	Fn8996(m, q, C, C, C)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		c = v
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = v
	goto a
}
func Fn9747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aB, b, H, n, I, u, J, v, K, w, L, x, aC, aD, y int32
	var N, z, O, A, P, o, aE, aF, aG, B, aH, aI, Q, R, C, D int32
	var aJ, E, F, e, f, aK, aL, aM, aN, S, c, T, i, j, aO, U int32
	var aP, V, aQ, aR, d, aS, W, aT, X, aU, aV, g, Y, Z, aW, aX int32
	var p, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, h int32
	var ao, ap, aq, ar, as, at, k, q, aY, aZ, a0, r, au, av, s, aw int32
	var ax, t, ay, az, aA, l int32
	var a1, a2 int64
	_, _ = aG, a0
	G = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	H = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	if l3 == G {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86752
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+122397, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aA = m.G1
	Fn9575(m, aA+86704, 238, aA+1036)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86752
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30144
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+122397, b+32)
	a = m.M
	goto c
y:
	k = f + 2
	goto a
z:
	k = f + 3
	goto a
A:
	k = l2 + D
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
B:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[181])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if V == 0 {
		goto C
	}
	aQ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	d = aQ
D:
	if d == 0 {
		goto m
	}
	aS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[182])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if X == 0 {
		goto E
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	g = aU
F:
	if g == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, aX, b+80, int32(-2147483644), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if p == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		h = ag
		goto r
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	h = ai
r:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if j == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		l = h
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		l = h
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = h
	goto e
t:
	Q = 3
	R = l2 & Q
	if R == Q {
		F = l2
		goto G
	}
	C = b + 64 + l2<<2
	D = 0
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == 0 {
		goto A
	}
	E = D + 1
	if R^E != 3 {
		C = C + 4
		D = E
		goto H
	}
	F = l2 + E
G:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 64 + F<<2
	f = F
I:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK == 0 {
		k = f
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aL != 0 {
		goto J
	}
	k = f + 1
	goto a
v:
	B = 0
	aH = m.G1
	aI = Fn9685(m, l3, I, b+80, B, b+64, l2, n, aH+86752, B)
	a = m.M
	if aI < B {
		goto c
	}
	goto t
j:
	if l2 != 3 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = 0
	aC = m.G1
	aD = Fn9685(m, l3, I, b+80, x, b+64, l2, n, aC+86752, x)
	a = m.M
	if aD < x {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	goto k
w:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto l
J:
	aM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aN == 0 {
		goto z
	}
	S = f + 4
	if S != 3 {
		e = e + 16
		f = S
		goto I
	}
	goto f
C:
	aR = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	d = aR
	goto D
b:
	an = m.G1
	Fn9575(m, an+86704, 239, an+1036)
	a = m.M
	h = 0
	goto r
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
E:
	aV = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	g = aV
	goto F
}
func Fn9903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aB, b, aC, A, B, H, aD, aE, h, s, aF, aG, aH, t, I int32
	var u, J, aI, C, aJ, n, K, v, aK, aL, aM, L, N, O, aN, aO int32
	var aP, P, Q, d, aQ, R, aR, S, aS, aT, f, w, T, aU, aV, D int32
	var E, U, V, W, X, j, o, Y, Z, c, aa, ab, ac, ad, aW, aX int32
	var aY, aZ, ae, af, ag, ah, i, ai, a0, a1, a2, a3, aj, a4, a5, ak int32
	var k, al, a6, F, a7, p, am, an, a8, a9, ba, ao, x, y, ap, aq int32
	var ar, as, g, at, l, au, av, aw, ax, bb, bc, q, ay, e, z, az int32
	var aA, r int32
	var bd int64
	_, _ = aH, aM
	G = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aC = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == G {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 49696
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122975
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+122397, b)
	a = m.M
c:
	Q = m.G1
	Fn9856(m, Q+49677, 30, Q+1890)
	a = m.M
	r = 0
d:
	m.G0 = b + 64
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = e
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		r = e
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = e
	goto d
e:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	bb = m.G30
	bc = m.G31
	if k == l {
		goto x
	}
	q = bb
y:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		e = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ay + 1
	e = q
	goto b
a:
	at = m.G1
	Fn9856(m, at+49677, g, at+1890)
	a = m.M
	e = 0
	goto b
f:
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[187])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if S == 0 {
		goto z
	}
	aS = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	f = aS
A:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto B
	}
	if 1073741823 < w {
		goto m
	}
	T = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = m.G43
	if aU == aV {
		goto C
	}
	j = 0
	o = f
	Y = b + 60
	Z = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = Fn9854(m, o, Y, Z)
	a = m.M
	if j == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if c != 0 {
		goto E
	}
	g = 31
	goto a
F:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto o
	}
	aN = m.G11
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, O, aO)
	a = m.M
	if aP != 0 {
		goto G
	}
	g = 31
	goto a
H:
	if h == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
h:
	J = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[185])))
	C = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[186])))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aI, C, aJ)
	a = m.M
	if n == 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		d = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	d = n
	goto f
i:
	if l2 != 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	u = t
	goto h
j:
	aD = m.G1
	aE = Fn9897(m, l3, l1+l2<<2, b+56, b+52, l2, A, aD+49696)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < 0 {
		goto H
	}
	if l2 != 0 {
		u = h
		goto h
	}
	if h != 0 {
		u = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 49696
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+122397, b+32)
	a = m.M
	goto c
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
o:
	P = Fn9862(m, C)
	a = m.M
	if P != 0 {
		d = P
		goto f
	}
	g = 31
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
z:
	aT = m.Env.PyObject_GetAttr(m, d, R)
	a = m.M
	f = aT
	goto A
p:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	g = ar
	goto a
q:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		g = x
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	if aq != 0 {
		g = x
		goto a
	}
	ar = x
	as = y
	goto p
r:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != 0 {
		goto K
	}
	if 1073741823 < i {
		goto s
	}
	ai = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[188])))
	a2 = m.Env.PyObject_GetOptionalAttr(m, u, a1, b+56)
	a = m.M
	if a2 != 0 {
		goto L
	}
	a3 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < aj {
		goto M
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = aj + 1
M:
	a5 = m.G5
	k = a5
N:
	al = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[185])))
	F = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[188])))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a6, F, a7)
	a = m.M
	if p == 0 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		l = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	l = p
	goto e
B:
	if w <= 1073741823 {
		goto P
	}
	g = 31
	goto a
C:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	j = E
	o = D
	Y = b + 56
	Z = 2
	goto D
E:
	aW = m.G31
	if c == aW {
		goto u
	}
	aX = m.G30
	if c == aX {
		goto u
	}
	aY = m.G5
	if c != aY {
		goto S
	}
u:
	aZ = m.G31
	ah = base.B2i32(c == aZ)
	goto r
S:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ae {
		ah = ae
		goto r
	}
	x = 31
	y = c
	goto q
P:
	af = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	ag = 31
	if af != 0 {
		g = ag
		goto a
	}
	ar = ag
	as = d
	goto p
K:
	if 1073741823 < i {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		e = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto b
L:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		k = ak
		goto N
	}
	g = 32
	goto a
O:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto T
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, an, a9)
	a = m.M
	if ba == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ao = Fn9862(m, F)
	a = m.M
	if ao != 0 {
		l = ao
		goto e
	}
U:
	x = 32
	y = k
	goto q
x:
	q = bc
	goto y
}
func Fn10570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, o, J, x, K, y, L, aI, aJ, z, N, A, O int32
	var p, aK, aL, aM, aN, aO, P, B, C, Q, aP, R, S, D, f, g int32
	var aQ, aR, aS, aT, T, U, E, aU, F, aV, j, V, W, aW, aX, aY int32
	var X, c, aZ, Y, a0, Z, a1, a2, d, q, aa, a3, a4, G, H, ab int32
	var ac, ad, ae, k, af, h, ag, ah, e, ai, aj, ak, al, a5, am, a6 int32
	var an, a7, a8, ao, r, ap, aq, ar, as, at, au, av, aw, i, s, ax int32
	var ay, t, az, aA, l, u, a9, ba, bb, v, aB, aC, w, aD, aE, aF int32
	var n int32
	var bc int64
	_, _ = aM, bb
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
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
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 12088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+122397, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aF = m.G1
	Fn10459(m, aF+12067, 60, aF+1733)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 12088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+122397, b+32)
	a = m.M
	goto c
w:
	l = f + 2
	goto b
x:
	l = f + 3
	goto b
f:
	U = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[192])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if j == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		c = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	c = j
l:
	aZ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[193])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if Z == 0 {
		goto z
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	d = a1
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto B
	}
	if 1073741823 < q {
		goto m
	}
	aa = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G43
	if a3 == a4 {
		goto C
	}
	k = d
	af = b + 60
	h = 0
	ag = -2147483648
D:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn10456(m, k, af, ag)
	a = m.M
	if h == ah {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if e == 0 {
		goto a
	}
	a5 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[194])))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if an == 0 {
		goto E
	}
	a7 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, E, am, e)
	a = m.M
	ao = a7
F:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao < 0 {
		goto G
	}
	if 1073741823 < r {
		goto o
	}
	ap = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		i = aq
		goto p
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	i = as
p:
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
		n = i
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		n = i
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = i
	goto e
q:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	Q = P
I:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == 0 {
		l = B
		goto b
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto I
	}
	D = R
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = D
	g = b + 72 + D<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ == 0 {
		l = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aR != 0 {
		goto K
	}
	l = f + 1
	goto b
t:
	aN = m.G1
	aO = Fn10565(m, l3, J, b+56, b+72, l2, o, aN+12088)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aI = m.G1
	aJ = Fn10565(m, l3, J, b+56, b+72, l2, o, aI+12088)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aS == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aT == 0 {
		goto x
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto J
	}
	goto f
a:
	aw = m.G1
	Fn10459(m, aw+12067, 61, aw+1733)
	a = m.M
	i = 0
	goto p
y:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto P
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, W, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	X = Fn10462(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto l
z:
	a2 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	d = a2
	goto A
r:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto a
B:
	if 1073741823 < q {
		goto a
	}
	au = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto a
	}
	av = c
	goto r
C:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	k = G
	af = b + 56
	h = H
	ag = 1
	goto D
E:
	a8 = m.Env.PyObject_SetAttr(m, E, am, e)
	a = m.M
	ao = a8
	goto F
G:
	if 1073741823 < r {
		goto a
	}
	at = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at == 0 {
		av = e
		goto r
	}
	goto a
	goto a
}
func Fn10611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aH, b, I, J, x, y, K, z, L, A, N, aI, aJ, O, j int32
	var P, k, aK, B, aL, l, Q, C, D, R, E, S, n, T, g, aM int32
	var U, V, aN, aO, aP, c, aQ, F, W, aR, X, aS, Y, aT, aU, d int32
	var aV, aW, G, H, Z, aa, ab, ac, ad, e, h, ae, o, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, f, p, at, au, q int32
	var av, aw, r, ax, ay, az, s, aX, aY, aZ, t, aA, aB, u, aC, aD int32
	var v, aE, aF, aG, i int32
	var a0, a1 int64
	_, _, _ = aM, aP, aZ
	w = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == w {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5732
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30144
	aM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	U = g + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto z
	}
	V = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, g+122397, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aG = m.G1
	Fn10459(m, aG+5647, 292, aG+1733)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 5732
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30144
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+122397, b+32)
	a = m.M
	goto e
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
B:
	aR = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[194])))
	aS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if Y == 0 {
		goto C
	}
	aT = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, F, X)
	a = m.M
	d = aT
D:
	if d == 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G43
	if aV == aW {
		goto F
	}
	ad = b + 68
	e = 0
	h = c
	ae = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	o = Fn10456(m, h, ad, ae)
	a = m.M
	if e == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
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
	if o == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		f = an
		goto s
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	f = ap
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		i = f
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		i = f
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = f
	goto c
k:
	switch l2 + -2 {
	case 0:
		C = w
		goto t
	case 1:
		goto H
	default:
		goto w
	}
l:
	aI = m.G1
	aJ = Fn10565(m, l3, l1+l2<<2, b+64, b+80, l2, x, aI+5732)
	a = m.M
	if aJ < 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O != 0 {
		k = O
		goto I
	}
	j = *(*int32)(unsafe.Add(a, uint32(J)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	k = j
I:
	if 1 < uint32(l2) {
		c = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		az = l2
		goto o
	}
	B = l2 + 1
	if B == 2 {
		c = k
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aL == 0 {
		az = B
		goto o
	}
	c = k
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		c = C
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(J)+8))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	c = n
	goto a
H:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	C = l
	goto t
x:
	U = g + 7131
	goto y
z:
	V = 2
	goto A
C:
	aU = m.Env.PyObject_GetAttr(m, F, X)
	a = m.M
	d = aU
	goto D
d:
	as = m.G1
	Fn10459(m, as+5647, 293, as+1733)
	a = m.M
	f = 0
	goto s
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
F:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
R:
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ad = b + 64
	e = H
	h = G
	ae = 3
	goto G
}
func Fn12331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aK, b, I, v, w, J, x, K, y, L, aL, aM, N, aN, O int32
	var aO, P, z, Q, aP, R, aQ, S, A, aR, k, aS, aT, aU, l, T int32
	var U, n, V, W, o, X, B, C, D, Y, aV, Z, aW, aa, E, aX int32
	var ab, aY, ac, d, p, c, F, ad, G, aZ, e, ae, a0, a1, q, af int32
	var ag, ah, ai, f, a2, aj, ak, al, a3, a4, a5, r, am, an, s, ao int32
	var ap, aq, ar, as, at, au, a6, a7, t, av, aw, ax, ay, az, aA, aB int32
	var H, aC, h, aD, g, aE, aF, aG, aH, u, aI, aJ, i int32
	var a8, a9 int64
	_, _, _ = aU, a2, a5
	j = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == j {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 22211
	a2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	aj = f + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto z
	}
	ak = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto B
	}
	al = f + 30144
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, f+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aq = m.G1
	Fn12236(m, aq+22174, 332, aq+825)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
h:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		i = g
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		i = g
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = g
	goto c
a:
	aD = m.G1
	Fn12236(m, aD+22174, h, aD+825)
	a = m.M
	g = 0
	goto h
D:
	H = 333
	if 1073741823 < G {
		h = H
		goto a
	}
	aC = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		h = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = H
	goto a
E:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
F:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483647), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if t != 0 {
		goto G
	}
	h = 334
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto H
	}
	ad = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	G = ad
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[199])))
	if e == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
I:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[200])))
	q = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), e)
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
	if q != 0 {
		goto E
	}
	h = 333
	goto a
i:
	switch l2 + -1 {
	case 0:
		B = 0
		C = j
		goto s
	case 1:
		W = j
		goto t
	case 2:
		goto J
	default:
		goto w
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	aL = m.G1
	aM = Fn12277(m, l3, l1+l2<<2, b+64, b+80, l2, v, aL+22211)
	a = m.M
	if aM < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		z = N
		goto K
	}
	aN = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < O {
		goto L
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = O + 1
L:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	z = P
K:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		A = Q
		goto M
	}
	aP = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < R {
		goto N
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = R + 1
N:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	A = S
M:
	if l2 != 0 {
		d = z
		p = A
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR != 0 {
		d = z
		p = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 22211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+122397, b+32)
	a = m.M
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto j
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto k
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto l
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	if B != 0 {
		E = B
		goto S
	}
	aV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Z {
		goto T
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = Z + 1
T:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	E = aa
S:
	if C != 0 {
		d = E
		p = C
		goto d
	}
	aX = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ab {
		goto U
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ab + 1
U:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	d = E
	p = ac
	goto d
t:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	B = o
	C = W
	goto s
J:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	W = n
	goto t
x:
	aj = f + 7131
	goto y
z:
	ak = 1
	goto A
B:
	al = f + 122975
	goto C
G:
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		g = az
		goto h
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	g = aB
	goto h
}
func Fn12821(m *base.Module) int32 {
	a := m.M
	var v, b, k, e, f, w, x, y, z, A, B, C, D, E, l, c int32
	var F, G, H, I, J, K, L, N, O, P, n, g, Q, R, S, T int32
	var U, V, W, X, Y, o, d, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, p, q, r, i, s, j, t, u, h int32
	v = m.G0
	b = v - 48
	m.G0 = b
	k = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		h = k
		goto a
	}
	f = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	l = Fn12831(m, b+12, b+16, C, D, E, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211]))) = l
	if l == 0 {
		goto b
	}
	c = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	n = Fn12831(m, b+8, b+16, N, O, P, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	o = Fn12831(m, b+4, b+16, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220]))) = o
	if o == 0 {
		goto b
	}
	d = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	p = Fn12831(m, b, b+16, ag, ah, ai, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		h = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	i = 0
	if r == i {
		u = i
		goto c
	}
	h = i
a:
	m.G0 = b + 48
	return h
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		h = k
		goto a
	}
	j = -1
	t = s + j
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		h = j
		goto a
	}
	u = j
	goto c
}
func Fn13343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, F, aC, n, G, v, H, w, I, aD, J, aE, x, K, y int32
	var L, o, aF, aG, aH, aI, N, aJ, O, z, A, P, aK, Q, R, B int32
	var g, h, aL, aM, aN, aO, S, j, c, e, aP, aQ, aR, T, U, V int32
	var p, C, aS, aT, aU, W, X, aV, aW, d, Y, Z, aa, aX, aY, q int32
	var ab, D, ac, ad, ae, af, ag, ah, ai, aZ, a0, r, aj, ak, al, am int32
	var an, ao, ap, aq, ar, E, i, as, at, f, au, av, k, s, a1, a2 int32
	var a3, t, aw, ax, u, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	G = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11608
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+122397, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	aA = m.G1
	Fn13203(m, aA+11519, 120, aA+2479)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11608
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+122397, b+32)
	a = m.M
	goto b
v:
	k = g + 2
	goto a
w:
	k = g + 3
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto x
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+54429)
	a = m.M
l:
	ar = m.G1
	Fn13203(m, ar+11519, 121, ar+2479)
	a = m.M
	E = 0
	if c == E {
		f = E
		goto g
	}
	i = E
h:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		f = i
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		f = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = i
g:
	if j == 0 {
		l = f
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		l = f
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto d
m:
	O = (2 - l2) & 3
	if O == 0 {
		B = l2
		goto y
	}
	z = l2
	A = b + 56 + l2<<2
	P = O
z:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK == 0 {
		k = z
		goto a
	}
	Q = z + 1
	R = P + -1
	if R != 0 {
		z = Q
		A = A + 4
		P = R
		goto z
	}
	B = Q
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 56 + B<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if aL == 0 {
		k = g
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aM != 0 {
		goto B
	}
	k = g + 1
	goto a
s:
	aI = m.G1
	N = 0
	aJ = Fn13324(m, l3, G, b+64, b+56, l2, n, aI+11608, N)
	a = m.M
	if aJ < N {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aD = m.G1
	J = 0
	aE = Fn13324(m, l3, G, b+64, b+56, l2, n, aD+11608, J)
	a = m.M
	if aE < J {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
B:
	aN = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aO == 0 {
		goto w
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto A
	}
	goto e
x:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	U = b + 68
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[227])))
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[228])))
	if C != aS {
		goto H
	}
	W = 24
I:
	X = *(*int32)(unsafe.Add(a, uint32(p+W)))
	if X == 0 {
		goto n
	}
	aV = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, U, -2147483646, 0)
	a = m.M
	d = aV
J:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if d == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	q = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto i
	}
	D = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		ad = D
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac
L:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if q == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
M:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if r != 0 {
		goto N
	}
	al = m.G1
	Fn13203(m, al+11519, 122, al+2479)
	a = m.M
	i = 0
	goto h
n:
	aW = m.Env.PyObject_VectorcallDict(m, p, U, int32(-2147483646), int32(0))
	a = m.M
	d = aW
	goto J
H:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aT&8 == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)+28))
	W = aU
	goto I
N:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto h
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto h
}
func Fn13345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, F, aC, n, G, v, H, w, I, aD, J, aE, x, K, y int32
	var L, o, aF, aG, aH, aI, N, aJ, O, z, A, P, aK, Q, R, B int32
	var g, h, aL, aM, aN, aO, S, j, c, e, aP, aQ, aR, T, U, V int32
	var p, C, aS, aT, aU, W, X, aV, aW, d, Y, Z, aa, aX, aY, q int32
	var ab, D, ac, ad, ae, af, ag, ah, ai, aZ, a0, r, aj, ak, al, am int32
	var an, ao, ap, aq, ar, E, i, as, at, f, au, av, k, s, a1, a2 int32
	var a3, t, aw, ax, u, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	G = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 89211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+122397, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	aA = m.G1
	Fn13203(m, aA+89119, 131, aA+2479)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 89211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+122397, b+32)
	a = m.M
	goto b
v:
	k = g + 2
	goto a
w:
	k = g + 3
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto x
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+54429)
	a = m.M
l:
	ar = m.G1
	Fn13203(m, ar+89119, 132, ar+2479)
	a = m.M
	E = 0
	if c == E {
		f = E
		goto g
	}
	i = E
h:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		f = i
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		f = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = i
g:
	if j == 0 {
		l = f
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		l = f
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto d
m:
	O = (2 - l2) & 3
	if O == 0 {
		B = l2
		goto y
	}
	z = l2
	A = b + 56 + l2<<2
	P = O
z:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK == 0 {
		k = z
		goto a
	}
	Q = z + 1
	R = P + -1
	if R != 0 {
		z = Q
		A = A + 4
		P = R
		goto z
	}
	B = Q
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 56 + B<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if aL == 0 {
		k = g
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aM != 0 {
		goto B
	}
	k = g + 1
	goto a
s:
	aI = m.G1
	N = 0
	aJ = Fn13324(m, l3, G, b+64, b+56, l2, n, aI+89211, N)
	a = m.M
	if aJ < N {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aD = m.G1
	J = 0
	aE = Fn13324(m, l3, G, b+64, b+56, l2, n, aD+89211, J)
	a = m.M
	if aE < J {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
B:
	aN = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aO == 0 {
		goto w
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto A
	}
	goto e
x:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	U = b + 68
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[227])))
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[228])))
	if C != aS {
		goto H
	}
	W = 24
I:
	X = *(*int32)(unsafe.Add(a, uint32(p+W)))
	if X == 0 {
		goto n
	}
	aV = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, U, -2147483646, 0)
	a = m.M
	d = aV
J:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if d == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	q = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto i
	}
	D = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		ad = D
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac
L:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if q == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
M:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if r != 0 {
		goto N
	}
	al = m.G1
	Fn13203(m, al+89119, 133, al+2479)
	a = m.M
	i = 0
	goto h
n:
	aW = m.Env.PyObject_VectorcallDict(m, p, U, int32(-2147483646), int32(0))
	a = m.M
	d = aW
	goto J
H:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aT&8 == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)+28))
	W = aU
	goto I
N:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto h
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto h
}
func Fn13422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, v, aI, j, J, w, K, x, L, y, N, z, O, aJ, P int32
	var aK, A, Q, B, R, C, S, D, T, k, aL, aM, aN, aO, U, aP int32
	var V, W, E, X, F, aQ, Y, Z, G, e, f, aR, aS, aT, aU, aa int32
	var ab, c, H, ac, I, aV, aW, d, ad, aX, aY, l, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, g, ap, aq, n, ar, as, o, at, au int32
	var p, av, aw, h, q, aZ, a0, a1, r, ax, ay, s, az, aA, t, aB int32
	var aC, u, aD, aE, aF, i int32
	var aG, a2, a3 int64
	_, _ = aN, a1
	aH = m.G0
	b = aH - 112
	m.G0 = b
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	v = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	a2 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30144
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, k+122397, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aF = m.G1
	Fn13203(m, aF+97372, 699, aF+2479)
	a = m.M
	i = 0
d:
	m.G0 = b + 112
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30144
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+122397, b+32)
	a = m.M
	goto b
y:
	h = f + 2
	goto a
z:
	h = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		I = H
		goto A
	}
	ac = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	I = ac
A:
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[235])))
	if d == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
C:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[236])))
	l = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), d)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if l == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ak = m.G30
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		g = ak
		goto s
	}
	am = m.G30
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	g = am
s:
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		i = g
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		i = g
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = g
	goto d
u:
	V = 0
	W = (V - l2) & 3
	if W == V {
		G = l2
		goto D
	}
	E = b + 96 + l2<<2
	X = W
	F = l2
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aQ == 0 {
		h = F
		goto a
	}
	Y = F + 1
	Z = X + -1
	if Z != 0 {
		E = E + 4
		X = Z
		F = Y
		goto E
	}
	G = Y
D:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + G<<2
	f = G
F:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR == 0 {
		h = f
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aS != 0 {
		goto G
	}
	h = f + 1
	goto a
v:
	aO = m.G1
	U = 0
	aP = Fn13324(m, l3, J, b+64, b+96, l2, j, aO+98082, U)
	a = m.M
	if aP < U {
		goto b
	}
	goto u
l:
	if l2 != 4 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	aJ = m.G1
	P = 0
	aK = Fn13324(m, l3, J, b+64, b+96, l2, j, aJ+98082, P)
	a = m.M
	if aK < P {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto u
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto m
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto n
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto o
G:
	aT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aT == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aU == 0 {
		goto z
	}
	aa = 4
	ab = f + aa
	if ab != aa {
		e = e + 16
		f = ab
		goto F
	}
	goto e
f:
	ao = m.G1
	Fn13203(m, ao+97372, 700, ao+2479)
	a = m.M
	g = 0
	goto s
B:
	if 1073741823 < I {
		goto f
	}
	an = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn14105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aA, b, aB, z, A, I, B, aC, aD, f, o, aE, aF, aG, p int32
	var J, c, q, aH, K, aI, L, aJ, r, aK, aL, aM, N, O, aN, P int32
	var C, aO, Q, aP, R, aQ, aR, S, aS, T, aT, U, aU, aV, V, k int32
	var aW, D, g, aX, W, E, X, F, Y, aY, s, h, i, aZ, Z, a0 int32
	var aa, a1, a2, d, ab, ac, l, ad, ae, af, t, ag, ah, ai, aj, ak int32
	var al, a3, a4, a5, a6, a7, a8, a9, ba, G, am, bb, bc, bd, n, an int32
	var be, ao, ap, u, v, aq, ar, e, w, as, at, x, au, av, aw, j int32
	var ax, ay, az, y int32
	var bf int64
	_, _, _ = aG, aM, a7
	H = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	aB = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	if l3 == H {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 122975
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+122397, b+16)
	a = m.M
b:
	az = m.G1
	Fn13806(m, az+108694, 198, az+2690)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
m:
	C = 201
	if P < 0 {
		e = C
		goto a
	}
	aO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[238])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if R == 0 {
		goto r
	}
	aQ = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, 0)
	a = m.M
	S = aQ
s:
	if S < 0 {
		e = C
		goto a
	}
	aS = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[239])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if U == 0 {
		goto t
	}
	aU = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, 0)
	a = m.M
	V = aU
u:
	if V < 0 {
		e = C
		goto a
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(k)+92))
	D = aW
v:
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	if g == 0 {
		goto w
	}
	aX = m.G5
	if g != aX {
		goto x
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if W != 0 {
		D = W
		goto v
	}
	E = 0
	s = E
	h = E
	i = E
y:
	aZ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[240])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aa == 0 {
		goto z
	}
	a1 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	d = a1
A:
	if d == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	if ac == 0 {
		goto B
	}
	l = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l != 0 {
		goto C
	}
	Fn14106(m)
	a = m.M
n:
	Fn13761(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = m.G22
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = Fn14107(m, k, a9)
	a = m.M
	if ba != 0 {
		goto D
	}
	Fn14086(m, k, h, s, i)
	a = m.M
	e = 203
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aw = m.G1
	Fn13806(m, aw+108694, e, aw+2690)
	a = m.M
	j = 0
c:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		y = j
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		y = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = j
	goto e
E:
	aN = m.Env.PyObject_SetAttr(m, c, K, int32(0))
	a = m.M
	P = aN
	goto m
F:
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	aH = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[241])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	if L == q {
		goto E
	}
	aJ = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, c, K, 0)
	a = m.M
	P = aJ
	goto m
k:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
	c = p
	goto d
l:
	B = 0
	aC = m.G1
	aD = Fn14062(m, l3, l1+l2<<2, b+72, B, b+68, l2, z, aC+109232, B)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD < B {
		goto F
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 122975
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+122397, b+48)
	a = m.M
	goto b
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto l
r:
	aR = m.Env.PyObject_SetAttr(m, c, Q, int32(0))
	a = m.M
	S = aR
	goto s
t:
	aV = m.Env.PyObject_SetAttr(m, c, T, int32(0))
	a = m.M
	V = aV
	goto u
x:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
H:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	aY = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	s = g
	h = F
	i = aY
	goto y
z:
	a2 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	d = a2
	goto A
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = m.G1
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+33861, b)
	a = m.M
	goto n
C:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(k)+92))
	t = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = s
	if t == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		j = l
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		j = l
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		j = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = l
	goto c
D:
	G = m.G1
	Fn13806(m, G+108694, 203, G+2690)
	a = m.M
	Fn14074(m, k, b+88, b+92, b+84)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	bb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = Fn13804(m, bd, b+76, -2147483647)
	a = m.M
	if n == am {
		goto j
	}
	an = 0
	be = m.G5
	Fn13839(m, n, an, an, be)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn14086(m, k, h, s, i)
	a = m.M
	v = 205
	if u == 0 {
		e = v
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		e = v
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = v
	goto a
}
func Fn14117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aK, b, aL, D, E, O, F, aM, aN, j, y, aO, aP, aQ, z int32
	var P, o, Q, A, R, aR, S, T, p, aS, B, aT, aU, aV, U, V int32
	var aW, W, X, Y, Z, aa, ab, c, ac, ad, aX, G, aY, q, ae, af int32
	var aZ, a0, a1, ag, e, a2, a3, H, I, ah, ai, aj, ak, r, al, l int32
	var am, a4, d, an, ao, ap, aq, s, J, t, a5, a6, a7, a8, u, a9 int32
	var ba, K, L, ar, as, at, au, av, v, n, aw, f, ax, ay, az, aA int32
	var aB, aC, w, aD, aE, g, h, aF, i, k, aG, aH, C, aI, aJ, x int32
	var bb int64
	_, _, _ = aQ, aS, aV
	N = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aL = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == N {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 40572
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122975
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, B+122397, b)
	a = m.M
b:
	ab = m.G1
	Fn13806(m, ab+40561, 338, ab+2690)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
c:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		x = i
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		x = i
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		x = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = i
	goto d
a:
	aF = m.G1
	Fn13806(m, aF+40561, h, aF+2690)
	a = m.M
	i = 0
	k = g
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
v:
	ad = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[246])))
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[247])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aX, G, aY)
	a = m.M
	if q == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		e = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	e = q
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = m.G43
	if a2 == a3 {
		goto x
	}
	r = e
	al = b + 60
	l = 0
	am = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	d = Fn13804(m, r, al, am)
	a = m.M
	if l == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = 365
	if d == 0 {
		g = c
		h = s
		goto a
	}
	J = 0
	t = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[248])))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[249])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[250])))
	u = Fn13803(m, t+883844, J, a5, c, a6, a7, a8)
	a = m.M
	if u == J {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G43
	if a9 == ba {
		goto A
	}
	av = b + 60
	v = d
	n = J
	aw = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	f = Fn13804(m, v, av, aw)
	a = m.M
	if n == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if f == 0 {
		g = c
		h = s
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= w {
		i = f
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	if w == 1073741823 {
		i = f
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		i = f
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = f
	k = c
	goto c
p:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+152))
	W = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if W != 0 {
		c = W
		goto k
	}
	X = 338
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		h = X
		goto a
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	h = X
	goto a
C:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	Q = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[244])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[245])))
	if R < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aR != 12 {
		goto p
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[245]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+989924+T<<2)+2392))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	aS = m.Env.PyObject_Init(m, p, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto k
h:
	if l2 != 1 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	o = z
	goto g
i:
	F = 0
	aM = m.G1
	aN = Fn14062(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, aM+40572, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < F {
		goto C
	}
	if l2 != 0 {
		o = j
		goto g
	}
	if j != 0 {
		o = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 40572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122975
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, y+122397, b+32)
	a = m.M
	goto b
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto i
w:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	aZ = m.G11
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, af, a0)
	a = m.M
	if a1 != 0 {
		goto F
	}
	g = c
	h = 365
	goto a
q:
	ag = Fn13809(m, G)
	a = m.M
	if ag != 0 {
		e = ag
		goto l
	}
	g = c
	h = 365
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
x:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
G:
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ai {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
H:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	r = H
	al = b + 56
	l = I
	am = 2
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		g = c
		h = s
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		g = c
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = c
	h = s
	goto a
A:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
I:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
J:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	av = b + 56
	v = K
	n = L
	aw = 2
	goto B
}
func Fn14119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aK, b, aL, D, E, O, F, aM, aN, j, y, aO, aP, aQ, z int32
	var P, o, Q, A, R, aR, S, T, p, aS, B, aT, aU, aV, U, V int32
	var aW, W, X, Y, Z, aa, ab, c, ac, ad, aX, G, aY, q, ae, af int32
	var aZ, a0, a1, ag, e, a2, a3, H, I, ah, ai, aj, ak, r, al, l int32
	var am, a4, d, an, ao, ap, aq, s, J, t, a5, a6, a7, a8, u, a9 int32
	var ba, K, L, ar, as, at, au, av, v, n, aw, f, ax, ay, az, aA int32
	var aB, aC, w, aD, aE, g, h, aF, i, k, aG, aH, C, aI, aJ, x int32
	var bb int64
	_, _, _ = aQ, aS, aV
	N = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aL = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == N {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 40493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122975
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, B+122397, b)
	a = m.M
b:
	ab = m.G1
	Fn13806(m, ab+40482, 371, ab+2690)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
c:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		x = i
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		x = i
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		x = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = i
	goto d
a:
	aF = m.G1
	Fn13806(m, aF+40482, h, aF+2690)
	a = m.M
	i = 0
	k = g
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
v:
	ad = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[246])))
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[247])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aX, G, aY)
	a = m.M
	if q == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		e = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	e = q
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = m.G43
	if a2 == a3 {
		goto x
	}
	r = e
	al = b + 60
	l = 0
	am = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	d = Fn13804(m, r, al, am)
	a = m.M
	if l == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = 398
	if d == 0 {
		g = c
		h = s
		goto a
	}
	J = 0
	t = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[253])))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[249])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[254])))
	u = Fn13803(m, t+883872, J, a5, c, a6, a7, a8)
	a = m.M
	if u == J {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G43
	if a9 == ba {
		goto A
	}
	av = b + 60
	v = d
	n = J
	aw = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	f = Fn13804(m, v, av, aw)
	a = m.M
	if n == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if f == 0 {
		g = c
		h = s
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= w {
		i = f
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	if w == 1073741823 {
		i = f
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		i = f
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = f
	k = c
	goto c
p:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+152))
	W = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if W != 0 {
		c = W
		goto k
	}
	X = 371
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		h = X
		goto a
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	h = X
	goto a
C:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	Q = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[251])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[252])))
	if R < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aR != 12 {
		goto p
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[252]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+989924+T<<2)+2428))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	aS = m.Env.PyObject_Init(m, p, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto k
h:
	if l2 != 1 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	o = z
	goto g
i:
	F = 0
	aM = m.G1
	aN = Fn14062(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, aM+40493, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < F {
		goto C
	}
	if l2 != 0 {
		o = j
		goto g
	}
	if j != 0 {
		o = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 40493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122975
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, y+122397, b+32)
	a = m.M
	goto b
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto i
w:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	aZ = m.G11
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, af, a0)
	a = m.M
	if a1 != 0 {
		goto F
	}
	g = c
	h = 398
	goto a
q:
	ag = Fn13809(m, G)
	a = m.M
	if ag != 0 {
		e = ag
		goto l
	}
	g = c
	h = 398
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
x:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
G:
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ai {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
H:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	r = H
	al = b + 56
	l = I
	am = 2
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		g = c
		h = s
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		g = c
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = c
	h = s
	goto a
A:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
I:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
J:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	av = b + 56
	v = K
	n = L
	aw = 2
	goto B
}
func Fn14147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, K, aE, q, L, y, N, z, O, A, aF, aG, B, P, C int32
	var Q, r, aH, aI, aJ, D, aK, aL, R, E, F, S, aM, T, U, G int32
	var e, f, aN, aO, aP, aQ, V, W, g, h, aR, H, aS, j, X, Y int32
	var aT, aU, aV, Z, c, aW, aX, I, J, aa, ab, ac, ad, ae, k, i int32
	var af, aY, aZ, l, ag, ah, ai, aj, ak, a0, a1, s, al, am, an, ao int32
	var ap, aq, ar, n, as, at, d, t, au, av, u, aw, ax, o, v, a2 int32
	var a3, a4, w, ay, az, x, aA, aB, aC, p int32
	var a5 int64
	_, _ = aJ, a4
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a5 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 60305
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30144
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+122397, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aC = m.G1
	Fn13806(m, aC+60279, 567, aC+2690)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 60305
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+122397, b+32)
	a = m.M
	goto b
w:
	o = e + 2
	goto a
x:
	o = e + 3
	goto a
e:
	W = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[246])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[257])))
	aS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, H, aS)
	a = m.M
	if j == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		c = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	c = j
m:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G43
	if aW == aX {
		goto z
	}
	ae = b + 64 | 4
	k = c
	i = 0
	af = -2147483645
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	l = Fn13804(m, k, ae, af)
	a = m.M
	if i == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	s = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if s == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		n = g
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
	n = g
q:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		d = n
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		d = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		p = d
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		p = d
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		p = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = d
	goto d
r:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto D
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
E:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == 0 {
		o = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto E
	}
	G = T
D:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = G
	f = b + 56 + G<<2
F:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		o = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto G
	}
	o = e + 1
	goto a
t:
	D = 0
	aK = m.G1
	aL = Fn14062(m, l3, L, b+64, D, b+56, l2, q, aK+60305, D)
	a = m.M
	if aL < D {
		goto b
	}
	goto r
k:
	if l2 != 2 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = 0
	aF = m.G1
	aG = Fn14062(m, l3, L, b+64, A, b+56, l2, q, aF+60305, A)
	a = m.M
	if aG < A {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto r
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto l
G:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto x
	}
	V = e + 4
	if V != 2 {
		e = V
		f = f + 16
		goto F
	}
	goto e
C:
	ar = m.G1
	Fn13806(m, ar+60279, 575, ar+2690)
	a = m.M
	n = 0
	goto q
h:
	aq = m.G1
	Fn13806(m, aq+60279, 574, aq+2690)
	a = m.M
	d = 0
	goto i
y:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto L
	}
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Y, aU)
	a = m.M
	if aV == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Z = Fn13809(m, H)
	a = m.M
	if Z == 0 {
		goto h
	}
	c = Z
	goto m
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
M:
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
N:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = b + 64
	k = I
	i = J
	af = 4
	goto A
}
func Fn14159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, Q, l, R, x, S, y, T, z, U, A, aJ, aK, B int32
	var V, C, W, D, X, n, aL, aM, aN, E, aO, aP, Y, Z, F, G int32
	var aQ, H, I, e, f, aR, aS, aT, aU, aa, ab, o, J, K, L, ac int32
	var aV, ad, ae, g, aW, aX, af, ag, ah, ai, c, N, aj, ak, al, am int32
	var aY, h, aZ, a0, a1, a2, a3, p, an, ao, i, ap, aq, ar, as, at int32
	var au, d, q, av, aw, r, ax, ay, s, az, aA, j, t, a4, a5, a6 int32
	var u, aB, aC, v, aD, aE, w, aF, aG, aH, k int32
	var a7, a8, O int64
	_, _, _ = aN, aW, a6
	P = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == P {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 37524
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aH = m.G1
	Fn13806(m, aH+37473, 705, aH+2690)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 37524
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+122397, b+32)
	a = m.M
	goto b
u:
	j = f + 2
	goto a
v:
	j = f + 3
	goto a
w:
	j = l2 + G
	goto a
e:
	ab = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[262])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[263])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 24 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[263]))) = ae
	g = *(*int32)(unsafe.Add(a, uint32(ad+989924+ae<<2)+2644))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	aW = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
x:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
B:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	p = Fn14072(m, aZ, aY+8440, a0, c, a1, a2, a3)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = p
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		at = c
		au = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		k = d
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		I = l2
		goto C
	}
	F = b + 80 + l2<<2
	G = 0
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aQ == 0 {
		goto w
	}
	H = G + 1
	if Z^H != 3 {
		F = F + 4
		G = H
		goto D
	}
	I = l2 + H
C:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + I<<2
	f = I
E:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR == 0 {
		j = f
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aS != 0 {
		goto F
	}
	j = f + 1
	goto a
r:
	E = 0
	aO = m.G1
	aP = Fn14062(m, l3, R, b+64, E, b+80, l2, l, aO+37524, E)
	a = m.M
	if aP < E {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = 0
	aJ = m.G1
	aK = Fn14062(m, l3, R, b+64, A, b+80, l2, l, aJ+37524, A)
	a = m.M
	if aK < A {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
F:
	aT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aT == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aU == 0 {
		goto v
	}
	aa = f + 4
	if aa != 3 {
		e = e + 16
		f = aa
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = au
	goto f
i:
	ap = m.G1
	Fn13806(m, ap+37473, 705, ap+2690)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = 0
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 0
	if ar != 0 {
		d = as
		goto f
	}
	at = i
	au = as
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+152))
	af = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if af != 0 {
		c = af
		goto x
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto i
}
func Fn14163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, K, aE, q, L, y, N, z, O, A, aF, aG, B, P, C int32
	var Q, r, aH, aI, aJ, D, aK, aL, R, E, F, S, aM, T, U, G int32
	var e, f, aN, aO, aP, aQ, V, W, g, h, aR, H, aS, j, X, Y int32
	var aT, aU, aV, Z, c, aW, aX, I, J, aa, ab, ac, ad, ae, k, i int32
	var af, aY, aZ, l, ag, ah, ai, aj, ak, a0, a1, a2, s, al, am, an int32
	var ao, ap, aq, ar, n, as, at, d, t, au, av, u, aw, ax, o, v int32
	var a3, a4, a5, w, ay, az, x, aA, aB, aC, p int32
	var a6 int64
	_, _ = aJ, a5
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a6 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 11767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30144
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+122397, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aC = m.G1
	Fn13806(m, aC+11741, 729, aC+2690)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 11767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, v+122397, b+32)
	a = m.M
	goto b
w:
	o = e + 2
	goto a
x:
	o = e + 3
	goto a
e:
	W = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[246])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[257])))
	aS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, H, aS)
	a = m.M
	if j == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		c = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	c = j
m:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G43
	if aW == aX {
		goto z
	}
	ae = b + 64 | 4
	k = c
	i = 0
	af = -2147483645
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	l = Fn13804(m, k, ae, af)
	a = m.M
	if i == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
B:
	a0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	s = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483645), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if s == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		n = g
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
	n = g
q:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		d = n
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		d = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		p = d
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		p = d
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		p = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = d
	goto d
r:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto D
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
E:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == 0 {
		o = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto E
	}
	G = T
D:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = G
	f = b + 56 + G<<2
F:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		o = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto G
	}
	o = e + 1
	goto a
t:
	D = 0
	aK = m.G1
	aL = Fn14062(m, l3, L, b+64, D, b+56, l2, q, aK+11767, D)
	a = m.M
	if aL < D {
		goto b
	}
	goto r
k:
	if l2 != 2 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = 0
	aF = m.G1
	aG = Fn14062(m, l3, L, b+64, A, b+56, l2, q, aF+11767, A)
	a = m.M
	if aG < A {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto r
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto l
G:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto x
	}
	V = e + 4
	if V != 2 {
		e = V
		f = f + 16
		goto F
	}
	goto e
C:
	ar = m.G1
	Fn13806(m, ar+11741, 738, ar+2690)
	a = m.M
	n = 0
	goto q
h:
	aq = m.G1
	Fn13806(m, aq+11741, 737, aq+2690)
	a = m.M
	d = 0
	goto i
y:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto L
	}
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Y, aU)
	a = m.M
	if aV == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Z = Fn13809(m, H)
	a = m.M
	if Z == 0 {
		goto h
	}
	c = Z
	goto m
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
M:
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
N:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = b + 64
	k = I
	i = J
	af = 4
	goto A
}
func Fn14182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aK, b, B, C, g, aL, w, x, D, E, F, aM, G, aN, e int32
	var H, I, J, K, L, N, O, P, Q, R, p, S, q, aO, aP, aQ int32
	var i, T, aR, y, aS, k, U, V, aT, aU, aV, W, f, aW, X, aX int32
	var Y, aY, aZ, c, Z, aa, a0, ab, a1, ac, a2, a3, d, a4, a5, ad int32
	var a6, ae, a7, a8, a9, ba, h, af, ag, bb, bc, z, A, ah, ai, aj int32
	var ak, j, l, al, am, r, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, s, ay, az, aA, aB, aC, n, t, aD, aE, aF, aG, u, bd, be int32
	var bf, aH, aI, aJ, o int32
	var bg int64
	_, _ = aQ, bf
	v = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	B = 1
	if B < l2 {
		goto v
	}
	C = B
w:
	g = m.Env.PyTuple_FromArray(m, l1+4, C+-1)
	a = m.M
	if g == 0 {
		o = v
		goto c
	}
	aL = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	if l2 == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
x:
	E = 1
	if l2 < E {
		goto z
	}
	F = E
A:
	aM = m.G1
	G = 0
	aN = Fn14062(m, l3, l1+l2<<2, b+56, 0, b+52, F, w, aM+98082, G)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < G {
		goto B
	}
	if 0 < l2 {
		i = e
		goto d
	}
	H = (1 - l2) & 7
	if H == 0 {
		N = l2
		goto C
	}
	I = l2
	J = H
D:
	if e == 0 {
		goto h
	}
	K = I + 1
	L = J + -1
	if L != 0 {
		I = K
		J = L
		goto D
	}
	N = K
C:
	if uint32(l2+6) < 7 {
		i = e
		goto d
	}
	O = N + -1
E:
	if e == 0 {
		goto h
	}
	P = O + 8
	if P != 0 {
		O = P
		goto E
	}
	i = e
d:
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[246])))
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[269])))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, y, aS)
	a = m.M
	if k == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		f = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	f = k
i:
	aW = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[270])))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Y == 0 {
		goto G
	}
	aY = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	c = aY
H:
	if c == 0 {
		s = f
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	a0 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[271])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ac == 0 {
		goto I
	}
	a2 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	d = a2
J:
	if d == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G20
	if a4 != a5 {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad <= a6>>1 {
		goto L
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+ae<<2)))
	h = a8
m:
	if h == 0 {
		s = d
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G43
	if bb == bc {
		goto M
	}
	j = 0
	l = c
	al = -2147483647
	am = b + 60
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	r = Fn13804(m, l, am, al)
	a = m.M
	if j == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if r == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		n = av
		goto r
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	n = ax
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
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
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		o = n
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = n
c:
	m.G0 = b + 64
	return o
v:
	C = l2
	goto w
a:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aJ = m.G1
	Fn13806(m, aJ+97415, 858, aJ+2690)
	a = m.M
	o = v
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+122397, b+32)
	a = m.M
	goto a
g:
	if l2 < 1 {
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	i = p
	goto d
z:
	F = l2
	goto A
B:
	if e == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122975
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+122397, b)
	a = m.M
	goto a
b:
	aC = m.G1
	Fn13806(m, aC+97415, 859, aC+2690)
	a = m.M
	n = 0
	goto r
F:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto Q
	}
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, V, aU)
	a = m.M
	if aV == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	W = Fn13809(m, y)
	a = m.M
	if W == 0 {
		goto b
	}
	f = W
	goto i
G:
	aZ = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	c = aZ
	goto H
l:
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
j:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if c == 0 {
		goto b
	}
	goto l
I:
	a3 = m.Env.PyObject_GetAttr(m, i, ab)
	a = m.M
	d = a3
	goto J
K:
	ba = Fn14133(m, d)
	a = m.M
	h = ba
	goto m
L:
	a9 = Fn14132(m, d)
	a = m.M
	h = a9
	goto m
M:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
R:
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ai + 1
S:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	j = A
	l = z
	al = 2
	am = b + 56
	goto N
}
