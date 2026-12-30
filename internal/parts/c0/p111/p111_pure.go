//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p110"
	"unsafe"
)

func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 43670
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+98279, c)
	a = m.M
a:
	aw = m.G1
	Fn393(m, aw+43651, 762, aw+1936)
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
	Fn373(m, t)
	a = m.M
	ar = m.G1
	Fn393(m, ar+43651, u, ar+1936)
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
	aA = Fn529(m, l3, l1+l2<<2, c+64, y, c+76, l2, w, az+43670, y)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 43670
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+98279, c+32)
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
	ad = Fn428(m, a6)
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
	an = Fn428(m, bo)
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
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 72287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+98279, b)
	a = m.M
a:
	aB = m.G1
	Fn393(m, aB+72268, 2971, aB+1936)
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
	Fn373(m, q)
	a = m.M
	Fn373(m, r)
	a = m.M
	Fn373(m, p)
	a = m.M
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn392(m, i, bc)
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
	Fn396(m, i, k, w, l)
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
	aH = Fn529(m, l3, l1+l2<<2, b+64, C, b+76, l2, A, aG+72287, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 72287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+98279, b+32)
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
	c = Fn630(m, d, o)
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
	Fn396(m, i, k, w, l)
	a = m.M
	ay = m.G1
	Fn393(m, ay+72268, 2974, ay+1936)
	a = m.M
	f = 0
	goto b
}
func Fn1115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, K, aJ, s, L, A, N, B, O, aK, aL, C, P, D, Q int32
	var t, aM, aN, aO, aP, aQ, R, E, F, S, aR, T, U, G, h, i int32
	var aS, aT, aU, aV, V, aW, W, aX, j, aY, X, aZ, a0, c, Y, a1 int32
	var H, a2, p, Z, aa, a3, a4, a5, ab, k, ac, ad, u, I, a6, a7 int32
	var a8, ae, af, a9, ba, d, ag, ah, ai, l, aj, ak, al, v, am, an int32
	var ao, ap, aq, e, f, ar, as, at, au, av, aw, ax, J, ay, n, o int32
	var az, aA, g, w, aB, aC, q, x, bb, bc, bd, y, aD, aE, z, aF int32
	var aG, aH, r int32
	var be int64
	_, _ = aO, bd
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	be = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77213
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+98279, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aH = m.G1
	Fn941(m, aH+77133, 107, aH+825)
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
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 77213
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, x+98279, b+32)
	a = m.M
	goto b
y:
	q = h + 2
	goto a
z:
	q = h + 3
	goto a
e:
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[11])))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if X == 0 {
		goto A
	}
	aZ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, j, W)
	a = m.M
	c = aZ
B:
	if c == 0 {
		goto f
	}
	Y = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a1, H, a2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	if I != a6 {
		goto D
	}
	ae = 24
E:
	af = *(*int32)(unsafe.Add(a, uint32(u+ae)))
	if af == 0 {
		goto o
	}
	a9 = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, ac, -2147483646, 0)
	a = m.M
	d = a9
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
	e = ai
	f = 0
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if f == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if e == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	ax = m.G1
	Fn941(m, ax+77133, 108, ax+825)
	a = m.M
	J = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == J {
		g = J
		goto j
	}
	n = J
	o = ay
k:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		g = n
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		g = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = g
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		r = g
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR == 0 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if aS == 0 {
		q = h
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aT != 0 {
		goto K
	}
	q = h + 1
	goto a
v:
	aP = m.G1
	aQ = Fn1073(m, l3, L, b+64, b+56, l2, s, aP+77213)
	a = m.M
	if aQ < 0 {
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
	aK = m.G1
	aL = Fn1073(m, l3, L, b+64, b+56, l2, s, aK+77213)
	a = m.M
	if aL < 0 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aU == 0 {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aV == 0 {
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
	a0 = m.Env.PyObject_GetAttr(m, j, W)
	a = m.M
	c = a0
	goto B
s:
	aq = 0
	e = aq
	f = aq
	goto h
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto P
	}
	a3 = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, aa, a4)
	a = m.M
	if a5 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ab = Fn948(m, H)
	a = m.M
	if ab == 0 {
		goto s
	}
	k = ab
	goto n
o:
	ba = m.Env.PyObject_VectorcallDict(m, u, ac, int32(-2147483646), int32(0))
	a = m.M
	d = ba
	goto F
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if a7&8 == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ae = a8
	goto E
G:
	l = m.Env.PySet_New(m, d)
	a = m.M
	if l == 0 {
		e = ai
		f = d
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
	al = 0
	v = m.Env.PyObject_RichCompare(m, c, l, al)
	a = m.M
	if v == 0 {
		e = l
		f = al
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		n = v
		o = j
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		n = v
		o = j
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = v
	o = j
	goto k
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	bd = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 81964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+98279, b)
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
	Fn941(m, aG+81884, 114, aG+825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 81964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24710
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, x+98279, b+32)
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
	W = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[11])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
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
	u = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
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
	Fn941(m, aw+81884, 115, aw+825)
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
	aP = Fn1073(m, l3, L, b+64, b+56, l2, s, aO+81964)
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
	aK = Fn1073(m, l3, L, b+64, b+56, l2, s, aJ+81964)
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
	ab = Fn948(m, H)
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
func Fn1617(m *base.Module) int32 {
	a := m.M
	var an, b, f, ao, ap, aq, t, u, ar, v, as, w, at, x, y, z int32
	var A, au, B, g, av, aw, C, D, ax, E, F, ay, G, az, k, H int32
	var I, aA, J, h, aB, aC, aD, K, l, aE, aF, L, c, aG, aH, aI int32
	var aJ, N, i, aK, aL, aM, O, n, aN, aO, P, o, aP, aQ, Q, d int32
	var aR, aS, aT, aU, R, p, aV, aW, S, q, aX, T, r, aY, aZ, U int32
	var j, a0, a1, a2, V, W, a3, X, e, a4, a5, a6, a7, Y, s, a8 int32
	var a9, Z, aa, ab, ac, ba, ad, bb, bc, ae, bd, be, af, ag, bf, ah int32
	var ai, bg, aj, ak, bh, al, am int32
	var bi, bj, bk, bl int64
	an = m.G0
	b = an - 16
	m.G0 = b
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21]))) = v
	if v == 0 {
		goto a
	}
	as = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	w = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[27]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	bj = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(bj, int64(32))
	C = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35]))) = G
	if G == 0 {
		goto a
	}
	az = m.G1
	k = m.G5
	H = m.Env.PySlice_New(m, k, k, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[36]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	K = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42]))) = K
	if K == 0 {
		goto a
	}
	l = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45]))) = L
	if L == 0 {
		goto a
	}
	c = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	N = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52]))) = O
	if O == 0 {
		goto a
	}
	n = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55]))) = P
	if P == 0 {
		goto a
	}
	o = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))) = Q
	if Q == 0 {
		goto a
	}
	d = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	R = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))) = R
	if R == 0 {
		goto a
	}
	p = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64]))) = S
	if S == 0 {
		goto a
	}
	q = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	bk = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	T = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67]))) = T
	if T == 0 {
		goto a
	}
	r = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[75]))) = X
	if X == 0 {
		goto a
	}
	e = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	Y = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))) = Y
	if Y == 0 {
		goto a
	}
	s = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[84]))) = ab
	if ab == 0 {
		goto a
	}
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	ad = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[85]))) = ad
	if ad == 0 {
		goto a
	}
	bb = m.G31
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	bc = m.G1
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[86]))) = ae
	if ae == 0 {
		goto a
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = m.G1
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[87]))) = af
	if af == 0 {
		goto a
	}
	ag = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	ah = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[89]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[90]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[92]))) = al
	if al != 0 {
		am = 0
		goto b
	}
a:
	am = -1
b:
	m.G0 = b + 16
	return am
}
func Fn2150(m *base.Module, l0 int32) {
	a := m.M
	var ac, ad, ae, af, ag, ah, ai, b, t, u, c, v, w, d, x, y int32
	var e, z, A, f, B, C, g, D, E, h, F, G, i, H, I, j int32
	var J, K, k, L, N, l, O, P, n, Q, R, o, S, T, p, U int32
	var V, q, W, X, r, Y, Z, aj, aa, s, ak, ab, al int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+196))
	if ad == 0 {
		goto a
	}
	ae = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ae != 0 {
		goto a
	}
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah != af+1024 {
		goto a
	}
	ai = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ai != 0 {
		goto r
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[93])))
	if 7 < s {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ak != 72 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[93]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ab+787972+s<<2)+uint32(_consts[94]))) = l0
	return
r:
	return
s:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+160))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto r
}
func Fn2349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aE, b, t, u, v, K, w, L, x, N, y, O, z, P, A int32
	var aF, aG, Q, aH, R, aI, S, d, aJ, aK, T, aL, aM, aN, B, aO int32
	var C, aP, U, D, V, W, f, X, E, Y, F, Z, G, aa, H, ab int32
	var aQ, ac, aR, ad, I, aS, ae, aT, aU, e, aV, af, ag, aW, aX, aY int32
	var c, aZ, a0, g, ah, h, ai, aj, i, ak, al, j, am, an, ao, ap int32
	var k, aq, ar, J, l, a1, a2, a3, n, as, at, o, au, av, p, aw int32
	var ax, q, ay, az, r, aA, aB, aC int32
	var aD, a4, a5, a6 int64
	_, _, _ = aV, aY, a3
	s = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	t = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == s {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
		goto r
	case 5:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 24710
	aV = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	af = e + 5792
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 3 {
		goto z
	}
	ag = 5
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, e+98279, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aC = m.G1
	Fn1958(m, aC+8327, 524, aC+1003)
	a = m.M
c:
	m.G0 = b + 128
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24710
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, l+98279, b+32)
	a = m.M
	goto d
a:
	aZ = m.G57
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = 0
	Fn2007(m, a0, g, g, g)
	a = m.M
	ah = m.G1
	Fn1958(m, ah+8327, 527, ah+1003)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == g {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
m:
	U = 1
	switch l2 + -3 {
	case 0:
		E = s
		Y = U
		goto t
	case 1:
		W = U
		goto u
	case 2:
		goto B
	default:
		goto w
	}
n:
	A = 0
	aF = m.G1
	aG = Fn2256(m, l3, l1+l2<<2, b+64, A, b+96, l2, u, aF+8361, A)
	a = m.M
	if aG < A {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		d = Q
		goto C
	}
	aH = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < R {
		goto D
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = R + 1
D:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	d = S
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ != 0 {
		goto E
	}
	aK = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < T {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = T + 1
F:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
E:
	if 2 < uint32(l2) {
		c = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aN != 0 {
		goto G
	}
	J = l2
	goto i
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto p
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto q
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto r
G:
	B = l2 + 1
	if B == 3 {
		c = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aO == 0 {
		J = B
		goto i
	}
	C = l2 + 2
	if C == 3 {
		c = d
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aP == 0 {
		J = C
		goto i
	}
	c = d
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if E != 0 {
		I = E
		goto P
	}
	aQ = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ac {
		goto Q
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	I = ad
P:
	if Y == 0 {
		c = I
		goto a
	}
	aS = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ae {
		goto R
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = ae + 1
R:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	c = I
	goto a
u:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	E = f
	Y = W
	goto t
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	W = 0
	goto u
x:
	af = e + 6863
	goto y
z:
	ag = 3
	goto A
}
func Fn2350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aE, b, t, u, v, K, w, L, x, N, y, O, z, P, A int32
	var aF, aG, Q, aH, R, aI, S, d, aJ, aK, T, aL, aM, aN, B, aO int32
	var C, aP, U, D, V, W, f, X, E, Y, F, Z, G, aa, H, ab int32
	var aQ, ac, aR, ad, I, aS, ae, aT, aU, e, aV, af, ag, aW, aX, aY int32
	var c, aZ, a0, g, ah, h, ai, aj, i, ak, al, j, am, an, ao, ap int32
	var k, aq, ar, J, l, a1, a2, a3, n, as, at, o, au, av, p, aw int32
	var ax, q, ay, az, r, aA, aB, aC int32
	var aD, a4, a5, a6 int64
	_, _, _ = aV, aY, a3
	s = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	t = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == s {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
		goto r
	case 5:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 8231
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 24710
	aV = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	af = e + 5792
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 3 {
		goto z
	}
	ag = 5
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, e+98279, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aC = m.G1
	Fn1958(m, aC+8197, 529, aC+1003)
	a = m.M
c:
	m.G0 = b + 128
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24710
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, l+98279, b+32)
	a = m.M
	goto d
a:
	aZ = m.G57
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = 0
	Fn2007(m, a0, g, g, g)
	a = m.M
	ah = m.G1
	Fn1958(m, ah+8197, 532, ah+1003)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == g {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
m:
	U = 1
	switch l2 + -3 {
	case 0:
		E = s
		Y = U
		goto t
	case 1:
		W = U
		goto u
	case 2:
		goto B
	default:
		goto w
	}
n:
	A = 0
	aF = m.G1
	aG = Fn2256(m, l3, l1+l2<<2, b+64, A, b+96, l2, u, aF+8231, A)
	a = m.M
	if aG < A {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		d = Q
		goto C
	}
	aH = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < R {
		goto D
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = R + 1
D:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	d = S
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ != 0 {
		goto E
	}
	aK = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < T {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = T + 1
F:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
E:
	if 2 < uint32(l2) {
		c = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aN != 0 {
		goto G
	}
	J = l2
	goto i
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto p
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto q
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto r
G:
	B = l2 + 1
	if B == 3 {
		c = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aO == 0 {
		J = B
		goto i
	}
	C = l2 + 2
	if C == 3 {
		c = d
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aP == 0 {
		J = C
		goto i
	}
	c = d
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if E != 0 {
		I = E
		goto P
	}
	aQ = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ac {
		goto Q
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	I = ad
P:
	if Y == 0 {
		c = I
		goto a
	}
	aS = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ae {
		goto R
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = ae + 1
R:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	c = I
	goto a
u:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	E = f
	Y = W
	goto t
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	W = 0
	goto u
x:
	af = e + 6863
	goto y
z:
	ag = 3
	goto A
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, f, g, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, h int32
	var aX, aY, aZ, a0, a1, q, al, am, i, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, j, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, k int32
	var a5, a6, l int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 63885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+98279, b)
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
	Fn1958(m, aF+63851, 1714, aF+1003)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 63885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+98279, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[100])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[101])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 44 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+787972+ad<<2)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	q = Fn2282(m, aX, aW+1087, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		i = d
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
		k = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		k = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		j = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aQ != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn2256(m, l3, Q, b+64, F, b+80, l2, n, aM+63885, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn2256(m, l3, Q, b+64, B, b+80, l2, n, aH+63885, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aS == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn1958(m, an+63851, 1714, an+1003)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = i
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto i
}
func Fn2461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, f, g, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, h int32
	var aX, aY, aZ, a0, a1, q, al, am, i, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, j, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, k int32
	var a5, a6, l int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 63772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+98279, b)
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
	Fn1958(m, aF+63738, 1730, aF+1003)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 63772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+98279, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[108])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[109])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 44 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[109]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+787972+ad<<2)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	q = Fn2282(m, aX, aW+1088, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		i = d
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
		k = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		k = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		j = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aQ != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn2256(m, l3, Q, b+64, F, b+80, l2, n, aM+63772, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn2256(m, l3, Q, b+64, B, b+80, l2, n, aH+63772, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aS == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn1958(m, an+63738, 1730, an+1003)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = i
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto i
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, E, aC, o, F, u, G, v, H, w, aD, aE, x, I, y int32
	var J, p, aF, aG, aH, z, aI, aJ, K, A, B, L, aK, N, O, C int32
	var f, g, aL, aM, aN, aO, P, aP, Q, k, d, aQ, R, aR, aS, aT int32
	var aU, S, T, aV, U, aW, V, aX, aY, c, h, W, aZ, X, a0, Y int32
	var a1, a2, i, a3, a4, q, Z, aa, ab, ac, ad, ae, af, ag, a5, ah int32
	var a6, ai, a7, a8, a9, ba, aj, ak, al, am, an, D, ao, ap, aq, e int32
	var ar, j, as, at, au, av, l, r, bb, bc, bd, s, aw, ax, t, ay int32
	var az, aA, n int32
	var be int64
	_, _ = aH, bd
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	be = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto h
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 6533
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+98279, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aA = m.G1
	Fn2586(m, aA+6330, 311, aA+1061)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 6533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, r+98279, b+32)
	a = m.M
	goto c
t:
	l = f + 2
	goto b
u:
	l = f + 3
	goto b
f:
	aP = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[116])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if R == 0 {
		goto v
	}
	aR = m.G31
	aS = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, aR)
	a = m.M
	S = aS
w:
	T = 0
	if T <= S {
		goto x
	}
	e = 312
a:
	ar = m.G1
	Fn2586(m, ar+6330, e, ar+1061)
	a = m.M
	j = T
j:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if k == 0 {
		n = j
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		n = j
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		n = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = j
	goto e
l:
	K = (2 - l2) & 3
	if K == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 56 + l2<<2
	L = K
z:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if aK == 0 {
		l = A
		goto b
	}
	N = A + 1
	O = L + -1
	if O != 0 {
		A = N
		B = B + 4
		L = O
		goto z
	}
	C = N
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = C
	g = b + 56 + C<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 0 {
		l = f
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aM != 0 {
		goto B
	}
	l = f + 1
	goto b
q:
	z = 0
	aI = m.G1
	aJ = Fn2696(m, l3, F, b+64, z, b+56, l2, o, aI+6533, z)
	a = m.M
	if aJ < z {
		goto c
	}
	goto l
h:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	aD = m.G1
	aE = Fn2696(m, l3, F, b+64, w, b+56, l2, o, aD+6533, w)
	a = m.M
	if aE < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto i
B:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aN == 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO == 0 {
		goto u
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto A
	}
	goto f
v:
	aT = m.G31
	aU = m.Env.PyObject_SetAttr(m, d, Q, aT)
	a = m.M
	S = aU
	goto w
x:
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[117])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if V == 0 {
		goto G
	}
	aX = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	c = aX
H:
	h = 313
	if c == 0 {
		e = h
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
I:
	aZ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[118])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if Y == 0 {
		goto J
	}
	a1 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	i = a1
K:
	if i == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483645), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if q == 0 {
		e = h
		goto a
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
	a5 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[117])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ai == 0 {
		goto M
	}
	a7 = m.G5
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, d, ah, a7)
	a = m.M
	aj = a8
N:
	if 0 <= aj {
		goto O
	}
	e = 314
	goto a
G:
	aY = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	c = aY
	goto H
J:
	a2 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	i = a2
	goto K
L:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		e = h
		goto a
	}
	D = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ap = D
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		e = h
		goto a
	}
	ap = ao
P:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = h
	goto a
M:
	a9 = m.G5
	ba = m.Env.PyObject_SetAttr(m, d, ah, a9)
	a = m.M
	aj = ba
	goto N
O:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto j
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto j
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bd = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[120])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 41446
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+98279, b)
	a = m.M
c:
	Q = m.G1
	Fn2867(m, Q+41427, 30, Q+1585)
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
	Fn2867(m, at+41427, g, at+1585)
	a = m.M
	e = 0
	goto b
f:
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[123])))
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
	c = Fn2865(m, o, Y, Z)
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
	aI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	C = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[122])))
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
	aE = Fn2908(m, l3, l1+l2<<2, b+56, b+52, l2, A, aD+41446)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 41446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+98279, b+32)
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
	P = Fn2873(m, C)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[124])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[121])))
	F = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[124])))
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
	ao = Fn2873(m, F)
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
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a0 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24710
	aM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	U = g + 5792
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
	aP = m.Env.PyErr_Format(m, aO, g+98279, b)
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
	Fn3470(m, aG+5297, 292, aG+1529)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+98279, b+32)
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
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[127])))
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
	o = Fn3467(m, h, ad, ae)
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
	aJ = Fn3576(m, l3, l1+l2<<2, b+64, b+80, l2, x, aI+5382)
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
	U = g + 6863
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
	Fn3470(m, as+5297, 293, as+1529)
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
func Fn6354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+98279, b)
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
	Fn6214(m, aA+11596, 120, aA+2050)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+98279, b+32)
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
	m.Env.PyErr_SetString(m, aR, aP+46286)
	a = m.M
l:
	ar = m.G1
	Fn6214(m, ar+11596, 121, ar+2050)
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
	aJ = Fn6335(m, l3, G, b+64, b+56, l2, n, aI+11685, N)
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
	aE = Fn6335(m, l3, G, b+64, b+56, l2, n, aD+11685, J)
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
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[130])))
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[131])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[132])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[133])))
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
	Fn6214(m, al+11596, 122, al+2050)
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
func Fn6356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73694
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+98279, b)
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
	Fn6214(m, aA+73602, 131, aA+2050)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 73694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+98279, b+32)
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
	m.Env.PyErr_SetString(m, aR, aP+46286)
	a = m.M
l:
	ar = m.G1
	Fn6214(m, ar+73602, 132, ar+2050)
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
	aJ = Fn6335(m, l3, G, b+64, b+56, l2, n, aI+73694, N)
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
	aE = Fn6335(m, l3, G, b+64, b+56, l2, n, aD+73694, J)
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
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[130])))
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[131])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[134])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[133])))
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
	Fn6214(m, al+73602, 133, al+2050)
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
func Fn6433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	a2 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, k+98279, b)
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
	Fn6214(m, aF+78126, 699, aF+2050)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+98279, b+32)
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
	d = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[138])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[139])))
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
	aP = Fn6335(m, l3, J, b+64, b+96, l2, j, aO+78436, U)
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
	aK = Fn6335(m, l3, J, b+64, b+96, l2, j, aJ+78436, P)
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
	Fn6214(m, ao+78126, 700, ao+2050)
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
func Fn7116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 87037
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 98896
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+98279, b+16)
	a = m.M
b:
	az = m.G1
	Fn6817(m, az+86867, 198, az+2180)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[141])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[142])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[143])))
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
	Fn7117(m)
	a = m.M
n:
	Fn6772(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = m.G22
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = Fn7118(m, k, a9)
	a = m.M
	if ba != 0 {
		goto D
	}
	Fn7097(m, k, h, s, i)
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
	Fn6817(m, aw+86867, e, aw+2180)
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
	K = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[144])))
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
	aD = Fn7073(m, l3, l1+l2<<2, b+72, B, b+68, l2, z, aC+87037, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 87037
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 98896
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+98279, b+48)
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
	a7 = m.Env.PyErr_Format(m, a6, a4+30277, b)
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
	Fn6817(m, G+86867, 203, G+2180)
	a = m.M
	Fn7085(m, k, b+88, b+92, b+84)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	bb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = Fn6815(m, bd, b+76, -2147483647)
	a = m.M
	if n == am {
		goto j
	}
	an = 0
	be = m.G5
	Fn6850(m, n, an, an, be)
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
	Fn7097(m, k, h, s, i)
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
func Fn7130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[146])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 34707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, B+98279, b)
	a = m.M
b:
	ab = m.G1
	Fn6817(m, ab+34696, 371, ab+2180)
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
	Fn6817(m, aF+34696, h, aF+2180)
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
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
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
	d = Fn6815(m, r, al, am)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[149])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	u = Fn6814(m, t+727536, J, a5, c, a6, a7, a8)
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
	f = Fn6815(m, v, av, aw)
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
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	if R < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aR != 12 {
		goto p
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[148]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+825892+T<<2)+2428))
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
	aN = Fn7073(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, aM+34707, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 34707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, y+98279, b+32)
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
	ag = Fn6820(m, G)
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
func Fn7158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a5 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 50645
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+98279, b)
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
	Fn6817(m, aC+50581, 567, aC+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 50645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+98279, b+32)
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
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[149])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[156])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	l = Fn6815(m, k, ae, af)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[158])))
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
	aL = Fn7073(m, l3, L, b+64, D, b+56, l2, q, aK+50645, D)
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
	aG = Fn7073(m, l3, L, b+64, A, b+56, l2, q, aF+50645, A)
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
	Fn6817(m, ar+50581, 575, ar+2180)
	a = m.M
	n = 0
	goto q
h:
	aq = m.G1
	Fn6817(m, aq+50581, 574, aq+2180)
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
	Z = Fn6820(m, H)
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
func Fn7170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[160])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 32680
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+98279, b)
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
	Fn6817(m, aH+32629, 705, aH+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 32680
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+98279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[161])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[162])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 24 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[162]))) = ae
	g = *(*int32)(unsafe.Add(a, uint32(ad+825892+ae<<2)+2644))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	p = Fn7083(m, aZ, aY+3891, a0, c, a1, a2, a3)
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
	aP = Fn7073(m, l3, R, b+64, E, b+80, l2, l, aO+32680, E)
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
	aK = Fn7073(m, l3, R, b+64, A, b+80, l2, l, aJ+32680, A)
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
	Fn6817(m, ap+32629, 705, ap+2180)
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
func Fn7174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a6 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 11844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+98279, b)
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
	Fn6817(m, aC+11818, 729, aC+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 11844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, v+98279, b+32)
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
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[149])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[156])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	l = Fn6815(m, k, ae, af)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[158])))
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
	aL = Fn7073(m, l3, L, b+64, D, b+56, l2, q, aK+11844, D)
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
	aG = Fn7073(m, l3, L, b+64, A, b+56, l2, q, aF+11844, A)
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
	Fn6817(m, ar+11818, 738, ar+2180)
	a = m.M
	n = 0
	goto q
h:
	aq = m.G1
	Fn6817(m, aq+11818, 737, aq+2180)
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
	Z = Fn6820(m, H)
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
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[140])))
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
	aN = Fn7073(m, l3, l1+l2<<2, b+56, 0, b+52, F, w, aM+78436, G)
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
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[149])))
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[168])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[169])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[170])))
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
	r = Fn6815(m, l, am, al)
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
	Fn6817(m, aJ+78169, 858, aJ+2180)
	a = m.M
	o = v
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+98279, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+98279, b)
	a = m.M
	goto a
b:
	aC = m.G1
	Fn6817(m, aC+78169, 859, aC+2180)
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
	W = Fn6820(m, y)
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
	ba = Fn7144(m, d)
	a = m.M
	h = ba
	goto m
L:
	a9 = Fn7143(m, d)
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
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 10861
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+98279, b)
	a = m.M
a:
	Y = m.G1
	Fn7966(m, Y+10821, 250, Y+1698)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn7966(m, aH+10821, aG, aH+1698)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 253
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 252
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G20
	if R == aT {
		goto K
	}
	aU = m.G21
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn8112(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+10861, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 10861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+98279, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 252
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[173])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 254
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn7990(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 252
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[174])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G31
	if f == bf {
		goto w
	}
	bg = m.G30
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G31
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G35
	if J == bc {
		goto g
	}
	bd = m.G36
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G17
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn8151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 57518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+98279, b)
	a = m.M
a:
	Y = m.G1
	Fn7966(m, Y+57378, 266, Y+1698)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn7966(m, aH+57378, aG, aH+1698)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 269
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 268
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G20
	if R == aT {
		goto K
	}
	aU = m.G21
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn8112(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+57518, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 57518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+98279, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 268
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[173])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 270
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn7990(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 268
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[174])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G31
	if f == bf {
		goto w
	}
	bg = m.G30
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G31
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G35
	if J == bc {
		goto g
	}
	bd = m.G36
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G17
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn8181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 9433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+98279, b)
	a = m.M
a:
	Y = m.G1
	Fn7966(m, Y+9349, 439, Y+1698)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn7966(m, aH+9349, aG, aH+1698)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 442
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 441
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G20
	if R == aT {
		goto K
	}
	aU = m.G21
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn8112(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+9433, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 9433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+98279, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 441
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[175])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 443
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn7990(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 441
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[176])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G31
	if f == bf {
		goto w
	}
	bg = m.G30
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G31
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G35
	if J == bc {
		goto g
	}
	bd = m.G36
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G17
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn8182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 43133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+98279, b)
	a = m.M
a:
	Y = m.G1
	Fn7966(m, Y+42964, 445, Y+1698)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn7966(m, aH+42964, aG, aH+1698)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 448
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 447
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G20
	if R == aT {
		goto K
	}
	aU = m.G21
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn8112(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+43133, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 43133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+98279, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 447
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[177])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 449
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn7990(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 447
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[176])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G31
	if f == bf {
		goto w
	}
	bg = m.G30
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G31
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G35
	if J == bc {
		goto g
	}
	bd = m.G36
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G17
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 58216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+98279, b)
	a = m.M
a:
	Y = m.G1
	Fn7966(m, Y+58179, 451, Y+1698)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn7966(m, aH+58179, aG, aH+1698)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 454
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 453
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G20
	if R == aT {
		goto K
	}
	aU = m.G21
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn8112(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+58216, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 58216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+98279, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 453
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[178])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 455
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn7990(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 453
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[179])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G31
	if f == bf {
		goto w
	}
	bg = m.G30
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G31
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G35
	if J == bc {
		goto g
	}
	bd = m.G36
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G17
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 38030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+98279, b)
	a = m.M
a:
	Y = m.G1
	Fn7966(m, Y+37989, 672, Y+1698)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn7966(m, aH+37989, aG, aH+1698)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 675
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 674
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G20
	if R == aT {
		goto K
	}
	aU = m.G21
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn8112(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+38030, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 38030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+98279, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 674
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[173])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 676
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn7990(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 674
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[180])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G31
	if f == bf {
		goto w
	}
	bg = m.G30
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G31
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G35
	if J == bc {
		goto g
	}
	bd = m.G36
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G17
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, aQ, z, A, O, B, aR, aS, i, u, aT, aU, aV, v int32
	var P, j, Q, aW, aX, R, S, w, aY, aZ, a0, T, U, x, a1, V int32
	var W, X, Y, c, C, k, l, a2, a3, Z, a4, D, aa, E, ab, F int32
	var ac, G, ad, ae, a5, a6, a7, af, ag, ah, ai, aj, ak, d, al, am int32
	var an, a8, ao, a9, ap, ba, bb, e, H, I, aq, ar, bc, bd, f, as int32
	var J, at, au, av, be, bf, bg, bh, aw, ax, ay, az, bi, aA, bj, aB int32
	var bk, bl, s, aC, aD, o, h, p, g, aE, aF, aG, aH, aI, aJ, aK int32
	var K, L, q, r, aL, aM, n, y, aN, aO, t int32
	var bm int64
	_, _ = aV, a0
	N = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aQ = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == N {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 57518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, w+98279, b)
	a = m.M
a:
	X = m.G1
	Fn7966(m, X+57481, 723, X+1698)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		t = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		t = n
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		t = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = n
	goto c
e:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		n = r
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		n = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto d
m:
	if K == 0 {
		n = L
		goto d
	}
	q = K
	r = L
	goto e
n:
	aK = m.G1
	Fn7966(m, aK+57481, aJ, aK+1698)
	a = m.M
	K = aI
	L = 0
	goto m
b:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aI = o
	aJ = p
	goto n
p:
	k = 0
	l = Y
x:
	if C != 0 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G20
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a2 != a3 {
		goto z
	}
	if Z <= l {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(a4+l<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if aa < 1073741824 {
		F = D
		ac = aa
		goto q
	}
	G = D
r:
	d = G
	al = l + 1
A:
	if k == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	a8 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[172])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ap == 0 {
		goto B
	}
	ba = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	e = ba
C:
	H = 0
	I = 726
	if e != 0 {
		goto D
	}
	o = d
	h = c
	p = I
	g = H
	goto b
E:
	x = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if x != 0 {
		goto F
	}
	aI = 0
	aJ = 725
	goto n
G:
	if i == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = m.G20
	if Q == aW {
		goto H
	}
	aX = m.G21
	if Q != aX {
		goto E
	}
H:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		S = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	S = 0
I:
	Y = 0
	c = j
	C = S
	goto p
k:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	j = v
	goto i
l:
	B = 0
	aR = m.G1
	aS = Fn8112(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aR+57518, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS < B {
		goto G
	}
	if l2 != 0 {
		j = i
		goto i
	}
	if i != 0 {
		j = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 57518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+98279, b+32)
	a = m.M
	goto a
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto l
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	if V != 0 {
		Y = -1
		c = x
		C = V
		goto p
	}
	W = 0
	o = W
	h = x
	p = 725
	g = W
	goto b
L:
	bi = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[173])))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aB == 0 {
		goto M
	}
	bk = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	s = bk
N:
	if s != 0 {
		goto O
	}
	o = d
	h = c
	p = 727
	g = H
	goto b
f:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		ak = ah
		goto P
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	ak = aj
P:
	K = k
	L = ak
	goto m
y:
	ad = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ad != 0 {
		d = ad
		al = l
		goto A
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto f
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = Fn7990(m, ae, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	o = k
	h = c
	p = 725
	g = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
	G = F
	goto r
z:
	if Z <= l {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		G = E
		goto r
	}
	F = E
	ac = ab
	goto q
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	bb = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	e = bb
	goto C
D:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
R:
	ar = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto j
	}
	J = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		au = J
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto j
	}
	au = at
S:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		o = d
		h = c
		p = I
		g = H
		goto b
	}
	be = m.G31
	if f == be {
		goto t
	}
	bf = m.G30
	if f == bf {
		goto t
	}
	bg = m.G5
	if f != bg {
		goto T
	}
t:
	bh = m.G31
	ax = base.B2i32(f == bh)
U:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if ax == 0 {
		k = d
		l = al
		goto x
	}
	goto L
T:
	aw = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto U
	}
	o = d
	h = c
	p = I
	g = f
	goto b
M:
	bl = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	s = bl
	goto N
O:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = d
		r = s
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = d
		r = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = d
	r = s
	goto e
}
func Fn8256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aD, b, aE, x, y, F, z, aF, aG, g, s, aH, aI, aJ, t int32
	var G, d, H, I, aK, aL, e, J, K, L, aM, A, aN, j, N, u int32
	var aO, aP, aQ, O, P, Q, aR, aS, aT, R, c, S, T, U, B, aU int32
	var k, V, l, W, X, aV, n, Y, Z, aW, aX, C, D, aa, ab, ac int32
	var ad, o, ae, h, af, aY, aZ, i, ag, ah, ai, aj, ak, al, v, am int32
	var an, a0, a1, a2, a3, a4, ao, ap, aq, ar, as, at, au, av, p, q int32
	var aw, ax, ay, az, f, w, aA, aB, aC, r int32
	var a5 int64
	_, _, _ = aJ, aQ, a4
	E = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aE = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	if l3 == E {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 16115
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+98279, b+16)
	a = m.M
a:
	aC = m.G1
	Fn7966(m, aC+16088, 1068, aC+1698)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		r = f
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		r = f
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = f
	goto d
k:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q == 0 {
		f = p
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		f = p
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		f = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
	goto c
m:
	p = 0
	q = av
	goto k
n:
	au = m.G1
	Fn7966(m, au+16088, as, au+1698)
	a = m.M
	av = at
	goto m
e:
	as = 1077
	at = 0
	goto n
y:
	ar = m.G1
	Fn7966(m, ar+16088, 1076, ar+1698)
	a = m.M
	f = 0
	goto c
f:
	S = m.Env.PyObject_Size(m, d)
	a = m.M
	if S == -1 {
		goto b
	}
	T = m.Env.PyObject_Size(m, e)
	a = m.M
	if T == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if B == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aU == 0 {
		goto o
	}
	k = m.Env.PyLong_FromSsize_t(m, S-T)
	a = m.M
	if k == 0 {
		goto b
	}
	V = m.G5
	l = m.Env.PySlice_New(m, V, k, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if n == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G43
	if aW == aX {
		goto z
	}
	o = c
	ae = b + 84
	h = 0
	af = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	i = Fn7958(m, o, ae, af)
	a = m.M
	if h == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if i == 0 {
		goto e
	}
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v != 0 {
		goto B
	}
	as = 1078
	at = i
	goto n
C:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto D
	}
	aR = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Q, aS)
	a = m.M
	if aT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	R = Fn7969(m, A)
	a = m.M
	if R == 0 {
		goto e
	}
	c = R
	goto f
E:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
F:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, aL, b+80, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto t
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto y
	}
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[185])))
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[186])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if j == 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	c = j
	goto f
i:
	if l2 != 1 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto h
j:
	z = 0
	aF = m.G1
	aG = Fn8112(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aF+16115, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG < z {
		goto E
	}
	if l2 != 0 {
		d = g
		goto h
	}
	if g != 0 {
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 16115
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+98279, b+48)
	a = m.M
	goto a
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
b:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aq = m.G1
	Fn7966(m, aq+16088, 1077, aq+1698)
	a = m.M
	av = 0
	goto m
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = m.G1
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, a1+67404, b)
	a = m.M
	goto b
z:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
I:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto v
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	o = C
	ae = b + 80
	h = D
	af = 3
	goto A
B:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
K:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = e
	p = v
	q = i
	goto k
}
func Fn9072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aF, b, d, y, z, f, A, B, aG, v, w, C, D, E, aH int32
	var aI, g, F, G, H, I, J, K, L, N, O, P, q, Q, r, aJ int32
	var aK, aL, n, j, aM, aN, aO, R, S, T, s, x, aP, aQ, aR, U int32
	var V, aS, aT, h, W, X, aU, Y, aV, Z, aW, aX, c, aa, ab, e int32
	var aY, ac, aZ, a0, ad, a1, a2, a3, a4, ae, t, af, ag, ah, ai, aj int32
	var ak, al, am, an, k, ao, ap, aq, ar, as, a5, o, p, at, au, av int32
	var aw, ax, ay, az, u, a6, a7, a8, aA, aB, aC, aD, aE, l int32
	var a9 int64
	_, _ = aL, a8
	i = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		l = i
		goto b
	}
	y = 1
	if y < l2 {
		goto v
	}
	z = y
w:
	f = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if f != 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		l = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		az = i
		goto g
	}
	l = i
b:
	m.G0 = b + 80
	return l
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aE = m.G1
	Fn9025(m, aE+79387, 88, aE+1150)
	a = m.M
	l = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+98279, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = az
	goto b
x:
	aG = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	if l2 == 0 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
y:
	D = 1
	if l2 < D {
		goto A
	}
	E = D
B:
	aH = m.G1
	aI = Fn9066(m, l3, l1+l2<<2, b+64, d, b+60, E, v, aH+81865, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < 0 {
		goto C
	}
	if 0 < l2 {
		n = g
		goto e
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto D
	}
	G = l2
	H = F
E:
	if g == 0 {
		goto j
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto E
	}
	K = I
D:
	if uint32(l2+6) < 7 {
		n = g
		goto e
	}
	L = K + -1
F:
	if g == 0 {
		goto j
	}
	N = L + 8
	if N != 0 {
		L = N
		goto F
	}
	n = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto G
	}
	aM = m.G1
	aN = m.G6
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+46286)
	a = m.M
c:
	as = m.G1
	Fn9025(m, as+79387, 89, as+1150)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = a5
	p = 0
l:
	if o == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		l = p
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		l = p
		goto b
	}
	az = p
	goto g
v:
	z = l2
	goto w
k:
	if l2 < 1 {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	n = q
	goto e
A:
	E = l2
	goto B
C:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+98279, b)
	a = m.M
	goto a
G:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	S = b + 68
	T = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[189])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[190])))
	if x != aP {
		goto K
	}
	U = 24
L:
	V = *(*int32)(unsafe.Add(a, uint32(s+U)))
	if V == 0 {
		goto n
	}
	aS = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, S, -2147483646, 0)
	a = m.M
	h = aS
M:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if h == 0 {
		goto c
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[191])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto N
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	c = aW
O:
	if c == 0 {
		k = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ac == 0 {
		goto Q
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+15237)
	a = m.M
	if a0 != 0 {
		k = e
		goto d
	}
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ad != 0 {
		t = ad
		goto q
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		k = e
		goto d
	}
	a2 = m.G1
	a3 = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+46857)
	a = m.M
	k = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if c == 0 {
		goto c
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
n:
	aT = m.Env.PyObject_VectorcallDict(m, s, S, int32(-2147483646), int32(0))
	a = m.M
	h = aT
	goto M
K:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aQ&8 == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)+28))
	U = aR
	goto L
N:
	aX = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	c = aX
	goto O
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		o = n
		p = al
		goto l
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	o = n
	p = an
	goto l
Q:
	ae = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if ae == 0 {
		k = e
		goto d
	}
	t = ae
	goto q
}
func Fn9215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aG, b, aH, y, z, I, aI, aJ, g, q, aK, aL, aM, r, J int32
	var e, h, aN, A, i, aO, K, B, s, aP, aQ, aR, L, N, O, C int32
	var P, aS, j, c, d, Q, R, aT, aU, l, S, T, aV, U, V, W int32
	var X, Y, Z, aa, ab, o, aW, k, f, aX, ac, aY, aZ, a0, a1, a2 int32
	var D, ad, ae, E, a3, af, F, ag, a4, a5, G, a6, t, ah, u, ai int32
	var aj, ak, v, al, am, an, ao, ap, aq, ar, w, as, at, au, av, aw int32
	var ax, ay, az, a7, aA, aB, aC, n, x, aD, aE, aF, p int32
	var a8 int64
	_, _ = aM, aR
	H = 0
	aG = m.G0
	b = aG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aH = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == H {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 59872
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 98896
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+98279, b)
	a = m.M
a:
	aF = m.G1
	Fn9098(m, aF+59844, 178, aF+1671)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
q:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
y:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	l = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aV = m.G1
	if l == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if c == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if j == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if d == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto b
	}
A:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		n = aA
		goto t
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	n = aC
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		p = n
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		p = n
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		p = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = n
	goto c
B:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
C:
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
D:
	aS = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	c = C
	d = aS
	goto q
E:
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
h:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)+92))
	A = aN
F:
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		goto G
	}
	aO = m.G5
	if i != aO {
		goto B
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if K != 0 {
		A = K
		goto F
	}
	B = 0
	j = B
	c = B
	d = B
	goto q
o:
	if l2 != 1 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	e = r
	goto h
p:
	aI = m.G1
	aJ = Fn9184(m, l3, l1+l2<<2, b+56, b+52, l2, y, aI+59872)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ < 0 {
		goto E
	}
	if l2 != 0 {
		e = g
		goto h
	}
	if g != 0 {
		e = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59872
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+98279, b+32)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto p
z:
	o = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aW = m.G22
	if o == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int32)(unsafe.Add(a, uint32(aW)))
	if k != f {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	u = o
K:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = j
	if v == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		goto A
	}
	goto b
d:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+92))
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	if w == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if l != 0 {
		goto L
	}
	aw = 180
M:
	if l != 0 {
		goto N
	}
	ax = aV + 1671
O:
	if d == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a7 = m.G1
	Fn9098(m, a7+59844, aw, ax)
	a = m.M
	n = 0
	goto t
J:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if ac&67108864 == 0 {
		goto P
	}
	aY = Fn9211(m, k, f)
	a = m.M
	G = aY
u:
	if G == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	t = a6
v:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = ah
	if t == ah {
		goto i
	}
	u = t
	goto K
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto e
	}
	if -1 < ac {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if a1&1073741824 == 0 {
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a2&64 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if D == 0 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ad < 1 {
		goto d
	}
	ae = ad
	E = D + 16
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 == f {
		t = o
		goto v
	}
	af = ae + -1
	if af == 0 {
		goto d
	}
	ae = af
	E = E + 4
	goto R
e:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, k, f)
	a = m.M
	G = a5
	goto u
Q:
	F = k
S:
	if F == 0 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+128))
	if ag != f {
		F = ag
		goto S
	}
	t = o
	goto v
T:
	a4 = m.G14
	G = base.B2i32(f == a4)
	goto u
L:
	aw = 0
	goto M
N:
	ax = 0
	goto O
}
func Fn9562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aJ, b, I, w, x, J, y, K, z, L, A, aK, aL, N, aM int32
	var O, aN, P, B, Q, aO, R, aP, S, C, aQ, l, aR, aS, aT, n int32
	var T, U, o, V, W, p, X, D, E, F, Y, aU, Z, aV, aa, G int32
	var aW, ab, aX, ac, i, c, aY, ad, f, aZ, ae, a0, g, a1, af, ag int32
	var ah, a2, a3, a4, q, ai, aj, r, ak, al, am, a5, an, ao, a6, a7 int32
	var a8, a9, ap, aq, ba, bb, ar, as, bc, at, d, bd, au, be, av, bf int32
	var bg, aw, s, ax, ay, az, aA, H, aB, e, aC, h, t, aD, aE, u int32
	var aF, aG, v, aH, aI, j int32
	var bh, bi int64
	_, _, _ = aT, a1, a4
	k = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == k {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81865
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	af = g + 5792
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto y
	}
	ag = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto A
	}
	ah = g + 24710
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, g+98279, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	am = m.G1
	Fn9448(m, am+80623, 104, am+741)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
o:
	ao = 0
	if ao <= an {
		goto C
	}
	e = 119
a:
	aC = m.G1
	Fn9448(m, aC+80623, e, aC+741)
	a = m.M
	h = ao
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = h
	goto c
D:
	a5 = m.Env.PyObject_SetAttr(m, f, ad, i)
	a = m.M
	an = a5
	goto o
d:
	aY = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[196])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ae == 0 {
		goto D
	}
	a0 = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, ad, i)
	a = m.M
	an = a0
	goto o
k:
	switch l2 + -1 {
	case 0:
		D = 0
		E = k
		goto q
	case 1:
		W = k
		goto r
	case 2:
		goto E
	default:
		goto v
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
l:
	A = 0
	aK = m.G1
	aL = Fn9537(m, l3, l1+l2<<2, b+64, A, b+80, l2, w, aK+81865, A)
	a = m.M
	if aL < A {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		B = N
		goto F
	}
	aM = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < O {
		goto G
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = O + 1
G:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	B = P
F:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		C = Q
		goto H
	}
	aO = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < R {
		goto I
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	C = S
H:
	if l2 != 0 {
		i = B
		c = C
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 0 {
		i = B
		c = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, l+98279, b+32)
	a = m.M
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		G = D
		goto N
	}
	aU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Z {
		goto O
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	G = aa
N:
	if E != 0 {
		i = G
		c = E
		goto d
	}
	aW = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ab {
		goto P
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ab + 1
P:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	i = G
	c = ac
	goto d
r:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	D = p
	E = W
	goto q
E:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	W = o
	goto r
w:
	af = g + 6863
	goto x
y:
	ag = 1
	goto z
A:
	ah = g + 98896
	goto B
C:
	a6 = m.G31
	if c == a6 {
		goto s
	}
	a7 = m.G30
	if c == a7 {
		goto s
	}
	a8 = m.G5
	if c != a8 {
		goto S
	}
s:
	a9 = m.G31
	aq = base.B2i32(c == a9)
T:
	if aq == 0 {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G21
	if ba != bb {
		goto V
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	d = c
j:
	bd = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[197])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if av == 0 {
		goto W
	}
	bf = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, f, au, d)
	a = m.M
	aw = bf
X:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw < 0 {
		goto Y
	}
	if 1073741823 < s {
		goto t
	}
	ax = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		h = ay
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	h = aA
	goto p
S:
	ap = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ap {
		aq = ap
		goto T
	}
	e = 120
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = m.G21
	at = Fn9439(m, bc, b+68, -2147483648, 0)
	a = m.M
	if at != 0 {
		d = at
		goto j
	}
	e = 120
	goto a
V:
	as = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if as != 0 {
		d = as
		goto j
	}
	e = 120
	goto a
W:
	bg = m.Env.PyObject_SetAttr(m, f, au, d)
	a = m.M
	aw = bg
	goto X
Y:
	H = 120
	if 1073741823 < s {
		e = H
		goto a
	}
	aB = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		e = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = H
	goto a
}
func Fn9737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aN, b, N, B, C, O, D, P, E, Q, aO, aP, R, aQ, l int32
	var S, F, T, aR, U, aS, V, G, aT, n, aU, aV, aW, o, W, X int32
	var p, Y, Z, q, aa, H, I, J, ab, aX, r, ac, K, aY, ad, aZ int32
	var ae, f, g, af, s, L, ag, a0, ah, ai, d, a1, h, a2, aj, ak int32
	var al, a3, a4, a5, t, am, an, u, ao, ap, aq, a6, ar, as, at, au int32
	var c, av, aw, ax, a7, v, a8, a9, ay, ba, w, az, aA, i, aB, aC int32
	var aD, aE, aF, aG, e, x, aH, aI, y, aJ, aK, z, aL, aM, j int32
	var bb, bc, A int64
	_, _, _, _ = aW, a1, a2, a5
	k = 0
	aN = m.G0
	b = aN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == k {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 30047
	a2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	aj = h + 5792
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto x
	}
	ak = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto z
	}
	al = h + 24710
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, h+98279, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn9635(m, aq+30031, 43, aq+1124)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		j = e
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		j = e
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = e
	goto c
o:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	e = aG
	goto a
j:
	aB = m.G1
	Fn9635(m, aB+30031, 43, aB+1124)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		e = 0
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	aE = 0
	if aD != 0 {
		e = aE
		goto a
	}
	aF = i
	aG = aE
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
D:
	a7 = m.G2
	v = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[204])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[205])))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[206])))
	w = Fn9726(m, a8, a7+5457, a9, c, ay, ay, ba)
	a = m.M
	if w == 0 {
		i = c
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		e = w
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA == 0 {
		aF = c
		aG = w
		goto o
	}
	e = w
	goto a
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+152))
	ar = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto p
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		i = as
		goto j
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	i = au
	goto j
d:
	af = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[201])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[202])))
	if ag < 1 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a0 != 36 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[202]))) = ai
	d = *(*int32)(unsafe.Add(a, uint32(ah+851924+ai<<2)+500))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	a1 = m.Env.PyObject_Init(m, d, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto p
k:
	switch l2 + -1 {
	case 0:
		H = 0
		I = k
		goto r
	case 1:
		Z = k
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	aO = m.G1
	aP = Fn9724(m, l3, l1+l2<<2, b+64, b+80, l2, B, aO+30047)
	a = m.M
	if aP < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R != 0 {
		F = R
		goto F
	}
	aQ = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[200])))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	F = l
F:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		G = T
		goto H
	}
	aR = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < U {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = U + 1
I:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	G = V
H:
	if l2 != 0 {
		f = F
		g = G
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT != 0 {
		f = F
		g = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 30047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, n+98279, b+32)
	a = m.M
	goto e
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto m
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto n
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if H != 0 {
		K = H
		goto N
	}
	aX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[200])))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	K = r
N:
	if I != 0 {
		f = K
		g = I
		goto d
	}
	aY = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ad {
		goto P
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ad + 1
P:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = K
	g = ae
	goto d
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	H = q
	I = Z
	goto r
E:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	Z = p
	goto s
v:
	aj = h + 6863
	goto w
x:
	ak = 1
	goto y
z:
	al = h + 98896
	goto A
}
func Fn9945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aA, b, K, n, L, v, N, w, O, x, P, y, aB, aC, z int32
	var Q, A, R, B, S, o, aD, aE, aF, C, aG, aH, T, U, D, E int32
	var aI, F, G, g, h, aJ, aK, aL, aM, V, aN, W, e, f, i, aO int32
	var X, aP, aQ, c, H, Y, d, Z, aa, aR, aS, ab, p, ac, aT, aU int32
	var aV, aW, q, I, ad, ae, af, ag, ah, ai, aj, ak, al, am, j, an int32
	var ao, ap, aq, ar, as, k, r, aX, aY, aZ, s, at, au, t, av, aw int32
	var u, ax, ay, az, l int32
	var a0, a1 int64
	_, _ = aF, aZ
	J = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == J {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 3988
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+98279, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	az = m.G1
	Fn9771(m, az+3966, 523, az+2156)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 3988
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+98279, b+32)
	a = m.M
	goto c
x:
	k = h + 2
	goto a
y:
	k = h + 3
	goto a
z:
	k = l2 + E
	goto a
f:
	aN = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[209])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if X == 0 {
		goto A
	}
	aP = m.T0[X].(func(*base.Module, int32, int32) int32)(m, i, W)
	a = m.M
	c = aP
B:
	H = 0
	if c == H {
		I = H
		goto i
	}
	Y = 0
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == Y {
		I = Y
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G20
	if aR != aS {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab <= p {
		goto n
	}
	if p <= ab>>1 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aT+p<<2))) = d
b:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto q
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
q:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if f == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		l = j
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		l = j
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = j
	goto e
s:
	T = 3
	U = l2 & T
	if U == T {
		G = l2
		goto G
	}
	D = b + 80 + l2<<2
	E = 0
H:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		goto z
	}
	F = E + 1
	if U^F != 3 {
		D = D + 4
		E = F
		goto H
	}
	G = l2 + F
G:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + G<<2
	h = G
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		k = h
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aK != 0 {
		goto J
	}
	k = h + 1
	goto a
u:
	C = 0
	aG = m.G1
	aH = Fn9873(m, l3, L, b+64, C, b+80, l2, n, aG+3988, C)
	a = m.M
	if aH < C {
		goto c
	}
	goto s
k:
	if l2 != 3 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = 0
	aB = m.G1
	aC = Fn9873(m, l3, L, b+64, y, b+80, l2, n, aB+3988, y)
	a = m.M
	if aC < y {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto l
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto m
J:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aM == 0 {
		goto y
	}
	V = h + 4
	if V != 3 {
		g = g + 16
		h = V
		goto I
	}
	goto f
A:
	aQ = m.Env.PyObject_GetAttr(m, i, W)
	a = m.M
	c = aQ
	goto B
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	Fn9747(m, c)
	a = m.M
	Fn9747(m, I)
	a = m.M
	ad = m.G1
	Fn9771(m, ad+3966, 528, ad+2156)
	a = m.M
	j = H
	goto q
t:
	I = d
	goto i
E:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483646), int32(0))
	a = m.M
	if q != 0 {
		goto Q
	}
	goto t
n:
	aU = m.Env.PyList_Append(m, c, d)
	a = m.M
	if aU < 0 {
		goto t
	}
	goto b
	goto b
}
func Fn9974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, g, h, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, i int32
	var aX, aY, aZ, a0, a1, q, al, am, j, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, k, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, l int32
	var a5, a6, f int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 2936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+98279, b)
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
	Fn9771(m, aF+2913, 1021, aF+2156)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 2936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+98279, b+32)
	a = m.M
	goto b
u:
	k = h + 2
	goto a
v:
	k = h + 3
	goto a
w:
	k = l2 + H
	goto a
e:
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[213])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[214])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 56 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[214]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+852516+ad<<2)+2520))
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	i = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	q = Fn9939(m, aX, aW+5530, aY, d, aZ, a0, a1)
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
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + J<<2
	h = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if aP == 0 {
		k = h
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aQ != 0 {
		goto E
	}
	k = h + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn9873(m, l3, Q, b+64, F, b+80, l2, n, aM+2936, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn9873(m, l3, Q, b+64, B, b+80, l2, n, aH+2936, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aS == 0 {
		goto v
	}
	Z = h + 4
	if Z != 3 {
		g = g + 16
		h = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn9771(m, an+2913, 1021, an+2156)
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
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		j = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	j = ah
	goto i
}
