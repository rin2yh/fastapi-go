//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p105"
	"unsafe"
)

func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, Q, aS, s, R, B, S, C, T, D, aT, aU, E, U, F int32
	var V, t, aV, aW, aX, G, aY, aZ, W, H, I, X, a0, Y, Z, J int32
	var j, k, a1, a2, a3, a4, aa, ab, ac, e, a5, K, a6, n, ad, ae int32
	var a7, a8, a9, af, c, ba, ag, bb, ah, bc, bd, l, be, bf, o, p int32
	var ai, aj, L, N, ak, al, f, g, u, v, d, am, an, ao, ap, aq int32
	var ar, O, bg, bh, bi, bj, as, at, au, av, bk, P, aw, bl, bm, ax int32
	var bn, bo, ay, az, aA, aB, aC, aD, aE, aF, aG, h, aH, i, w, aI int32
	var aJ, x, aK, aL, q, y, bp, bq, br, z, aM, aN, A, aO, aP, aQ int32
	var r int32
	var bs int64
	_, _ = aX, br
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 40317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aQ = m.G1
	Fn393(m, aQ+40298, 1835, aQ+1936)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 40317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+98279, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, K, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		c = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
	c = n
o:
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto C
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	l = bc
D:
	if l == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G43
	if be == bf {
		goto F
	}
	f = 0
	g = c
	u = b + 68
	v = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	d = Fn404(m, g, u, v)
	a = m.M
	if f == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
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
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	O = 1837
	if d == 0 {
		h = O
		goto a
	}
	bg = m.G31
	if d == bg {
		goto r
	}
	bh = m.G30
	if d == bh {
		goto r
	}
	bi = m.G5
	if d != bi {
		goto G
	}
r:
	bj = m.G31
	at = base.B2i32(d == bj)
H:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if at == 0 {
		goto I
	}
	bk = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		i = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[5])))
	i = bm
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = i
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		r = i
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = i
	goto e
t:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	X = W
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		q = H
		goto b
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto K
	}
	J = Y
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = J
	k = b + 56 + J<<2
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto M
	}
	q = j + 1
	goto b
w:
	G = 0
	aY = m.G1
	aZ = Fn529(m, l3, R, b+64, G, b+56, l2, s, aY+40317, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto t
m:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = 0
	aT = m.G1
	aU = Fn529(m, l3, R, b+64, D, b+56, l2, s, aT+40317, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto n
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	aa = j + 4
	if aa != 2 {
		j = aa
		k = k + 16
		goto L
	}
	goto f
a:
	aH = m.G1
	Fn393(m, aH+40298, h, aH+1936)
	a = m.M
	i = 0
	goto j
l:
	h = 1837
	goto a
B:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto R
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	af = Fn415(m, K)
	a = m.M
	if af == 0 {
		goto l
	}
	c = af
	goto o
C:
	bd = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	l = bd
	goto D
u:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto l
E:
	aD = 1837
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		h = aD
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		h = aD
		goto a
	}
	aG = c
	goto u
F:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
S:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
T:
	L = 3
	N = b + 64
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		f = p
		g = o
		u = N
		v = L
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		f = p
		g = o
		u = N
		v = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
	g = o
	u = N
	v = L
	goto h
U:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		h = O
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC == 0 {
		aG = d
		goto u
	}
	h = O
	goto a
G:
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < 0 {
		goto U
	}
	at = as
	goto H
I:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if ay != 0 {
		i = ay
		goto j
	}
	h = 1840
	goto a
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 48216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, x+98279, b)
	a = m.M
a:
	a3 = m.G1
	Fn393(m, a3+48197, 3418, a3+1936)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[8])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[9])))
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
	Fn373(m, n)
	a = m.M
	Fn373(m, p)
	a = m.M
	aV = m.G1
	Fn393(m, aV+48197, q, aV+1936)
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
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10])))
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
	a7 = Fn529(m, l3, l1+l2<<2, b+64, L, b+76, l2, J, a6+48216, L)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 48216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+98279, b+32)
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
	an = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[8])))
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
	ah = Fn428(m, bm)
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
	aq = Fn428(m, bv)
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
	aP = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[11])))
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
	bJ = Fn445(m, aH, bI)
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
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, J, aF, o, K, x, L, y, N, z, aG, aH, A, O, B int32
	var P, p, aI, aJ, aK, C, aL, aM, Q, D, E, R, aN, S, T, F int32
	var g, h, aO, aP, aQ, aR, U, V, aS, aT, aU, G, aV, j, W, X int32
	var aW, aX, aY, Y, c, aZ, Z, a0, aa, a1, a2, e, q, ab, a3, a4 int32
	var H, I, ac, ad, ae, af, k, ag, i, ah, d, ai, aj, ak, al, am int32
	var a5, a6, r, an, ao, ap, aq, ar, as, at, au, f, s, av, aw, t int32
	var ax, ay, l, u, a7, a8, a9, v, az, aA, w, aB, aC, aD, n int32
	var ba int64
	_, _ = aK, a9
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	ba = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 15738
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+98279, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	aD = m.G1
	Fn393(m, aD+15719, 4192, aD+1936)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 15738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+98279, b+32)
	a = m.M
	goto b
x:
	l = g + 2
	goto a
y:
	l = g + 3
	goto a
e:
	V = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	aV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aU, G, aV)
	a = m.M
	if j == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		c = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	c = j
m:
	aZ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[15])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aa == 0 {
		goto A
	}
	a1 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	e = a1
B:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto C
	}
	if 1073741823 < q {
		goto n
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G43
	if a3 == a4 {
		goto D
	}
	k = e
	ag = b + 60
	i = 0
	ah = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	d = Fn404(m, k, ag, ah)
	a = m.M
	if i == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if d == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	r = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if r != 0 {
		goto G
	}
	ap = m.G1
	Fn393(m, ap+15719, 4207, ap+1936)
	a = m.M
G:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		f = r
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		f = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		n = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = f
	goto d
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
I:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		l = D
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
	h = b + 72 + F<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		l = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto K
	}
	l = g + 1
	goto a
u:
	C = 0
	aL = m.G1
	aM = Fn529(m, l3, K, b+56, C, b+72, l2, o, aL+15738, C)
	a = m.M
	if aM < C {
		goto b
	}
	goto q
k:
	if l2 != 2 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aG = m.G1
	aH = Fn529(m, l3, K, b+56, z, b+72, l2, o, aG+15738, z)
	a = m.M
	if aH < z {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto y
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto J
	}
	goto e
r:
	f = 0
	goto i
h:
	au = m.G1
	Fn393(m, au+15719, 4206, au+1936)
	a = m.M
	goto r
z:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, X, aX)
	a = m.M
	if aY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn415(m, G)
	a = m.M
	if Y == 0 {
		goto h
	}
	c = Y
	goto m
A:
	a2 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	e = a2
	goto B
C:
	if 1073741823 < q {
		goto s
	}
	as = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	at = m.G1
	Fn393(m, at+15719, 4206, at+1936)
	a = m.M
	goto r
D:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	k = H
	ag = b + 56
	i = I
	ah = 2
	goto E
}
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bG = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 75312
	a5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	aj = k + 5792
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
	al = k + 24710
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, k+98279, b)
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
	Fn393(m, ao+75301, 6085, ao+1936)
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
	Fn373(m, t)
	a = m.M
	Fn373(m, v)
	a = m.M
	Fn373(m, u)
	a = m.M
	aO = m.G1
	Fn393(m, aO+75301, w, aO+1936)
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
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	E = 6090
	bb = m.G25
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	p = Fn404(m, bc, b+60, -2147483647)
	a = m.M
	if p == T {
		l = T
		n = E
		goto b
	}
	q = 0
	Fn406(m, p, q, q)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[8])))
	ai = Fn563(m, g, a4)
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
	aY = Fn529(m, l3, l1+l2<<2, b+56, O, b+72, l2, K, aX+75312, O)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 75312
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 98896
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, z+98279, b+32)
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
	aj = k + 6863
	goto B
C:
	ak = 1
	goto D
E:
	al = k + 98896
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
	bs = Fn787(m, j, h)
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
	m.Env.PyErr_SetString(m, bm, bk+67658)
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
	bD = Fn426(m, c, e, 0)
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
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, R, aW, w, S, F, T, G, U, aX, aY, H, V, I, W int32
	var x, aZ, a0, a1, a2, a3, X, J, K, Y, a4, Z, aa, L, n, o int32
	var a5, a6, a7, a8, ab, a9, ac, ad, c, ba, ae, bb, bc, g, af, ag int32
	var ah, bd, y, ai, be, aj, bf, ak, bg, bh, d, al, bi, N, bj, t int32
	var am, an, bk, bl, bm, ao, p, ap, aq, z, O, bn, bo, bp, ar, as int32
	var bq, br, h, at, au, P, av, q, aw, ax, A, ay, az, aA, aB, aC int32
	var aD, i, r, j, k, aE, aF, aG, aH, aI, aJ, s, aK, Q, aL, e int32
	var f, aM, aN, l, B, aO, aP, u, C, bs, bt, bu, D, aQ, aR, E int32
	var aS, aT, aU, v int32
	var bv int64
	_, _ = a1, bu
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto l
	}
	S = l1 + l2<<2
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24710
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, x+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aU = m.G1
	Fn941(m, aU+87659, 117, aU+825)
	a = m.M
	v = 0
f:
	m.G0 = b + 80
	return v
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, C+98279, b+32)
	a = m.M
	goto d
z:
	u = n + 2
	goto a
A:
	u = n + 3
	goto a
g:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[22])))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ae == 0 {
		goto B
	}
	bb = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	g = bb
C:
	if g != 0 {
		goto D
	}
	s = 118
b:
	aK = m.G1
	Fn941(m, aK+87659, s, aK+825)
	a = m.M
	Q = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL == Q {
		l = Q
		goto i
	}
	e = aL
	f = Q
c:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		l = f
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		l = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = f
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		v = l
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		v = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		v = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = l
	goto f
n:
	X = (2 - l2) & 3
	if X == 0 {
		L = l2
		goto E
	}
	J = l2
	K = b + 56 + l2<<2
	Y = X
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		u = J
		goto a
	}
	Z = J + 1
	aa = Y + -1
	if aa != 0 {
		J = Z
		K = K + 4
		Y = aa
		goto F
	}
	L = Z
E:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = L
	o = b + 56 + L<<2
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a5 == 0 {
		u = n
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a6 != 0 {
		goto H
	}
	u = n + 1
	goto a
w:
	a2 = m.G1
	a3 = Fn1073(m, l3, S, b+64, b+56, l2, w, a2+87864)
	a = m.M
	if a3 < 0 {
		goto d
	}
	goto n
l:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto g
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	aX = m.G1
	aY = Fn1073(m, l3, S, b+64, b+56, l2, w, aX+87864)
	a = m.M
	if aY < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto n
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto m
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a7 == 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if a8 == 0 {
		goto A
	}
	ab = n + 4
	if ab != 2 {
		n = ab
		o = o + 16
		goto G
	}
	goto g
B:
	bc = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	g = bc
	goto C
D:
	af = m.Env.PyObject_IsInstance(m, ad, g)
	a = m.M
	if af != -1 {
		goto M
	}
	aC = g
	aD = 118
N:
	i = 0
	r = aC
	j = 0
	k = aD
j:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if j == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		s = k
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		s = k
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		s = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = k
	goto b
M:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if af != 0 {
		goto O
	}
	bd = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		e = c
		f = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
	e = c
	f = y
	goto c
O:
	be = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[24])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ak == 0 {
		goto P
	}
	bg = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	d = bg
Q:
	if d != 0 {
		goto R
	}
	s = 120
	goto b
P:
	bh = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	d = bh
	goto Q
R:
	al = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[26])))
	bj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bi, N, bj)
	a = m.M
	if t == 0 {
		goto S
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		p = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = am + 1
	p = t
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = b + 68
	aq = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[27])))
	O = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[28])))
	if O != bn {
		goto T
	}
	ar = 24
U:
	as = *(*int32)(unsafe.Add(a, uint32(z+ar)))
	if as == 0 {
		goto r
	}
	bq = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, ap, -2147483646, 0)
	a = m.M
	h = bq
V:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	P = 120
	av = 0
	if h != 0 {
		goto W
	}
	i = 0
	r = d
	j = av
	k = P
	goto j
t:
	aC = d
	aD = 120
	goto N
S:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto X
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, an, bl)
	a = m.M
	if bm == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	ao = Fn948(m, N)
	a = m.M
	if ao == 0 {
		goto t
	}
	p = ao
	goto q
r:
	br = m.Env.PyObject_VectorcallDict(m, z, ap, int32(-2147483646), int32(0))
	a = m.M
	h = br
	goto V
T:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bo&8 == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O)+28))
	ar = bp
	goto U
W:
	q = m.Env.PySet_New(m, h)
	a = m.M
	if q == 0 {
		i = 0
		r = d
		j = h
		k = P
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	A = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	if A == 0 {
		i = q
		r = d
		j = av
		k = P
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		e = c
		f = A
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		e = c
		f = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = c
	f = A
	goto c
}
func Fn1822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1650(m, l0)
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
	Fn1800(m)
	a = m.M
	Fn1639(m, a0+48883, c, a0+787)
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31])))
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
	m.Env.PyErr_SetString(m, a6, a4+30419)
	a = m.M
	c = L
	goto a
H:
	N = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	v = 428
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	h = Fn1628(m, a8, b+8, 1)
	a = m.M
	if h == 0 {
		c = v
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[29])))
	i = Fn1783(m, h, ba)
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
	D = Fn1637(m, r, aa, ab, ac)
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
	u = Fn1637(m, t, aH, aI, aJ)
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
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[32])))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[33])))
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
	az = Fn1646(m, F)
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[34])))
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
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[35])))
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
	Fn1639(m, bJ+23012, bF, bJ+787)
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
	au = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[35])))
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
	az = Fn1826(m, l, q)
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
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 46917
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, bn+63452, c)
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
	cc = Fn1661(m, aU, cb)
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
	bj = Fn1826(m, g, k)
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
func Fn2348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	bq = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 7790
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24710
	bh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto B
	}
	aq = f + 5792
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
	bk = m.Env.PyErr_Format(m, bj, f+98279, b)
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
	Fn1958(m, aR+7756, 519, aR+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 7790
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, p+98279, b+32)
	a = m.M
	goto d
a:
	bl = m.G57
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	i = 0
	Fn2007(m, bm, i, i, i)
	a = m.M
	as = m.G1
	Fn1958(m, as+7756, 522, as+1003)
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
	aV = Fn2256(m, l3, l1+l2<<2, b+64, D, b+96, l2, w, aU+7790, D)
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
	aq = f + 6863
	goto C
D:
	ar = 3
	goto E
}
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 41486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+98279, b)
	a = m.M
b:
	aN = m.G1
	Fn2867(m, aN+41467, 20, aN+1585)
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
	V = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[42])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[44])))
	k = Fn2909(m, b+92, bh)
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
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[48])))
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
	Fn2867(m, aI+41467, p, aI+1585)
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[41])))
	c = Fn2863(m, aW)
	a = m.M
	if c != 0 {
		goto y
	}
	R = m.G1
	Fn2867(m, R+41467, 22, R+1585)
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
	aR = Fn2908(m, l3, l1+l2<<2, b+64, b+60, l2, A, aQ+41486)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 41486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, r+98279, b+32)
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
	aB = Fn2865(m, o, az, aA)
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[43])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[49])))
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[50])))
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
	aq = Fn2873(m, J)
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
func Fn2915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	by = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 64481
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, x+98279, b)
	a = m.M
c:
	T = m.G1
	Fn2867(m, T+64462, 41, T+1585)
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
	Fn2867(m, aT+64462, c, aT+1585)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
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
	aZ = Fn2908(m, l3, l1+l2<<2, b+56, b+52, l2, B, aY+64481)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 64481
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+98279, b+32)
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
	S = Fn2873(m, D)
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
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[53])))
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
	ad = Fn2873(m, E)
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
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[49])))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[52])))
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
	ak = Fn2873(m, F)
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
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49])))
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[52])))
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
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[54])))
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
	z = Fn2865(m, r, aC, aD)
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
	au = Fn2873(m, G)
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
func Fn3615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 12800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+98279, b)
	a = m.M
b:
	aJ = m.G1
	Fn3470(m, aJ+12779, 203, aJ+1529)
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
	Fn3470(m, aG+12779, aD, aG+1529)
	a = m.M
	goto i
a:
	aC = m.G1
	Fn3470(m, aC+12779, e, aC+1529)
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
	O = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[60])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[56])))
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
	aN = Fn3576(m, l3, l1+l2<<2, b+56, b+52, l2, w, aM+12800)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 12800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+98279, b+32)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[61])))
	l = Fn3464(m, bi)
	a = m.M
	if l == 0 {
		e = an
		goto a
	}
	ao = 0
	Fn3502(m, l, ao, ao)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[57])))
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
	W = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[58])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[59])))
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
	Fn3470(m, ai+12779, 217, ai+1529)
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
	bj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	z = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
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
	Fn3502(m, k, aw, aw)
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
	av = Fn3473(m, z)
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
func Fn3616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aR, b, aS, y, z, G, aT, aU, i, p, aV, aW, aX, q, H int32
	var c, aY, I, aZ, J, a0, r, a1, a2, a3, K, L, a4, j, a5, a6 int32
	var N, O, P, Q, a7, a8, R, a9, ba, k, S, T, U, V, bb, W int32
	var bc, X, bd, be, d, Y, bf, bg, Z, A, bh, aa, ab, bi, bj, bk int32
	var bl, bm, bn, bo, bp, ac, ad, bq, f, ae, af, br, ag, bs, ah, bt int32
	var bu, ai, aj, ak, bv, al, bw, am, bx, by, g, bz, an, ao, bA, bB int32
	var bC, bD, ap, s, aq, ar, bE, as, bF, at, bG, bH, h, au, av, aw int32
	var bI, bJ, t, ax, B, ay, az, aA, aB, aC, aD, aE, aF, u, v, aG int32
	var aH, w, x, aI, aJ, C, D, e, aK, E, aL, l, n, aM, aN, aO int32
	var o int32
	var bK, bL, bM, aP, aQ int64
	var bN, bO float64
	_, _ = aX, a3
	F = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aS = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 64003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+98279, b)
	a = m.M
b:
	aO = m.G1
	Fn3470(m, aO+63982, 220, aO+1529)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
k:
	if j != 0 {
		goto t
	}
	e = 234
a:
	aK = m.G1
	Fn3470(m, aK+63982, e, aK+1529)
	a = m.M
	E = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL == E {
		o = E
		goto d
	}
	l = aL
	n = E
l:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		o = n
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
	goto d
u:
	a4 = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	j = a4
	goto k
v:
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	aY = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[64])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if J == 0 {
		goto u
	}
	a0 = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	j = a0
	goto k
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto e
j:
	aT = m.G1
	aU = Fn3576(m, l3, l1+l2<<2, b+56, b+52, l2, y, aT+64003)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < 0 {
		goto v
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 64003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, p+98279, b+32)
	a = m.M
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
t:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[65])))
	N = Fn3595(m, j, a6)
	a = m.M
	if 0 <= N {
		goto y
	}
	w = j
	x = 234
z:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		e = x
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		e = x
		goto a
	}
	C = w
	D = x
m:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	e = D
	goto a
y:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if N == 0 {
		goto A
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	R = 235
	a9 = m.G25
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = Fn3467(m, ba, b+60, -2147483647)
	a = m.M
	if k == Q {
		e = R
		goto a
	}
	S = 0
	Fn3502(m, k, S, S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		e = R
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	V = 235
	if U != 0 {
		e = V
		goto a
	}
	C = k
	D = V
	goto m
A:
	bb = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[64])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if X == 0 {
		goto B
	}
	bd = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = bd
C:
	if d != 0 {
		goto D
	}
	e = 236
	goto a
B:
	be = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = be
	goto C
D:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G36
	bg = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[66])))
	if Y != bf {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A&1 == 0 {
		goto F
	}
	bh = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	f = bh
c:
	if f != 0 {
		goto G
	}
	w = d
	x = 236
	goto z
H:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa != 0 {
		goto I
	}
	ad = ac
J:
	bq = m.Env.PyLong_FromLong(m, ad+-1)
	a = m.M
	f = bq
	goto c
E:
	bn = m.G35
	if Y != bn {
		goto K
	}
	bN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bo = m.Env.PyFloat_FromDouble(m, base.F64_add(bN, float64(-1)))
	a = m.M
	f = bo
	goto c
F:
	aa = A & 2
	ab = int32(uint32(A) >> 3)
	if ab == 1 {
		goto H
	}
	if ab != 2 {
		goto L
	}
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aP = bL<<30 | bM
	if aa != 0 {
		goto M
	}
	aQ = aP
N:
	bi = m.Env.PyLong_FromLongLong(m, aQ+-1)
	a = m.M
	f = bi
	goto c
L:
	bj = m.G36
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+48))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = bm
	goto c
M:
	aQ = 0 - aP
	goto N
K:
	bp = m.Env.PyNumber_InPlaceSubtract(m, d, Z)
	a = m.M
	f = bp
	goto c
I:
	ad = 0 - ac
	goto J
G:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	br = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[64])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if ah == 0 {
		goto O
	}
	bt = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, f)
	a = m.M
	ai = bt
P:
	if 0 <= ai {
		goto Q
	}
	u = f
	v = 236
R:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		e = v
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH == 0 {
		C = u
		D = v
		goto m
	}
	e = v
	goto a
O:
	bu = m.Env.PyObject_SetAttr(m, c, ag, f)
	a = m.M
	ai = bu
	goto P
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bv = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[64])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if am == 0 {
		goto S
	}
	bx = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	g = bx
T:
	if g != 0 {
		goto U
	}
	e = 237
	goto a
S:
	by = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	g = by
	goto T
U:
	bz = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[65])))
	if g != an {
		goto V
	}
	s = 1
f:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if s == 0 {
		goto g
	}
	bE = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[67])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if at == 0 {
		goto W
	}
	bG = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	h = bG
X:
	au = 238
	if h == 0 {
		e = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
Y:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	t = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto h
	}
	B = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		az = B
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto h
	}
	az = ay
Z:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if t == 0 {
		e = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		l = c
		n = aD
		goto l
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	l = c
	n = aF
	goto l
V:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G36
	if ao == bA {
		bB = *(*int32)(unsafe.Add(a, uint32(g)+8))
		s = bB & 1
		goto f
	}
	bC = m.G35
	if ao == bC {
		bO = *(*float64)(unsafe.Add(a, uint32(g)+8))
		s = base.F64_eq(bO, float64(0))
		goto f
	}
	bD = m.Env.PyObject_RichCompare(m, g, an, int32(2))
	a = m.M
	ap = Fn3600(m, bD)
	a = m.M
	if 0 <= ap {
		s = ap
		goto f
	}
	u = g
	v = 237
	goto R
W:
	bH = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	h = bH
	goto X
}
func Fn4235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bB = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 7462
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
b:
	aK = m.G1
	Fn4117(m, aK+7433, 374, aK+1880)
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
	Fn4117(m, aH+7433, d, aH+1880)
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
	I = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[71])))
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
	aO = Fn4188(m, l3, l1+l2<<2, b+64, b+60, l2, x, aN+7462)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 7462
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+98279, b+32)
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
	P = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[72])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[71])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	W = 377
	ba = m.G6
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	l = Fn4128(m, bb, b+68, -2147483647)
	a = m.M
	if l == V {
		d = W
		goto a
	}
	Fn4189(m, l)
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
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[73])))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[75])))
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
	h = Fn4128(m, o, ak, al)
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
	ad = Fn4133(m, z)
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
	as = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[71])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[72])))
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
func Fn4258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bs = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 39915
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	aZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	Y = l + 5792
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
	a2 = m.Env.PyErr_Format(m, a1, l+98279, b)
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
	Fn4117(m, aP+39886, 488, aP+1880)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 39915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+98279, b+32)
	a = m.M
	goto f
c:
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[79])))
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
	Fn4117(m, aB+39886, h, aB+1880)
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
	aS = Fn4188(m, l3, l1+l2<<2, b+64, b+80, l2, C, aR+39915)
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
	Y = l + 6863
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
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[79])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[80])))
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
		bd = Fn4259(m, e, n)
		a = m.M
		j = bd
		goto t
	}
Y:
	be = Fn4260(m, e, n)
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
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[80])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[81])))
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
func Fn4268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bI = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 5708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+98279, b)
	a = m.M
a:
	aW = m.G1
	Fn4117(m, aW+5679, 552, aW+1880)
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
	Fn4117(m, aR+5679, l, aR+1880)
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
	U = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[82])))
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
	a0 = Fn4188(m, l3, l1+l2<<2, b+64, b+52, l2, F, aZ+5708)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 5708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+98279, b+32)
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
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[73])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[83])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[84])))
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
	ai = Fn4240(m, f, i)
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
	ab = Fn4133(m, H)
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
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[85])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = Fn4199(m, b+64, 3, bD+69, at<<25>>31+int32(uint32(at)>>2)&7)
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[88])))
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
	bE = m.G78
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	q = Fn4128(m, bF, b+60, -2147483647)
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[89])))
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
func Fn4281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bw = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[91])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 8529
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+98279, b)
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
	Fn4117(m, aR+8500, 679, aR+1880)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 8529
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+98279, b+32)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[73])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[83])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[92])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[93])))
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
	Fn4117(m, aH+8500, f, aH+1880)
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
	a0 = Fn4188(m, l3, N, b+56, b+72, l2, s, aZ+8529)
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
	aV = Fn4188(m, l3, N, b+56, b+72, l2, s, aU+8529)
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
	ab = Fn4133(m, I)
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
	am = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[80])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[80])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[94])))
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
func Fn4481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aO, b, S, n, T, y, U, z, V, A, W, B, aP, aQ, C int32
	var X, D, Y, E, Z, o, aR, aS, aT, F, aU, aV, aa, ab, G, H int32
	var aW, I, J, f, g, aX, aY, aZ, a0, ac, a1, a2, h, c, ad, ae int32
	var a3, a4, a5, a6, a7, af, K, a8, ag, ah, a9, ba, bb, bc, ai, bd int32
	var aj, be, bf, L, bg, bh, ak, N, al, am, an, ao, bi, ap, bj, aq int32
	var bk, bl, O, d, bm, ar, bn, bo, p, as, at, au, av, bp, bq, P int32
	var Q, br, aw, ax, i, j, ay, az, q, aA, e, r, aB, aC, s, aD int32
	var aE, t, aF, aG, k, u, bs, bt, bu, v, aH, aI, w, aJ, aK, x int32
	var aL, aM, aN, l int32
	var bv, bw int64
	var bx, by float64
	_, _ = aT, bu
	R = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == R {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto m
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72010
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, o+98279, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aN = m.G1
	Fn4344(m, aN+71966, 64, aN+1095)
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
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 72010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, u+98279, b+32)
	a = m.M
	goto b
A:
	k = g + 2
	goto a
B:
	k = g + 3
	goto a
C:
	k = l2 + H
	goto a
e:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[97])))
	if c == ad {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G36
	if ae != a3 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4&-6 != 8 {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = base.B2i32(a5 == 1)
q:
	if K != 0 {
		goto p
	}
E:
	a8 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[98])))
	if c == ag {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G36
	if ah != a9 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba&-6 != 8 {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = base.B2i32(bb == 2)
s:
	if N != 0 {
		goto r
	}
G:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		e = al
		goto f
	}
	an = m.G5
	ao = am + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	P = an
	Q = ao
H:
	br = m.G5
	if 1073741823 < Q {
		i = P
		j = br
		goto t
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = Q + 1
	i = P
	j = aw
t:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		e = j
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		e = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		l = e
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = e
	goto d
u:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		J = l2
		goto I
	}
	G = b + 80 + l2<<2
	H = 0
J:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if aW == 0 {
		goto C
	}
	I = H + 1
	if ab^I != 3 {
		G = G + 4
		H = I
		goto J
	}
	J = l2 + I
I:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
K:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX == 0 {
		k = g
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aY != 0 {
		goto L
	}
	k = g + 1
	goto a
x:
	F = 0
	aU = m.G1
	aV = Fn4471(m, l3, T, b+64, F, b+80, l2, n, aU+72010, F)
	a = m.M
	if aV < F {
		goto b
	}
	goto u
m:
	if l2 != 3 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aP = m.G1
	aQ = Fn4471(m, l3, T, b+64, B, b+80, l2, n, aP+72010, B)
	a = m.M
	if aQ < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto u
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto n
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto o
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a0 == 0 {
		goto B
	}
	ac = g + 4
	if ac != 3 {
		f = f + 16
		g = ac
		goto K
	}
	goto e
g:
	aA = m.G1
	Fn4344(m, aA+71966, q, aA+1095)
	a = m.M
	e = 0
	goto f
S:
	ax = m.G1
	Fn4344(m, ax+71966, 72, ax+1095)
	a = m.M
	i = d
	j = 0
	goto t
v:
	bm = m.G5
	if d == bm {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if p == 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	P = d
	Q = bq
	goto H
r:
	bi = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[100])))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aq == 0 {
		goto U
	}
	bk = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	O = bk
V:
	if O != 0 {
		d = O
		goto v
	}
	q = 68
	goto g
F:
	bg = m.G35
	if ah != bg {
		goto W
	}
	by = *(*float64)(unsafe.Add(a, uint32(c)+8))
	N = base.F64_eq(by, float64(2))
	goto s
p:
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[101])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto X
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, h, ai)
	a = m.M
	L = be
Y:
	if L != 0 {
		d = L
		goto v
	}
	q = 66
	goto g
D:
	a6 = m.G35
	if ae == a6 {
		bx = *(*float64)(unsafe.Add(a, uint32(c)+8))
		K = base.F64_eq(bx, float64(1))
		goto q
	}
	a7 = m.Env.PyObject_RichCompare(m, c, ad, int32(2))
	a = m.M
	af = Fn4482(m, a7)
	a = m.M
	if 0 <= af {
		K = af
		goto q
	}
	q = 65
	goto g
X:
	bf = m.Env.PyObject_GetAttr(m, h, ai)
	a = m.M
	L = bf
	goto Y
W:
	bh = m.Env.PyObject_RichCompare(m, c, ag, int32(2))
	a = m.M
	ak = Fn4482(m, bh)
	a = m.M
	if 0 <= ak {
		N = ak
		goto s
	}
	q = 67
	goto g
U:
	bl = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	O = bl
	goto V
}
func Fn5601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 47655
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, p+98279, b)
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
	Fn5456(m, aT+47612, 136, aT+939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 47655
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+98279, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[104])))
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
	Fn5456(m, aJ+47612, O, aJ+939)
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
	a2 = Fn5575(m, l3, S, b+56, G, b+72, l2, o, a1+47655, G)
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
	aX = Fn5575(m, l3, S, b+56, D, b+72, l2, o, aW+47655, D)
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
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[105])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[106])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[107])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[108])))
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
func Fn5795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, K, aS, A, B, L, aT, aU, N, aV, O, aW, P, C, aX int32
	var s, aY, aZ, a0, t, Q, R, D, S, a1, T, a2, U, E, V, a3 int32
	var a4, F, a5, o, W, u, a6, a7, a8, v, X, Y, Z, aa, a9, ba int32
	var bb, ab, f, bc, ac, bd, ad, be, bf, c, ae, af, ag, bg, G, bh int32
	var p, ah, ai, bi, bj, bk, aj, g, bl, ak, bm, al, bn, bo, d, am int32
	var an, bp, bq, H, I, ao, ap, aq, ar, h, e, as, at, br, bs, n int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, w, aE, aF, x, J, aG int32
	var aH, i, k, j, aI, aJ, aK, aL, l, aM, q, y, aN, aO, z, aP int32
	var aQ, r int32
	var bt int64
	_, _ = a0, a8
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bt = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 68575
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	Z = m.G1
	Fn5725(m, Z+68568, 155, Z+2436)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = q
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		r = q
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = q
	goto d
a:
	aM = m.G1
	Fn5725(m, aM+68568, l, aM+2436)
	a = m.M
	q = 0
	goto m
h:
	bc = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[113])))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ad == 0 {
		goto A
	}
	be = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	c = be
B:
	if c != 0 {
		goto C
	}
	x = f
	J = 164
D:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if c == 0 {
		l = J
		goto a
	}
	i = 0
	k = c
	j = J
b:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if i == 0 {
		l = j
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		l = j
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		l = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto a
E:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto p
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, aa, ba)
	a = m.M
	if bb != 0 {
		goto F
	}
	l = 164
	goto a
i:
	V = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[111])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[112])))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a4, F, a5)
	a = m.M
	if o == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		f = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	f = o
	goto h
k:
	if l2 != 1 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a1 = m.G31
	T = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < T {
		goto H
	}
	a2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a2))) = T + 1
H:
	U = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	E = U
	goto i
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
l:
	aT = m.G1
	aU = Fn5771(m, l3, l1+l2<<2, b+64, b+56, l2, A, aT+68575)
	a = m.M
	if aU < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N != 0 {
		C = N
		goto I
	}
	aV = m.G31
	O = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < O {
		goto J
	}
	aW = m.G31
	*(*int32)(unsafe.Add(a, uint32(aW))) = O + 1
J:
	P = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	C = P
I:
	if l2 != 0 {
		E = C
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aX != 0 {
		E = C
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 68575
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+98279, b+32)
	a = m.M
	goto e
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	goto l
p:
	ab = Fn5731(m, F)
	a = m.M
	if ab != 0 {
		f = ab
		goto h
	}
	l = 164
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
A:
	bf = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	c = bf
	goto B
C:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ag = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[111])))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[112])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bg, G, bh)
	a = m.M
	if p == 0 {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		g = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
	g = p
r:
	bl = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[114])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if al == 0 {
		goto M
	}
	bn = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	d = bn
N:
	if d != 0 {
		goto O
	}
	x = g
	J = 165
	goto D
s:
	i = 0
	k = c
	j = 165
	goto b
L:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto P
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ai, bj)
	a = m.M
	if bk == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aj = Fn5731(m, G)
	a = m.M
	if aj == 0 {
		goto s
	}
	g = aj
	goto r
M:
	bo = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	d = bo
	goto N
O:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G43
	if bp == bq {
		goto Q
	}
	h = c
	e = 0
	as = b + 64 | 4
	at = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	br = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bs = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[115])))
	if n == 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
T:
	av = m.Env.PyObject_Vectorcall(m, h, as, at, n)
	a = m.M
	if e == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if av != 0 {
		q = av
		goto m
	}
	l = 164
	goto a
Q:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
V:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	h = H
	e = I
	as = b + 64
	at = 2
	goto R
S:
	w = 164
	if e == 0 {
		i = d
		k = h
		j = w
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		i = d
		k = h
		j = w
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		i = d
		k = h
		j = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	k = h
	j = w
	goto b
}
func Fn6169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bJ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[116])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 70461
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+98279, b)
	a = m.M
b:
	aT = m.G1
	Fn6097(m, aT+70415, 124, aT+1329)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[119])))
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
	V = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[120])))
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
	Fn6097(m, aQ+70415, h, aQ+1329)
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
	H = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[117])))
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
	aX = Fn6144(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aW+70461, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 70461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+98279, b+32)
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[118])))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[121])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[122])))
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
	af = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[123])))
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
	aH = br + 63402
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
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[124])))
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(by)+64))
	if ap == 0 {
		goto R
	}
	bz = m.G1
	bA = m.Env.Py_EnterRecursiveCall(m, bz+15237)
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
	w = Fn6100(m, bw, b+60, -2147483647)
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
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[125])))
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
	aH = bB + 46857
	aI = e
	aJ = bC
	goto O
U:
	bH = m.Env.PyObject_SetAttr(m, c, ax, l)
	a = m.M
	az = bH
	goto V
}
func Fn6551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 74952
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, O+98852, b+32)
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
	Fn6457(m, V+74916, 203, V+2252)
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
	Fn6457(m, aQ+74916, 221, aQ+2252)
	a = m.M
	goto g
h:
	be = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[128])))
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
	Fn6457(m, aP+74916, 221, aP+2252)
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
	X = Fn6459(m, A)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[126])))
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[127])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 74952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+98279, b)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[129])))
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
	j = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[130])))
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
	Fn6457(m, at+74916, 221, at+2252)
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
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[131])))
	i = Fn6447(m, bs)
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
	t = Fn6454(m, s, ay, az, 0)
	a = m.M
	Fn6436(m, F)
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
	Fn6525(m, t, 0)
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
	Fn6457(m, aE+74916, 223, aE+2252)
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
func Fn6631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, aT, b, aU, K, L, V, aV, aW, h, z, aX, aY, aZ, A, W int32
	var c, N, X, q, a0, O, i, a1, Y, P, B, a2, a3, a4, Z, aa int32
	var ab, Q, ac, a5, j, k, l, ad, a6, R, a7, r, ae, af, a8, a9 int32
	var ba, ag, d, ah, ai, aj, ak, bb, bc, bd, be, g, al, am, S, an int32
	var ao, ap, aq, ar, as, C, at, au, D, bf, bg, bh, av, T, E, bi int32
	var bj, bk, aw, n, bl, bm, s, ax, ay, t, bn, bo, u, az, aA, aB int32
	var aC, e, F, v, G, aD, aE, o, f, p, H, aF, aG, I, aH, aI int32
	var aJ, aK, aL, w, x, aM, aN, aO, aP, J, aQ, aR, aS, y int32
	var bp int64
	_, _ = aZ, a4
	U = 0
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	aU = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == U {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 70226
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 98896
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, B+98279, b)
	a = m.M
a:
	aS = m.G1
	Fn6573(m, aS+70189, 85, aS+1816)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
o:
	ad = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[133])))
	R = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[134])))
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a6, R, a7)
	a = m.M
	if r == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		d = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + 1
	d = r
p:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if aj == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		goto q
	}
	bb = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	g = bb
r:
	if g == 0 {
		au = d
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	if k == S {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	if j == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if l == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	C = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	if C != 0 {
		goto A
	}
	o = g
	f = 0
	p = 91
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aL = m.G1
	Fn6573(m, aL+70189, p, aL+1816)
	a = m.M
	w = 0
	x = o
B:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if x == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		y = w
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		y = w
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aR
	if aR != 0 {
		y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = w
	goto d
C:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
E:
	a5 = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	k = Q
	l = a5
	goto o
F:
	if h == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
G:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	O = a0
H:
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == 0 {
		goto I
	}
	a1 = m.G5
	if i != a1 {
		goto C
	}
I:
	Y = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if Y != 0 {
		O = Y
		goto H
	}
	P = 0
	j = P
	k = P
	l = P
	goto o
m:
	if l2 != 1 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	c = A
	goto l
n:
	aV = m.G1
	aW = Fn6616(m, l3, l1+l2<<2, b+56, b+52, l2, K, aV+70226)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aW < 0 {
		goto F
	}
	if l2 != 0 {
		c = h
		goto l
	}
	if h != 0 {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 70226
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 98896
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, z+98279, b+32)
	a = m.M
	goto a
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto n
s:
	Fn6557(m, au)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	bf = m.G54
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn6634(m, q, bg)
	a = m.M
	if bh != 0 {
		goto L
	}
	Fn6635(m, q, k, j, l)
	a = m.M
	av = 0
	o = av
	f = av
	p = 88
	goto c
z:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto M
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, af, a9)
	a = m.M
	if ba == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ag = Fn6579(m, R)
	a = m.M
	if ag != 0 {
		d = ag
		goto p
	}
N:
	au = 0
	goto s
q:
	if ai == 0 {
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if bc != 0 {
		bd = Fn6632(m, d, c)
		a = m.M
		g = bd
		goto r
	}
O:
	be = Fn6633(m, d, c)
	a = m.M
	g = be
	goto r
A:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
P:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	w = C
	x = g
	goto B
L:
	T = m.G1
	Fn6573(m, T+70189, 88, T+1816)
	a = m.M
	Fn6636(m, q, b+72, b+76, b+68)
	a = m.M
	E = m.Env.PyObject_Repr(m, c)
	a = m.M
	if E == 0 {
		e = D
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bk = m.G17
	if bj == bk {
		n = E
		goto Q
	}
	aw = Fn6637(m, E, bi)
	a = m.M
	if aw == 0 {
		e = D
		goto b
	}
	n = aw
Q:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[136])))
	s = m.Env.PyUnicode_Concat(m, bm, n)
	a = m.M
	if s != 0 {
		goto R
	}
	e = n
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6635(m, q, k, j, l)
	a = m.M
	v = 0
	G = 90
	if F == v {
		o = v
		f = e
		p = G
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		o = v
		f = e
		p = G
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		o = v
		f = e
		p = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = v
	f = e
	p = G
	goto c
R:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	bn = m.G57
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	u = Fn6569(m, bo, b+60, -2147483647)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if u == 0 {
		e = t
		goto b
	}
	Fn6622(m, u)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		e = t
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		e = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = t
	goto b
}
func Fn6719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aT, b, aU, C, D, Q, aV, aW, i, v, aX, aY, aZ, w, R int32
	var E, S, a0, F, a1, o, T, x, a2, a3, a4, U, V, W, a5, a6 int32
	var a7, X, d, a8, Y, a9, Z, ba, bb, c, y, aa, ab, bc, G, bd int32
	var p, ac, ad, be, bf, bg, ae, k, bh, bi, H, I, af, ag, ah, ai int32
	var l, q, aj, ak, f, al, am, an, ao, ap, aq, ar, bj, J, bk, r int32
	var as, at, bl, bm, bn, au, av, aw, ax, ay, az, e, bo, aA, bp, aB int32
	var bq, br, n, z, aC, aD, aE, aF, bs, K, bt, s, aG, aH, bu, bv int32
	var bw, aI, L, aJ, j, aK, bx, t, aL, aM, g, aN, aO, N, A, O int32
	var aP, h, B, aQ, aR, aS, u int32
	var by int64
	_, _ = aZ, a4
	P = 0
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aU = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == P {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 70276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, x+98279, b)
	a = m.M
b:
	aS = m.G1
	Fn6668(m, aS+70244, 58, aS+1487)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		u = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		u = h
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		u = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = h
	goto e
n:
	if 1073741823 < N {
		h = A
		goto d
	}
	aP = N + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		h = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = A
	goto d
f:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		h = g
		goto d
	}
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	N = aO
	A = g
	O = g
	goto n
g:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		g = t
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = t
	goto f
a:
	aK = m.G1
	Fn6668(m, aK+70244, j, aK+1487)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	N = bx
	A = 0
	O = f
	goto n
h:
	bo = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[141])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aB == 0 {
		goto C
	}
	bq = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	n = bq
D:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto E
	}
	if 1073741823 < z {
		goto o
	}
	aC = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if f == n {
		goto F
	}
	g = f
	goto f
q:
	h = 0
	goto d
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	az = m.G1
	Fn6668(m, az+70244, 59, az+1487)
	a = m.M
	goto q
c:
	aw = m.G1
	Fn6668(m, aw+70244, 59, aw+1487)
	a = m.M
	goto q
i:
	a8 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[140])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if Z == 0 {
		goto G
	}
	ba = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	c = ba
H:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto I
	}
	if 1073741823 < y {
		goto t
	}
	aa = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ab = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[138])))
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[142])))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, G, bd)
	a = m.M
	if p == 0 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		k = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
	k = p
u:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G43
	if bh == bi {
		goto K
	}
	l = 0
	q = c
	aj = b + 68
	ak = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	f = Fn6663(m, q, aj, ak)
	a = m.M
	if l == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if f == 0 {
		goto c
	}
	ar = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[138])))
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[139])))
	bk = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bj, J, bk)
	a = m.M
	if r == 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		e = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	e = r
	goto h
N:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto O
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, W, a6)
	a = m.M
	if a7 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	X = Fn6670(m, F)
	a = m.M
	if X == 0 {
		goto c
	}
	d = X
	goto i
P:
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
k:
	S = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[138])))
	F = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[139])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a0, F, a1)
	a = m.M
	if o == 0 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		d = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	d = o
	goto i
l:
	if l2 != 1 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	E = w
	goto k
m:
	aV = m.G1
	aW = Fn6714(m, l3, l1+l2<<2, b+64, b+60, l2, C, aV+70276)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW < 0 {
		goto P
	}
	if l2 != 0 {
		E = i
		goto k
	}
	if i != 0 {
		E = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 70276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+98279, b+32)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto m
G:
	bb = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	c = bb
	goto H
I:
	if 1073741823 < y {
		goto c
	}
	av = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
J:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto S
	}
	be = m.G11
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ad, bf)
	a = m.M
	if bg == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ae = Fn6670(m, G)
	a = m.M
	if ae == 0 {
		goto r
	}
	k = ae
	goto u
K:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
U:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = I
	q = H
	aj = b + 64
	ak = 3
	goto L
M:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto y
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, at, bm)
	a = m.M
	if bn != 0 {
		goto V
	}
	j = 60
	goto a
y:
	au = Fn6670(m, J)
	a = m.M
	if au != 0 {
		e = au
		goto h
	}
	j = 60
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
C:
	br = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	n = br
	goto D
E:
	L = 60
	if 1073741823 < z {
		j = L
		goto a
	}
	aJ = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		j = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = L
	goto a
F:
	aF = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[138])))
	K = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[141])))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bs, K, bt)
	a = m.M
	if s == 0 {
		goto W
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		t = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aG + 1
	t = s
	goto g
W:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aH, bv)
	a = m.M
	if bw != 0 {
		goto X
	}
	j = 61
	goto a
z:
	aI = Fn6670(m, K)
	a = m.M
	if aI != 0 {
		t = aI
		goto g
	}
	j = 61
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
}
func Fn7392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	br = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[144])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 76386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, w+98279, b)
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
	Fn7320(m, aR+76378, 106, aR+2004)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 76386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, C+98279, b+32)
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
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[145])))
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
	Fn7310(m, f)
	a = m.M
	Fn7310(m, i)
	a = m.M
	Fn7310(m, h)
	a = m.M
	Fn7310(m, g)
	a = m.M
	aD = m.G1
	Fn7320(m, aD+76378, 110, aD+2004)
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
	aZ = Fn7360(m, l3, T, b+64, b+80, l2, v, aY+76386)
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
	aU = Fn7360(m, l3, T, b+64, b+80, l2, v, aT+76386)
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
	az = bb + 63402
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
	bj = m.Env.Py_EnterRecursiveCall(m, bi+15237)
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
	ap = Fn7319(m, bg, b+68, -2147483647)
	a = m.M
	if ap == ao {
		goto s
	}
	d = ap
	goto t
X:
	az = bk + 46857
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
func Fn7608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a7, b, h, y, z, X, A, a8, a9, c, ba, Y, bb, Z, B int32
	var aa, bc, ab, bd, ac, C, ad, be, ae, bf, af, D, ag, bg, ah, bh int32
	var ai, E, aj, bi, ak, bj, al, F, am, bk, an, bl, ao, G, ap, bm int32
	var aq, bn, ar, H, as, bo, bp, bq, at, I, au, av, i, J, br, aw int32
	var bs, bt, K, bu, bv, L, bw, bx, d, by, ax, ay, bz, az, bA, bB int32
	var aA, N, bC, bD, f, aB, e, bE, aC, aD, bF, bG, bH, aE, aF, j int32
	var aG, aH, k, aI, aJ, l, aK, aL, n, aM, aN, o, aO, aP, p, aQ int32
	var aR, aS, O, P, Q, R, S, T, U, q, r, aT, aU, s, aV, aW int32
	var t, aX, aY, u, aZ, a0, v, a1, a2, w, a3, a4, x, a5, a6, g int32
	var V, bI, bJ, bK, bL int64
	_ = bH
	W = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	h = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	if l3 == W {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto a
	}
	if y == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 21846
	bE = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	if -1 < l2 {
		goto w
	}
	aC = e + 6863
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if -1 < l2 {
		goto y
	}
	aD = e + 24710
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, e+98279, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if j == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aS = m.G1
	Fn7465(m, aS+21816, 86, aS+1473)
	a = m.M
	g = 0
b:
	m.G0 = b + 96
	return g
i:
	q = Fn7609(m, P, O, Q, S, T, U, R)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		g = q
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		g = q
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		g = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = q
	goto b
A:
	if c == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
q:
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		goto v
	}
r:
	A = 0
	a8 = m.G1
	a9 = Fn7598(m, l3, l1+l2<<2, b+32, A, b+64, l2, y, a8+21846, A)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a9 < A {
		goto A
	}
	if c != 0 {
		B = c
		goto D
	}
	ba = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto E
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
E:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	B = Z
D:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 0 {
		C = aa
		goto F
	}
	bc = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ab {
		goto G
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ab + 1
G:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	C = ac
F:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad != 0 {
		D = ad
		goto H
	}
	be = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ae {
		goto I
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ae + 1
I:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	D = af
H:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag != 0 {
		E = ag
		goto J
	}
	bg = m.G30
	ah = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ah {
		goto K
	}
	bh = m.G30
	*(*int32)(unsafe.Add(a, uint32(bh))) = ah + 1
K:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	E = ai
J:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj != 0 {
		F = aj
		goto L
	}
	bi = m.G30
	ak = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ak {
		goto M
	}
	bj = m.G30
	*(*int32)(unsafe.Add(a, uint32(bj))) = ak + 1
M:
	al = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	F = al
L:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am != 0 {
		G = am
		goto N
	}
	bk = m.G30
	an = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < an {
		goto O
	}
	bl = m.G30
	*(*int32)(unsafe.Add(a, uint32(bl))) = an + 1
O:
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	G = ao
N:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap != 0 {
		O = C
		P = B
		Q = D
		R = ap
		S = E
		T = F
		U = G
		goto i
	}
	bm = m.G30
	aq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < aq {
		goto P
	}
	bn = m.G30
	*(*int32)(unsafe.Add(a, uint32(bn))) = aq + 1
P:
	ar = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	O = C
	P = B
	Q = D
	R = ar
	S = E
	T = F
	U = G
	goto i
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	goto r
p:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = m.G30
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	if d < 1073741824 {
		goto R
	}
	by = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
S:
	ay = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	N = bz
T:
	bC = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	if 1073741823 < N {
		goto s
	}
	bD = m.G30
	*(*int32)(unsafe.Add(a, uint32(bD))) = N + 1
s:
	f = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	aB = m.G5
	O = aB
	P = L
	Q = aB
	R = f
	S = f
	T = f
	U = f
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	if 1073741823 < J {
		goto U
	}
	br = m.G5
	aw = J + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = aw
	K = aw
V:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	if 1073741823 < K {
		L = i
		goto p
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = K + 1
	L = i
	goto p
B:
	bq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bq)))
	if at < 1073741824 {
		goto W
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	L = I
	goto p
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
X:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	i = H
	J = bp
	goto t
W:
	au = m.G5
	av = at + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	i = au
	J = av
	goto t
U:
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	K = bt
	goto V
Y:
	az = m.G30
	*(*int32)(unsafe.Add(a, uint32(az))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	if d < 1073741822 {
		goto Z
	}
	bA = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	goto s
R:
	ax = m.G30
	*(*int32)(unsafe.Add(a, uint32(ax))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if d != 1073741823 {
		goto Y
	}
	goto S
Z:
	bB = m.G30
	aA = d + 3
	*(*int32)(unsafe.Add(a, uint32(bB))) = aA
	N = aA
	goto T
w:
	aC = e + 5792
	goto x
y:
	aD = e + 98896
	goto z
}
func Fn8196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a6, b, a7, K, L, S, N, a8, a9, o, B, ba, bb, bc, C int32
	var T, d, U, D, bd, be, bf, V, W, X, c, bg, Y, bh, Z, bi int32
	var bj, t, aa, ab, ac, ad, bk, ae, bl, af, bm, bn, e, ag, ah, ai int32
	var aj, bo, bp, j, ak, O, al, am, an, ao, P, k, bq, ap, br, aq int32
	var bs, bt, p, ar, as, at, g, au, av, aw, ax, ay, l, bu, az, bv int32
	var aA, bw, bx, f, aB, aC, aD, aE, by, bz, s, aF, Q, aG, aH, aI int32
	var aJ, E, aK, aL, aM, aN, aO, aP, F, G, aQ, aR, aS, H, u, I int32
	var J, aT, aU, v, w, x, aV, aW, aX, aY, aZ, q, r, y, z, a0 int32
	var a1, n, a2, bA, h, i, a3, a4, a5, A int32
	var bB int64
	_, _ = bc, bf
	R = 0
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	a7 = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	if l3 == R {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 58049
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+98279, b)
	a = m.M
b:
	a5 = m.G1
	Fn7966(m, a5+57964, 555, a5+1698)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
c:
	if h == 0 {
		A = i
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		A = i
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		A = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = i
	goto e
a:
	a2 = m.G1
	Fn7966(m, a2+57964, n, a2+1698)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = bA
	i = 0
	goto c
z:
	X = 0
	c = Fn8133(m, d, X, X)
	a = m.M
	if 2 < U {
		goto A
	}
	if c != 0 {
		goto B
	}
	n = 558
	goto a
C:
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
f:
	U = m.Env.PyObject_Size(m, d)
	a = m.M
	if U != -1 {
		goto z
	}
	n = 557
	goto a
l:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	d = C
	goto f
m:
	N = 0
	a8 = m.G1
	a9 = Fn8112(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, a8+58049, N)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 < N {
		goto C
	}
	if l2 != 0 {
		d = o
		goto f
	}
	if o != 0 {
		d = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 58049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, B+98279, b+32)
	a = m.M
	goto b
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto m
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		n = y
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		n = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = y
	goto a
d:
	if r == 0 {
		n = q
		goto a
	}
	y = q
	z = r
	goto g
n:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	q = aY
	r = aZ
	goto d
h:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		q = w
		r = x
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		q = w
		r = x
		goto d
	}
	aX = v
	aY = w
	aZ = x
	goto n
i:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if H == 0 {
		q = I
		r = J
		goto d
	}
	v = H
	w = I
	x = J
	goto h
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		q = 559
		r = G
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	aS = 559
	if aR != 0 {
		q = aS
		r = G
		goto d
	}
	aX = F
	aY = aS
	aZ = G
	goto n
q:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = d
	i = aP
	goto c
A:
	ad = 559
	if c == 0 {
		n = ad
		goto a
	}
	bk = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[151])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if af == 0 {
		goto F
	}
	bm = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bm
G:
	if e != 0 {
		goto H
	}
	F = c
	G = 0
	goto p
B:
	bg = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[151])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if Z == 0 {
		goto I
	}
	bi = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	t = bi
J:
	if t != 0 {
		goto K
	}
	aa = 0
	H = aa
	u = c
	I = 558
	J = aa
	goto i
I:
	bj = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	t = bj
	goto J
K:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		h = d
		i = t
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		aO = c
		aP = t
		goto q
	}
	h = d
	i = t
	goto c
F:
	bn = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bn
	goto G
H:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
L:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	j = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	O = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		am = O
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto j
	}
	am = al
M:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if j == 0 {
		n = ad
		goto a
	}
	ao = 559
	P = 0
	k = Fn8133(m, d, 1, P)
	a = m.M
	if k == P {
		v = j
		w = ao
		x = P
		goto h
	}
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[151])))
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto N
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, k, ap)
	a = m.M
	p = bs
O:
	if p != 0 {
		goto P
	}
	v = j
	w = ao
	x = k
	goto h
N:
	bt = m.Env.PyObject_GetAttr(m, k, ap)
	a = m.M
	p = bt
	goto O
P:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	at = 0
	g = Fn8185(m, j, p, at)
	a = m.M
	if g == 0 {
		H = j
		u = p
		I = 559
		J = at
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	ay = 559
	l = Fn8133(m, d, 2, 0)
	a = m.M
	if l == 0 {
		y = ay
		z = g
		goto g
	}
	bu = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[151])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aA == 0 {
		goto Q
	}
	bw = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l, az)
	a = m.M
	f = bw
R:
	if f != 0 {
		goto S
	}
	F = l
	G = g
	goto p
Q:
	bx = m.Env.PyObject_GetAttr(m, l, az)
	a = m.M
	f = bx
	goto R
S:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
T:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	s = m.Env.PyObject_VectorcallMethod(m, bz, b+56, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto k
	}
	Q = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		aH = Q
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG
U:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if s == 0 {
		y = ay
		z = g
		goto g
	}
	aJ = 0
	E = Fn8185(m, g, s, aJ)
	a = m.M
	if E == 0 {
		H = aJ
		u = s
		I = 559
		J = g
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		h = d
		i = E
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		h = d
		i = E
		goto c
	}
	aO = s
	aP = E
	goto q
}
func Fn8354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aS, b, o, p, X, A, Y, B, Z, C, aa, D, ab, E, ac int32
	var F, ad, G, ae, H, aT, aU, I, af, J, ag, K, ah, L, ai, N int32
	var aj, O, ak, P, al, q, aV, aW, aX, Q, aY, aZ, am, an, R, S int32
	var a0, T, U, c, d, a1, a2, a3, a4, ao, e, f, g, h, i, j int32
	var k, r, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var l, s, a5, a6, a7, t, aD, aE, u, aF, aG, v, aH, aI, w, aJ int32
	var aK, x, aL, aM, y, aN, aO, z, aP, aQ, aR, n int32
	var V, a8, a9, ba, bb int64
	_, _ = aX, a7
	W = 0
	aS = m.G0
	b = aS - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	o = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == W {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto r
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 3911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+98279, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aR = m.G1
	Fn7966(m, aR+3884, 3065, aR+1698)
	a = m.M
	n = 0
e:
	m.G0 = b + 128
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 7
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 3911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+98279, b+32)
	a = m.M
	goto c
C:
	l = d + 2
	goto a
D:
	l = d + 3
	goto a
E:
	l = l2 + S
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r = Fn8355(m, e, f, g, h, i, j, k)
	a = m.M
	if e == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if k == 0 {
		n = r
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		n = r
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		n = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = r
	goto e
y:
	am = 3
	an = l2 & am
	if an == am {
		U = l2
		goto F
	}
	R = b + 96 + l2<<2
	S = 0
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a0 == 0 {
		goto E
	}
	T = S + 1
	if an^T != 3 {
		R = R + 4
		S = T
		goto G
	}
	U = l2 + T
F:
	if uint32(l2+-4) < 3 {
		goto b
	}
	c = b + 96 + U<<2
	d = U
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 == 0 {
		l = d
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a2 != 0 {
		goto I
	}
	l = d + 1
	goto a
z:
	Q = 0
	aY = m.G1
	aZ = Fn8112(m, l3, X, b+64, Q, b+96, l2, p, aY+3911, Q)
	a = m.M
	if aZ < Q {
		goto c
	}
	goto y
r:
	if l2 != 7 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = 0
	aT = m.G1
	aU = Fn8112(m, l3, X, b+64, H, b+96, l2, p, aT+3911, H)
	a = m.M
	if aU < H {
		goto c
	}
	if 6 < uint32(l2) {
		goto b
	}
	goto y
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto s
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto u
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto v
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	goto w
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	goto x
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if a3 == 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if a4 == 0 {
		goto D
	}
	ao = d + 4
	if ao != 7 {
		c = c + 16
		d = ao
		goto H
	}
	goto b
	goto b
}
func Fn9229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, E, aJ, o, F, v, G, w, H, aK, aL, x, I, y, J int32
	var p, aM, aN, aO, aP, aQ, K, z, A, L, aR, N, O, B, g, h int32
	var aS, aT, aU, aV, P, e, j, f, aW, aX, aY, Q, R, S, q, C int32
	var aZ, a0, a1, T, U, a2, a3, c, V, W, X, a4, Y, a5, Z, a6 int32
	var a7, d, a8, aa, a9, ab, ba, bb, ac, bc, bd, be, bf, ad, ae, k int32
	var af, ag, bg, bh, r, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, D, at, au, av, aw, ax, ay, i, az, aA, aB, aC, l, s, bi int32
	var bj, bk, t, aD, aE, u, aF, aG, aH, n int32
	var bl int64
	_, _ = aO, bk
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 74001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+98279, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aH = m.G1
	Fn9098(m, aH+73935, 535, aH+1671)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 74001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, s+98279, b+32)
	a = m.M
	goto c
z:
	l = g + 2
	goto b
A:
	l = g + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto B
	}
	aW = m.G1
	aX = m.G6
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+46286)
	a = m.M
a:
	ay = m.G1
	Fn9098(m, ay+73935, 536, ay+1671)
	a = m.M
	i = 0
m:
	if j == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if e == 0 {
		n = i
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		n = i
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = i
	goto e
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
D:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR == 0 {
		l = z
		goto b
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto D
	}
	B = N
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = B
	h = b + 56 + B<<2
E:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		l = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto F
	}
	l = g + 1
	goto b
w:
	aP = m.G1
	aQ = Fn9184(m, l3, F, b+64, b+56, l2, o, aP+74001)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aK = m.G1
	aL = Fn9184(m, l3, F, b+64, b+56, l2, o, aK+74001)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto l
F:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto A
	}
	P = g + 4
	if P != 2 {
		g = P
		h = h + 16
		goto E
	}
	goto f
B:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	R = b + 68
	S = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[160])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[161])))
	if C != aZ {
		goto L
	}
	T = 24
M:
	U = *(*int32)(unsafe.Add(a, uint32(q+T)))
	if U == 0 {
		goto o
	}
	a2 = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, R, -2147483646, 0)
	a = m.M
	c = a2
N:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if c == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
O:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[162])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto P
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	d = a6
Q:
	if d == 0 {
		goto g
	}
	a8 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[163])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+64))
	if ab == 0 {
		goto R
	}
	ba = m.G1
	bb = m.Env.Py_EnterRecursiveCall(m, ba+15237)
	a = m.M
	if bb != 0 {
		goto g
	}
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ac != 0 {
		k = ac
		goto q
	}
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc != 0 {
		goto g
	}
	bd = m.G1
	be = m.G12
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+46857)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto j
	}
	D = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		au = D
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto j
	}
	au = at
S:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
o:
	a3 = m.Env.PyObject_VectorcallDict(m, q, R, int32(-2147483646), int32(0))
	a = m.M
	c = a3
	goto N
L:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if a0&8 == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	T = a1
	goto M
P:
	a7 = m.Env.PyObject_GetAttr(m, e, Y)
	a = m.M
	d = a7
	goto Q
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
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
	if r == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		i = ap
		goto m
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	i = ar
	goto m
R:
	ad = 0
	ae = m.Env.PyObject_Call(m, d, aa, ad)
	a = m.M
	if ae == ad {
		goto g
	}
	k = ae
	goto q
}
func Fn9736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, a5, b, d, a6, a7, S, a8, a9, ba, p, T, U, bb, bc, e int32
	var V, W, X, bd, be, Y, Z, aa, q, bf, ab, bg, w, D, x, y int32
	var ac, ad, E, bh, bi, F, G, ae, af, s, k, c, j, bj, bk, ag int32
	var bl, H, ah, I, ai, aj, J, K, ak, al, bm, bn, bo, am, an, ao int32
	var ap, bp, z, aq, A, ar, as, l, at, bq, br, n, au, bs, bt, av int32
	var aw, ax, ay, az, aA, B, aB, aC, bu, bv, bw, aD, bx, L, by, t int32
	var aE, aF, bz, bA, bB, aG, i, bC, bD, N, O, aH, aI, aJ, aK, u int32
	var r, aL, aM, bE, v, aN, aO, aP, aQ, aR, P, aS, aT, aU, Q, aV int32
	var aW, C, aX, aY, f, g, h, aZ, a0, a1, a2, o, bF, a3, bG, a4 int32
	R = 0
	a5 = m.G0
	b = a5 - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a6 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		a4 = R
	}
D:
	m.G0 = b + 16
	return a4
k:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = bG
	goto D
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9645(m, l0)
	a = m.M
	goto k
b:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF == 0 {
		goto d
	}
	a3 = m.G1
	Fn9732(m)
	a = m.M
	Fn9635(m, a3+30258, o, a3+1124)
	a = m.M
	goto d
a:
	if h == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		o = f
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		o = f
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		o = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = f
	goto b
c:
	j = s
l:
	if k != 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G20
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj != bk {
		goto F
	}
	if ag <= j {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bl+j<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if ah < 1073741824 {
		aj = ah
		J = H
		goto m
	}
	K = H
n:
	z = j + 1
	aq = K
G:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	if A == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[165])))
	if n == 0 {
		aA = l
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
J:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[166])))
	av = m.Env.PyObject_VectorcallMethod(m, bt, b+4, int32(-2147483647), n)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if av != 0 {
		goto K
	}
	aA = 0
I:
	f = 38
	g = aA
	h = c
	goto a
q:
	F = 37
	G = 0
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		f = F
		g = G
		h = q
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		f = F
		g = G
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = F
	g = G
	h = q
	goto a
C:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	if l2 == E {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	s = bi
	k = bh
	c = ad
	goto c
B:
	a7 = m.G5
	if l2 == a7 {
		goto M
	}
	S = 32
	if l2 == 0 {
		o = S
		goto b
	}
	a8 = m.G1
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+30419)
	a = m.M
	o = S
	goto b
M:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = T + 1
N:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	e = m.Env.PyObject_VectorcallMethod(m, bc, b+4, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if e == 0 {
		o = 37
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G20
	if X == bd {
		goto O
	}
	be = m.G21
	if X != be {
		goto P
	}
O:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y <= 1073741823 {
		goto Q
	}
	s = 0
	k = 0
	c = e
	goto c
s:
	if 1073741823 < D {
		s = w
		k = x
		c = y
		goto c
	}
	ac = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		s = w
		k = x
		c = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = w
	k = x
	c = y
	goto c
P:
	q = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if q == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	if ab == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	w = -1
	D = bg
	x = ab
	y = q
	goto s
Q:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	aa = 0
	w = aa
	D = Z
	x = aa
	y = e
	goto s
L:
	f = 40
	g = E
	h = ad
	goto a
t:
	f = 40
	g = 0
	h = c
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
e:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		goto d
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ap + 1
	goto d
E:
	ak = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ak != 0 {
		z = j
		aq = ak
		goto G
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto e
	}
	bm = m.G22
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = Fn9659(m, al, bn)
	a = m.M
	if bo != 0 {
		goto R
	}
	f = 37
	g = 0
	h = c
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
	K = J
	goto n
F:
	if ag <= j {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		K = I
		goto n
	}
	aj = ai
	J = I
	goto m
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
K:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = av
	if B == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+87)))
	if bw&16 == 0 {
		j = z
		goto l
	}
	aD = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[168])))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[169])))
	by = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bx, L, by)
	a = m.M
	if t == 0 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		i = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
	i = t
w:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = m.G43
	if bC == bD {
		goto T
	}
	u = i
	r = 0
	aL = -2147483647
	aM = b + 8
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	v = Fn9657(m, u, aM, aL)
	a = m.M
	if r == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aR = 40
	P = 0
	if v == P {
		f = aR
		g = P
		h = c
		goto a
	}
	aS = Fn9731(m, l0, v, b+12)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if aS == 1 {
		goto u
	}
	if aS != 0 {
		f = aR
		g = P
		h = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = z
	goto l
S:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto V
	}
	bz = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aF, bA)
	a = m.M
	if bB == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aG = Fn9658(m, L)
	a = m.M
	if aG == 0 {
		goto t
	}
	i = aG
	goto w
T:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
W:
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aI + 1
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	u = N
	r = O
	aL = 2
	aM = b + 4
	goto U
	goto u
}
func Fn9751(m *base.Module) int32 {
	a := m.M
	var az, b, v, aA, w, c, aB, aC, aD, x, y, aE, z, e, aF, aG int32
	var A, f, aH, aI, B, g, aJ, aK, C, h, aL, aM, D, i, aN, aO int32
	var E, j, aP, aQ, F, k, aR, aS, G, l, aT, aU, H, I, aV, J int32
	var n, aW, aX, K, L, aY, N, O, P, aZ, Q, R, a0, S, d, a1 int32
	var a2, a3, T, o, a4, a5, U, V, a6, W, X, a7, Y, Z, a8, aa int32
	var ab, ac, a9, ba, ad, bb, ae, af, ag, ah, ai, bc, bd, aj, be, bf int32
	var ak, bg, al, bh, bi, bj, p, bk, bl, am, bm, an, bn, ao, bo, ap int32
	var bp, aq, q, bq, ar, as, br, at, r, bs, bt, au, s, bu, bv, av int32
	var t, bw, bx, aw, u, by, bz, ax, ay int32
	var bA, bB, bC, bD int64
	az = m.G0
	b = az - 32
	m.G0 = b
	v = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171]))) = w
	if w == 0 {
		goto a
	}
	c = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	x = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[177]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192]))) = F
	if F == 0 {
		goto a
	}
	k = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195]))) = G
	if G == 0 {
		goto a
	}
	l = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[200]))) = J
	if J == 0 {
		goto a
	}
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[197])))
	N = m.G5
	O = m.Env.PySlice_New(m, aY, N, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[203]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[205]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[206]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	T = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210]))) = T
	if T == 0 {
		goto a
	}
	o = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213]))) = U
	if U == 0 {
		goto a
	}
	V = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[214]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	Y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[215]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[216]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[218]))) = ac
	if ac == 0 {
		goto a
	}
	a9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	ad = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	ae = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[220]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[222]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	ai = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[224]))) = ai
	if ai == 0 {
		goto a
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = m.G1
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[225]))) = aj
	if aj == 0 {
		goto a
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	ak = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	al = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[227]))) = al
	if al == 0 {
		goto a
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	p = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	am = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228]))) = am
	if am == 0 {
		goto a
	}
	bm = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	an = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[229]))) = ao
	if ao == 0 {
		goto a
	}
	bo = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	ap = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[230]))) = aq
	if aq == 0 {
		goto a
	}
	q = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	bD = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	ar = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[234]))) = at
	if at == 0 {
		goto a
	}
	r = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[236]))) = au
	if au == 0 {
		goto a
	}
	s = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[237]))) = av
	if av == 0 {
		goto a
	}
	t = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	aw = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[239]))) = aw
	if aw == 0 {
		goto a
	}
	u = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240]))) = ax
	if ax != 0 {
		ay = 0
		goto b
	}
a:
	ay = -1
b:
	m.G0 = b + 32
	return ay
}
func Fn9909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, C, aO, D, v, w, E, x, F, y, aP, aQ, G, k, H int32
	var z, aR, l, aS, aT, aU, n, I, J, o, K, A, B, L, p, N int32
	var i, aV, O, c, aW, P, aX, g, aY, Q, R, S, aZ, a0, a1, q int32
	var T, U, V, a2, W, X, e, a3, Y, a4, Z, a5, a6, aa, ab, ac int32
	var a7, ad, a8, ae, a9, ba, bb, bc, af, bd, ag, be, ah, bf, bg, bh int32
	var bi, ai, bj, aj, bk, ak, bl, bm, bn, bo, al, bp, am, bq, an, br int32
	var bs, bt, bu, ao, ap, bv, aq, bw, ar, bx, by, bz, bA, as, f, bB int32
	var at, bC, au, bD, bE, av, aw, ax, ay, az, aA, bF, aB, bG, bH, aC int32
	var aD, aE, aF, r, s, aG, aH, d, aI, h, t, aJ, aK, u, aL, aM int32
	var j int32
	var bI int64
	_, _, _ = aU, aY, a1
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bI = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81865
	aY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	Q = g + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto t
	}
	R = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto v
	}
	S = g + 24710
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, g+98279, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	V = m.G1
	Fn9771(m, V+81740, 156, V+2156)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
k:
	X = 0
	if X <= W {
		goto x
	}
	d = 157
a:
	aI = m.G1
	Fn9771(m, aI+81740, d, aI+2156)
	a = m.M
	h = X
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		j = h
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = h
	goto c
y:
	a2 = m.Env.PyObject_SetAttr(m, c, O, i)
	a = m.M
	W = a2
	goto k
d:
	aV = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[174])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if P == 0 {
		goto y
	}
	aX = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, i)
	a = m.M
	W = aX
	goto k
h:
	switch l2 + -1 {
	case 0:
		A = 0
		goto m
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	y = 0
	aP = m.G1
	aQ = Fn9873(m, l3, l1+l2<<2, b+56, y, b+72, l2, v, aP+81865, y)
	a = m.M
	if aQ < y {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		z = G
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	z = k
A:
	if l2 != 0 {
		i = z
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR != 0 {
		i = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, l+98279, b+32)
	a = m.M
	goto e
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto i
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		i = A
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(D)+8))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	i = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	A = o
	goto m
r:
	Q = g + 6863
	goto s
t:
	R = 1
	goto u
v:
	S = g + 98896
	goto w
x:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e == 0 {
		d = 158
		goto a
	}
	a3 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[243])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if Z == 0 {
		goto H
	}
	a5 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y, e)
	a = m.M
	aa = a5
I:
	if 0 <= aa {
		goto J
	}
	r = 158
	s = e
K:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		d = r
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = r
	goto a
H:
	a6 = m.Env.PyObject_SetAttr(m, c, Y, e)
	a = m.M
	aa = a6
	goto I
J:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	a7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[244])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ae == 0 {
		goto L
	}
	a9 = m.G5
	ba = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, a9)
	a = m.M
	af = ba
M:
	if 0 <= af {
		goto N
	}
	d = 159
	goto a
L:
	bb = m.G5
	bc = m.Env.PyObject_SetAttr(m, c, ad, bb)
	a = m.M
	af = bc
	goto M
N:
	bd = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[245])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if ah == 0 {
		goto O
	}
	bf = m.G5
	bg = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, bf)
	a = m.M
	ai = bg
P:
	if 0 <= ai {
		goto Q
	}
	d = 160
	goto a
O:
	bh = m.G5
	bi = m.Env.PyObject_SetAttr(m, c, ag, bh)
	a = m.M
	ai = bi
	goto P
Q:
	bj = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[246])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if ak == 0 {
		goto R
	}
	bl = m.G5
	bm = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, bl)
	a = m.M
	al = bm
S:
	if 0 <= al {
		goto T
	}
	d = 161
	goto a
R:
	bn = m.G5
	bo = m.Env.PyObject_SetAttr(m, c, aj, bn)
	a = m.M
	al = bo
	goto S
T:
	bp = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[247])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if an == 0 {
		goto U
	}
	br = m.G5
	bs = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, br)
	a = m.M
	ao = bs
V:
	ap = 163
	if ao < 0 {
		d = ap
		goto a
	}
	bv = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[248])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ar == 0 {
		goto W
	}
	bx = m.G5
	by = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, bx)
	a = m.M
	as = by
X:
	if as < 0 {
		d = ap
		goto a
	}
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto Y
	}
	d = 164
	goto a
U:
	bt = m.G5
	bu = m.Env.PyObject_SetAttr(m, c, am, bt)
	a = m.M
	ao = bu
	goto V
W:
	bz = m.G5
	bA = m.Env.PyObject_SetAttr(m, c, aq, bz)
	a = m.M
	as = bA
	goto X
Y:
	bB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[249])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if au == 0 {
		goto Z
	}
	bD = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, c, at, f)
	a = m.M
	av = bD
aa:
	if 0 <= av {
		goto ab
	}
	r = 164
	s = f
	goto K
Z:
	bE = m.Env.PyObject_SetAttr(m, c, at, f)
	a = m.M
	av = bE
	goto aa
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[191])))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[250])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if aB == 0 {
		goto ac
	}
	bG = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, az)
	a = m.M
	aC = bG
ad:
	if 0 <= aC {
		goto ae
	}
	d = 166
	goto a
ac:
	bH = m.Env.PyObject_SetAttr(m, c, aA, az)
	a = m.M
	aC = bH
	goto ad
ae:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		h = aD
		goto l
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	h = aF
	goto l
}
