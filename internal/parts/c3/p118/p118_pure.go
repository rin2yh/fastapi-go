//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p117"
	"unsafe"
)

func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aU, b, e, aV, B, C, J, aW, aX, l, w, aY, aZ, a0, x int32
	var K, f, L, a1, D, a2, q, N, y, a3, a4, a5, O, P, Q, a6 int32
	var a7, a8, R, c, a9, S, ba, T, bb, bc, d, E, U, r, bd, be int32
	var h, V, F, W, X, Y, Z, bf, aa, bg, ab, bh, bi, g, bj, ac int32
	var bk, ad, bl, bm, n, ae, af, o, bn, G, ag, bo, bp, ah, bq, br int32
	var H, I, ai, aj, ak, al, s, p, am, an, ao, z, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, i, j, k, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, t, A, aN, aO, aP, aQ, aR, aS, aT int32
	var u int32
	var bs int64
	_, _ = a0, a5
	v = 0
	aU = m.G0
	b = aU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == v {
		u = v
		goto c
	}
	aV = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 84673
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104833
	a3 = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, y+104287, b)
	a = m.M
b:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aT = m.G1
	Fn269(m, aT+84646, 824, aT+2151)
	a = m.M
	u = v
c:
	m.G0 = b + 96
	return u
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		u = t
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		u = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = t
	goto c
a:
	aM = m.G1
	Fn269(m, aM+84646, 830, aM+2151)
	a = m.M
	t = 0
	goto e
g:
	a9 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if T == 0 {
		goto z
	}
	bb = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	d = bb
A:
	if d != 0 {
		goto B
	}
	E = 0
	i = E
	j = E
	k = E
d:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if i == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if j == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
C:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto D
	}
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, Q, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	R = Fn272(m, D)
	a = m.M
	if R == 0 {
		goto a
	}
	c = R
	goto g
E:
	if l == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	L = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	D = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if q == 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		c = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	c = q
	goto g
m:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	f = x
	goto j
n:
	aW = m.G1
	aX = Fn401(m, l3, l1+l2<<2, b+64, e, b+60, l2, B, aW+84673, 1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX < 0 {
		goto E
	}
	if l2 != 0 {
		f = l
		goto j
	}
	if l != 0 {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 84673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104833
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, w+104287, b+32)
	a = m.M
	goto b
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
z:
	bc = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	d = bc
	goto A
B:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
H:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483647), r)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto k
	}
	F = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		X = F
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto k
	}
	X = W
I:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if h == 0 {
		Z = 0
		i = Z
		j = Z
		k = r
		goto d
	}
	bf = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[5])))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ab == 0 {
		goto J
	}
	bh = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, aa)
	a = m.M
	g = bh
K:
	if g != 0 {
		goto L
	}
	i = h
	j = 0
	k = r
	goto d
J:
	bi = m.Env.PyObject_GetAttr(m, f, aa)
	a = m.M
	g = bi
	goto K
L:
	bj = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[6])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ad == 0 {
		goto M
	}
	bl = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	n = bl
N:
	if n != 0 {
		goto O
	}
	i = h
	j = 0
	k = g
	goto d
M:
	bm = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	n = bm
	goto N
O:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		i = h
		j = n
		k = r
		goto d
	}
	bn = m.G13
	G = *(*int32)(unsafe.Add(a, uint32(bn)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		ah = G
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ah = bp
P:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ah
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G21
	if bq == br {
		goto Q
	}
	s = c
	p = 0
	am = b + 64 | 4
	an = -2147483643
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ao = 0
	z = Fn255(m, s, am, an, ao)
	a = m.M
	if p == ao {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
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
	if z == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = aB
		goto e
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = aD
	goto e
Q:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	s = H
	p = I
	am = b + 64
	an = 6
	goto R
}
func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, aZ, b, c, h, U, C, D, V, a0, a1, W, a2, X, a3, Y int32
	var E, Z, a4, aa, a5, ab, F, ac, i, ad, G, ae, a6, af, a7, ag int32
	var H, ah, a8, ai, a9, aj, I, ak, ba, al, bb, am, J, bc, j, bd int32
	var be, bf, k, an, ao, K, ap, bg, l, bh, aq, bi, bj, n, ar, bk int32
	var d, bl, as, bm, at, bn, e, L, N, O, P, Q, R, bo, S, o int32
	var au, av, p, aw, ax, q, ay, az, r, aA, aB, s, aC, aD, t, aE int32
	var aF, u, aG, aH, aI, aJ, v, bp, bq, br, w, aK, aL, x, aM, aN int32
	var y, aO, aP, z, aQ, aR, A, aS, aT, B, aU, aV, aW, aX, aY, f int32
	var T, bs, bt, bu, bv int64
	_, _ = bf, br
	g = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == g {
		f = g
		goto a
	}
	h = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 43965
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	bp = m.G12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, v+104287, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if B == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aY = m.G1
	Fn269(m, aY+43948, 973, aY+2151)
	a = m.M
	f = g
a:
	m.G0 = b + 128
	return f
j:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = Fn508(m, bo, N, L, O, Q, R, P, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		f = S
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		f = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = S
	goto a
r:
	if l2 != 1 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	bg = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(bg)))
	if l < 1073741824 {
		goto A
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
u:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	n = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	bk = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(bk)))
	if d < 1073741824 {
		goto C
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
v:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
w:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	L = e
	N = e
	O = n
	P = e
	Q = e
	R = e
	goto j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
s:
	a0 = m.G1
	a1 = Fn401(m, l3, l1+l2<<2, b+64, c, b+96, l2, C, a0+43965, 1)
	a = m.M
	if a1 < 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W != 0 {
		E = W
		goto D
	}
	a2 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < X {
		goto E
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = X + 1
E:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	E = Y
D:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		F = Z
		goto F
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto G
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
G:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	F = ab
F:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		G = ac
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	G = i
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ae != 0 {
		H = ae
		goto J
	}
	a6 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < af {
		goto K
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = af + 1
K:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	H = ag
J:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah != 0 {
		I = ah
		goto L
	}
	a8 = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ai {
		goto M
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ai + 1
M:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	I = aj
L:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ak != 0 {
		J = ak
		goto N
	}
	ba = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < al {
		goto O
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = al + 1
O:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	J = am
N:
	if l2 != 0 {
		L = F
		N = E
		O = G
		P = J
		Q = H
		R = I
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc != 0 {
		L = F
		N = E
		O = G
		P = J
		Q = H
		R = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 43965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, j+104287, b+32)
	a = m.M
	goto c
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto s
A:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if l == 1073741823 {
		goto u
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = l + 2
	goto u
Q:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	if 1073741821 < d {
		goto w
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = d + 3
	goto w
C:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	if d != 1073741823 {
		goto Q
	}
	goto v
	goto v
}
func Fn1463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, K, aT, s, L, A, N, B, O, aU, aV, C, P, D, Q int32
	var t, aW, aX, aY, aZ, a0, R, E, F, S, a1, T, U, G, k, l int32
	var a2, a3, a4, a5, V, W, a6, n, a7, H, a8, p, X, Y, a9, ba int32
	var bb, Z, c, bc, aa, bd, ab, be, bf, d, bg, ac, bh, ad, bi, bj int32
	var e, bk, bl, I, J, ae, af, ag, ah, g, f, ai, aj, bm, j, ak int32
	var u, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, h, i, aC, aD, aE, aF, aG, aH, aI, o, v, aJ, aK, w int32
	var aL, aM, q, x, bn, bo, bp, y, aN, aO, z, aP, aQ, aR, r int32
	var bq int64
	_, _ = aY, bp
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	bq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+104287, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aR = m.G1
	Fn1222(m, aR+95357, 360, aR+1806)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21920
	bn = m.G12
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+104287, b+32)
	a = m.M
	goto d
A:
	q = k + 2
	goto b
B:
	q = k + 3
	goto b
g:
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if p == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	c = p
n:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[15])))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto D
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, n, aa)
	a = m.M
	d = be
E:
	if d != 0 {
		goto F
	}
	h = 0
	i = c
c:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	aI = m.G1
	Fn1222(m, aI+95357, 362, aI+1806)
	a = m.M
	o = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = o
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		r = o
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		r = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = o
	goto f
q:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto G
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a1 == 0 {
		q = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto H
	}
	G = T
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = G
	l = b + 56 + G<<2
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == 0 {
		q = k
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a3 != 0 {
		goto J
	}
	q = k + 1
	goto b
x:
	aZ = m.G1
	a0 = Fn1434(m, l3, L, b+64, b+56, l2, s, aZ+96072)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aU = m.G1
	aV = Fn1434(m, l3, L, b+64, b+56, l2, s, aU+96072)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a5 == 0 {
		goto B
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto I
	}
	goto g
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto O
	}
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn1225(m, H)
	a = m.M
	if Z == 0 {
		goto a
	}
	c = Z
	goto n
D:
	bf = m.Env.PyObject_GetAttr(m, n, aa)
	a = m.M
	d = bf
	goto E
F:
	bg = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16])))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ad == 0 {
		goto P
	}
	bi = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, n, ac)
	a = m.M
	e = bi
Q:
	if e != 0 {
		goto R
	}
	h = 0
	i = c
	goto c
P:
	bj = m.Env.PyObject_GetAttr(m, n, ac)
	a = m.M
	e = bj
	goto Q
R:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G21
	if bk == bl {
		goto S
	}
	g = c
	f = 0
	ai = b + 64 | 4
	aj = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[17])))
	if j == 0 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
V:
	u = m.Env.PyObject_Vectorcall(m, g, ai, aj, j)
	a = m.M
	if f == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if u == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		o = ax
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	o = az
	goto p
S:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	g = I
	f = J
	ai = b + 64
	aj = 2
	goto T
U:
	if f == 0 {
		h = e
		i = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		h = e
		i = g
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		h = e
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	i = g
	goto c
}
func Fn1477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, K, aT, s, L, A, N, B, O, aU, aV, C, P, D, Q int32
	var t, aW, aX, aY, aZ, a0, R, E, F, S, a1, T, U, G, k, l int32
	var a2, a3, a4, a5, V, W, a6, n, a7, H, a8, p, X, Y, a9, ba int32
	var bb, Z, c, bc, aa, bd, ab, be, bf, d, bg, ac, bh, ad, bi, bj int32
	var e, bk, bl, I, J, ae, af, ag, ah, g, f, ai, aj, bm, j, ak int32
	var u, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, h, i, aC, aD, aE, aF, aG, aH, aI, o, v, aJ, aK, w int32
	var aL, aM, q, x, bn, bo, bp, y, aN, aO, z, aP, aQ, aR, r int32
	var bq int64
	_, _ = aY, bp
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	bq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+104287, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aR = m.G1
	Fn1222(m, aR+95152, 499, aR+1806)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21920
	bn = m.G12
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+104287, b+32)
	a = m.M
	goto d
A:
	q = k + 2
	goto b
B:
	q = k + 3
	goto b
g:
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if p == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	c = p
n:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[18])))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto D
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, n, aa)
	a = m.M
	d = be
E:
	if d != 0 {
		goto F
	}
	h = 0
	i = c
c:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	aI = m.G1
	Fn1222(m, aI+95152, 501, aI+1806)
	a = m.M
	o = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = o
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		r = o
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		r = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = o
	goto f
q:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto G
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a1 == 0 {
		q = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto H
	}
	G = T
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = G
	l = b + 56 + G<<2
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == 0 {
		q = k
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a3 != 0 {
		goto J
	}
	q = k + 1
	goto b
x:
	aZ = m.G1
	a0 = Fn1434(m, l3, L, b+64, b+56, l2, s, aZ+96072)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aU = m.G1
	aV = Fn1434(m, l3, L, b+64, b+56, l2, s, aU+96072)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a5 == 0 {
		goto B
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto I
	}
	goto g
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto O
	}
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn1225(m, H)
	a = m.M
	if Z == 0 {
		goto a
	}
	c = Z
	goto n
D:
	bf = m.Env.PyObject_GetAttr(m, n, aa)
	a = m.M
	d = bf
	goto E
F:
	bg = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ad == 0 {
		goto P
	}
	bi = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, n, ac)
	a = m.M
	e = bi
Q:
	if e != 0 {
		goto R
	}
	h = 0
	i = c
	goto c
P:
	bj = m.Env.PyObject_GetAttr(m, n, ac)
	a = m.M
	e = bj
	goto Q
R:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G21
	if bk == bl {
		goto S
	}
	g = c
	f = 0
	ai = b + 64 | 4
	aj = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[20])))
	if j == 0 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
V:
	u = m.Env.PyObject_Vectorcall(m, g, ai, aj, j)
	a = m.M
	if f == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if u == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		o = ax
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	o = az
	goto p
S:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	g = I
	f = J
	ai = b + 64
	aj = 2
	goto T
U:
	if f == 0 {
		h = e
		i = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		h = e
		i = g
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		h = e
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	i = g
	goto c
}
func Fn1485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, K, aT, s, L, A, N, B, O, aU, aV, C, P, D, Q int32
	var t, aW, aX, aY, aZ, a0, R, E, F, S, a1, T, U, G, k, l int32
	var a2, a3, a4, a5, V, W, a6, n, a7, H, a8, p, X, Y, a9, ba int32
	var bb, Z, c, bc, aa, bd, ab, be, bf, d, bg, ac, bh, ad, bi, bj int32
	var e, bk, bl, I, J, ae, af, ag, ah, g, f, ai, aj, bm, j, ak int32
	var u, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, h, i, aC, aD, aE, aF, aG, aH, aI, o, v, aJ, aK, w int32
	var aL, aM, q, x, bn, bo, bp, y, aN, aO, z, aP, aQ, aR, r int32
	var bq int64
	_, _ = aY, bp
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	bq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+104287, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aR = m.G1
	Fn1222(m, aR+95095, 541, aR+1806)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21920
	bn = m.G12
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+104287, b+32)
	a = m.M
	goto d
A:
	q = k + 2
	goto b
B:
	q = k + 3
	goto b
g:
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if p == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	c = p
n:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[18])))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto D
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, n, aa)
	a = m.M
	d = be
E:
	if d != 0 {
		goto F
	}
	h = 0
	i = c
c:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	aI = m.G1
	Fn1222(m, aI+95095, 543, aI+1806)
	a = m.M
	o = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = o
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		r = o
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		r = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = o
	goto f
q:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto G
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a1 == 0 {
		q = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto H
	}
	G = T
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = G
	l = b + 56 + G<<2
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == 0 {
		q = k
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a3 != 0 {
		goto J
	}
	q = k + 1
	goto b
x:
	aZ = m.G1
	a0 = Fn1434(m, l3, L, b+64, b+56, l2, s, aZ+96072)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aU = m.G1
	aV = Fn1434(m, l3, L, b+64, b+56, l2, s, aU+96072)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a5 == 0 {
		goto B
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto I
	}
	goto g
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto O
	}
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn1225(m, H)
	a = m.M
	if Z == 0 {
		goto a
	}
	c = Z
	goto n
D:
	bf = m.Env.PyObject_GetAttr(m, n, aa)
	a = m.M
	d = bf
	goto E
F:
	bg = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ad == 0 {
		goto P
	}
	bi = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, n, ac)
	a = m.M
	e = bi
Q:
	if e != 0 {
		goto R
	}
	h = 0
	i = c
	goto c
P:
	bj = m.Env.PyObject_GetAttr(m, n, ac)
	a = m.M
	e = bj
	goto Q
R:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G21
	if bk == bl {
		goto S
	}
	g = c
	f = 0
	ai = b + 64 | 4
	aj = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[20])))
	if j == 0 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
V:
	u = m.Env.PyObject_Vectorcall(m, g, ai, aj, j)
	a = m.M
	if f == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if u == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		o = ax
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	o = az
	goto p
S:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	g = I
	f = J
	ai = b + 64
	aj = 2
	goto T
U:
	if f == 0 {
		h = e
		i = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		h = e
		i = g
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		h = e
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	i = g
	goto c
}
func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bp, d, bq, i, n, W, br, bs, bt, X, bu, bv, Y, Z, B, bw int32
	var aa, b, G, ab, k, bx, by, ac, bz, H, ad, I, ae, J, af, K int32
	var ag, ah, bA, bB, bC, ai, aj, ak, al, am, c, an, ao, bD, bE, ap int32
	var aq, C, ar, bF, as, L, at, au, t, bG, bH, bI, bJ, N, av, aw int32
	var bK, bL, bM, D, ax, O, ay, az, P, aA, u, v, aB, aC, e, aD int32
	var aE, bN, Q, j, w, aF, bO, bP, aG, aH, aI, aJ, aK, x, y, E int32
	var aL, aM, F, aN, aO, bQ, R, aP, bR, bS, bT, aQ, aR, S, bU, T int32
	var bV, aS, z, bW, o, aT, aU, aV, bX, aW, aX, aY, aZ, bY, a0, bZ int32
	var a1, b0, a2, b1, b2, b3, b4, b5, b6, b7, a3, a4, a5, a6, a7, b8 int32
	var a8, a9, b9, ca, cb, U, ba, bb, f, g, h, bc, p, A, q, r int32
	var s, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, V, cc, bn, l, bo int32
	_, _, _, _, _, _ = bt, bJ, bM, bT, b7, cb
	bp = m.G0
	d = bp - 96
	m.G0 = d
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bq != 0 {
		bo = 0
		goto B
	}
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != 0 {
		goto C
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 97487
	br = m.G38
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, W+7505, d)
	a = m.M
b:
	V = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cc == V {
		l = V
		goto c
	}
	bn = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, bn+26603, 623, bn+1806)
	a = m.M
	l = V
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	bo = l
B:
	m.G0 = d + 96
	return bo
C:
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bu = m.G32
	if X == bu {
		goto D
	}
	bv = m.G31
	if X != bv {
		goto E
	}
D:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		Z = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	Z = 0
F:
	b = n
	G = Z
	ab = 0
G:
	k = ab
H:
	if G != 0 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = m.G32
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bx != by {
		goto J
	}
	if ac <= k {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bz+k<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad < 1073741824 {
		J = H
		af = ad
		goto l
	}
	K = H
m:
	c = K
	an = k + 1
K:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G31
	if ao == bD {
		goto L
	}
	bE = m.G32
	if ao != bE {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap != 2 {
		t = ap
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		as = aq
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = bF
N:
	L = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if at <= 1073741823 {
		az = C
		P = L
		aA = at
		goto o
	}
	u = C
	v = L
p:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		x = u
		y = v
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aI = c
		aJ = u
		aK = v
		goto q
	}
	x = u
	y = v
e:
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	if E == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	if F == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if R != 0 {
		goto O
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP + 4158
	bR = m.G13
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aP+57119, d+16)
	a = m.M
	aQ = 0
	f = aQ
	g = b
	h = aQ
a:
	bc = 0
	p = f
	A = g
	q = h
	r = bc
	s = bc
r:
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto s
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if p == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if q == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if s == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
t:
	bb = 0
	f = bb
	g = ba
	h = bb
	goto a
E:
	B = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if B == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	if aa == 0 {
		ba = B
		goto t
	}
	b = B
	G = aa
	ab = -1
	goto G
k:
	f = U
	g = b
	h = 0
	goto a
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	a7 = 0
	b8 = Fn1232(m)
	a = m.M
	if b8 != 0 {
		f = a7
		g = b
		h = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a4
	a8 = m.G1
	if j != 0 {
		goto P
	}
	a9 = 21920
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a8 + a9
	b9 = m.G22
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, a8+45284, d+80)
	a = m.M
	f = a7
	g = b
	h = j
	goto a
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b3
	b4 = m.G1
	b5 = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, b4+61493, d+32)
	a = m.M
	a3 = 0
	f = a3
	g = b
	h = a3
	goto a
R:
	bY = m.G9
	a0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < a0 {
		goto S
	}
	bZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(bZ))) = a0 + 1
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	b0 = m.G9
	if 1073741823 < a1 {
		l = b0
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	b1 = m.G9
	if a2 != 0 {
		l = b1
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b2 = m.G9
	l = b2
	goto c
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
x:
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		l = ak
		goto c
	}
	am = m.G10
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	l = am
	goto c
I:
	ag = m.T0[G].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ag != 0 {
		c = ag
		an = k
		goto K
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto d
	}
	bA = m.G23
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = Fn1252(m, ah, bB)
	a = m.M
	if bC == 0 {
		ba = b
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
	K = J
	goto m
J:
	if ac <= k {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16+k<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		K = I
		goto m
	}
	J = I
	af = ae
	goto l
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	x = aJ
	y = aK
	goto e
M:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		U = c
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bN)+112))
	j = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto T
	}
	a4 = 0
	goto u
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
	u = az
	v = P
	goto p
U:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
V:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= ay {
		u = D
		v = O
		goto p
	}
	az = D
	P = O
	aA = ay
	goto o
n:
	if t < 3 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 2
	bG = m.G1
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, bG+104371, d+48)
	a = m.M
	f = c
	g = b
	h = 0
	goto a
L:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au == 2 {
		goto U
	}
	t = au
	goto n
W:
	N = 0
	if t < N {
		f = c
		g = b
		h = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = t
	av = m.G1
	if t == 1 {
		goto X
	}
	aw = 21920
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = av + aw
	bK = m.G22
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, av+45284, d+64)
	a = m.M
	f = c
	g = b
	h = N
	goto a
X:
	aw = 104833
	goto Y
T:
	w = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if w == 0 {
		a4 = 1
		goto u
	}
	aF = 0
	bO = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bP = Fn1496(m, bO)
	a = m.M
	if bP < aF {
		p = aF
		A = b
		q = j
		r = w
		s = e
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		x = j
		y = w
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		x = j
		y = w
		goto e
	}
	aI = e
	aJ = j
	aK = w
	goto q
O:
	aR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	if S == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bU == 0 {
		goto w
	}
	T = 0
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = m.G5
	z = m.Env.PySlice_New(m, bV, aS, aS)
	a = m.M
	if z == T {
		U = T
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, R, z)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if o == 0 {
		U = T
		goto k
	}
	aV = 0
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aW = m.Env.PySequence_Contains(m, o, bX)
	a = m.M
	if !(aV <= aW) {
		aX = 0
		p = o
		A = b
		q = aX
		r = aX
		s = aV
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aW != 1 {
		k = an
		goto H
	}
	goto R
P:
	a9 = 104833
	goto Q
}
func Fn1529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, N, aY, u, O, E, P, F, Q, aZ, a0, G, R, H, S int32
	var v, a1, a2, a3, a4, a5, T, I, J, U, a6, V, W, K, j, k int32
	var a7, a8, a9, ba, X, c, Y, Z, bb, bc, d, aa, ab, ac, bd, be int32
	var bf, bg, ad, ae, af, ag, p, bh, bi, g, bj, ah, bk, ai, bl, bm int32
	var f, w, aj, bn, bo, l, h, ak, al, am, an, bp, ao, L, bq, ap int32
	var aq, i, q, ar, as, at, r, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, n, aK, aL, aM, x, y, e, aN, o int32
	var z, aO, aP, A, aQ, aR, s, B, br, bs, bt, C, aS, aT, D, aU int32
	var aV, aW, t int32
	var bu int64
	_, _ = a3, bt
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bu = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21920
	a1 = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+104287, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aW = m.G1
	Fn1222(m, aW+52758, 822, aW+1806)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21920
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+104287, b+32)
	a = m.M
	goto c
y:
	s = j + 2
	goto b
z:
	s = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
A:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ac = 824
	if d == 0 {
		e = ac
		goto a
	}
	bd = m.G9
	if d == bd {
		goto n
	}
	be = m.G10
	if d == be {
		goto n
	}
	bf = m.G5
	if d != bf {
		goto B
	}
n:
	bg = m.G9
	ae = base.B2i32(d == bg)
C:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if ae != 0 {
		goto D
	}
	p = 825
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[24])))
	g = Fn1209(m, bi)
	a = m.M
	if g == 0 {
		e = p
		goto a
	}
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[25])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto E
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, g, ah)
	a = m.M
	f = bl
F:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto G
	}
	if 1073741823 < w {
		goto p
	}
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G21
	if bn != bo {
		goto H
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
I:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
J:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[26])))
	if ao == 0 {
		goto K
	}
	aq = b + 56
	i = ao
	q = l
	ar = h
	as = 1
L:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
M:
	r = m.Env.PyObject_Vectorcall(m, q, aq, as, i)
	a = m.M
	Fn1174(m, ar)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if r == 0 {
		e = p
		goto a
	}
	ay = 0
	Fn1263(m, r, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		e = p
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	aB = 825
	if aA == 0 {
		x = r
		y = aB
		goto g
	}
	e = aB
a:
	aN = m.G1
	Fn1222(m, aN+52758, e, aN+1806)
	a = m.M
	o = 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = o
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = o
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		t = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = o
	goto e
u:
	T = (2 - l2) & 3
	if T == 0 {
		K = l2
		goto N
	}
	I = l2
	J = b + 72 + l2<<2
	U = T
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 == 0 {
		s = I
		goto b
	}
	V = I + 1
	W = U + -1
	if W != 0 {
		I = V
		J = J + 4
		U = W
		goto O
	}
	K = V
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 72 + K<<2
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		s = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto Q
	}
	s = j + 1
	goto b
v:
	a4 = m.G1
	a5 = Fn1434(m, l3, O, b+56, b+72, l2, u, a4+52982)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto u
k:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aZ = m.G1
	a0 = Fn1434(m, l3, O, b+56, b+72, l2, u, aZ+52982)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto l
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto z
	}
	X = j + 4
	if X != 2 {
		j = X
		k = k + 16
		goto P
	}
	goto f
g:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = y
	goto a
h:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		e = p
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	aM = 825
	if aL != 0 {
		e = aM
		goto a
	}
	x = n
	y = aM
	goto g
V:
	n = f
	goto h
G:
	if 1073741823 < w {
		e = p
		goto a
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	aJ = 825
	if aI == 0 {
		x = g
		y = aJ
		goto g
	}
	e = aJ
	goto a
K:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if aG <= 1073741823 {
		goto W
	}
	n = l
	goto h
X:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		e = ac
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = 824
	if aE == 0 {
		x = d
		y = aF
		goto g
	}
	e = aF
	goto a
B:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ad < 0 {
		goto X
	}
	ae = ad
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		o = c
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	o = c
	goto t
E:
	bm = m.Env.PyObject_GetAttr(m, g, ah)
	a = m.M
	f = bm
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[26])))
	if ap == L {
		goto V
	}
	aq = b + 60
	i = ap
	q = f
	ar = L
	as = -2147483648
	goto L
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		n = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = l
	goto h
}
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, R, aW, s, S, B, T, C, U, aX, aY, D, V, E, W int32
	var t, aZ, a0, a1, a2, a3, X, F, G, Y, a4, Z, aa, H, g, h int32
	var a5, a6, a7, a8, ab, d, c, ac, a9, ad, ae, af, ba, I, bb, k int32
	var ag, ah, bc, bd, be, ai, e, bf, bg, J, K, aj, ak, al, am, i int32
	var l, an, ao, ap, u, aq, ar, as, at, au, av, aw, bh, bi, L, N int32
	var ax, ay, az, aA, n, aB, j, aC, aD, aE, aF, aG, aH, aI, o, p int32
	var aJ, O, aK, bj, P, Q, v, aL, f, w, aM, aN, x, aO, aP, q int32
	var y, bk, bl, bm, z, aQ, aR, A, aS, aT, aU, r int32
	var bn int64
	_, _ = a1, bm
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bn = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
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
	S = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21920
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+104287, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aU = m.G1
	Fn1222(m, aU+52399, 903, aU+1806)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21920
	bk = m.G12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, y+104287, b+32)
	a = m.M
	goto c
A:
	q = g + 2
	goto a
B:
	q = g + 3
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
C:
	a9 = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch a9 + 1 {
	case 0:
		o = c
		p = 905
		goto b
	case 1:
		goto D
	default:
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad <= 1073741823 {
		goto E
	}
	f = c
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = f
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		r = f
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
n:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto F
	}
	F = l2
	G = b + 72 + l2<<2
	Y = X
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a4 == 0 {
		q = F
		goto a
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto G
	}
	H = Z
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 72 + H<<2
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 == 0 {
		q = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a6 != 0 {
		goto I
	}
	q = g + 1
	goto a
x:
	a2 = m.G1
	a3 = Fn1434(m, l3, S, b+56, b+72, l2, s, a2+52982)
	a = m.M
	if a3 < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aX = m.G1
	aY = Fn1434(m, l3, S, b+56, b+72, l2, s, aX+52982)
	a = m.M
	if aY < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a8 == 0 {
		goto B
	}
	ab = g + 4
	if ab != 2 {
		g = ab
		h = h + 16
		goto H
	}
	goto f
o:
	if 1073741823 < P {
		f = v
		goto h
	}
	aL = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	if aL != 0 {
		f = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = v
	goto h
p:
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bj
	Q = O
	v = aK
	goto o
b:
	aJ = m.G1
	Fn1222(m, aJ+52399, p, aJ+1806)
	a = m.M
	O = o
	aK = 0
	goto p
D:
	af = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if k == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		e = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	e = k
q:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G21
	if bf == bg {
		goto O
	}
	i = 0
	l = e
	an = b + 60
	ao = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ap = 0
	u = Fn1211(m, l, an, ao, ap)
	a = m.M
	if i == ap {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if u != 0 {
		goto Q
	}
	o = c
	p = 907
	goto b
E:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	P = ae
	Q = c
	v = c
	goto o
N:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto s
	}
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ah, bd)
	a = m.M
	if be != 0 {
		goto R
	}
	o = c
	p = 907
	goto b
s:
	ai = Fn1225(m, I)
	a = m.M
	if ai != 0 {
		e = ai
		goto q
	}
	o = c
	p = 907
	goto b
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
O:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
T:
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
	i = K
	l = J
	an = b + 56
	ao = 2
	goto P
Q:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
U:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G21
	if bh == bi {
		goto V
	}
	n = d
	aB = -2147483647
	j = 0
	aC = b + 60
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aD = 0
	aE = Fn1211(m, n, aC, aB, aD)
	a = m.M
	if j == aD {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if aE == 0 {
		goto X
	}
	O = u
	aK = aE
	goto p
V:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
Z:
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
	n = L
	aB = 2
	j = N
	aC = b + 56
	goto W
X:
	o = u
	p = 908
	goto b
}
func Fn1765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, by, g, b, bz, bA, bB, bC, bD, q, ai, bE, bF, bG, aj, bH int32
	var bI, ak, al, z, bJ, am, an, ao, A, ap, bK, bL, bM, bN, aq, ar int32
	var as, at, c, B, au, av, aw, ax, R, d, r, h, C, bO, bP, ay int32
	var bQ, S, az, T, aA, aB, U, V, aC, W, aD, D, aE, aF, aG, bR int32
	var X, bS, v, aH, aI, bT, bU, bV, aJ, bW, bX, bY, aK, f, bZ, b0 int32
	var w, x, aL, aM, Y, Z, aN, aO, E, l, i, F, b1, e, aP, aQ int32
	var aR, aS, aT, b2, b3, aU, aV, aW, G, b4, aX, b5, aa, aY, aZ, a0 int32
	var a1, j, H, k, b6, b7, a2, b8, ab, a3, ac, a4, ad, a5, ae, a6 int32
	var a7, b9, ca, cb, I, J, n, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, K, bk, bl, af, bm, cc, bn, L, bo, bp, bq, s, t int32
	var u, N, O, P, br, bs, o, p, bt, bu, bv, bw, ag, cd, bx, Q int32
	var ah int32
	_ = bG
	y = 0
	by = m.G0
	g = by - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bz {
	case 0:
		goto D
	case 1:
		goto E
	default:
		ah = y
	}
o:
	m.G0 = g + 16
	return ah
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1644(m, l0)
	a = m.M
	ah = Q
	goto o
a:
	ag = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cd == ag {
		Q = ag
		goto c
	}
	bx = m.G1
	Fn1750(m)
	a = m.M
	Fn1622(m, bx+26603, 454, bx+2331)
	a = m.M
	Q = ag
	goto c
d:
	if o == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if p == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
p:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		o = O
		p = P
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		o = O
		p = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	o = O
	p = P
	goto d
b:
	if s == 0 {
		o = t
		p = u
		goto d
	}
	N = s
	O = t
	P = u
	goto p
q:
	R = at
	d = au
	r = av
	h = aw
	C = ax
r:
	switch R {
	case 0:
		goto F
	default:
	}
	if C != 0 {
		goto G
	}
	j = h
	H = d
	k = r
H:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G32
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b6 != b7 {
		goto I
	}
	if k < a2 {
		goto J
	}
	I = H
	J = k
	n = j
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	R = 0
	d = I
	r = J
	h = n
	goto r
t:
	at = 0
	c = aq
	B = ar
	au = as
	av = y
	aw = y
	ax = y
	goto q
E:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	if l2 == A {
		s = ao
		t = A
		u = ap
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = 1
	c = ao
	B = bM
	au = bN
	av = bL
	aw = ap
	ax = bK
	goto q
D:
	bA = m.G5
	if l2 == bA {
		goto K
	}
	if l2 == 0 {
		goto a
	}
	bB = m.G1
	bC = m.G12
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+27013)
	a = m.M
	goto a
K:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = ai + 97487
		bE = m.G38
		bF = *(*int32)(unsafe.Add(a, uint32(bE)))
		bG = m.Env.PyErr_Format(m, bF, ai+7505, g)
		a = m.M
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bH = m.G32
	if aj == bH {
		goto L
	}
	bI = m.G31
	if aj != bI {
		goto M
	}
L:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		al = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	al = 0
N:
	aq = q
	ar = al
	as = 0
	goto t
M:
	z = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if z == 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bJ)+112))
	if am != 0 {
		aq = z
		ar = am
		as = -1
		goto t
	}
	an = 0
	N = z
	O = an
	P = an
	goto p
u:
	s = c
	t = 0
	u = bq
	goto b
h:
	bq = 0
	goto u
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	if K == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bm {
		bn = af
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bm + 1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = cc
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = bn
	goto o
e:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		Q = bc
		goto c
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	Q = be
	goto c
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
G:
	a6 = m.T0[C].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if a6 == 0 {
		goto Q
	}
	bf = h
	bg = a6
	bh = d
	bi = r
	bj = C
	goto v
F:
	if B != 0 {
		goto R
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G32
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bO != bP {
		goto S
	}
	if ay <= d {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(bQ+d<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if az < 1073741824 {
		aB = az
		U = S
		goto x
	}
	V = S
y:
	W = d + 1
	aD = V
T:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	if D == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	aG = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[28])))
	X = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bR, X, bS)
	a = m.M
	if v == 0 {
		goto U
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		f = v
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	f = v
z:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G21
	if bZ == b0 {
		goto V
	}
	E = -2147483647
	l = f
	i = 0
	F = g + 12
l:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b1
	e = Fn1628(m, l, F, E)
	a = m.M
	if i == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if e != 0 {
		goto W
	}
	s = c
	t = 0
	u = 0
	goto b
U:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto X
	}
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aJ, bX)
	a = m.M
	if bY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aK = Fn1634(m, X)
	a = m.M
	if aK == 0 {
		goto h
	}
	f = aK
	goto z
Y:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto e
	}
	bT = m.G23
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = Fn1655(m, aI, bU)
	a = m.M
	if bV != 0 {
		goto P
	}
	goto h
R:
	aC = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aC == 0 {
		goto Y
	}
	W = d
	aD = aC
	goto T
x:
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	V = U
	goto y
S:
	if ay <= d {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+d<<2+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		V = T
		goto y
	}
	aB = aA
	U = T
	goto x
V:
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
aa:
	Y = 2
	Z = g + 8
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		E = Y
		l = w
		i = x
		F = Z
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		E = Y
		l = w
		i = x
		F = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = Y
	l = w
	i = x
	F = Z
	goto l
W:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G32
	if aT == b2 {
		goto ab
	}
	b3 = m.G31
	if aT != b3 {
		goto ac
	}
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		j = e
		H = W
		k = 0
		goto H
	}
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	aW = 0
	aa = aV
	aY = aW
	aZ = e
	a0 = aW
ad:
	if 1073741823 < aa {
		goto B
	}
	a1 = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	R = 1
	d = W
	r = aY
	h = aZ
	C = a0
	goto r
ac:
	G = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if G == 0 {
		s = c
		t = e
		u = 0
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	if aX == 0 {
		s = c
		t = e
		u = G
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = b5
	aY = -1
	aZ = G
	a0 = aX
	goto ad
n:
	bf = j
	bg = ae
	bh = H
	bi = k + 1
	bj = 0
	goto v
C:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
	ae = ad
	goto n
I:
	if k < a2 {
		goto ae
	}
	I = H
	J = k
	n = j
	goto g
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b8+k<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a3 < 1073741824 {
		ad = ab
		a5 = a3
		goto C
	}
	ae = ab
	goto n
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(j+k<<2+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a4 {
		ae = ac
		goto n
	}
	ad = ac
	a5 = a4
	goto C
Q:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		I = d
		J = r
		n = h
		goto g
	}
	b9 = m.G23
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn1655(m, a7, ca)
	a = m.M
	if cb == 0 {
		bq = h
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	I = d
	J = r
	n = h
	goto g
}
func Fn2050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, c, aF, y, z, N, A, aG, aH, i, s, aI, aJ, aK, t int32
	var O, b, P, Q, aL, aM, f, R, S, u, aN, aO, aP, T, U, aQ int32
	var aR, aS, aT, V, W, X, Y, Z, aa, ab, ac, aU, B, aV, l, ad int32
	var ae, aW, aX, aY, af, d, n, aZ, ag, a0, a1, a2, C, a3, a4, ah int32
	var a5, a6, ai, a7, v, D, aj, ak, al, am, o, a8, an, E, F, G int32
	var a9, ba, H, ao, bb, I, bc, bd, ap, be, bf, bg, bh, bi, bj, bk int32
	var bl, aq, bm, bn, ar, bo, bp, bq, br, bs, bt, as, bu, bv, bw, bx int32
	var by, bz, at, J, bA, bB, j, au, e, av, aw, w, x, ax, ay, k int32
	var az, K, aA, g, h, aB, aC, aD, p int32
	var bC int64
	var bD, bE, q, r float64
	_, _ = aK, aP
	L = 0
	aE = m.G0
	c = aE - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = L
	aF = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bC
	if l3 == L {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 66476
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 104833
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+104287, c)
	a = m.M
d:
	aD = m.G1
	Fn1817(m, aD+66458, 697, aD+1609)
	a = m.M
	p = 0
g:
	m.G0 = c + 64
	return p
e:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		p = g
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		p = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = g
	goto g
f:
	az = m.G1
	Fn1817(m, az+66458, k, az+1609)
	a = m.M
	K = 0
	aA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aA == K {
		p = K
		goto g
	}
	g = K
	h = aA
	goto e
v:
	aQ = m.G9
	if f == aQ {
		goto n
	}
	aR = m.G10
	if f == aR {
		goto n
	}
	aS = m.G5
	if f != aS {
		goto w
	}
n:
	aT = m.G9
	W = base.B2i32(f == aT)
x:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if W != 0 {
		goto y
	}
	Z = m.G9
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		g = Z
		h = b
		goto e
	}
	ab = m.G9
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	g = ab
	h = b
	goto e
z:
	if i == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 1
A:
	Q = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	f = m.Env.PyObject_VectorcallMethod(m, aM, c+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto p
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	if f != 0 {
		goto v
	}
	k = 698
	goto f
l:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	b = t
	goto h
m:
	A = 0
	aG = m.G1
	aH = Fn1956(m, l3, l1+l2<<2, c+56, A, c+52, l2, y, aG+66476, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aH < A {
		goto z
	}
	if l2 != 0 {
		b = i
		goto h
	}
	if i != 0 {
		b = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s + 66476
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s + 104833
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+104287, c+32)
	a = m.M
	goto d
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	goto m
q:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		k = x
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		k = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = x
	goto f
w:
	V = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= V {
		W = V
		goto x
	}
	w = f
	x = 698
	goto q
y:
	ac = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, B, aV)
	a = m.M
	if l == 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	d = l
r:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = m.G29
	if n != aZ {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = m.G29
	if ag != a0 {
		goto F
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a1 = m.G9
	if base.F64_ne(bE, bD) != 0 {
		goto b
	}
	e = a1
a:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		g = e
		h = b
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		g = e
		h = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = e
	h = b
	goto e
D:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto s
	}
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, ae, aX)
	a = m.M
	if aY != 0 {
		goto G
	}
	k = 700
	goto f
s:
	af = Fn1820(m, B)
	a = m.M
	if af != 0 {
		d = af
		goto r
	}
	k = 700
	goto f
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
i:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	e = j
	goto a
j:
	bB = m.G10
	j = bB
	goto i
k:
	bA = m.G9
	if J == 0 {
		j = bA
		goto i
	}
	goto j
c:
	at = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if at != 0 {
		e = at
		goto a
	}
	w = d
	x = 700
	goto q
H:
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = by - bz
	goto k
I:
	bf = m.G27
	if n != bf {
		goto J
	}
	bg = m.G9
	if d == b {
		e = bg
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = m.G27
	if bh != bi {
		goto c
	}
	bj = m.G10
	bk = m.G9
	bl = m.Env.PyUnicode_Equal(m, d, b)
	a = m.M
	if bl != 0 {
		goto K
	}
	aq = bj
L:
	e = aq
	goto a
b:
	be = m.G10
	e = be
	goto a
E:
	a5 = m.G28
	if n != a5 {
		goto I
	}
	a6 = m.G9
	if d == b {
		e = a6
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = m.G28
	if ai != a7 {
		goto M
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != D {
		goto N
	}
	o = int32(uint32(v) >> 3)
O:
	a8 = m.G9
	if o == 0 {
		j = a8
		goto i
	}
	if o == 1 {
		goto H
	}
	an = o<<2 + 8
	E = d + an
	F = o
	G = b + an
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	H = a9 - ba
	if uint32(F) < 2 {
		J = H
		goto k
	}
	ao = -4
	if H == 0 {
		E = E + ao
		F = F + -1
		G = G + ao
		goto P
	}
	J = H
	goto k
F:
	a2 = m.G28
	if ag != a2 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(C) {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = m.G9
	if base.F64_ne(q, base.F64_convert_i32_s(a3*(1-C&3))) != 0 {
		goto b
	}
	e = a4
	goto a
Q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		goto b
	}
	ah = C & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto R
	}
	if 1 < uint32(ah) {
		goto b
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
R:
	if ah == 0 {
		goto b
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
M:
	bb = m.G29
	if ai != bb {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(I) {
		goto S
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G9
	if base.F64_ne(r, base.F64_convert_i32_s(bc*(1-I&3))) != 0 {
		goto b
	}
	e = bd
	goto a
N:
	aj = 3
	ak = v & aj
	if ak != D&aj {
		goto j
	}
	al = 3
	am = int32(uint32(v) >> (uint(al) % 32))
	if base.B2i32(am-int32(uint32(D)>>(uint(al)%32)) != 0)&base.B2i32(ak != 1) != 0 {
		goto j
	}
	o = am
	goto O
S:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto b
	}
	ap = I & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto T
	}
	if 1 < uint32(ap) {
		goto b
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
T:
	if ap == 0 {
		goto b
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
J:
	bm = m.G35
	if n != bm {
		goto U
	}
	bn = m.G9
	if d == b {
		e = bn
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = m.G35
	if ar != bo {
		goto V
	}
	bp = Fn2051(m, d, b)
	a = m.M
	e = bp
	goto a
K:
	aq = bk
	goto L
U:
	bs = m.G36
	if n != bs {
		goto c
	}
	bt = m.G9
	if d == b {
		e = bt
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = m.G36
	if as != bu {
		goto W
	}
	bv = Fn2053(m, d, b)
	a = m.M
	e = bv
	goto a
V:
	bq = m.G36
	if ar != bq {
		goto c
	}
	br = Fn2052(m, d, b)
	a = m.M
	e = br
	goto a
W:
	bw = m.G35
	if as != bw {
		goto c
	}
	bx = Fn2054(m, d, b)
	a = m.M
	e = bx
	goto a
}
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aM, b, aN, B, C, R, aO, aP, i, t, aQ, aR, aS, u, S int32
	var c, aT, aU, aV, T, aW, D, aX, n, U, v, aY, aZ, a0, V, W int32
	var X, a1, a2, a3, Y, j, Z, aa, ab, a4, ac, a5, ad, a6, a7, E int32
	var ae, a8, F, a9, o, af, ag, ba, bb, bc, ah, d, ai, bd, be, bf int32
	var bg, bh, bi, aj, ak, G, bj, bk, bl, bm, al, H, bn, bo, am, an int32
	var ao, ap, aq, bp, bq, ar, as, l, at, br, bs, h, bt, au, bu, av int32
	var bv, bw, e, aw, ax, bx, by, I, J, ay, az, aA, aB, p, aC, K int32
	var aD, q, aE, aF, r, aG, aH, L, f, g, w, x, y, aI, N, aJ int32
	var z, s, bz, O, A, P, aK, aL, k int32
	var bA int64
	_, _ = aS, a0
	Q = 0
	aM = m.G0
	b = aM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	aN = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	if l3 == Q {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 28383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+104287, b)
	a = m.M
b:
	aL = m.G1
	Fn2089(m, aL+28360, 60, aL+1200)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
l:
	if 1073741823 < O {
		k = A
		goto c
	}
	aK = O + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aK
	if aK != 0 {
		k = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	k = A
	goto c
d:
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	O = bz
	A = z
	P = s
	goto l
e:
	Fn2065(m, w)
	a = m.M
	Fn2065(m, y)
	a = m.M
	aI = m.G1
	Fn2089(m, aI+28360, x, aI+1200)
	a = m.M
	N = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ == N {
		k = N
		goto c
	}
	z = N
	s = aJ
	goto d
a:
	w = 0
	x = f
	y = g
	goto e
m:
	f = 62
	g = 0
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	O = L
	A = c
	P = c
	goto l
z:
	a8 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[37])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, T, F, a9)
	a = m.M
	if o == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
	d = o
o:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G29
	if ai == bd {
		goto g
	}
	be = m.G29
	bf = m.Env.PyType_IsSubtype(m, ai, be)
	a = m.M
	if bf != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+87)))
	if bh&1 != 0 {
		goto g
	}
	bi = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if bi != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+84))
	bk = m.G36
	if G == bk {
		goto q
	}
	if bj&134217728 != 0 {
		goto q
	}
	bl = m.G36
	bm = m.Env.PyType_IsSubtype(m, G, bl)
	a = m.M
	if bm == 0 {
		goto B
	}
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
C:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	am = m.Env.PyObject_VectorcallMethod(m, bo, b+56, int32(-2147483647), H)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if am != 0 {
		z = am
		s = c
		goto d
	}
	f = 70
	g = H
	goto a
h:
	Z = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	if Z != -1 {
		goto D
	}
	w = j
	x = 62
	y = 0
	goto e
E:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto F
	}
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, X, a2)
	a = m.M
	if a3 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	Y = Fn2092(m, D)
	a = m.M
	if Y == 0 {
		goto m
	}
	j = Y
	goto h
G:
	if i == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
i:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	aV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[36])))
	if aU&16 == 0 {
		goto z
	}
	aW = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, T, D, aX)
	a = m.M
	if n == 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		j = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
	j = n
	goto h
j:
	if l2 != 1 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto i
k:
	aO = m.G1
	aP = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, B, aO+28383)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP < 0 {
		goto G
	}
	if l2 != 0 {
		c = i
		goto i
	}
	if i != 0 {
		c = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 28383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+104287, b+32)
	a = m.M
	goto b
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
D:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if Z == 0 {
		goto J
	}
	a4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[40])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ad == 0 {
		goto K
	}
	a6 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	E = a6
L:
	if E != 0 {
		z = E
		s = c
		goto d
	}
	f = 63
	g = 0
	goto a
J:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto M
	}
	k = c
	goto c
K:
	a7 = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	E = a7
	goto L
M:
	L = ae + 1
	goto n
t:
	f = 66
	g = 0
	goto a
A:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto N
	}
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ag, bb)
	a = m.M
	if bc == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ah = Fn2092(m, F)
	a = m.M
	if ah == 0 {
		goto t
	}
	d = ah
	goto o
B:
	l = 72
	at = 0
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[41])))
	h = Fn2082(m, bs)
	a = m.M
	if h != 0 {
		goto O
	}
	w = at
	x = l
	y = 0
	goto e
f:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G27
	if bp != bq {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar <= 1073741823 {
		goto Q
	}
	k = c
	goto c
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
P:
	as = m.Env.PyObject_Str(m, c)
	a = m.M
	if as != 0 {
		z = as
		s = c
		goto d
	}
	f = 68
	g = 0
	goto a
Q:
	L = ar + 1
	goto n
O:
	bt = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[42])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if av == 0 {
		goto R
	}
	bv = m.T0[av].(func(*base.Module, int32, int32) int32)(m, h, au)
	a = m.M
	e = bv
S:
	if e == 0 {
		w = at
		x = l
		y = h
		goto e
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
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G21
	if bx == by {
		goto T
	}
	p = e
	aC = b + 60
	K = 0
	aD = -2147483648
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	q = Fn2085(m, p, aC, aD)
	a = m.M
	Fn2065(m, K)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q != 0 {
		goto V
	}
	f = l
	g = 0
	goto a
R:
	bw = m.Env.PyObject_GetAttr(m, h, au)
	a = m.M
	e = bw
	goto S
T:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
W:
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	p = I
	aC = b + 56
	K = J
	aD = 1
	goto U
V:
	r = 0
	Fn2126(m, q, r, r)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		f = l
		g = r
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		f = l
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = l
	g = r
	goto a
}
func Fn2264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, ac, bc, y, ad, L, ae, N, af, bd, be, O, ag, P, ah int32
	var z, bf, bg, bh, bi, bj, ai, Q, R, aj, bk, ak, al, S, j, k int32
	var bl, bm, bn, bo, am, bp, an, f, l, bq, ao, br, bs, g, ap, aq int32
	var ar, T, as, at, d, A, bt, bu, e, U, bv, au, bw, av, bx, by int32
	var c, aw, ax, ay, bz, az, bA, aA, bB, bC, B, aB, h, bD, bE, bF int32
	var V, W, aC, aD, aE, aF, aG, aH, n, C, bG, i, aI, t, aJ, aK int32
	var aL, aM, aN, aO, X, aP, aQ, aR, u, aS, aT, aU, aV, D, E, Y int32
	var o, p, q, r, s, aW, aX, aY, aZ, a0, a1, a2, Z, bH, aa, ab int32
	var F, a3, G, v, H, a4, a5, w, I, bI, bJ, bK, J, a6, a7, K int32
	var a8, a9, ba, x int32
	var bL int64
	_, _ = bh, bK
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ac = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bL = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto j
	}
	ad = l1 + l2<<2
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 27307
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21920
	bf = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, z+104287, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	ba = m.G1
	Fn2089(m, ba+27284, 203, ba+1200)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 27307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21920
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, I+104287, b+32)
	a = m.M
	goto c
v:
	w = j + 2
	goto a
w:
	w = j + 3
	goto a
f:
	bp = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[45])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ao == 0 {
		goto x
	}
	br = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, l, an)
	a = m.M
	g = br
y:
	ap = 210
	if g != 0 {
		goto z
	}
	D = 0
	E = ap
h:
	Y = 0
	o = Y
	p = D
	q = Y
	r = E
	s = Y
b:
	aW = 0
	aX = o
	aY = p
	aZ = q
	a0 = r
	a1 = s
A:
	Fn2065(m, aW)
	a = m.M
	Fn2065(m, a1)
	a = m.M
	Fn2065(m, aY)
	a = m.M
	Fn2065(m, aZ)
	a = m.M
	Fn2065(m, aX)
	a = m.M
	a2 = m.G1
	Fn2089(m, a2+27284, a0, a2+1200)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		v = 0
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bH
	ab = Z
	F = 0
C:
	if 1073741823 < aa {
		G = F
		goto i
	}
	a3 = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a3
	if a3 != 0 {
		G = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	G = F
i:
	v = G
B:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		x = v
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		x = v
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		x = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = v
	goto e
l:
	ai = (2 - l2) & 3
	if ai == 0 {
		S = l2
		goto D
	}
	Q = l2
	R = b + 56 + l2<<2
	aj = ai
E:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if bk == 0 {
		w = Q
		goto a
	}
	ak = Q + 1
	al = aj + -1
	if al != 0 {
		Q = ak
		R = R + 4
		aj = al
		goto E
	}
	S = ak
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = S
	k = b + 56 + S<<2
F:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if bl == 0 {
		w = j
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bm != 0 {
		goto G
	}
	w = j + 1
	goto a
s:
	bi = m.G1
	bj = Fn2217(m, l3, ad, b+64, b+56, l2, y, bi+27307)
	a = m.M
	if bj < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto f
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	bd = m.G1
	be = Fn2217(m, l3, ad, b+64, b+56, l2, y, bd+27307)
	a = m.M
	if be < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto k
G:
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bn == 0 {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bo == 0 {
		goto w
	}
	am = j + 4
	if am != 2 {
		j = am
		k = k + 16
		goto F
	}
	goto f
x:
	bs = m.Env.PyObject_GetAttr(m, l, an)
	a = m.M
	g = bs
	goto y
z:
	aq = 0
	ar = Fn2265(m, f, g)
	a = m.M
	if !(aq <= ar) {
		T = 0
		aW = g
		aX = T
		aY = T
		aZ = aq
		a0 = ap
		a1 = T
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if ar == 0 {
		goto L
	}
	d = 211
	A = 0
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[41])))
	e = Fn2082(m, bu)
	a = m.M
	if e != 0 {
		goto M
	}
	U = 0
	o = U
	p = U
	q = U
	r = d
	s = A
	goto b
L:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		G = f
		goto i
	}
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	aa = aV
	ab = f
	F = f
	goto C
M:
	bv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[46])))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if av == 0 {
		goto N
	}
	bx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	c = bx
O:
	if c != 0 {
		goto P
	}
	aw = 0
	o = aw
	p = e
	q = aw
	r = d
	s = A
	goto b
N:
	by = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	c = by
	goto O
P:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bz = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[45])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aA == 0 {
		goto Q
	}
	bB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l, az)
	a = m.M
	B = bB
R:
	if B != 0 {
		goto S
	}
	aB = 0
	o = aB
	p = aB
	q = c
	r = d
	s = A
	goto b
Q:
	bC = m.Env.PyObject_GetAttr(m, l, az)
	a = m.M
	B = bC
	goto R
S:
	h = m.Env.PyList_New(m, int32(1))
	a = m.M
	if h == 0 {
		o = 0
		p = B
		q = c
		r = d
		s = A
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(bD))) = B
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G21
	if bE == bF {
		goto T
	}
	aG = b + 68
	aH = -2147483648
	n = c
	C = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	bG = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[47])))
	if i == 0 {
		aP = h
		aQ = n
		aR = C
		goto V
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
W:
	t = m.Env.PyObject_Vectorcall(m, n, aG, aH, i)
	a = m.M
	Fn2065(m, C)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if t != 0 {
		goto X
	}
	X = 0
	aP = X
	aQ = X
	aR = X
V:
	o = aP
	p = 0
	q = aQ
	r = d
	s = aR
	goto b
T:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aG = b + 64
	aH = 1
	n = V
	C = W
	goto U
X:
	u = 0
	Fn2126(m, t, u, u)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		D = u
		E = d
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		D = u
		E = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	D = u
	E = d
	goto h
}
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a0, b, y, z, n, a1, a2, h, a3, O, a4, P, A, Q, a5 int32
	var R, a6, S, B, T, a7, U, a8, V, C, W, a9, X, ba, Y, D int32
	var Z, bb, aa, bc, ab, bd, c, be, ac, bf, ad, bg, ae, bh, af, bi int32
	var i, o, bj, bk, bl, ag, ah, p, ai, aj, q, ak, al, r, am, an int32
	var s, ao, ap, aq, E, F, G, H, I, ar, bm, J, bn, j, as, at int32
	var bo, bp, bq, au, e, br, bs, K, L, av, aw, ax, ay, d, f, az int32
	var aA, aB, bt, g, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, k, t, aP, aQ, u, aR, aS, v, aT, aU, w, aV, aW, x, aX int32
	var aY, l int32
	var aZ, bu, bv, bw int64
	_ = bl
	N = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	y = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == N {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z <= -1 {
		goto a
	}
	if z == 0 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
	n = 0
	a1 = m.G1
	a2 = Fn2754(m, l3, l1+l2<<2, b+64, n, b+32, n, z, a1+72877, n)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a2 < n {
		goto v
	}
	if h != 0 {
		A = h
		goto w
	}
	a3 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < O {
		goto x
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = O + 1
x:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	A = P
w:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Q != 0 {
		B = Q
		goto y
	}
	a5 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < R {
		goto z
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = R + 1
z:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	B = S
y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if T != 0 {
		C = T
		goto A
	}
	a7 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < U {
		goto B
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = U + 1
B:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	C = V
A:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 0 {
		D = W
		goto C
	}
	a9 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < X {
		goto D
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = X + 1
D:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	D = Y
C:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Z != 0 {
		E = A
		F = Z
		G = B
		H = C
		I = D
		goto p
	}
	bb = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < aa {
		goto E
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa + 1
E:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	E = A
	F = ab
	G = B
	H = C
	I = D
p:
	ar = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[52])))
	bn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bm, J, bn)
	a = m.M
	if j == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		e = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
	e = j
q:
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = m.G21
	if br == bs {
		goto G
	}
	d = 0
	f = e
	az = b + 64 | 4
	aA = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aB = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	g = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[54])))
	if g == 0 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aC + 1
J:
	aD = m.Env.PyObject_Vectorcall(m, f, az, aA, g)
	a = m.M
	if d == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if aD == 0 {
		goto b
	}
	k = aD
K:
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if t == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if x == 0 {
		l = k
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		l = k
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = k
c:
	m.G0 = b + 96
	return l
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	aq = m.G1
	Fn2648(m, aq+72851, 1680, aq+2613)
	a = m.M
	l = 0
	goto c
v:
	if h == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	bj = m.G12
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, o+104287, b)
	a = m.M
	goto a
n:
	if l2 != 0 {
		goto o
	}
	bd = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bd)))
	if c < 1073741824 {
		goto L
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
M:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
N:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
O:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
t:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	E = i
	F = i
	G = i
	H = i
	I = i
	goto p
P:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	if 1073741819 < c {
		goto t
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = c + 5
	goto t
Q:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	if c != 1073741821 {
		goto P
	}
	goto O
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	if c < 1073741822 {
		goto Q
	}
	goto N
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	if c != 1073741823 {
		goto R
	}
	goto M
b:
	aO = m.G1
	Fn2648(m, aO+72851, 1688, aO+2613)
	a = m.M
	k = 0
	goto K
F:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto S
	}
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, at, bp)
	a = m.M
	if bq == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	au = Fn2664(m, J)
	a = m.M
	if au == 0 {
		goto b
	}
	e = au
	goto q
G:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
T:
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aw + 1
U:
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
	d = L
	f = K
	az = b + 64
	aA = 1
	goto H
I:
	if d == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
}
func Fn3271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, aU, b, U, q, V, B, W, C, X, D, Y, aV, aW, E, Z int32
	var F, aa, G, ab, r, aX, aY, aZ, a0, a1, ac, ad, H, I, a2, J int32
	var K, i, j, a3, a4, a5, a6, ae, a7, af, a8, s, ag, f, a9, t int32
	var ba, bb, c, L, ah, bc, bd, k, be, bf, bg, u, ai, aj, ak, al int32
	var am, an, ao, ap, bh, bi, d, bj, bk, g, bl, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, N, O, P, aC, aD, Q, R, aE, e int32
	var aF, S, aG, l, n, aH, aI, h, v, aJ, aK, w, aL, aM, o, x int32
	var bm, bn, bo, y, aN, aO, z, aP, aQ, A, aR, aS, aT, p int32
	var bp, bq int64
	_, _ = aZ, bo
	T = 0
	aU = m.G0
	b = aU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == T {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 45361
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+104287, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn3081(m, aT+45323, 707, aT+843)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 45361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21920
	bm = m.G12
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, x+104287, b+32)
	a = m.M
	goto c
C:
	o = j + 2
	goto b
D:
	o = j + 3
	goto b
E:
	o = l2 + I
	goto b
f:
	a7 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a8 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[57])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if af != a7 {
		goto F
	}
	if t == 0 {
		goto G
	}
	ba = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, s)
	a = m.M
	c = ba
H:
	L = 718
	if c == 0 {
		e = L
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
I:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[58])))
	k = m.Env.PyNumber_Add(m, bd, ag)
	a = m.M
	if k == 0 {
		goto J
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if u == 0 {
		e = L
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap == 0 {
		au = u
		goto r
	}
g:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		l = f
		n = av
		goto s
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	l = f
	n = ax
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		h = n
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		h = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		p = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		p = h
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = h
	goto e
t:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		K = l2
		goto K
	}
	H = b + 80 + l2<<2
	I = 0
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a2 == 0 {
		goto E
	}
	J = I + 1
	if ad^J != 3 {
		H = H + 4
		I = J
		goto L
	}
	K = l2 + J
K:
	if uint32(l2) < 3 {
		goto f
	}
	i = b + 80 + K<<2
	j = K
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a3 == 0 {
		o = j
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a4 != 0 {
		goto N
	}
	o = j + 1
	goto b
z:
	a0 = m.G1
	a1 = Fn3189(m, l3, V, b+64, b+80, l2, q, a0+45361)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto t
l:
	if l2 != 3 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aV = m.G1
	aW = Fn3189(m, l3, V, b+64, b+80, l2, q, aV+45361)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto m
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto n
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a5 == 0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a6 == 0 {
		goto D
	}
	ae = j + 4
	if ae != 3 {
		i = i + 16
		j = ae
		goto M
	}
	goto f
a:
	aF = m.G1
	Fn3081(m, aF+45323, e, aF+843)
	a = m.M
	S = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aG == S {
		h = S
		goto j
	}
	l = aG
	n = S
	goto s
u:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
	if aE != 0 {
		e = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = R
	goto a
v:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		e = P
		goto a
	}
	aD = aC
	Q = O
	R = P
	goto u
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		e = L
		goto a
	}
	N = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N == 0 {
		goto U
	}
	aD = N
	Q = c
	R = 718
	goto u
w:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aA = 720
	if g != 0 {
		O = g
		P = aA
		goto v
	}
	e = aA
	goto a
r:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto g
F:
	if t == 0 {
		goto V
	}
	bh = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, s)
	a = m.M
	d = bh
W:
	if d != 0 {
		goto X
	}
	e = 720
	goto a
G:
	bb = m.Env.PyObject_GetAttr(m, f, s)
	a = m.M
	c = bb
	goto H
V:
	bi = m.Env.PyObject_GetAttr(m, f, s)
	a = m.M
	d = bi
	goto W
X:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[58])))
	g = m.Env.PyNumber_Add(m, bk, ag)
	a = m.M
	if g == 0 {
		goto w
	}
	bl = m.Env.PyObject_SetItem(m, d, g, af)
	a = m.M
	if bl < 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto y
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto g
	}
	au = g
	goto r
U:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = c
	P = 718
	goto v
}
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aY, b, aZ, D, E, T, a0, a1, l, x, a2, a3, a4, y, U int32
	var i, a5, V, a6, W, a7, z, a8, a9, ba, X, Y, bb, n, Z, aa int32
	var bc, ab, ac, ad, bd, ae, be, af, bf, bg, f, ag, ah, ai, bh, bi int32
	var aj, c, ak, F, al, am, an, ao, ap, aq, ar, bj, bk, bl, bm, as int32
	var at, au, bn, G, av, bo, bp, d, bq, br, aw, ax, ay, H, az, I int32
	var aA, e, bs, bt, o, bu, bv, p, J, bw, aB, K, aC, aD, aE, aF int32
	var q, bx, aG, L, N, O, by, bz, P, aH, aI, aJ, aK, aL, aM, A int32
	var B, aN, bA, bB, r, bC, aO, aP, bD, bE, j, aQ, k, aR, aS, s int32
	var Q, R, t, u, aT, aU, h, g, C, aV, aW, aX, v, w int32
	var bF int64
	_, _ = a4, ba
	S = 0
	aY = m.G0
	b = aY - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	aZ = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == S {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 6059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 104833
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, z+104287, b)
	a = m.M
b:
	aX = m.G1
	Fn5173(m, aX+6031, 45, aX+1582)
	a = m.M
	v = 0
	w = b
e:
	m.G0 = w + 64
	return v
o:
	if n != 0 {
		goto A
	}
	A = 0
	B = 47
g:
	aN = m.G1
	Fn5173(m, aN+6031, B, aN+1582)
	a = m.M
	Q = 0
	R = A
B:
	if R == 0 {
		h = Q
		g = b
		goto c
	}
	t = Q
	u = R
p:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		h = t
		g = b
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		h = t
		g = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	g = b
c:
	C = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if C == 0 {
		v = h
		w = g
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		v = h
		w = g
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		v = h
		w = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = h
	w = g
	goto e
C:
	bb = m.Env.PyObject_GetAttr(m, i, V)
	a = m.M
	n = bb
	goto o
D:
	if l == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	a5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[61])))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if W == 0 {
		goto C
	}
	a7 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, i, V)
	a = m.M
	n = a7
	goto o
m:
	if l2 != 1 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	i = y
	goto h
n:
	a0 = m.G1
	a1 = Fn5314(m, l3, l1+l2<<2, b+56, b+52, l2, D, a0+6059)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a1 < 0 {
		goto D
	}
	if l2 != 0 {
		i = l
		goto h
	}
	if l != 0 {
		i = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 6059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 104833
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, x+104287, b+32)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto n
f:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	if s == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	Q = k
	R = c
	goto B
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		k = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
	k = j
	goto f
r:
	bE = m.G10
	j = bE
	goto d
s:
	bD = m.G9
	if aP < 1 {
		j = bD
		goto d
	}
	goto r
j:
	bC = m.G9
	if r == 0 {
		j = bC
		goto d
	}
	if p&2 != 0 {
		goto G
	}
	aO = r
H:
	aP = aO
	goto s
I:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	r = bA - bB
	goto j
A:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bc = m.G5
	if n != bc {
		goto J
	}
	ab = m.G9
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		h = ab
		g = b
		goto c
	}
	ad = m.G9
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	h = ad
	g = b
	goto c
J:
	bd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[61])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if af == 0 {
		goto K
	}
	bf = m.T0[af].(func(*base.Module, int32, int32) int32)(m, i, ae)
	a = m.M
	f = bf
L:
	ag = 49
	if f != 0 {
		goto M
	}
	A = 0
	B = ag
	goto g
K:
	bg = m.Env.PyObject_GetAttr(m, i, ae)
	a = m.M
	f = bg
	goto L
M:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
N:
	ai = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aj = 0
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto k
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		am = F
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto k
	}
	am = al
O:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if c == 0 {
		A = aj
		B = ag
		goto g
	}
	ao = m.Env.PyObject_Size(m, c)
	a = m.M
	if ao == -1 {
		goto a
	}
	if ao < 6 {
		goto P
	}
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq <= 1073741823 {
		goto Q
	}
	t = ap
	u = c
	goto p
a:
	A = c
	B = 50
	goto g
P:
	bj = m.G9
	if c == bj {
		goto u
	}
	bk = m.G10
	if c == bk {
		goto u
	}
	bl = m.G5
	if c != bl {
		goto R
	}
u:
	bm = m.G9
	at = base.B2i32(c == bm)
S:
	if at == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	d = c
l:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G28
	if bq != br {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		e = d
		goto V
	}
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	az = d
	I = ax
W:
	if 1073741823 < I {
		goto v
	}
	aA = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	e = az
V:
	bs = m.G5
	bt = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[64])))
	if e == bs {
		goto w
	}
	bu = m.G5
	if o == bu {
		goto w
	}
	bv = m.G9
	if e == o {
		k = bv
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p != J {
		goto X
	}
	q = int32(uint32(p) >> 3)
Y:
	bx = m.G9
	if q == 0 {
		j = bx
		goto d
	}
	if q == 1 {
		goto I
	}
	aG = q<<2 + 8
	L = e + aG
	N = q
	O = o + aG
Z:
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	P = by - bz
	if uint32(N) < 2 {
		r = P
		goto j
	}
	aH = -4
	if P == 0 {
		L = L + aH
		N = N + -1
		O = O + aH
		goto Z
	}
	r = P
	goto j
Q:
	ar = m.G10
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	t = ar
	u = c
	goto p
R:
	as = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if as < 0 {
		goto a
	}
	at = as
	goto S
T:
	bn = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[62])))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		d = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[62])))
	d = bp
	goto l
x:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto a
aa:
	if 1073741823 < H {
		goto a
	}
	aL = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto a
	}
	aM = d
	goto x
U:
	ay = m.Env.PyNumber_Long(m, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		goto aa
	}
	az = ay
	I = H
	goto W
w:
	aI = m.Env.PyObject_RichCompare(m, e, o, int32(1))
	a = m.M
	if aI != 0 {
		k = aI
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK == 0 {
		aM = e
		goto x
	}
	goto a
X:
	bw = m.G9
	aB = 3
	K = p & aB
	aC = J & aB
	if uint32(aC) < uint32(K) {
		j = bw
		goto d
	}
	if uint32(K) < uint32(aC) {
		goto r
	}
	aD = 3
	aE = int32(uint32(p) >> (uint(aD) % 32))
	aF = (aE - int32(uint32(J)>>(uint(aD)%32))) * (1 - K)
	if aF != 0 {
		aP = aF
		goto s
	}
	q = aE
	goto Y
G:
	aO = 0 - r
	goto H
}
func Fn6112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aO, b, O, C, D, P, E, Q, F, R, G, aP, aQ, S, aR int32
	var T, aS, U, p, aT, H, aU, q, V, I, J, W, K, X, aV, Y int32
	var aW, Z, i, aX, aa, ab, aY, aZ, a0, f, ac, e, g, ad, a1, ae int32
	var a2, af, a3, a4, h, ag, a5, ah, ai, a6, aj, a7, ak, a8, a9, c int32
	var L, d, al, am, ba, bb, an, r, ao, bc, bd, be, bf, s, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, bg, bh, bi, bj, t, N, j, k int32
	var l, az, n, u, aA, aB, v, aC, aD, w, aE, aF, aG, x, bk, bl int32
	var bm, y, aH, aI, z, aJ, aK, A, aL, aM, aN, o int32
	var bn, bo int64
	_, _, _ = aX, a0, bm
	B = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == B {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto g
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8130
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21920
	aX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aa = i + 5130
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 2 {
		goto C
	}
	ab = 3
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, i+104287, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aN = m.G1
	Fn5898(m, aN+8044, 372, aN+1745)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 8130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21920
	bk = m.G12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, x+104287, b+32)
	a = m.M
	goto g
a:
	ac = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = m.Env.PySequence_Contains(m, e, g)
	a = m.M
	if ac <= ad {
		goto E
	}
	N = 373
q:
	j = 0
	k = ac
	l = N
d:
	Fn5873(m, j)
	a = m.M
	Fn5873(m, k)
	a = m.M
	az = m.G1
	Fn5898(m, az+8044, l, az+1745)
	a = m.M
	n = 0
F:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		o = n
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		o = n
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = n
	goto c
l:
	switch l2 + -2 {
	case 0:
		I = B
		goto r
	case 1:
		goto G
	default:
		goto z
	}
m:
	G = 0
	aP = m.G1
	aQ = Fn6017(m, l3, l1+l2<<2, b+64, G, b+80, l2, C, aP+8130, G)
	a = m.M
	if aQ < G {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		p = S
		goto H
	}
	aR = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < T {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = T + 1
I:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	p = U
H:
	if 1 < uint32(l2) {
		f = p
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aT == 0 {
		aG = l2
		goto p
	}
	H = l2 + 1
	if H == 2 {
		f = p
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+80+H<<2)))
	if aU == 0 {
		aG = H
		goto p
	}
	f = p
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	goto m
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto n
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto o
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if I != 0 {
		f = I
		goto a
	}
	aV = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Y {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = Y + 1
O:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	f = Z
	goto a
G:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	I = q
	goto r
A:
	aa = i + 5883
	goto B
C:
	ab = 2
	goto D
E:
	if ad != 0 {
		goto e
	}
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[67])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if af == 0 {
		goto Q
	}
	a3 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	h = a3
R:
	ag = 374
	if h == 0 {
		N = ag
		goto q
	}
	a5 = m.Env.PyObject_SetItem(m, h, g, f)
	a = m.M
	if 0 <= a5 {
		goto S
	}
	j = h
	k = 0
	l = ag
	goto d
e:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto s
	}
	bg = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	t = bg
t:
	if t != 0 {
		n = t
		goto F
	}
	N = 377
	goto q
Q:
	a4 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	h = a4
	goto R
S:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	a6 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[68])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ak == 0 {
		goto T
	}
	a8 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = a8
U:
	L = 375
	if c != 0 {
		goto V
	}
	j = 0
	k = 0
	l = L
	goto d
T:
	a9 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = a9
	goto U
V:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		j = c
		k = 0
		l = L
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G32
	if ba != bb {
		goto Y
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an <= r {
		goto v
	}
	if r <= an>>1 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bc+r<<2))) = d
f:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto f
x:
	j = c
	k = d
	l = L
	goto d
Y:
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	if s != 0 {
		goto aa
	}
	goto x
v:
	bd = m.Env.PyList_Append(m, c, d)
	a = m.M
	if bd < 0 {
		goto x
	}
	goto f
s:
	if aw == 0 {
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if bh != 0 {
		bi = Fn5906(m, e, g)
		a = m.M
		t = bi
		goto t
	}
ab:
	bj = Fn5907(m, e, g)
	a = m.M
	t = bj
	goto t
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, ac, a7, w, ad, L, ae, N, af, O, a8, a9, P, ag, Q int32
	var ah, x, ba, bb, bc, R, bd, be, ai, S, T, aj, bf, ak, al, U int32
	var k, l, bg, bh, bi, bj, am, bk, c, y, bl, an, bm, bn, bo, ao int32
	var bp, bq, ap, br, aq, ar, as, at, g, au, av, bs, bt, V, W, aw int32
	var ax, bu, z, A, q, X, Y, ay, d, az, aA, Z, e, f, bv, aa int32
	var aB, aC, aD, ab, aE, aF, aG, bw, B, C, D, aH, aI, h, i, j int32
	var E, aJ, aK, r, s, t, F, aL, aM, aN, aO, aP, aQ, aR, aS, n int32
	var o, p, aT, aU, aV, aW, G, aX, aY, H, aZ, a0, u, I, bx, by int32
	var bz, J, a1, a2, K, a3, a4, a5, v int32
	var bA int64
	_, _, _ = bc, bo, bz
	a6 = m.G0
	b = a6 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ac = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	bA = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	if l3 == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto p
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 52247
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 21920
	ba = m.G12
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, x+104287, b+16)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	a5 = m.G1
	Fn5898(m, a5+52207, 669, a5+1745)
	a = m.M
	v = 0
d:
	m.G0 = b + 112
	return v
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 52247
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 21920
	bx = m.G12
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, I+104287, b+48)
	a = m.M
	goto b
A:
	u = k + 2
	goto a
B:
	u = k + 3
	goto a
e:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	bl = m.G5
	if c != bl {
		goto C
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 16426
	bm = m.G4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, an+104538, b)
	a = m.M
	h = y
	i = 0
	j = 670
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		r = h
		s = i
		t = j
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		r = h
		s = i
		t = j
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		r = h
		s = i
		t = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	r = h
	s = i
	t = j
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aN = m.G1
	Fn5898(m, aN+52207, t, aN+1745)
	a = m.M
	n = r
	o = 0
	p = s
r:
	if n == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == 0 {
		v = o
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		v = o
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		v = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	v = o
	goto d
s:
	ai = (2 - l2) & 3
	if ai == 0 {
		U = l2
		goto D
	}
	S = l2
	T = b + 88 + l2<<2
	aj = ai
E:
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if bf == 0 {
		u = S
		goto a
	}
	ak = S + 1
	al = aj + -1
	if al != 0 {
		S = ak
		T = T + 4
		aj = al
		goto E
	}
	U = ak
D:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = U
	l = b + 88 + U<<2
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if bg == 0 {
		u = k
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bh != 0 {
		goto G
	}
	u = k + 1
	goto a
x:
	R = 0
	bd = m.G1
	be = Fn6017(m, l3, ad, b+72, R, b+88, l2, w, bd+52247, R)
	a = m.M
	if be < R {
		goto b
	}
	goto s
p:
	if l2 != 2 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	goto e
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	O = 0
	a8 = m.G1
	a9 = Fn6017(m, l3, ad, b+72, O, b+88, l2, w, a8+52247, O)
	a = m.M
	if a9 < O {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	goto q
G:
	bi = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bi == 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bj == 0 {
		goto B
	}
	am = k + 4
	if am != 2 {
		k = am
		l = l + 16
		goto F
	}
	goto e
L:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		n = f
		o = aQ
		p = e
		goto r
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	n = f
	o = aS
	p = e
	goto r
C:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G11
	bq = m.G1
	if ao == bp {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	br = m.G33
	if ao != br {
		goto N
	}
M:
	aq = m.Env.PyDict_Size(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		q = c
		X = 1
		Y = aq
		goto u
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + as
	q = c
	X = as
	Y = aq
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	if q != 0 {
		d = q
		az = X
		aA = Y
		goto v
	}
	ay = 0
O:
	r = 0
	s = ay
	t = 670
	goto f
v:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	e = Z
	f = Z
P:
	bv = Fn6056(m, d, aA, b+108, b+104, b+100, az)
	a = m.M
	switch bv + 1 {
	case 0:
		B = f
		C = e
		D = 670
		goto Q
	case 1:
		goto L
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e == aD {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	bw = m.Env.PyObject_SetItem(m, bk, aa, ab)
	a = m.M
	if aG <= bw {
		e = ab
		f = aa
		goto P
	}
	B = aa
	C = ab
	D = 671
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		h = B
		i = C
		j = D
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		h = B
		i = C
		j = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = B
	i = C
	j = D
	goto i
w:
	d = g
	az = at
	aA = 0
	goto v
N:
	if ap == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	at = 0
	g = m.Env.PyObject_VectorcallMethod(m, ap, b+72, int32(-2147483647), at)
	a = m.M
	if g != 0 {
		goto S
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	ay = au
	goto O
g:
	q = z
	X = 0
	Y = A
	goto u
R:
	bu = m.Env.PyObject_GetIter(m, c)
	a = m.M
	z = bu
	A = 0
	goto g
S:
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = m.G31
	if av == bs {
		goto w
	}
	bt = m.G32
	if av == bt {
		goto w
	}
	V = m.Env.PyObject_GetIter(m, g)
	a = m.M
	W = 0
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		z = V
		A = W
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		z = V
		A = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = V
	A = W
	goto g
}
func Fn6708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, az, b, F, v, w, G, x, H, y, I, aA, aB, J, aC, K int32
	var aD, L, j, aE, z, aF, k, N, A, B, O, C, P, aG, Q, aH int32
	var R, g, aI, S, T, aJ, aK, aL, c, aM, U, V, d, aN, W, aO int32
	var aP, X, Y, aQ, aR, Z, aS, aa, aT, aU, D, ab, e, aV, ac, aW int32
	var ad, aX, aY, ae, l, af, ag, ah, ai, E, aj, h, ak, f, n, al int32
	var am, o, an, ao, p, ap, aq, ar, q, aZ, a0, a1, r, as, at, s int32
	var au, av, t, aw, ax, ay, i int32
	var a2, a3 int64
	_, _, _ = aI, aL, a1
	u = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == u {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21920
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	S = g + 5130
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 2 {
		goto w
	}
	T = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, g+104287, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ay = m.G1
	Fn6522(m, ay+79068, 97, ay+2465)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+104287, b+32)
	a = m.M
	goto e
a:
	aM = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[75])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aN)+76))
	if W == 0 {
		goto y
	}
	aO = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, d, U, V)
	a = m.M
	X = aO
z:
	Y = 0
	if Y <= X {
		goto A
	}
	h = 98
d:
	ak = m.G1
	Fn6522(m, ak+79068, h, ak+2465)
	a = m.M
	f = Y
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		i = f
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		i = f
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = f
	goto c
k:
	switch l2 + -2 {
	case 0:
		A = u
		goto q
	case 1:
		goto B
	default:
		goto t
	}
l:
	aA = m.G1
	aB = Fn6692(m, l3, l1+l2<<2, b+64, b+80, l2, v, aA+80351)
	a = m.M
	if aB < 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J != 0 {
		j = J
		goto C
	}
	aC = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < K {
		goto D
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = K + 1
D:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	j = L
C:
	if 1 < uint32(l2) {
		c = j
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aE == 0 {
		ar = l2
		goto o
	}
	z = l2 + 1
	if z == 2 {
		c = j
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+80+z<<2)))
	if aF == 0 {
		ar = z
		goto o
	}
	c = j
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if A != 0 {
		c = A
		goto a
	}
	aG = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Q {
		goto J
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = Q + 1
J:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	c = R
	goto a
B:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	A = k
	goto q
u:
	S = g + 5883
	goto v
w:
	T = 2
	goto x
y:
	aP = m.Env.PyObject_SetAttr(m, d, U, V)
	a = m.M
	X = aP
	goto z
A:
	aQ = m.G5
	if c != aQ {
		goto L
	}
	aR = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[77])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if aa == 0 {
		goto M
	}
	aT = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	D = aT
N:
	if D != 0 {
		e = D
		goto j
	}
	h = 99
	goto d
j:
	aV = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[76])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ad == 0 {
		goto O
	}
	aX = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, ac, e)
	a = m.M
	ae = aX
P:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae < 0 {
		goto Q
	}
	if 1073741823 < l {
		goto r
	}
	af = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		f = ag
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	f = ai
	goto p
L:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		e = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
	e = c
	goto j
M:
	aU = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	D = aU
	goto N
O:
	aY = m.Env.PyObject_SetAttr(m, d, ac, e)
	a = m.M
	ae = aY
	goto P
Q:
	E = 99
	if 1073741823 < l {
		h = E
		goto d
	}
	aj = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		h = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = E
	goto d
}
func Fn6880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aH, b, D, l, E, s, F, t, G, u, H, aI, aJ, v, I int32
	var w, J, x, K, n, aK, aL, aM, aN, aO, L, N, y, z, aP, A int32
	var B, e, f, aQ, aR, aS, aT, O, aU, P, g, h, c, aV, Q, aW int32
	var aX, R, S, aY, T, aZ, U, a0, a1, V, a2, W, a3, X, a4, a5 int32
	var a6, a7, Y, a8, Z, a9, aa, ba, bb, bc, bd, ab, be, ac, bf, ad int32
	var bg, bh, bi, bj, ae, bk, af, bl, ag, bm, bn, bo, bp, ah, ai, aj int32
	var ak, bq, al, br, bs, am, bt, an, bu, ao, bv, bw, bx, by, ap, aq int32
	var ar, as, d, at, i, au, av, aw, ax, ay, az, j, o, bz, bA, bB int32
	var p, aA, aB, q, aC, aD, r, aE, aF, aG, k int32
	var bC, bD int64
	_, _ = aM, bB
	C = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == C {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+104287, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aG = m.G1
	Fn6759(m, aG+76787, 46, aG+880)
	a = m.M
	k = 0
e:
	m.G0 = b + 96
	return k
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	bz = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, o+104287, b+32)
	a = m.M
	goto c
s:
	j = f + 2
	goto b
t:
	j = f + 3
	goto b
u:
	j = l2 + z
	goto b
f:
	aU = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[80])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if Q == 0 {
		goto v
	}
	aW = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, h)
	a = m.M
	R = aW
w:
	S = 0
	if S <= R {
		goto x
	}
	d = 47
a:
	at = m.G1
	Fn6759(m, at+76787, d, at+880)
	a = m.M
	i = S
m:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if h == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		k = i
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto e
o:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto y
	}
	y = b + 80 + l2<<2
	z = 0
z:
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP == 0 {
		goto u
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto z
	}
	B = l2 + A
y:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 80 + B<<2
	f = B
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ == 0 {
		j = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aR != 0 {
		goto B
	}
	j = f + 1
	goto b
p:
	aN = m.G1
	aO = Fn6866(m, l3, E, b+64, b+80, l2, l, aN+80351)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto o
j:
	if l2 != 3 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto f
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	aI = m.G1
	aJ = Fn6866(m, l3, E, b+64, b+80, l2, l, aI+80351)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
B:
	aS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aS == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aT == 0 {
		goto t
	}
	O = f + 4
	if O != 3 {
		e = e + 16
		f = O
		goto A
	}
	goto f
v:
	aX = m.Env.PyObject_SetAttr(m, c, P, h)
	a = m.M
	R = aX
	goto w
x:
	aY = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[81])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if U == 0 {
		goto I
	}
	a0 = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, g)
	a = m.M
	V = a0
J:
	if 0 <= V {
		goto K
	}
	d = 48
	goto a
I:
	a1 = m.Env.PyObject_SetAttr(m, c, T, g)
	a = m.M
	V = a1
	goto J
K:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[82])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if X == 0 {
		goto L
	}
	a4 = m.G5
	a5 = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, a4)
	a = m.M
	Y = a5
M:
	if 0 <= Y {
		goto N
	}
	d = 49
	goto a
L:
	a6 = m.G5
	a7 = m.Env.PyObject_SetAttr(m, c, W, a6)
	a = m.M
	Y = a7
	goto M
N:
	a8 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[83])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if aa == 0 {
		goto O
	}
	ba = m.G5
	bb = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, ba)
	a = m.M
	ab = bb
P:
	if 0 <= ab {
		goto Q
	}
	d = 50
	goto a
O:
	bc = m.G5
	bd = m.Env.PyObject_SetAttr(m, c, Z, bc)
	a = m.M
	ab = bd
	goto P
Q:
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[84])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ad == 0 {
		goto R
	}
	bg = m.G5
	bh = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, bg)
	a = m.M
	ae = bh
S:
	if 0 <= ae {
		goto T
	}
	d = 51
	goto a
R:
	bi = m.G5
	bj = m.Env.PyObject_SetAttr(m, c, ac, bi)
	a = m.M
	ae = bj
	goto S
T:
	bk = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[85])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if ag == 0 {
		goto U
	}
	bm = m.G5
	bn = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, bm)
	a = m.M
	ah = bn
V:
	if 0 <= ah {
		goto W
	}
	d = 52
	goto a
U:
	bo = m.G5
	bp = m.Env.PyObject_SetAttr(m, c, af, bo)
	a = m.M
	ah = bp
	goto V
W:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[86])))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if al == 0 {
		goto X
	}
	br = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, c, ak, aj)
	a = m.M
	am = br
Y:
	if 0 <= am {
		goto Z
	}
	d = 53
	goto a
X:
	bs = m.Env.PyObject_SetAttr(m, c, ak, aj)
	a = m.M
	am = bs
	goto Y
Z:
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[88])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if ao == 0 {
		goto aa
	}
	bv = m.G10
	bw = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, bv)
	a = m.M
	ap = bw
ab:
	if 0 <= ap {
		goto ac
	}
	d = 54
	goto a
aa:
	bx = m.G10
	by = m.Env.PyObject_SetAttr(m, c, an, bx)
	a = m.M
	ap = by
	goto ab
ac:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		i = aq
		goto m
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	i = as
	goto m
}
func Fn7037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, t, Q, B, R, C, S, aT, aU, D, T, E, U int32
	var u, aV, aW, aX, aY, aZ, V, F, G, W, a0, X, Y, H, l, n int32
	var a1, a2, a3, a4, Z, a5, aa, ab, c, a6, ac, a7, a8, d, a9, ba int32
	var bb, bc, ad, ae, af, ag, I, ah, bd, ai, be, aj, bf, bg, o, J int32
	var ak, al, bh, bi, am, bj, an, bk, bl, e, ao, bm, bn, f, ap, K int32
	var aq, ar, as, bo, bp, bq, br, at, au, av, aw, L, ax, bs, ay, bt int32
	var az, bu, bv, h, aA, aB, aC, bw, bx, v, aD, w, N, p, q, aE int32
	var aF, g, aG, O, aH, i, j, aI, aJ, k, x, aK, aL, r, y, by int32
	var bz, bA, z, aM, aN, A, aO, aP, aQ, s int32
	var bB int64
	_, _ = aX, bA
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bB = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	Q = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 40965
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21920
	aV = m.G12
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+104287, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aQ = m.G1
	Fn6920(m, aQ+40924, 93, aQ+1271)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 40965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21920
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, y+104287, b+32)
	a = m.M
	goto c
z:
	r = l + 2
	goto b
A:
	r = l + 3
	goto b
f:
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[91])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ac == 0 {
		goto B
	}
	a7 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a7
C:
	if d != 0 {
		goto D
	}
	g = 94
a:
	aG = m.G1
	Fn6920(m, aG+40924, g, aG+1271)
	a = m.M
	O = 0
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == O {
		k = O
		goto i
	}
	i = aH
	j = O
g:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		k = j
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		k = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		s = k
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		s = k
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		s = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = k
	goto e
o:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 72 + l2<<2
	W = V
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 == 0 {
		r = F
		goto b
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto F
	}
	H = X
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = H
	n = b + 72 + H<<2
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1 == 0 {
		r = l
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a2 != 0 {
		goto H
	}
	r = l + 1
	goto b
w:
	aY = m.G1
	aZ = Fn7021(m, l3, Q, b+56, b+72, l2, t, aY+40965)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto o
m:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aT = m.G1
	aU = Fn7021(m, l3, Q, b+56, b+72, l2, t, aT+40965)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto n
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a4 == 0 {
		goto A
	}
	Z = l + 4
	if Z != 2 {
		l = Z
		n = n + 16
		goto G
	}
	goto f
B:
	a8 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a8
	goto C
D:
	a9 = m.G9
	if d == a9 {
		goto p
	}
	ba = m.G10
	if d == ba {
		goto p
	}
	bb = m.G5
	if d != bb {
		goto M
	}
p:
	bc = m.G9
	ae = base.B2i32(d == bc)
N:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if ae == 0 {
		goto O
	}
	I = m.G9
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if ah < 1073741824 {
		w = I
		N = ah
		goto j
	}
	i = c
	j = I
	goto g
k:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		g = p
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		g = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = p
	goto a
M:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto N
	}
	p = 94
	q = d
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
	i = c
	j = w
	goto g
O:
	bd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[92])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if aj == 0 {
		goto P
	}
	bf = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = bf
Q:
	J = 97
	if o == 0 {
		g = J
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	bh = m.G5
	if o == bh {
		goto s
	}
	bi = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[92])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if an == 0 {
		goto R
	}
	bk = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	e = bk
S:
	if e == 0 {
		g = J
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto l
	}
	K = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		ar = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq
U:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if f == 0 {
		g = J
		goto a
	}
	bo = m.G9
	if f == bo {
		goto t
	}
	bp = m.G10
	if f == bp {
		goto t
	}
	bq = m.G5
	if f != bq {
		goto V
	}
t:
	br = m.G9
	au = base.B2i32(f == br)
W:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if au == 0 {
		goto s
	}
	L = m.G9
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if ax < 1073741824 {
		w = L
		N = ax
		goto j
	}
	i = c
	j = L
	goto g
P:
	bg = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = bg
	goto Q
s:
	bs = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[94])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if az == 0 {
		goto X
	}
	bu = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	h = bu
Y:
	if h != 0 {
		goto Z
	}
	g = 100
	goto a
R:
	bl = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	e = bl
	goto S
V:
	at = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= at {
		au = at
		goto W
	}
	p = 97
	q = f
	goto k
X:
	bv = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	h = bv
	goto Y
Z:
	aA = m.Env.PySequence_Contains(m, h, ab)
	a = m.M
	if !(0 <= aA) {
		p = 100
		q = h
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	bw = m.G10
	bx = m.G9
	if aA == 1 {
		goto aa
	}
	v = bw
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= aD {
		i = c
		j = v
		goto g
	}
	w = v
	N = aD
	goto j
aa:
	v = bx
	goto ab
}
func Fn8056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, F, a1, G, H, U, I, a2, a3, V, a4, o, W, J, X int32
	var a5, p, Y, K, Z, a6, q, aa, L, a7, r, a8, a9, ba, s, ab int32
	var ac, N, ad, bb, t, ae, bc, u, af, bd, v, ag, O, P, Q, ah int32
	var d, be, R, bf, g, ai, w, bg, bh, bi, x, aj, ak, y, al, am int32
	var z, an, ao, ap, aq, bj, bk, bl, ar, c, as, bm, e, at, bn, bo int32
	var h, au, av, aw, ax, i, ay, az, A, aA, aB, bp, bq, S, T, aC int32
	var aD, aE, aF, aG, f, j, aH, aI, aJ, aK, aL, aM, aN, aO, aP, k int32
	var aQ, l, B, aR, aS, C, aT, aU, D, aV, aW, E, aX, aY, n int32
	var aZ, br, bs int64
	_, _ = ba, bi
	a0 = m.G0
	b = a0 - 112
	m.G0 = b
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	F = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 41794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104833
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+104287, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	ap = m.G1
	Fn7816(m, ap+41767, 319, ap+1028)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		n = l
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		n = l
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = l
	goto c
a:
	aQ = m.G1
	Fn7816(m, aQ+41767, k, aQ+1028)
	a = m.M
	l = 0
	goto q
k:
	k = 326
	goto a
l:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[102])))
	if e == 0 {
		i = d
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
B:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[103])))
	h = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), e)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if h != 0 {
		goto C
	}
	i = 0
A:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	A = 327
	if i == 0 {
		k = A
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		k = A
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		k = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = A
	goto a
D:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto E
	}
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aq, bk)
	a = m.M
	if bl == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	ar = Fn7832(m, R)
	a = m.M
	if ar == 0 {
		goto k
	}
	c = ar
	goto l
m:
	ah = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[100])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[101])))
	bf = *(*int32)(unsafe.Add(a, uint32(R)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, be, R, bf)
	a = m.M
	if g == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		c = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	c = g
	goto l
o:
	if l2 != 1 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[98])))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	bc = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[98])))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = af + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	bd = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[99])))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	O = t
	P = u
	Q = v
	goto m
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	I = 0
	a2 = m.G1
	a3 = Fn8002(m, l3, l1+l2<<2, b+64, I, b+96, l2, G, a2+41794, I)
	a = m.M
	if a3 < I {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if V != 0 {
		J = V
		goto J
	}
	a4 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[98])))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	J = o
J:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		K = X
		goto L
	}
	a5 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[98])))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	K = p
L:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		L = Z
		goto N
	}
	a6 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[99])))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	L = q
N:
	if l2 != 0 {
		O = J
		P = K
		Q = L
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a7 != 0 {
		O = J
		P = K
		Q = L
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 41794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+104287, b+32)
	a = m.M
	goto d
x:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	goto p
C:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G21
	if bp == bq {
		goto Q
	}
	aG = b + 68
	f = 0
	j = c
	aH = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aI = 0
	aJ = Fn7827(m, j, aG, aH, aI)
	a = m.M
	if f == aI {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if aJ != 0 {
		l = aJ
		goto q
	}
	goto k
Q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
S:
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aD + 1
T:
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
	aG = b + 64
	f = T
	j = S
	aH = 2
	goto R
}
func Fn8352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, s, P, C, Q, D, R, aU, aV, E, S, F, T int32
	var t, aW, aX, aY, aZ, a0, U, G, H, V, a1, W, X, I, i, j int32
	var a2, a3, a4, a5, Y, Z, a6, a7, J, a8, l, aa, ab, a9, ba, bb int32
	var ac, d, bc, ad, bd, ae, be, bf, g, u, af, bg, bh, n, o, ag int32
	var ah, K, L, ai, aj, c, e, v, w, bi, ak, al, bj, h, am, f int32
	var an, ao, ap, aq, ar, as, at, au, bk, bl, av, aw, N, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, k, aI, p, x, aJ, aK, y, aL int32
	var aM, q, z, bm, bn, bo, A, aN, aO, B, aP, aQ, aR, r int32
	var bp int64
	_, _ = aY, bo
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	bp = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto o
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 33266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+104287, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aR = m.G1
	Fn8105(m, aR+33197, 199, aR+1715)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 33266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21920
	bm = m.G12
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+104287, b+32)
	a = m.M
	goto c
y:
	q = i + 2
	goto a
z:
	q = i + 3
	goto a
f:
	Z = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[106])))
	J = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a7, J, a8)
	a = m.M
	if l == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		d = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
	d = l
p:
	bc = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[108])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ae == 0 {
		goto B
	}
	be = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	g = be
C:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto D
	}
	if 1073741823 < u {
		goto q
	}
	af = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = m.G21
	if bg == bh {
		goto E
	}
	c = 0
	e = g
	v = b + 64 | 4
	w = -2147483647
i:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	ak = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	al = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	h = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[110])))
	if h == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
G:
	f = m.Env.PyObject_Vectorcall(m, e, v, w, h)
	a = m.M
	if c == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
H:
	au = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	av = m.Env.PyObject_VectorcallMethod(m, bl, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto k
	}
	N = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		ay = N
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax
I:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if av != 0 {
		p = av
		goto J
	}
	k = 206
b:
	aI = m.G1
	Fn8105(m, aI+33197, k, aI+1715)
	a = m.M
	p = 0
J:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		r = p
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
t:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto K
	}
	G = l2
	H = b + 56 + l2<<2
	V = U
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a1 == 0 {
		q = G
		goto a
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto L
	}
	I = W
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 == 0 {
		q = i
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a3 != 0 {
		goto N
	}
	q = i + 1
	goto a
v:
	aZ = m.G1
	a0 = Fn8316(m, l3, P, b+64, b+56, l2, s, aZ+33266)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto t
n:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aU = m.G1
	aV = Fn8316(m, l3, P, b+64, b+56, l2, s, aU+33266)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto o
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a4 == 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a5 == 0 {
		goto z
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto M
	}
	goto f
g:
	k = 200
	goto b
A:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto S
	}
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ac = Fn8112(m, J)
	a = m.M
	if ac == 0 {
		goto g
	}
	d = ac
	goto p
B:
	bf = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	g = bf
	goto C
u:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto g
D:
	aF = 200
	if 1073741823 < u {
		k = aF
		goto b
	}
	aG = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		k = aF
		goto b
	}
	aH = d
	goto u
E:
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
U:
	K = 2
	L = b + 64
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		c = o
		e = n
		v = L
		w = K
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		c = o
		e = n
		v = L
		w = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = o
	e = n
	v = L
	w = K
	goto i
F:
	if c == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aC = 200
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		k = aC
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE == 0 {
		aH = e
		goto u
	}
	k = aC
	goto b
}
func Fn9597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, a3, b, a4, a5, j, R, a6, F, a7, r, S, T, a8, a9, ba int32
	var U, l, bb, bc, G, H, V, W, X, Y, o, s, Z, aa, ab, c int32
	var ac, ad, ae, af, t, ag, ah, bd, I, be, u, ai, aj, bf, bg, bh int32
	var ak, k, bi, al, bj, am, bk, bl, i, D, an, ao, ap, bm, bn, E int32
	var d, aq, J, ar, as, at, bo, bp, bq, br, au, K, av, aw, ax, ay int32
	var bs, L, bt, v, az, aA, bu, bv, bw, aB, aC, bx, by, aD, aE, aF int32
	var aG, n, bz, bA, N, O, aH, aI, aJ, aK, w, p, aL, aM, aN, aO int32
	var aP, aQ, aR, q, bB, aS, bC, aT, bD, bE, P, Q, e, f, g, h int32
	var aU, x, y, z, A, aV, aW, aX, aY, aZ, a0, a1, a2, B int32
	C = 0
	a3 = m.G0
	b = a3 - 16
	m.G0 = b
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[113])))
	j = Fn9488(m, a5, C, C)
	a = m.M
	if j == C {
		goto x
	}
	R = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[114])))
	F = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[115])))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a6, F, a7)
	a = m.M
	if r == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		l = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
	l = r
h:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = m.G21
	if bb == bc {
		goto z
	}
	o = 0
	s = l
	Z = b + 8
	aa = -2147483648
A:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = Fn9495(m, s, Z, aa)
	a = m.M
	if o == ab {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = 0
	if c != 0 {
		goto B
	}
	ag = 0
	e = 359
	f = t
	g = ag
	h = ag
a:
	aU = m.G1
	Fn9503(m, aU+69077, e, aU+2801)
	a = m.M
	x = 0
	y = f
	z = g
	A = h
C:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if z == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	if y == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if A == 0 {
		B = x
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		B = x
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		B = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = x
b:
	m.G0 = b + 16
	return B
k:
	Q = 0
	e = 359
	f = Q
	g = Q
	h = Q
	goto a
l:
	e = 360
	f = t
	g = c
	h = 0
	goto a
m:
	if ax == 0 {
		goto D
	}
	ay = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[114])))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[117])))
	bt = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bs, L, bt)
	a = m.M
	if v == 0 {
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		n = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
	n = v
n:
	bz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bA = m.G21
	if bz == bA {
		goto F
	}
	w = n
	p = 0
	aL = b + 8
	aM = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	aN = Fn9495(m, w, aL, aM)
	a = m.M
	if p == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if aN != 0 {
		q = aN
		goto p
	}
	e = 361
	f = d
	g = c
	h = 0
	goto a
x:
	aw = m.G1
	Fn9503(m, aw+69077, 357, aw+2801)
	a = m.M
	B = C
	goto b
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto H
	}
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, T, a9)
	a = m.M
	if ba == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	U = Fn9505(m, F)
	a = m.M
	if U == 0 {
		goto k
	}
	l = U
	goto h
z:
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	o = H
	s = G
	Z = b + 4
	aa = 1
	goto A
B:
	ah = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[114])))
	I = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	be = *(*int32)(unsafe.Add(a, uint32(I)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bd, I, be)
	a = m.M
	if u == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		k = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	k = u
r:
	bi = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[118])))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if am == 0 {
		goto L
	}
	bk = m.T0[am].(func(*base.Module, int32, int32) int32)(m, k, al)
	a = m.M
	i = bk
M:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
		goto N
	}
	if 1073741823 < D {
		goto s
	}
	an = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
O:
	ap = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	E = 0
	d = m.Env.PyObject_VectorcallMethod(m, bn, b+4, int32(-2147483646), E)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto g
	}
	J = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		as = J
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto g
	}
	as = ar
P:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if d != 0 {
		goto Q
	}
	e = 360
	f = 0
	g = c
	h = E
	goto a
K:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto R
	}
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, aj, bg)
	a = m.M
	if bh == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ak = Fn9505(m, I)
	a = m.M
	if ak == 0 {
		goto l
	}
	k = ak
	goto r
L:
	bl = m.Env.PyObject_GetAttr(m, k, al)
	a = m.M
	i = bl
	goto M
N:
	K = 360
	if D <= 1073741823 {
		goto S
	}
	e = K
	f = t
	g = c
	h = 0
	goto a
Q:
	bo = m.G9
	if d == bo {
		goto t
	}
	bp = m.G10
	if d == bp {
		goto t
	}
	bq = m.G5
	if d != bq {
		goto T
	}
t:
	br = m.G9
	ax = base.B2i32(d == br)
	goto m
T:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		ax = au
		goto m
	}
	e = 361
	f = d
	g = c
	h = 0
	goto a
S:
	av = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		e = K
		f = t
		g = c
		h = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = K
	f = t
	g = c
	h = 0
	goto a
p:
	bB = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[121])))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aT == 0 {
		goto U
	}
	bD = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, q, aS)
	a = m.M
	P = bD
V:
	if P == 0 {
		goto W
	}
	x = P
	y = d
	z = c
	A = q
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	aD = 0
	aE = m.Env.PyObject_VectorcallMethod(m, by, b+4, int32(-2147483646), aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if aE != 0 {
		q = aE
		goto p
	}
	e = 361
	f = d
	g = c
	h = aD
	goto a
E:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto v
	}
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aA, bv)
	a = m.M
	if bw != 0 {
		goto Y
	}
	e = 361
	f = d
	g = c
	h = E
	goto a
v:
	aB = Fn9505(m, L)
	a = m.M
	if aB != 0 {
		n = aB
		goto n
	}
	e = 361
	f = d
	g = c
	h = E
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
F:
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aI + 1
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = N
	p = O
	aL = b + 4
	aM = 3
	goto G
U:
	bE = m.Env.PyObject_GetAttr(m, q, aS)
	a = m.M
	P = bE
	goto V
W:
	e = 363
	f = d
	g = c
	h = q
	goto a
}
func Fn9777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a0, b, a1, D, E, W, a2, a3, i, t, a4, a5, a6, u, X int32
	var F, j, a7, G, k, a8, Y, H, v, a9, ba, bb, Z, aa, ab, I int32
	var ac, bc, J, d, e, ad, bd, K, be, p, ae, af, bf, bg, bh, ag int32
	var c, bi, ah, bj, ai, bk, bl, f, w, aj, bm, bn, L, N, ak, al int32
	var am, an, q, n, ao, ap, x, aq, ar, as, at, au, av, O, aw, ax int32
	var r, bo, l, g, bp, ay, bq, br, bs, bt, bu, P, az, aA, Q, bv int32
	var aB, R, aC, bw, bx, S, by, y, aD, z, aE, aF, T, aG, aH, A int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, U, o, aQ, B, aR, aS, aT, aU int32
	var aV, aW, h, C, aX, aY, aZ, s int32
	var bz int64
	_, _ = a6, bb
	V = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	a1 = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	if l3 == V {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 12161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	a9 = m.G12
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+104287, b)
	a = m.M
a:
	aZ = m.G1
	Fn9652(m, aZ+12152, 78, aZ+2501)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
q:
	ad = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[124])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[125])))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bd, K, be)
	a = m.M
	if p == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		c = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	c = p
r:
	bi = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[126])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ai == 0 {
		goto C
	}
	bk = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bk
D:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto E
	}
	if 1073741823 < w {
		goto s
	}
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = m.G21
	if bm == bn {
		goto F
	}
	q = f
	n = 0
	ao = b + 60
	ap = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	x = Fn9646(m, q, ao, ap)
	a = m.M
	if n == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if x == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	O = m.G9
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= aw {
		o = O
		goto v
	}
	aP = aw
	U = O
H:
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
	o = U
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	if B == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = o
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		h = o
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		h = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = o
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		s = h
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		s = h
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		s = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = h
	goto c
I:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
J:
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
K:
	bc = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	J = k
	d = I
	e = bc
	goto q
L:
	if i == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	G = a7
M:
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	if k == 0 {
		goto N
	}
	a8 = m.G5
	if k != a8 {
		goto I
	}
N:
	Y = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if Y != 0 {
		G = Y
		goto M
	}
	H = 0
	J = H
	d = H
	e = H
	goto q
o:
	if l2 != 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	F = u
	goto j
p:
	a2 = m.G1
	a3 = Fn9778(m, l3, l1+l2<<2, b+56, b+52, l2, D, a2+12161)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < 0 {
		goto L
	}
	if l2 != 0 {
		F = i
		goto j
	}
	if i != 0 {
		F = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 12161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+104287, b+32)
	a = m.M
	goto a
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto p
b:
	r = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bo = m.G55
	if r == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bo)))
	if l != g {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	z = r
R:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	T = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	if aG < 1073741824 {
		aP = aG
		U = T
		goto H
	}
	o = T
	goto v
B:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto S
	}
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, af, bg)
	a = m.M
	if bh == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ag = Fn9665(m, K)
	a = m.M
	if ag == 0 {
		goto b
	}
	c = ag
	goto r
C:
	bl = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = bl
	goto D
E:
	if 1073741823 < w {
		goto b
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
F:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
U:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	q = L
	n = N
	ao = b + 56
	ap = 2
	goto G
e:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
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
	if d == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aO = m.G1
	Fn9652(m, aO+12152, 80, aO+2501)
	a = m.M
	h = 0
	goto d
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+84))
	if ay&67108864 == 0 {
		goto V
	}
	bq = Fn9670(m, l, g)
	a = m.M
	S = bq
x:
	if S == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = by
y:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aD
	if y == aD {
		goto k
	}
	z = y
	goto R
V:
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+84))
	if -1 < bs {
		goto f
	}
	if -1 < ay {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bt&1073741824 == 0 {
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bu&64 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if P == 0 {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if az < 1 {
		goto e
	}
	aA = az
	Q = P + 16
X:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bv == g {
		y = r
		goto y
	}
	aB = aA + -1
	if aB == 0 {
		goto e
	}
	aA = aB
	Q = Q + 4
	goto X
f:
	bx = m.Env.PyErr_GivenExceptionMatches(m, l, g)
	a = m.M
	S = bx
	goto x
W:
	R = l
Y:
	if R == 0 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if aC != g {
		R = aC
		goto Y
	}
	y = r
	goto y
Z:
	bw = m.G18
	S = base.B2i32(g == bw)
	goto x
}
func Fn9810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aR, b, aS, B, C, L, aT, aU, g, t, aV, aW, aX, u, N int32
	var v, O, aY, D, aZ, l, P, w, a0, a1, a2, Q, R, S, a3, a4 int32
	var a5, T, U, e, a6, a7, E, F, V, W, X, Y, h, n, Z, aa int32
	var x, ab, ac, ad, ae, af, ag, ah, a8, G, a9, o, ai, aj, ba, bb int32
	var bc, ak, c, al, bd, H, be, p, am, an, bf, bg, bh, ao, f, bi int32
	var ap, bj, aq, bk, bl, i, ar, as, bm, bn, I, J, at, au, av, aw int32
	var j, q, ax, ay, bo, bp, y, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, r, aK, aL, z, aM, aN, d, aO, k, A, aP, aQ, s int32
	var bq int64
	_, _ = aX, a2
	K = 0
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aS = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == K {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 16016
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104833
	a0 = m.G12
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+104287, b)
	a = m.M
b:
	U = m.G1
	Fn9652(m, U+16007, 285, U+2501)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = k
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		s = k
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		s = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = k
	goto c
a:
	aO = m.G1
	Fn9652(m, aO+16007, d, aO+2501)
	a = m.M
	k = 0
	goto d
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G21
	if a6 == a7 {
		goto B
	}
	h = 0
	n = e
	Z = b + 68
	aa = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn9646(m, n, Z, aa)
	a = m.M
	if h == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if x != 0 {
		goto D
	}
	d = 286
	goto a
E:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto l
	}
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, S, a4)
	a = m.M
	if a5 != 0 {
		goto F
	}
	d = 286
	goto a
G:
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	O = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	D = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[128])))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aY, D, aZ)
	a = m.M
	if l == 0 {
		goto E
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	e = l
	goto e
i:
	if l2 != 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto g
j:
	aT = m.G1
	aU = Fn9778(m, l3, l1+l2<<2, b+64, b+60, l2, B, aT+16016)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU < 0 {
		goto G
	}
	if l2 != 0 {
		v = g
		goto g
	}
	if g != 0 {
		v = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 16016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aV = m.G12
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+104287, b+32)
	a = m.M
	goto b
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto j
l:
	T = Fn9665(m, D)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	d = 286
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
B:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	h = F
	n = E
	Z = b + 64
	aa = 2
	goto C
D:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ah = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[124])))
	G = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[129])))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a8, G, a9)
	a = m.M
	if o == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		c = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
	c = o
o:
	al = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[124])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[125])))
	be = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bd, H, be)
	a = m.M
	if p == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		f = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	f = p
p:
	bi = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[130])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aq == 0 {
		goto N
	}
	bk = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	i = bk
O:
	if i == 0 {
		r = f
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G21
	if bm == bn {
		goto P
	}
	j = 0
	q = c
	ax = b + 64 | 4
	ay = -2147483645
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	y = Fn9646(m, q, ax, ay)
	a = m.M
	if j == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if y != 0 {
		goto R
	}
	d = 287
	goto a
L:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto u
	}
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aj, bb)
	a = m.M
	if bc != 0 {
		goto S
	}
	d = 287
	goto a
u:
	ak = Fn9665(m, G)
	a = m.M
	if ak != 0 {
		c = ak
		goto o
	}
	d = 287
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
q:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	z = 287
	if r == 0 {
		d = z
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		d = z
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = z
	goto a
w:
	r = 0
	goto q
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto T
	}
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, an, bg)
	a = m.M
	if bh == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ao = Fn9665(m, H)
	a = m.M
	if ao == 0 {
		goto w
	}
	f = ao
	goto p
N:
	bl = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	i = bl
	goto O
P:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = at + 1
U:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
V:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	j = J
	q = I
	ax = b + 64
	ay = 4
	goto Q
R:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		k = aH
		goto d
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	k = aJ
	goto d
}
func Fn10287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aU, b, aV, F, G, Q, H, aW, aX, k, y, aY, aZ, a0, z int32
	var R, o, S, A, T, a1, U, V, p, a2, B, a3, a4, a5, W, X int32
	var a6, Y, Z, aa, ab, ac, ad, e, ae, af, a7, a8, h, I, J, ag int32
	var a9, ba, c, q, ah, ai, aj, bb, bc, r, s, ak, al, K, L, am int32
	var an, i, C, l, D, bd, d, ao, ap, aq, ar, t, be, bf, bg, bh int32
	var u, bi, bj, N, O, as, at, au, av, aw, v, n, ax, w, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, aO int32
	var aP, g, j, aQ, aR, E, aS, aT, x int32
	var bk int64
	_, _, _ = a0, a2, a5
	P = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aV = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == P {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 26826
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104833
	a3 = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, B+104287, b)
	a = m.M
a:
	ad = m.G1
	Fn10080(m, ad+26816, 904, ad+2360)
	a = m.M
	x = 0
c:
	m.G0 = b + 64
	return x
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		x = g
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		x = g
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		x = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = g
	goto c
B:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[135])))
	c = Fn10077(m, h, ba)
	a = m.M
	if c == 0 {
		goto C
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	if q == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
D:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G21
	if bb == bc {
		goto E
	}
	i = 0
	C = b + 60
	l = c
	D = -2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	d = Fn10092(m, l, C, D)
	a = m.M
	if i == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	t = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139])))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	u = Fn10086(m, t+837460, be, e, bf, bg, bh)
	a = m.M
	if u == 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G21
	if bi == bj {
		goto G
	}
	aw = b + 60
	v = d
	n = 0
	ax = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	w = Fn10092(m, v, aw, ax)
	a = m.M
	if n == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if w == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		f = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
	f = w
r:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if f != 0 {
		goto I
	}
	g = 0
	j = e
	goto b
h:
	ag = m.G1
	Fn10080(m, ag+26816, I, ag+2360)
	a = m.M
	g = 0
	j = J
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
J:
	af = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[136])))
	h = Fn10076(m, a8, b+56, 1)
	a = m.M
	if h != 0 {
		goto B
	}
	I = 927
	J = e
	goto h
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+152))
	Y = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if Y != 0 {
		e = Y
		goto t
	}
	Z = 904
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		I = Z
		J = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	I = Z
	J = ac
	goto h
K:
	if k == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	S = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[133])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[134])))
	if T < 1 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if a1 != 12 {
		goto u
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[134]))) = V
	p = *(*int32)(unsafe.Add(a, uint32(U+960436+V<<2)+3188))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	a2 = m.Env.PyObject_Init(m, p, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	e = p
	goto t
j:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	o = z
	goto i
k:
	H = 0
	aW = m.G1
	aX = Fn10172(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aW+26826, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX < H {
		goto K
	}
	if l2 != 0 {
		o = k
		goto i
	}
	if k != 0 {
		o = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 26826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104833
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, y+104287, b+32)
	a = m.M
	goto a
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
v:
	f = 0
	goto r
o:
	aL = m.G1
	Fn10080(m, aL+26816, 929, aL+2360)
	a = m.M
	goto v
F:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aK = m.G1
	Fn10080(m, aK+26816, 929, aK+2360)
	a = m.M
	goto v
C:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aH = m.G1
	Fn10080(m, aH+26816, 927, aH+2360)
	a = m.M
	g = 0
	j = e
	goto b
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
N:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
O:
	K = 2
	L = b + 56
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		i = s
		C = L
		l = r
		D = K
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		i = s
		C = L
		l = r
		D = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = s
	C = L
	l = r
	D = K
	goto e
G:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
Q:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aw = b + 56
	v = N
	n = O
	ax = 2
	goto H
I:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		g = f
		j = e
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		g = f
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = f
	j = e
	goto b
}
func Fn11207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, aT, B, C, R, aU, aV, i, t, aW, aX, aY, u, S int32
	var c, aZ, T, a0, U, a1, v, a2, a3, a4, V, W, a5, j, X, D int32
	var E, a6, a7, e, Y, Z, a8, a9, ba, bb, aa, ab, ac, ad, ae, af int32
	var bc, F, bd, w, ag, ah, be, bf, bg, ai, bh, aj, bi, ak, bj, bk int32
	var k, G, H, bl, bm, f, al, am, bn, bo, bp, bq, an, ao, ap, aq int32
	var ar, as, br, I, bs, x, at, au, bt, bu, bv, av, bw, aw, bx, ax int32
	var by, bz, l, J, K, bA, bB, g, ay, az, bC, bD, bE, bF, aA, aB int32
	var aC, aD, aE, bG, aF, bH, L, bI, y, aG, aH, bJ, bK, bL, aI, bM int32
	var N, bN, z, aJ, A, q, aK, bO, bP, bQ, aL, O, r, s, n, o int32
	var p, aM, aN, aO, h, d, aP, aQ, aR, P int32
	var bR int64
	_, _ = aY, a4
	Q = 0
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	aT = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	if l3 == Q {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 7932
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+104287, b)
	a = m.M
c:
	aR = m.G1
	Fn11017(m, aR+7922, 406, aR+2551)
	a = m.M
	P = 0
j:
	m.G0 = b + 80
	return P
k:
	X = 0
	D = 408
	if j == X {
		O = D
		goto f
	}
	E = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[143])))
	e = Fn11135(m, j, a7, E)
	a = m.M
	if e == E {
		n = j
		o = E
		p = D
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	a8 = m.G9
	if e == a8 {
		goto m
	}
	a9 = m.G10
	if e == a9 {
		goto m
	}
	ba = m.G5
	if e != ba {
		goto A
	}
m:
	bb = m.G9
	ac = base.B2i32(e == bb)
B:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if ac != 0 {
		goto C
	}
	af = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bc, F, bd)
	a = m.M
	if w == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag < 1073741824 {
		A = ag
		q = w
		goto e
	}
	h = w
	d = c
a:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	P = h
	goto j
E:
	a5 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	j = a5
	goto k
F:
	if i == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
g:
	aZ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[142])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if U == 0 {
		goto E
	}
	a1 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	j = a1
	goto k
h:
	if l2 != 1 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto g
i:
	aU = m.G1
	aV = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, B, aU+7932)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aV < 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 7932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+104287, b+32)
	a = m.M
	goto c
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
b:
	Fn10992(m, n)
	a = m.M
	Fn10992(m, o)
	a = m.M
	aM = m.G1
	Fn11017(m, aM+7922, p, aM+2551)
	a = m.M
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == aN {
		P = X
		goto j
	}
	h = aN
	d = aO
	goto a
d:
	n = 0
	o = r
	p = s
	goto b
p:
	r = 0
	s = 409
	goto d
f:
	r = 0
	s = O
	goto d
A:
	aa = 0
	ab = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aa <= ab {
		ac = ab
		goto B
	}
	n = aa
	o = e
	p = D
	goto b
q:
	r = 0
	s = 411
	goto d
r:
	r = 0
	s = 413
	goto d
I:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto J
	}
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aK, bP)
	a = m.M
	if bQ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	aL = Fn11023(m, N)
	a = m.M
	if aL != 0 {
		h = aL
		d = c
		goto a
	}
K:
	r = 0
	s = 415
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	h = q
	d = c
	goto a
C:
	bh = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[142])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ak == 0 {
		goto L
	}
	bj = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	k = bj
M:
	G = 410
	if k == 0 {
		O = G
		goto f
	}
	H = 0
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[146])))
	f = Fn11135(m, k, bm, H)
	a = m.M
	if f == H {
		n = H
		o = k
		p = G
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bn = m.G9
	if f == bn {
		goto t
	}
	bo = m.G10
	if f == bo {
		goto t
	}
	bp = m.G5
	if f != bp {
		goto N
	}
t:
	bq = m.G9
	ap = base.B2i32(f == bq)
O:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if ap != 0 {
		goto P
	}
	as = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[144])))
	I = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[147])))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, br, I, bs)
	a = m.M
	if x == 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if at < 1073741824 {
		A = at
		q = x
		goto e
	}
	h = x
	d = c
	goto a
D:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto R
	}
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ah, bf)
	a = m.M
	if bg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ai = Fn11023(m, F)
	a = m.M
	if ai == 0 {
		goto p
	}
	h = ai
	d = c
	goto a
L:
	bk = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	k = bk
	goto M
N:
	an = 0
	ao = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if an <= ao {
		ap = ao
		goto O
	}
	n = f
	o = an
	p = G
	goto b
P:
	bw = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[142])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ax == 0 {
		goto S
	}
	by = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = by
T:
	J = 412
	if l == 0 {
		O = J
		goto f
	}
	K = 0
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[148])))
	g = Fn11135(m, l, bB, K)
	a = m.M
	if g == K {
		n = l
		o = K
		p = J
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	bC = m.G9
	if g == bC {
		goto w
	}
	bD = m.G10
	if g == bD {
		goto w
	}
	bE = m.G5
	if g != bE {
		goto U
	}
w:
	bF = m.G9
	aC = base.B2i32(g == bF)
V:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bG = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[144])))
	if aC != 0 {
		goto W
	}
	bH = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[149])))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aF, L, bI)
	a = m.M
	if y == 0 {
		goto X
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if aG < 1073741824 {
		A = aG
		q = y
		goto e
	}
	h = y
	d = c
	goto a
Q:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Y
	}
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, au, bu)
	a = m.M
	if bv == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	av = Fn11023(m, I)
	a = m.M
	if av == 0 {
		goto q
	}
	h = av
	d = c
	goto a
S:
	bz = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = bz
	goto T
U:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aA <= aB {
		aC = aB
		goto V
	}
	n = aA
	o = g
	p = J
	goto b
W:
	bM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[150])))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, aF, N, bN)
	a = m.M
	if z == 0 {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741824 <= aJ {
		h = z
		d = c
		goto a
	}
	A = aJ
	q = z
	goto e
X:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto Z
	}
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aH, bK)
	a = m.M
	if bL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aI = Fn11023(m, L)
	a = m.M
	if aI == 0 {
		goto r
	}
	h = aI
	d = c
	goto a
}
func Fn11539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, a8, b, c, a9, ba, U, bb, bc, bd, V, be, W, D, bf, X int32
	var bg, bh, e, n, Y, Z, bi, bj, d, aa, E, ab, ac, ad, ae, bk int32
	var af, bl, bm, bn, ag, bo, bp, ah, bq, ai, aj, ak, al, i, am, br int32
	var bs, F, G, an, ao, bt, s, t, o, H, I, ap, aq, bu, bv, bw int32
	var ar, as, at, au, av, aw, g, J, K, bx, u, by, ax, ay, v, bz int32
	var az, aA, aB, L, aC, bA, h, bB, bC, w, N, aD, aE, aF, aG, j int32
	var p, aH, aI, O, q, aJ, aK, aL, aM, x, aN, aO, bD, P, bE, r int32
	var Q, aP, bF, aQ, R, aR, bG, aS, bH, y, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, k, l, a1, a2, f, z, a3, a4, A, a5, a6, S, bI, a7 int32
	var B, T int32
	_ = bn
	C = 0
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a9 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		T = C
	}
m:
	m.G0 = b + 32
	return T
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11375(m, l0)
	a = m.M
	T = B
	goto m
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	S = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bI == S {
		B = S
		goto b
	}
	a7 = m.G1
	Fn11541(m)
	a = m.M
	Fn11364(m, a7+16426, f, a7+2380)
	a = m.M
	B = S
	goto b
f:
	if l == 0 {
		f = k
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		f = k
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
n:
	k = 177
	l = a0
	goto f
g:
	bx = Fn11531(m, g, K, b+28, b+20, b+24, J)
	a = m.M
	switch bx + 1 {
	case 0:
		k = 174
		l = g
		goto f
	case 1:
		goto z
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by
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
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bz
	if v == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aC {
		h = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = bA
A:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = m.G21
	if bB == bC {
		goto B
	}
	j = 0
	p = h
	aH = -2147483648
	aI = b + 16
C:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	q = Fn11362(m, p, aI, aH, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if j == O {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if q != 0 {
		goto D
	}
	k = 175
	l = g
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	g = ar
	J = as
	K = at
	goto g
r:
	ar = i
	as = al
	at = 0
	goto p
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	if l2 == aq {
		a0 = ap
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = ap
	J = bv
	K = bw
	goto g
x:
	ba = m.G5
	if l2 == ba {
		goto E
	}
	U = 173
	if l2 == 0 {
		f = U
		goto a
	}
	bb = m.G1
	bc = m.G12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+27013)
	a = m.M
	f = U
	goto a
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	be = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[151])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if X == V {
		goto F
	}
	bg = m.T0[X].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	e = bg
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = 174
	if e == 0 {
		f = n
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
H:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bj, b+12, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto k
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ac = E
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab
I:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if d == ae {
		f = n
		goto a
	}
	bk = m.G5
	if d != bk {
		goto J
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 16426
	bl = m.G4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, af+104538, b)
	a = m.M
	f = n
	goto a
F:
	bh = m.Env.PyObject_GetAttr(m, D, W)
	a = m.M
	e = bh
	goto G
J:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G11
	bp = m.G1
	if ag == bo {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[153])))
	bq = m.G33
	if ag != bq {
		goto L
	}
K:
	ai = m.Env.PyDict_Size(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto M
	}
	o = d
	H = 1
	I = ai
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		f = n
		goto a
	}
	ar = o
	as = H
	at = I
	goto p
L:
	if ah == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	al = 0
	i = m.Env.PyObject_VectorcallMethod(m, ah, b+12, int32(-2147483647), al)
	a = m.M
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = n
	goto a
M:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + ak
	o = d
	H = ak
	I = ai
	goto s
c:
	o = s
	H = 0
	I = t
	goto s
N:
	bt = m.Env.PyObject_GetIter(m, d)
	a = m.M
	s = bt
	t = 0
	goto c
O:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = m.G31
	if am == br {
		goto r
	}
	bs = m.G32
	if am == bs {
		goto r
	}
	F = m.Env.PyObject_GetIter(m, i)
	a = m.M
	G = 0
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		s = F
		t = G
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		s = F
		t = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = F
	t = G
	goto c
z:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		B = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	B = aZ
	goto b
u:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		a0 = g
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		aQ = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = bF
P:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aQ
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = bG
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bH
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = r
	goto m
B:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
R:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 1
S:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	j = w
	p = N
	aH = 1
	aI = b + 12
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	if x == 0 {
		P = q
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		P = q
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = bD
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bE = m.G5
	if P == bE {
		goto g
	}
	goto u
	goto u
}
func Fn11572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, a8, b, c, a9, ba, U, bb, bc, bd, V, be, W, D, bf, X int32
	var bg, bh, e, n, Y, Z, bi, bj, d, aa, E, ab, ac, ad, ae, bk int32
	var af, bl, bm, bn, ag, bo, bp, ah, bq, ai, aj, ak, al, i, am, br int32
	var bs, F, G, an, ao, bt, s, t, o, H, I, ap, aq, bu, bv, bw int32
	var ar, as, at, au, av, aw, g, J, K, bx, u, by, ax, ay, v, bz int32
	var az, aA, aB, L, aC, bA, h, bB, bC, w, N, aD, aE, aF, aG, j int32
	var p, aH, aI, O, q, aJ, aK, aL, aM, x, aN, aO, bD, P, bE, r int32
	var Q, aP, bF, aQ, R, aR, bG, aS, bH, y, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, k, l, a1, a2, f, z, a3, a4, A, a5, a6, S, bI, a7 int32
	var B, T int32
	_ = bn
	C = 0
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a9 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		T = C
	}
m:
	m.G0 = b + 32
	return T
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11375(m, l0)
	a = m.M
	T = B
	goto m
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	S = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bI == S {
		B = S
		goto b
	}
	a7 = m.G1
	Fn11541(m)
	a = m.M
	Fn11364(m, a7+16426, f, a7+2380)
	a = m.M
	B = S
	goto b
f:
	if l == 0 {
		f = k
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		f = k
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
n:
	k = 370
	l = a0
	goto f
g:
	bx = Fn11531(m, g, K, b+28, b+20, b+24, J)
	a = m.M
	switch bx + 1 {
	case 0:
		k = 367
		l = g
		goto f
	case 1:
		goto z
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = by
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
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz
	if v == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aC {
		h = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = bA
A:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = m.G21
	if bB == bC {
		goto B
	}
	j = 0
	p = h
	aH = -2147483648
	aI = b + 16
C:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	q = Fn11362(m, p, aI, aH, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if j == O {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if q != 0 {
		goto D
	}
	k = 368
	l = g
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	g = ar
	J = as
	K = at
	goto g
r:
	ar = i
	as = al
	at = 0
	goto p
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	if l2 == aq {
		a0 = ap
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = ap
	J = bv
	K = bw
	goto g
x:
	ba = m.G5
	if l2 == ba {
		goto E
	}
	U = 366
	if l2 == 0 {
		f = U
		goto a
	}
	bb = m.G1
	bc = m.G12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+27013)
	a = m.M
	f = U
	goto a
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	be = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[151])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if X == V {
		goto F
	}
	bg = m.T0[X].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	e = bg
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = 367
	if e == 0 {
		f = n
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
H:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bj, b+12, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto k
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ac = E
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab
I:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if d == ae {
		f = n
		goto a
	}
	bk = m.G5
	if d != bk {
		goto J
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 16426
	bl = m.G4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, af+104538, b)
	a = m.M
	f = n
	goto a
F:
	bh = m.Env.PyObject_GetAttr(m, D, W)
	a = m.M
	e = bh
	goto G
J:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G11
	bp = m.G1
	if ag == bo {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[153])))
	bq = m.G33
	if ag != bq {
		goto L
	}
K:
	ai = m.Env.PyDict_Size(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto M
	}
	o = d
	H = 1
	I = ai
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		f = n
		goto a
	}
	ar = o
	as = H
	at = I
	goto p
L:
	if ah == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	al = 0
	i = m.Env.PyObject_VectorcallMethod(m, ah, b+12, int32(-2147483647), al)
	a = m.M
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = n
	goto a
M:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + ak
	o = d
	H = ak
	I = ai
	goto s
c:
	o = s
	H = 0
	I = t
	goto s
N:
	bt = m.Env.PyObject_GetIter(m, d)
	a = m.M
	s = bt
	t = 0
	goto c
O:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = m.G31
	if am == br {
		goto r
	}
	bs = m.G32
	if am == bs {
		goto r
	}
	F = m.Env.PyObject_GetIter(m, i)
	a = m.M
	G = 0
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		s = F
		t = G
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		s = F
		t = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = F
	t = G
	goto c
z:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		B = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	B = aZ
	goto b
u:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		a0 = g
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		aQ = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = bF
P:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aQ
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = bG
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bH
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = r
	goto m
B:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
R:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 1
S:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	j = w
	p = N
	aH = 1
	aI = b + 12
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if x == 0 {
		P = q
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		P = q
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = bD
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bE = m.G5
	if P == bE {
		goto g
	}
	goto u
	goto u
}
func Fn11887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, a5, w, a6, S, b, i, T, a7, U, V, W, X, x, Y, Z int32
	var a8, a9, n, ba, bb, aa, ab, ac, ad, bc, bd, be, bf, A, ae, o int32
	var B, af, bg, q, ag, ah, bh, bi, ai, aj, ak, y, al, am, j, an int32
	var bj, bk, ao, C, ap, bl, bm, aq, ar, bn, bo, bp, bq, br, bs, bt int32
	var bu, e, as, at, bv, bw, au, r, c, D, av, aw, ax, bx, by, bz int32
	var bA, bB, bC, bD, bE, ay, az, bF, s, t, p, u, aA, aB, bG, bH int32
	var aC, aD, aE, E, aF, aG, d, bI, bJ, bK, aH, F, aI, aJ, aK, bL int32
	var bM, bN, bO, bP, aL, G, bQ, bR, v, aM, k, bS, aN, l, aO, bT int32
	var aP, aQ, aR, aS, aT, aU, z, aV, aW, aX, aY, aZ, H, I, J, K int32
	var L, N, O, bU, bV, bW, bX, f, g, h, a0, a1, P int32
	var bY, bZ float64
	var b0, b1, a2, a3, b2, b3, a4, Q int64
	_ = bX
	R = 0
	a5 = m.G0
	w = a5 - 16
	m.G0 = w
	a6 = m.G1
	S = 737
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != 0 {
		goto x
	}
	H = R
	I = S
	J = a6 + 97482
i:
	K = 0
	L = H
	N = I
	O = J
j:
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	bU = m.G1
	bV = m.G13
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, bU+57119, w)
	a = m.M
	f = K
	g = L
	h = N
a:
	Fn11604(m, f)
	a = m.M
	Fn11604(m, g)
	a = m.M
	a0 = 0
	Fn11604(m, a0)
	a = m.M
	a1 = m.G1
	Fn11626(m, a1+11753, h, a1+2932)
	a = m.M
	P = a0
k:
	m.G0 = w + 16
	return P
x:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
y:
	a7 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U == 0 {
		K = i
		L = R
		N = S
		O = a7 + 96974
		goto j
	}
	V = Fn11888(m, U, l1, i)
	a = m.M
	if V == 0 {
		f = i
		g = 0
		h = 737
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if x == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a9 == 0 {
		H = 0
		I = 738
		J = a8 + 96980
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = m.G28
	if ba != bb {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aa&1 == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		o = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	o = n
m:
	B = 0
	af = 738
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = Fn11827(m, bg, o, B)
	a = m.M
	if q == B {
		f = B
		g = o
		h = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[155])))
	ai = Fn11889(m, q, bi)
	a = m.M
	if ai != 0 {
		goto B
	}
	f = q
	g = 0
	h = af
	goto a
o:
	if A != 0 {
		o = A
		goto m
	}
	ae = 0
	f = ae
	g = ae
	h = 738
	goto a
z:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[154])))
	bf = m.Env.PyNumber_And(m, n, be)
	a = m.M
	A = bf
	goto o
A:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aa&2 == 0 {
		ad = ac
		goto C
	}
	ad = 1073741824 - ac
C:
	bc = m.Env.PyLong_FromLong(m, ad&255)
	a = m.M
	A = bc
	goto o
B:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	if y == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = m.G28
	bk = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[156])))
	if an != bj {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if C&1 == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
F:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[157])))
	r = bm
	c = j
G:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&1 == 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		p = r
		u = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	p = r
	u = c
q:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[155])))
	aC = Fn11889(m, p, bH)
	a = m.M
	if aC != 0 {
		goto I
	}
	f = p
	g = 0
	h = 739
	goto a
b:
	if s != 0 {
		p = s
		u = t
		goto q
	}
	f = 0
	g = t
	h = 739
	goto a
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw != 0 {
		goto K
	}
	az = ay
L:
	bF = m.Env.PyLong_FromLong(m, az+1)
	a = m.M
	s = bF
	t = c
	goto b
M:
	bC = m.G29
	if at != bC {
		goto N
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bD = m.Env.PyFloat_FromDouble(m, base.F64_add(bZ, float64(1)))
	a = m.M
	s = bD
	t = e
	goto b
c:
	if e != 0 {
		goto O
	}
	as = 0
	f = as
	g = as
	h = 739
	goto a
D:
	bs = m.G29
	if an != bs {
		goto P
	}
	bY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bt = m.Env.PyFloat_FromDouble(m, base.F64_mul(bY, float64(1.34775813e+08)))
	a = m.M
	e = bt
	goto c
E:
	if C&-8 != 8 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C&2 != 0 {
		goto R
	}
	ar = aq
S:
	bn = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ar)*134775813)
	a = m.M
	e = bn
	goto c
Q:
	bo = m.G28
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, j, ao)
	a = m.M
	e = br
	goto c
R:
	ar = 0 - aq
	goto S
P:
	bu = m.Env.PyNumber_Multiply(m, j, ao)
	a = m.M
	e = bu
	goto c
O:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G28
	bw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[157])))
	if at != bv {
		goto M
	}
	r = au
	c = e
	goto G
H:
	aw = D & 2
	ax = int32(uint32(D) >> 3)
	if ax == 1 {
		goto J
	}
	if ax != 2 {
		goto T
	}
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	a2 = b0<<30 | b1
	if aw != 0 {
		goto U
	}
	a3 = a2
V:
	bx = m.Env.PyLong_FromLongLong(m, a3+1)
	a = m.M
	s = bx
	t = c
	goto b
T:
	by = m.G28
	bz = *(*int32)(unsafe.Add(a, uint32(by)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	s = bB
	t = c
	goto b
U:
	a3 = 0 - a2
	goto V
N:
	bE = m.Env.PyNumber_Add(m, e, au)
	a = m.M
	s = bE
	t = e
	goto b
K:
	az = 0 - ay
	goto L
I:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G28
	bK = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[158])))
	if bI != bJ {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F&1 == 0 {
		goto W
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		k = d
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
	k = d
u:
	bS = m.G1
	aN = 740
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		goto X
	}
	H = k
	I = aN
	J = bS + 96800
	goto i
d:
	if v != 0 {
		k = v
		goto u
	}
	aM = 0
	f = aM
	g = aM
	h = 740
	goto a
Y:
	bR = m.Env.PyLong_FromLong(m, int32(uint32(G)>>24))
	a = m.M
	v = bR
	goto d
g:
	bQ = m.Env.PyNumber_Rshift(m, d, aH)
	a = m.M
	v = bQ
	goto d
W:
	aJ = F & 2
	aK = int32(uint32(F) >> 3)
	if aK == 1 {
		goto Z
	}
	if aK != 2 {
		goto aa
	}
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	a4 = b2<<30 | b3
	if aJ != 0 {
		goto ab
	}
	Q = a4
ac:
	if Q < 0 {
		goto g
	}
	bL = m.Env.PyLong_FromLongLong(m, int64(uint64(Q)>>24))
	a = m.M
	v = bL
	goto d
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ != 0 {
		goto ad
	}
	G = aL
ae:
	if 0 <= G {
		goto Y
	}
	goto g
aa:
	bM = m.G28
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+48))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	bP = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	v = bP
	goto d
ab:
	Q = 0 - a4
	goto ac
ad:
	G = 0 - aL
	goto ae
X:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
af:
	bT = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP == 0 {
		K = l
		L = k
		N = aN
		O = bT + 96974
		goto j
	}
	aQ = Fn11888(m, aP, k, l)
	a = m.M
	if aQ == 0 {
		f = l
		g = k
		h = 740
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	if z == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		P = aX
		goto k
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	P = aZ
	goto k
}
func Fn12148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aX, b, R, D, E, S, F, T, G, U, H, aY, aZ, V, a0 int32
	var p, W, q, a1, I, a2, r, X, J, K, Y, L, Z, a3, s, aa int32
	var k, a4, ab, ac, a5, a6, a7, g, ad, a8, h, a9, N, ba, l, ae int32
	var af, bb, bc, bd, ag, c, be, ah, bf, ai, bg, bh, d, t, aj, bi int32
	var bj, O, P, ak, al, am, an, n, ao, i, ap, e, aq, ar, as, at int32
	var Q, bk, au, bl, av, bm, bn, aw, u, ax, bo, ay, bp, az, bq, br int32
	var aA, aB, aC, aD, aE, aF, aG, aH, f, aI, j, v, aJ, aK, w, aL int32
	var aM, x, aN, aO, aP, y, bs, bt, bu, z, aQ, aR, A, aS, aT, B int32
	var aU, aV, aW, o int32
	var bv, bw int64
	_, _, _ = a4, a7, bu
	C = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == C {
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
		goto o
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21920
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ab = k + 5130
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 2 {
		goto C
	}
	ac = 3
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	a5 = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, k+104287, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aW = m.G1
	Fn12032(m, aW+77692, 312, aW+2742)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21920
	bs = m.G12
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+104287, b+32)
	a = m.M
	goto e
b:
	ad = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[162])))
	N = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[163])))
	ba = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a9, N, ba)
	a = m.M
	if l == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		c = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	c = l
q:
	be = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[164])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ai == 0 {
		goto F
	}
	bg = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bg
G:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto H
	}
	if 1073741823 < t {
		goto r
	}
	aj = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G21
	if bi == bj {
		goto I
	}
	n = d
	ao = b + 68
	i = 0
	ap = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	e = Fn12026(m, n, ao, ap)
	a = m.M
	if i == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	Q = 322
	if e == 0 {
		f = Q
		goto a
	}
	bk = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[165])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if av == 0 {
		goto K
	}
	bm = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, h, au, e)
	a = m.M
	aw = bm
L:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw < 0 {
		goto M
	}
	if 1073741823 < u {
		goto t
	}
	ax = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bo = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[166])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bp)+76))
	if az == 0 {
		goto N
	}
	bq = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, h, ay, g)
	a = m.M
	aA = bq
O:
	if 0 <= aA {
		goto P
	}
	f = 323
a:
	aI = m.G1
	Fn12032(m, aI+77692, f, aI+2742)
	a = m.M
	j = 0
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		o = j
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		o = j
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		o = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = j
	goto d
l:
	switch l2 + -2 {
	case 0:
		J = C
		goto v
	case 1:
		goto Q
	default:
		goto z
	}
m:
	H = 0
	aY = m.G1
	aZ = Fn12116(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, aY+80351, H)
	a = m.M
	if aZ < H {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V != 0 {
		q = V
		goto R
	}
	a0 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[161])))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	q = p
R:
	if 1 < uint32(l2) {
		g = q
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a1 == 0 {
		aP = l2
		goto p
	}
	I = l2 + 1
	if I == 2 {
		g = q
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if a2 == 0 {
		aP = I
		goto p
	}
	g = q
	goto b
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto m
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto n
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto o
v:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		g = J
		goto b
	}
	a3 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[161])))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	g = s
	goto b
Q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	J = r
	goto v
A:
	ab = k + 5883
	goto B
C:
	ac = 2
	goto D
k:
	f = 322
	goto a
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto aa
	}
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, af, bc)
	a = m.M
	if bd == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ag = Fn12039(m, N)
	a = m.M
	if ag == 0 {
		goto k
	}
	c = ag
	goto q
F:
	bh = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = bh
	goto G
w:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto k
H:
	aF = 322
	if 1073741823 < t {
		f = aF
		goto a
	}
	aG = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		f = aF
		goto a
	}
	aH = c
	goto w
I:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ab:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
ac:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	n = O
	ao = b + 64
	i = P
	ap = 2
	goto J
K:
	bn = m.Env.PyObject_SetAttr(m, h, au, e)
	a = m.M
	aw = bn
	goto L
M:
	if 1073741823 < u {
		f = Q
		goto a
	}
	aE = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE == 0 {
		aH = e
		goto w
	}
	f = Q
	goto a
N:
	br = m.Env.PyObject_SetAttr(m, h, ay, g)
	a = m.M
	aA = br
	goto O
P:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		j = aB
		goto u
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	j = aD
	goto u
}
