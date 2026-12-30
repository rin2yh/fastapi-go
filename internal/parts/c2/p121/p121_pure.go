//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p120"
	"math"
	"unsafe"
)

func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aZ, b, a0, Q, z, A, R, a1, a2, h, B, S, C, T, i int32
	var a3, U, V, a4, a5, a6, W, X, D, Y, E, v, n, F, Z, a7 int32
	var G, a8, o, aa, ab, a9, ba, bb, ac, d, bc, bd, H, I, ad, ae int32
	var af, ag, ah, j, p, ai, k, aj, ak, al, am, an, be, J, bf, q int32
	var ao, ap, bg, bh, bi, aq, ar, f, as, w, at, bj, bk, au, av, bl int32
	var bm, aw, bn, bo, r, K, ax, ay, az, aA, bp, L, bq, s, aB, aC int32
	var br, bs, bt, aD, aE, aF, aG, aH, e, bu, bv, N, O, aI, aJ, aK int32
	var aL, l, aM, t, aN, aO, aP, aQ, aR, aS, c, aT, x, aU, aV, g int32
	var y, aW, aX, aY, u int32
	var bw int64
	_ = a6
	P = 0
	aZ = m.G0
	b = aZ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	a0 = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == P {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z <= -1 {
		goto b
	}
	if z == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 65993
	a3 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if -1 < l2 {
		goto A
	}
	U = i + 7219
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if -1 < l2 {
		goto C
	}
	V = i + 27635
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+124861, b)
	a = m.M
b:
	aY = m.G1
	Fn249(m, aY+65986, 591, aY+3523)
	a = m.M
	u = 0
c:
	m.G0 = b + 32
	return u
m:
	Z = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[1])))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if o == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		d = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	d = o
n:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G12
	if bc == bd {
		goto F
	}
	ah = b + 28
	j = 0
	p = d
	ai = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn253(m, p, ah, ai)
	a = m.M
	if j == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if k == 0 {
		goto f
	}
	an = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if q == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
p:
	as = Fn368(m, F, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if as < 0 {
		goto I
	}
	if 1073741823 < w {
		goto q
	}
	at = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if as == 0 {
		goto r
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	au = m.Env.PySequence_Contains(m, k, bk)
	a = m.M
	if 0 <= au {
		goto J
	}
	c = 605
a:
	aT = m.G1
	Fn249(m, aT+65986, c, aT+3523)
	a = m.M
	x = 0
K:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		g = x
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		g = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = x
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		u = g
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		u = g
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = g
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	F = n
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
	n = v
	goto d
L:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= Y {
		n = D
		goto d
	}
	E = Y
	v = D
	goto h
M:
	if h == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
k:
	switch l2 {
	case 0:
		goto N
	case 1:
		goto L
	default:
		goto z
	}
l:
	a1 = m.G1
	a2 = Fn346(m, l3, l1+l2<<2, b+24, b+20, l2, z, a1+65993)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a2 < 0 {
		goto M
	}
	if h != 0 {
		F = h
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if S < 1073741824 {
		E = S
		v = B
		goto h
	}
	n = B
	goto d
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	goto l
N:
	C = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if T < 1073741824 {
		E = T
		v = C
		goto h
	}
	n = C
	goto d
A:
	U = i + 6745
	goto B
C:
	V = i + 125320
	goto D
f:
	ar = m.G1
	Fn249(m, ar+65986, 604, ar+3523)
	a = m.M
	g = 0
	goto g
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto P
	}
	a9 = m.G22
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ac = Fn269(m, G)
	a = m.M
	if ac == 0 {
		goto f
	}
	d = ac
	goto n
F:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ah = b + 24
	j = I
	p = H
	ai = 2
	goto G
H:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto t
	}
	bg = m.G22
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ap, bh)
	a = m.M
	if bi != 0 {
		goto S
	}
	c = 605
	goto a
t:
	aq = Fn269(m, J)
	a = m.M
	if aq != 0 {
		f = aq
		goto p
	}
	c = 605
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
i:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G12
	if bu == bv {
		goto T
	}
	l = 0
	aM = b + 28
	t = e
	aN = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	aO = Fn253(m, t, aM, aN)
	a = m.M
	if l == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if aO != 0 {
		x = aO
		goto K
	}
	c = 607
	goto a
v:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = aH
	goto a
I:
	if w <= 1073741823 {
		goto V
	}
	c = 605
	goto a
r:
	aA = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[5])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if s == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		e = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	e = s
	goto i
J:
	if au != 1 {
		goto r
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	aw = 606
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = Fn253(m, bo, b+28, -2147483647)
	a = m.M
	if r == av {
		c = aw
		goto a
	}
	K = 0
	Fn294(m, r, K, K, K)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		c = aw
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	az = 606
	if ay == 0 {
		aG = r
		aH = az
		goto v
	}
	c = az
	goto a
W:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto w
	}
	br = m.G22
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, aC, bs)
	a = m.M
	if bt != 0 {
		goto X
	}
	c = 607
	goto a
w:
	aD = Fn269(m, L)
	a = m.M
	if aD != 0 {
		e = aD
		goto i
	}
	c = 607
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
V:
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	aF = 605
	if aE != 0 {
		c = aF
		goto a
	}
	aG = f
	aH = aF
	goto v
T:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aI + 1
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	l = O
	aM = b + 24
	t = N
	aN = 2
	goto U
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aM, b, t, u, v, H, w, I, x, J, y, K, z, L, aN int32
	var aO, N, aP, O, aQ, P, A, aR, aS, Q, aT, aU, aV, aW, R, aX int32
	var aY, aZ, a0, S, a1, a2, a3, g, a4, a5, a6, h, T, U, c, B int32
	var V, W, C, X, Y, Z, D, aa, ab, ac, ad, i, ae, af, E, ag int32
	var ah, F, ai, a7, aj, a8, ak, G, a9, al, ba, bb, bc, am, bd, be int32
	var bf, an, bg, bh, d, bi, ao, bj, j, ap, aq, ar, as, k, at, au int32
	var l, av, aw, bk, n, ax, bl, ay, bm, bn, e, bo, az, aA, aB, bp int32
	var bq, br, o, aC, aD, p, aE, aF, q, aG, aH, r, aI, aJ, aK, f int32
	var aL, bs, bt, bu int64
	_, _, _ = a6, bo, br
	s = 0
	aM = m.G0
	b = aM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	t = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == s {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 94045
	bo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	az = e + 6745
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto A
	}
	aA = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto C
	}
	aB = e + 27635
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, e+124861, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aK = m.G1
	Fn764(m, aK+88605, 116, aK+3943)
	a = m.M
	f = 0
b:
	m.G0 = b + 128
	return f
c:
	bi = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ao {
		goto E
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ao + 1
E:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bk = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		f = bk
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	bl = m.G5
	if 1073741823 < ax {
		f = bl
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	bm = m.G5
	if ay != 0 {
		f = bm
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bn = m.G5
	f = bn
	goto b
l:
	c = 1
	switch l2 + -1 {
	case 0:
		af = c
		E = s
		ag = c
		ah = c
		goto s
	case 1:
		ab = c
		ac = c
		ad = c
		goto t
	case 2:
		Y = c
		Z = c
		goto u
	case 3:
		W = c
		goto v
	case 4:
		goto F
	default:
		goto x
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
m:
	aN = m.G1
	aO = Fn852(m, l3, l1+l2<<2, b+64, b+96, l2, u, aN+94045)
	a = m.M
	if aO < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N != 0 {
		A = N
		goto G
	}
	aP = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < O {
		goto H
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = O + 1
H:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	A = P
G:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR != 0 {
		goto I
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto J
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
J:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
I:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aV != 0 {
		goto K
	}
	aW = m.G18
	R = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < R {
		goto L
	}
	aX = m.G18
	*(*int32)(unsafe.Add(a, uint32(aX))) = R + 1
L:
	aY = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ != 0 {
		goto M
	}
	a0 = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < S {
		goto N
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = S + 1
N:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
M:
	if l2 != 0 {
		d = A
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 != 0 {
		d = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, g+124861, b+32)
	a = m.M
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto o
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto p
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	if E != 0 {
		G = E
		goto U
	}
	a7 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < aj {
		goto V
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = aj + 1
V:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	G = ak
U:
	if af == 0 {
		goto W
	}
	a9 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < al {
		goto X
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = al + 1
X:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
W:
	if ag == 0 {
		goto Y
	}
	bc = m.G18
	am = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < am {
		goto Z
	}
	bd = m.G18
	*(*int32)(unsafe.Add(a, uint32(bd))) = am + 1
Z:
	be = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
Y:
	if ah == 0 {
		d = G
		goto c
	}
	bf = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < an {
		goto aa
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = an + 1
aa:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	d = G
	goto c
t:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	af = ad
	E = i
	ag = ab
	ah = ac
	goto s
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	ab = Z
	ac = Y
	ad = 0
	goto t
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	Y = W
	Z = 0
	goto u
F:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	W = 0
	goto v
y:
	az = e + 7219
	goto z
A:
	aA = 1
	goto B
C:
	aB = e + 125320
	goto D
}
func Fn1739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aJ, b, w, x, y, N, z, O, A, P, B, Q, C, R, aK int32
	var aL, S, aM, g, T, h, aN, aO, D, U, aP, aQ, V, aR, aS, aT int32
	var E, aU, d, F, W, X, G, Y, Z, aa, i, ab, ac, H, ad, I int32
	var ae, J, af, aV, j, ag, K, aW, L, ah, aX, ai, aY, aZ, e, a0 int32
	var aj, ak, a1, a2, a3, c, a4, al, a5, k, am, an, l, ao, ap, aq int32
	var ar, n, as, at, a6, o, au, a7, av, a8, a9, aw, p, ba, bb, bc int32
	var q, ax, ay, r, az, aA, s, aB, aC, t, aD, aE, u, aF, aG, aH int32
	var f int32
	var aI, bd, be, bf int64
	_, _, _ = a0, a3, bc
	v = 0
	aJ = m.G0
	b = aJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	w = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == v {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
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
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27635
	a0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	aj = e + 6745
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto A
	}
	ak = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, e+124861, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	Fn1615(m, aH+92435, 427, aH+1428)
	a = m.M
	f = 0
c:
	m.G0 = b + 128
	return f
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27635
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, p+124861, b+32)
	a = m.M
	goto d
a:
	a4 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < al {
		goto C
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = al + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	a6 = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		f = a6
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = m.G5
	if 1073741823 < au {
		f = a7
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	a8 = m.G5
	if av != 0 {
		f = a8
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a9 = m.G5
	f = a9
	goto c
l:
	d = 1
	switch l2 + -2 {
	case 0:
		ac = d
		H = v
		ad = d
		goto t
	case 1:
		Z = d
		aa = d
		goto u
	case 2:
		X = d
		goto v
	case 3:
		goto D
	default:
		goto x
	}
m:
	aK = m.G1
	aL = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, x, aK+94045)
	a = m.M
	if aL < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		h = S
		goto E
	}
	aM = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[13])))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	h = g
E:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN != 0 {
		goto G
	}
	aO = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[13])))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
G:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aP != 0 {
		goto I
	}
	aQ = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < V {
		goto J
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = V + 1
J:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
I:
	if 1 < uint32(l2) {
		c = h
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT == 0 {
		aw = l2
		goto r
	}
	E = l2 + 1
	if E == 2 {
		c = h
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aU == 0 {
		aw = E
		goto r
	}
	c = h
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto p
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	goto q
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if H != 0 {
		K = H
		goto R
	}
	aV = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[13])))
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	K = j
R:
	if ad == 0 {
		goto T
	}
	aW = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[13])))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
T:
	if ac == 0 {
		c = K
		goto a
	}
	aX = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ai {
		goto V
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ai + 1
V:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	c = K
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	ac = Z
	H = i
	ad = aa
	goto t
v:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	Z = X
	aa = 0
	goto u
D:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	X = 0
	goto v
y:
	aj = e + 7219
	goto z
A:
	ak = 2
	goto B
}
func Fn2056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aF, b, O, o, P, x, Q, y, R, z, S, aG, aH, A, T int32
	var B, U, C, V, p, aI, aJ, aK, aL, aM, W, X, D, E, aN, F int32
	var G, h, i, aO, aP, aQ, aR, Y, j, d, Z, aS, aT, aU, c, aa int32
	var ab, aV, ac, ad, ae, af, ag, aW, H, aX, k, ah, ai, aY, aZ, a0 int32
	var aj, ak, e, al, q, am, a1, a2, an, I, ao, a3, J, ap, g, aq int32
	var K, a4, r, L, ar, f, s, as, at, au, av, aw, ax, l, t, a5 int32
	var a6, a7, u, ay, az, v, aA, aB, w, aC, aD, aE, n int32
	var a8, a9 int64
	_, _ = aK, a7
	N = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == N {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 11873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+124861, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aE = m.G1
	Fn1998(m, aE+11648, 64, aE+2914)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+124861, b+32)
	a = m.M
	goto c
y:
	l = i + 2
	goto b
z:
	l = i + 3
	goto b
A:
	l = l2 + E
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
B:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if c == 0 {
		goto C
	}
	aV = m.G5
	if c != aV {
		goto D
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		f = ac
		goto g
	}
	ae = m.G5
	af = ad + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	r = ae
	L = af
E:
	if 1073741823 < L {
		f = r
		goto g
	}
	ar = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		f = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = r
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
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
	if j == 0 {
		n = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		n = f
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = f
	goto e
r:
	W = 3
	X = l2 & W
	if X == W {
		G = l2
		goto F
	}
	D = b + 80 + l2<<2
	E = 0
G:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN == 0 {
		goto A
	}
	F = E + 1
	if X^F != 3 {
		D = D + 4
		E = F
		goto G
	}
	G = l2 + F
F:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + G<<2
	i = G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		l = i
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto I
	}
	l = i + 1
	goto b
v:
	aL = m.G1
	aM = Fn2049(m, l3, P, b+64, b+80, l2, o, aL+11873)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto r
m:
	if l2 != 3 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aG = m.G1
	aH = Fn2049(m, l3, P, b+64, b+80, l2, o, aG+11873)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto r
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto n
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto o
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto z
	}
	Y = i + 4
	if Y != 3 {
		h = h + 16
		i = Y
		goto H
	}
	goto f
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = K
	L = a4
	goto E
a:
	aq = m.G1
	Fn1998(m, aq+11648, g, aq+2914)
	a = m.M
	K = 0
	goto k
l:
	al = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == -1 {
		goto P
	}
	if 1073741823 < q {
		goto s
	}
	am = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if a2&16 != 0 {
		goto t
	}
	an = m.Env.PySequence_List(m, c)
	a = m.M
	if an != 0 {
		K = an
		goto k
	}
	g = 77
	goto a
C:
	ak = m.G1
	Fn1998(m, ak+11648, 73, ak+2914)
	a = m.M
	f = 0
	goto g
D:
	ag = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[17])))
	H = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aW, H, aX)
	a = m.M
	if k == 0 {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		e = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	e = k
	goto l
Q:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto u
	}
	aY = m.G22
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ai, aZ)
	a = m.M
	if a0 != 0 {
		goto R
	}
	g = 76
	goto a
u:
	aj = Fn2000(m, H)
	a = m.M
	if aj != 0 {
		e = aj
		goto l
	}
	g = 76
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
P:
	J = 76
	if 1073741823 < q {
		g = J
		goto a
	}
	ap = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		g = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = J
	goto a
t:
	I = m.Env.PyList_New(m, int32(1))
	a = m.M
	if I == 0 {
		g = 78
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c
	K = I
	goto k
}
func Fn2551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aH, b, u, v, w, I, x, J, y, K, z, L, A, N, aI int32
	var aJ, O, aK, P, aL, Q, g, aM, aN, R, aO, aP, aQ, aR, S, aS int32
	var aT, aU, B, aV, d, C, T, U, D, V, W, X, h, Y, Z, E int32
	var aa, F, ab, G, ac, aW, ad, aX, ae, H, aY, af, aZ, a0, a1, ag int32
	var a2, a3, e, a4, ah, ai, a5, a6, a7, c, a8, aj, a9, i, ak, al int32
	var j, am, an, ao, ap, k, aq, ar, ba, l, as, bb, at, bc, bd, au int32
	var n, be, bf, bg, o, av, aw, p, ax, ay, q, az, aA, r, aB, aC int32
	var s, aD, aE, aF, f int32
	var aG, bh, bi, bj int64
	_, _, _ = a4, a7, bg
	t = 0
	aH = m.G0
	b = aH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	u = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == t {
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
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 47713
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27635
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ah = e + 6745
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto A
	}
	ai = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, e+124861, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aF = m.G1
	Fn2451(m, aF+47683, 171, aF+3214)
	a = m.M
	f = 0
c:
	m.G0 = b + 128
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 47713
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, n+124861, b+32)
	a = m.M
	goto d
a:
	a8 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aj {
		goto C
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aj + 1
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ba = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		f = ba
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = m.G5
	if 1073741823 < as {
		f = bb
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	bc = m.G5
	if at != 0 {
		f = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bd = m.G5
	f = bd
	goto c
l:
	d = 1
	switch l2 + -2 {
	case 0:
		Z = d
		E = t
		aa = d
		goto t
	case 1:
		W = d
		X = d
		goto u
	case 2:
		U = d
		goto v
	case 3:
		goto D
	default:
		goto x
	}
m:
	aI = m.G1
	aJ = Fn2537(m, l3, l1+l2<<2, b+64, b+96, l2, v, aI+47713)
	a = m.M
	if aJ < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto E
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
F:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		goto I
	}
	aR = m.G17
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < S {
		goto J
	}
	aS = m.G17
	*(*int32)(unsafe.Add(a, uint32(aS))) = S + 1
J:
	aT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
I:
	if 1 < uint32(l2) {
		c = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aU == 0 {
		au = l2
		goto r
	}
	B = l2 + 1
	if B == 2 {
		c = g
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aV == 0 {
		au = B
		goto r
	}
	c = g
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto p
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto q
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if E != 0 {
		H = E
		goto R
	}
	aW = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ad {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	H = ae
R:
	if aa == 0 {
		goto T
	}
	aY = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < af {
		goto U
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = af + 1
U:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
T:
	if Z == 0 {
		c = H
		goto a
	}
	a1 = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ag {
		goto V
	}
	a2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag + 1
V:
	a3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	c = H
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	Z = W
	E = h
	aa = X
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	W = U
	X = 0
	goto u
D:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	U = 0
	goto v
y:
	ah = e + 7219
	goto z
A:
	ai = 2
	goto B
}
func Fn3442(m *base.Module) int32 {
	a := m.M
	var ax, b, r, ay, s, t, u, az, v, w, x, y, z, aA, A, B int32
	var aB, C, D, E, aC, F, G, aD, H, I, J, aE, K, h, aF, aG int32
	var L, i, aH, aI, N, j, aJ, O, d, aK, aL, aM, aN, P, Q, aO int32
	var R, k, aP, aQ, S, T, aR, U, e, aS, aT, aU, aV, V, l, aW int32
	var aX, W, n, aY, aZ, X, Y, a0, Z, aa, ab, a1, ac, ad, a2, ae int32
	var f, a3, a4, a5, a6, af, c, a7, a8, a9, ba, bb, bc, bd, be, ag int32
	var g, bf, bg, bh, bi, ah, bj, bk, ai, bl, bm, aj, ak, bn, al, o int32
	var p, bo, bp, am, q, bq, an, br, bs, ao, bt, ap, bu, aq, ar, as int32
	var bv, at, au, av, aw int32
	var bw, bx, by, bz int64
	ax = m.G0
	b = ax - 32
	m.G0 = b
	r = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	s = m.G5
	t = m.Env.PySlice_New(m, s, ay, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	v = m.G5
	w = m.Env.PySlice_New(m, az, v, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	C = m.G5
	D = m.Env.PySlice_New(m, aB, C, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	H = m.G5
	I = m.Env.PySlice_New(m, H, H, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[36]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	bx = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	P = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[54]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	V = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59]))) = W
	if W == 0 {
		goto a
	}
	n = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	Z = m.G5
	aa = m.Env.PySlice_New(m, Z, a0, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[62]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[64]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[66]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	af = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = af
	if af == 0 {
		goto a
	}
	c = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be
	ag = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = ag
	if ag == 0 {
		goto a
	}
	g = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	ah = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))) = ah
	if ah == 0 {
		goto a
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = m.G1
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[83]))) = ai
	if ai == 0 {
		goto a
	}
	bl = m.G18
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = m.G1
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[84]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[86]))) = al
	if al == 0 {
		goto a
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	am = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88]))) = am
	if am == 0 {
		goto a
	}
	q = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	by = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	an = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[91]))) = an
	if an == 0 {
		goto a
	}
	br = m.G17
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = m.G1
	ao = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[92]))) = ao
	if ao == 0 {
		goto a
	}
	bt = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[94]))) = aq
	if aq == 0 {
		goto a
	}
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	at = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[96]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[98]))) = av
	if av != 0 {
		aw = 0
		goto b
	}
a:
	aw = -1
b:
	m.G0 = b + 32
	return aw
}
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, I, aJ, s, J, y, K, z, L, A, aK, aL, B, N, C int32
	var O, t, aM, aN, aO, D, aP, aQ, P, E, F, Q, aR, R, S, G int32
	var j, k, aS, aT, aU, aV, T, aW, U, d, c, aX, V, aY, aZ, W int32
	var H, a0, X, a1, Y, a2, a3, e, a4, Z, a5, aa, a6, a7, ab, ac int32
	var ad, a8, ae, a9, af, ba, bb, f, bc, ag, bd, ah, be, bf, ai, aj int32
	var ak, bg, al, bh, am, bi, bj, g, bk, an, bl, ao, bm, bn, ap, aq int32
	var ar, as, at, au, l, n, av, aw, h, ax, ay, o, p, az, aA, i int32
	var u, aB, aC, q, v, bo, bp, bq, w, aD, aE, x, aF, aG, aH, r int32
	var br int64
	_, _ = aO, bq
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	br = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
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
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+124861, b)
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
	Fn3457(m, aH+88321, 57, aH+4472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27635
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+124861, b+32)
	a = m.M
	goto c
t:
	q = j + 2
	goto b
u:
	q = j + 3
	goto b
f:
	aW = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[67])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if V == 0 {
		goto v
	}
	aY = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, d)
	a = m.M
	W = aY
w:
	H = 0
	if H <= W {
		goto x
	}
	h = 58
a:
	ax = m.G1
	Fn3457(m, ax+88321, h, ax+4472)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		i = H
		goto h
	}
	o = H
	p = ay
k:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		i = o
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		i = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		r = i
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		r = i
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = i
	goto e
l:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto y
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
z:
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR == 0 {
		q = E
		goto b
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto z
	}
	G = R
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = G
	k = b + 72 + G<<2
A:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if aS == 0 {
		q = j
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aT != 0 {
		goto B
	}
	q = j + 1
	goto b
q:
	D = 0
	aP = m.G1
	aQ = Fn3584(m, l3, J, b+56, D, b+72, l2, s, aP+94045, D)
	a = m.M
	if aQ < D {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aK = m.G1
	aL = Fn3584(m, l3, J, b+56, A, b+72, l2, s, aK+94045, A)
	a = m.M
	if aL < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
B:
	aU = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aU == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aV == 0 {
		goto u
	}
	T = j + 4
	if T != 2 {
		j = T
		k = k + 16
		goto A
	}
	goto f
v:
	aZ = m.Env.PyObject_SetAttr(m, c, U, d)
	a = m.M
	W = aZ
	goto w
x:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[101])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto G
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = a2
H:
	if e != 0 {
		goto I
	}
	h = 59
	goto a
G:
	a3 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = a3
	goto H
I:
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[68])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if aa == 0 {
		goto J
	}
	a6 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, e)
	a = m.M
	ab = a6
K:
	if 0 <= ab {
		goto L
	}
	l = e
	n = 59
m:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		h = n
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
	goto a
J:
	a7 = m.Env.PyObject_SetAttr(m, c, Z, e)
	a = m.M
	ab = a7
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	a8 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[102])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if af == 0 {
		goto M
	}
	ba = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	f = ba
N:
	if f != 0 {
		goto O
	}
	h = 60
	goto a
M:
	bb = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	f = bb
	goto N
O:
	bc = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[69])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if ah == 0 {
		goto P
	}
	be = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, f)
	a = m.M
	ai = be
Q:
	if 0 <= ai {
		goto R
	}
	l = f
	n = 60
	goto m
P:
	bf = m.Env.PyObject_SetAttr(m, c, ag, f)
	a = m.M
	ai = bf
	goto Q
R:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[70])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto S
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	g = bi
T:
	if g != 0 {
		goto U
	}
	h = 61
	goto a
S:
	bj = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	g = bj
	goto T
U:
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[70])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if ao == 0 {
		goto V
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, g)
	a = m.M
	ap = bm
W:
	if 0 <= ap {
		goto X
	}
	l = g
	n = 61
	goto m
V:
	bn = m.Env.PyObject_SetAttr(m, c, an, g)
	a = m.M
	ap = bn
	goto W
X:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		o = as
		p = c
		goto k
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	o = au
	p = c
	goto k
}
func Fn3662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aQ, b, aR, F, G, N, H, aS, aT, l, u, aU, aV, aW, v int32
	var O, c, aX, P, aY, Q, aZ, w, a0, a1, a2, R, S, a3, f, x int32
	var T, a4, a5, a6, a7, U, V, W, X, Y, a8, Z, a9, aa, ba, bb int32
	var g, bc, bd, be, bf, ab, ac, ad, ae, af, bg, ag, bh, ah, bi, bj int32
	var j, n, bk, ai, bl, aj, bm, bn, o, I, ak, al, am, an, h, bo int32
	var ao, bp, ap, bq, br, d, bs, bt, aq, ar, as, bu, J, y, at, k int32
	var z, au, av, aw, ax, bv, ay, bw, az, bx, by, e, aA, bz, bA, aB int32
	var aC, aD, bB, aE, K, aF, aG, aH, aI, A, B, C, D, aJ, aK, aL int32
	var p, q, r, s, aM, i, E, aN, aO, aP, t int32
	var bC int64
	_, _ = aW, a2
	L = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	aR = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == L {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 14477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125320
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+124861, b)
	a = m.M
a:
	aP = m.G1
	Fn3457(m, aP+14426, 375, aP+4472)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
k:
	x = 379
	T = 0
	if f == T {
		D = x
		goto d
	}
	a4 = m.G18
	if f == a4 {
		goto l
	}
	a5 = m.G17
	if f == a5 {
		goto l
	}
	a6 = m.G5
	if f != a6 {
		goto z
	}
l:
	a7 = m.G18
	W = base.B2i32(f == a7)
A:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if W != 0 {
		goto B
	}
	a8 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[102])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if aa == 0 {
		goto C
	}
	ba = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	g = ba
D:
	if g == 0 {
		D = x
		goto d
	}
	bc = m.G18
	if g == bc {
		goto n
	}
	bd = m.G17
	if g == bd {
		goto n
	}
	be = m.G5
	if g != be {
		goto E
	}
n:
	bf = m.G18
	ad = base.B2i32(g == bf)
F:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if ad == 0 {
		goto G
	}
B:
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[101])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto H
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	j = bi
I:
	n = 380
	if j == 0 {
		D = n
		goto d
	}
	bk = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[102])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aj == 0 {
		goto J
	}
	bm = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = bm
K:
	if o != 0 {
		goto L
	}
	A = 0
	B = j
	C = n
f:
	p = A
	q = B
	r = 0
	s = C
e:
	Fn3438(m, q)
	a = m.M
	Fn3438(m, p)
	a = m.M
	Fn3438(m, r)
	a = m.M
	aM = m.G1
	Fn3457(m, aM+14426, s, aM+4472)
	a = m.M
	i = T
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = i
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		t = i
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		t = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = i
	goto c
M:
	a3 = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = a3
	goto k
N:
	if l == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
g:
	aX = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[101])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Q == 0 {
		goto M
	}
	aZ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = aZ
	goto k
i:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	c = v
	goto g
j:
	H = 0
	aS = m.G1
	aT = Fn3584(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aS+14477, H)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT < H {
		goto N
	}
	if l2 != 0 {
		c = l
		goto g
	}
	if l != 0 {
		c = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 14477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+124861, b+32)
	a = m.M
	goto a
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto j
p:
	aL = 0
	p = aJ
	q = aL
	r = aL
	s = aK
	goto e
d:
	aJ = 0
	aK = D
	goto p
z:
	U = 0
	V = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if V < U {
		A = U
		B = f
		C = x
		goto f
	}
	W = V
	goto A
q:
	aI = 0
	p = aI
	q = aI
	r = aG
	s = aH
	goto e
G:
	bv = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[70])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if az == 0 {
		goto Q
	}
	bx = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	e = bx
R:
	aA = 382
	if e == 0 {
		D = aA
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G13
	if bz != bA {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB <= 1073741823 {
		goto T
	}
	i = e
	goto b
C:
	bb = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	g = bb
	goto D
E:
	ab = 0
	ac = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ab <= ac {
		ad = ac
		goto F
	}
	p = 0
	q = g
	r = ab
	s = x
	goto e
H:
	bj = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	j = bj
	goto I
J:
	bn = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = bn
	goto K
L:
	I = Fn3648(m, j, o)
	a = m.M
	if I == 0 {
		A = o
		B = j
		C = n
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		aG = I
		aH = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	bo = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[70])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ap == 0 {
		goto U
	}
	bq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	d = bq
V:
	if d == 0 {
		aJ = h
		aK = n
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G13
	if bs != bt {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq <= 1073741823 {
		goto X
	}
	k = d
h:
	z = m.Env.PyNumber_Add(m, h, k)
	a = m.M
	if z == 0 {
		A = h
		B = k
		C = n
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw <= 1073741823 {
		goto Y
	}
	i = z
	goto b
U:
	br = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	d = br
	goto V
u:
	if 1073741823 < J {
		k = y
		goto h
	}
	at = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		k = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = y
	goto h
W:
	as = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if as != 0 {
		goto Z
	}
	p = h
	q = 0
	r = d
	s = n
	goto e
X:
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	J = ar
	y = d
	goto u
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	J = bu
	y = as
	goto u
Y:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		i = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = z
	goto b
Q:
	by = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	e = by
	goto R
v:
	if 1073741823 < K {
		goto w
	}
	aF = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	i = aE
	goto b
S:
	aD = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if aD == 0 {
		aG = e
		aH = aA
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = aD
	K = bB
	goto v
T:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	aE = e
	K = aC
	goto v
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aP, b, N, B, C, O, D, P, E, aQ, aR, Q, aS, R, aT int32
	var S, n, aU, F, aV, G, T, H, U, aW, V, aX, W, o, aY, aZ int32
	var a0, p, X, a1, a2, a3, I, a4, i, Y, Z, a5, a6, a7, aa, d int32
	var a8, ab, a9, ac, ba, bb, f, q, ad, bc, bd, j, k, ae, af, J int32
	var K, ag, ah, c, e, r, s, be, g, ai, t, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, h, u, aB int32
	var aC, v, aD, aE, w, aF, aG, aH, x, bf, bg, bh, y, aI, aJ, z int32
	var aK, aL, A, aM, aN, aO, l int32
	var bi, bj int64
	_, _ = a0, bh
	L = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	N = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	if l3 == L {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+124861, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aO = m.G1
	Fn3457(m, aO+69046, 1226, aO+4472)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 69059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27635
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+124861, b+32)
	a = m.M
	goto e
d:
	X = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[106])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[107])))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, I, a4)
	a = m.M
	if i == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
q:
	a8 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[108])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ac == 0 {
		goto A
	}
	ba = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	f = ba
B:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < q {
		goto r
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = m.G12
	if bc == bd {
		goto D
	}
	c = 0
	e = f
	r = b + 80 | 4
	s = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	be = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[36])))
	if g == 0 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
F:
	t = m.Env.PyObject_Vectorcall(m, e, r, s, g)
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
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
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
	if t == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		h = ar
		goto v
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	h = at
v:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		l = h
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		l = h
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = h
	goto c
m:
	if l2 != 2 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	aW = m.G18
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < V {
		goto I
	}
	aX = m.G18
	*(*int32)(unsafe.Add(a, uint32(aX))) = V + 1
I:
	W = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	p = W
	goto d
n:
	E = 0
	aQ = m.G1
	aR = Fn3584(m, l3, l1+l2<<2, b+80, E, b+64, l2, B, aQ+69059, E)
	a = m.M
	if aR < E {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q != 0 {
		n = Q
		goto J
	}
	aS = m.G18
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < R {
		goto K
	}
	aT = m.G18
	*(*int32)(unsafe.Add(a, uint32(aT))) = R + 1
K:
	S = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	n = S
J:
	if 1 < uint32(l2) {
		p = n
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aU == 0 {
		aH = l2
		goto p
	}
	F = l2 + 1
	if F == 2 {
		p = n
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+64+F<<2)))
	if aV == 0 {
		aH = F
		goto p
	}
	p = n
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	goto n
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto o
a:
	aA = m.G1
	Fn3457(m, aA+69046, 1230, aA+4472)
	a = m.M
	h = 0
	goto v
z:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, Z, a6)
	a = m.M
	if a7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn3476(m, I)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto q
A:
	bb = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	f = bb
	goto B
w:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
C:
	if 1073741823 < q {
		goto a
	}
	ay = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto a
	}
	az = d
	goto w
D:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
O:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
P:
	J = 3
	K = b + 80
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		c = k
		e = j
		r = K
		s = J
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		c = k
		e = j
		r = K
		s = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = k
	e = j
	r = K
	s = J
	goto h
E:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax == 0 {
		az = e
		goto w
	}
	goto a
	goto a
}
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aM, b, K, y, z, L, A, N, B, O, C, aN, aO, P, aP int32
	var Q, aQ, R, l, aR, D, aS, n, S, E, F, T, G, U, aT, V int32
	var aU, W, g, aV, X, Y, aW, aX, aY, h, Z, aZ, a0, a1, H, a2 int32
	var i, aa, ab, a3, a4, a5, ac, c, a6, ad, a7, ae, a8, a9, d, o int32
	var af, ba, bb, I, J, ag, ah, ai, aj, j, e, ak, al, am, p, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, f, q, ay, az, r, aA int32
	var aB, s, aC, aD, aE, t, bc, bd, be, u, aF, aG, v, aH, aI, w int32
	var aJ, aK, aL, k int32
	var bf, bg int64
	_, _, _ = aV, aY, be
	x = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 45932
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	X = g + 6745
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 2 {
		goto A
	}
	Y = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+124861, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aL = m.G1
	Fn3457(m, aL+45919, 1409, aL+4472)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+124861, b+32)
	a = m.M
	goto e
b:
	Z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[106])))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a1, H, a2)
	a = m.M
	if i == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		c = i
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	c = i
p:
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[111])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ae == 0 {
		goto D
	}
	a8 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	d = a8
E:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto F
	}
	if 1073741823 < o {
		goto q
	}
	af = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G12
	if ba == bb {
		goto G
	}
	j = d
	e = 0
	ak = b + 80 | 4
	al = -2147483645
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	am = 0
	p = Fn3468(m, j, ak, al, am)
	a = m.M
	if e == am {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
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
	if p == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		f = at
		goto t
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	f = av
t:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		k = f
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		k = f
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = f
	goto d
k:
	switch l2 + -2 {
	case 0:
		E = x
		goto u
	case 1:
		goto I
	default:
		goto x
	}
l:
	C = 0
	aN = m.G1
	aO = Fn3584(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+45932, C)
	a = m.M
	if aO < C {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		l = P
		goto J
	}
	aP = m.G17
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Q {
		goto K
	}
	aQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Q + 1
K:
	R = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	l = R
J:
	if 1 < uint32(l2) {
		h = l
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aR == 0 {
		aE = l2
		goto o
	}
	D = l2 + 1
	if D == 2 {
		h = l
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+64+D<<2)))
	if aS == 0 {
		aE = D
		goto o
	}
	h = l
	goto b
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto m
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto n
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if E != 0 {
		h = E
		goto b
	}
	aT = m.G17
	V = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < V {
		goto Q
	}
	aU = m.G17
	*(*int32)(unsafe.Add(a, uint32(aU))) = V + 1
Q:
	W = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	h = W
	goto b
I:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	E = n
	goto u
y:
	X = g + 7219
	goto z
A:
	Y = 2
	goto B
a:
	ax = m.G1
	Fn3457(m, ax+45919, 1414, ax+4472)
	a = m.M
	f = 0
	goto t
C:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto S
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ab, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ac = Fn3476(m, H)
	a = m.M
	if ac == 0 {
		goto a
	}
	c = ac
	goto p
D:
	a9 = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	d = a9
	goto E
F:
	if 1073741823 < o {
		goto a
	}
	aw = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
U:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	j = I
	e = J
	ak = b + 80
	al = 4
	goto H
}
func Fn4357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aE, b, aF, y, z, F, aG, aH, g, q, aI, aJ, aK, r, G int32
	var c, H, I, aL, aM, h, J, K, A, l, s, L, N, aN, aO, i int32
	var O, P, t, aP, aQ, aR, Q, R, S, aS, B, aT, n, T, U, aU int32
	var aV, aW, V, W, X, Y, e, aX, aY, C, D, Z, aa, ab, ac, o int32
	var ad, j, ae, d, af, ag, ah, ai, aZ, a0, aj, u, ak, a1, a2, a3 int32
	var al, v, am, an, a4, ao, ap, aq, ar, as, at, au, av, aw, w, ax int32
	var k, ay, az, aA, aB, f, x, aC, aD, p int32
	var a5 int64
	_, _ = aK, aR
	E = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aF = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == E {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 116260
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+124861, b)
	a = m.M
a:
	aw = m.G1
	Fn4121(m, aw+116242, 1432, aw+3506)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		p = f
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		p = f
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto c
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if i == 0 {
		f = k
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		f = k
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = k
	goto b
m:
	k = 0
	goto f
d:
	ax = m.G1
	Fn4121(m, ax+116242, w, ax+3506)
	a = m.M
	goto m
g:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = m.G12
	if aX == aY {
		goto A
	}
	o = e
	ad = b + 60
	j = 0
	ae = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	d = Fn4130(m, o, ad, ae)
	a = m.M
	if j == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if d != 0 {
		goto C
	}
	w = 1435
	goto d
D:
	Y = m.G1
	Fn4121(m, Y+116242, 1433, Y+3506)
	a = m.M
	f = 0
	goto b
E:
	if 1073741823 < s {
		goto o
	}
	W = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	X = m.G1
	Fn4121(m, X+116242, 1433, X+3506)
	a = m.M
	f = 0
	goto b
F:
	S = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[115])))
	B = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[116])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if n == 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		e = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	e = n
	goto g
H:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
I:
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if h == 0 {
		goto D
	}
	A = 0
	l = Fn4131(m, h, A, A)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == A {
		goto E
	}
	if 1073741823 < s {
		goto q
	}
	L = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto r
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if i != 0 {
		goto F
	}
	w = 1434
	goto d
j:
	if l2 != 1 {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto i
k:
	aG = m.G1
	aH = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, y, aG+116260)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto H
	}
	if l2 != 0 {
		c = g
		goto i
	}
	if g != 0 {
		c = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 116260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125320
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124861, b+32)
	a = m.M
	goto a
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto k
G:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto s
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, U, aV)
	a = m.M
	if aW != 0 {
		goto M
	}
	w = 1435
	goto d
s:
	V = Fn4134(m, B)
	a = m.M
	if V != 0 {
		e = V
		goto g
	}
	w = 1435
	goto d
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
A:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	o = C
	ad = b + 56
	j = D
	ae = 2
	goto B
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G14
	if aZ != a0 {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj <= u {
		goto u
	}
	if u <= aj>>1 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a1+u<<2))) = d
e:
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
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		k = at
		goto f
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	k = av
	goto f
w:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aq = m.G1
	Fn4121(m, aq+116242, 1435, aq+3506)
	a = m.M
	goto m
u:
	a4 = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= a4 {
		goto e
	}
	goto w
P:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = 0
	v = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), al)
	a = m.M
	if v == al {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
}
func Fn6002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, N, aK, q, O, A, P, B, Q, aL, aM, C, R, D, S int32
	var r, aN, aO, aP, aQ, aR, T, E, F, U, aS, V, W, G, i, j int32
	var aT, aU, aV, aW, X, aX, c, Y, k, aY, aZ, l, n, Z, aa, H int32
	var I, ab, ac, g, f, s, t, e, ad, ae, af, ag, ah, a0, a1, d int32
	var ai, aj, ak, al, a2, a3, u, am, an, ao, ap, aq, ar, as, a4, a5 int32
	var a6, J, at, au, o, av, a7, K, L, aw, v, ax, ay, az, h, aA int32
	var aB, aC, aD, p, w, a8, a9, ba, x, aE, aF, y, aG, aH, aI, z int32
	var bb int64
	_, _, _ = aP, a6, ba
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	N = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 79427
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 27635
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+124861, b+16)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aI = m.G1
	Fn5700(m, aI+79290, 598, aI+3818)
	a = m.M
	z = 0
h:
	m.G0 = b + 96
	return z
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 79427
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124861, b+48)
	a = m.M
	goto b
w:
	p = i + 2
	goto a
x:
	p = i + 3
	goto a
d:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
y:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G12
	if aY == aZ {
		goto z
	}
	g = c
	f = 0
	s = b + 76
	t = -2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	e = Fn5687(m, g, s, t)
	a = m.M
	if f == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if e == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, a1, b+72, int32(-2147483646), int32(0))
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
	if d != 0 {
		goto C
	}
	o = 600
e:
	av = m.G1
	Fn5700(m, av+79290, o, av+3818)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	K = 0
	L = a7
D:
	if 1073741823 < L {
		goto p
	}
	aw = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if d == 0 {
		h = K
		goto f
	}
	v = K
E:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		h = v
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		h = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = v
f:
	if k == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		z = h
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		z = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = h
	goto h
q:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto F
	}
	E = l2
	F = b + 88 + l2<<2
	U = T
G:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		p = E
		goto a
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto G
	}
	G = V
F:
	if uint32(l2+1) < 3 {
		goto d
	}
	i = G
	j = b + 88 + G<<2
H:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if aT == 0 {
		p = i
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aU != 0 {
		goto I
	}
	p = i + 1
	goto a
t:
	aQ = m.G1
	aR = Fn5903(m, l3, O, b+72, b+88, l2, q, aQ+79427)
	a = m.M
	if aR < 0 {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	aL = m.G1
	aM = Fn5903(m, l3, O, b+72, b+88, l2, q, aL+79427)
	a = m.M
	if aM < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto q
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	goto m
I:
	aV = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aW == 0 {
		goto x
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto H
	}
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
O:
	H = 2
	I = b + 72
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		g = l
		f = n
		s = I
		t = H
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		g = l
		f = n
		s = I
		t = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	f = n
	s = I
	t = H
	goto i
A:
	az = m.G1
	Fn5700(m, az+79290, 599, az+3818)
	a = m.M
	h = 0
	goto f
C:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
P:
	al = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if al == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	u = m.Env.PyObject_VectorcallMethod(m, a3, b+72, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if u != 0 {
		goto R
	}
	o = 601
	goto e
Q:
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 23950
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, as+62705, b)
	a = m.M
	J = 601
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		o = J
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		o = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = J
	goto e
R:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(aq <= 1073741823) {
		v = e
		goto E
	}
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	K = e
	L = ar
	goto D
}
func Fn6026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, J, aN, p, K, x, L, y, N, aO, aP, z, O, A, P int32
	var q, aQ, aR, aS, aT, aU, Q, B, C, R, aV, S, T, D, f, g int32
	var aW, aX, aY, aZ, U, V, a0, a1, E, a2, j, W, X, a3, a4, a5 int32
	var Y, c, a6, F, r, a7, a8, a9, Z, e, aa, ba, bb, bc, ab, k int32
	var h, ac, ad, ae, af, ag, ah, ai, aj, bd, be, G, H, ak, al, am int32
	var an, l, i, ao, ap, n, aq, ar, as, at, au, av, aw, I, ax, ay int32
	var az, aA, aB, d, aC, s, aD, aE, t, aF, aG, o, u, bf, bg, bh int32
	var v, aH, aI, w, aJ, aK, aL int32
	var bi int64
	_, _ = aS, bh
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	J = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	bi = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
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
	K = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 83180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+124861, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aL = m.G1
	Fn5700(m, aL+83129, 790, aL+3818)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 83180
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+124861, b+32)
	a = m.M
	goto c
y:
	o = f + 2
	goto b
z:
	o = f + 3
	goto b
f:
	V = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[124])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[125])))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a1, E, a2)
	a = m.M
	if j == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		c = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	c = j
l:
	a6 = m.G1
	F = 0
	r = m.Env.PyObject_Repr(m, a0)
	a = m.M
	if r == F {
		h = F
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[126])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a9 = m.G27
	if a8 == a9 {
		e = r
		goto B
	}
	Z = Fn6024(m, r, a7)
	a = m.M
	if Z == 0 {
		h = F
		goto m
	}
	e = Z
B:
	aa = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = Fn5912(m, b+80, 3, bc+468, ab<<25>>31+int32(uint32(ab)>>2)&7)
	a = m.M
	if k != 0 {
		goto C
	}
	h = e
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ae = 792
	if h == 0 {
		d = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		d = ae
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 792
	if ag == 0 {
		aA = ah
		aB = h
		goto o
	}
	d = ah
a:
	aC = m.G1
	Fn5700(m, aC+83129, d, aC+3818)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		D = l2
		goto D
	}
	B = l2
	C = b + 64 + l2<<2
	R = Q
E:
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if aV == 0 {
		o = B
		goto b
	}
	S = B + 1
	T = R + -1
	if T != 0 {
		B = S
		C = C + 4
		R = T
		goto E
	}
	D = S
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = D
	g = b + 64 + D<<2
F:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW == 0 {
		o = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aX != 0 {
		goto G
	}
	o = f + 1
	goto b
v:
	aT = m.G1
	aU = Fn5903(m, l3, K, b+80, b+64, l2, p, aT+83180)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aO = m.G1
	aP = Fn5903(m, l3, K, b+80, b+64, l2, p, aO+83180)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto k
G:
	aY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aZ == 0 {
		goto z
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto F
	}
	goto f
A:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, X, a4)
	a = m.M
	if a5 != 0 {
		goto L
	}
	d = 791
	goto a
q:
	Y = Fn5703(m, E)
	a = m.M
	if Y != 0 {
		c = Y
		goto l
	}
	d = 791
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
o:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aA
	goto a
C:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G12
	if bd == be {
		goto M
	}
	l = c
	i = 0
	ao = b + 76
	ap = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	n = Fn5687(m, l, ao, ap)
	a = m.M
	if i == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	aw = 791
	if n == 0 {
		d = aw
		goto a
	}
	I = 0
	Fn5735(m, n, I, I, I)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		d = aw
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	az = 791
	if ay != 0 {
		d = az
		goto a
	}
	aA = az
	aB = n
	goto o
M:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
O:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
P:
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
	l = G
	i = H
	ao = b + 72
	ap = 2
	goto N
}
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, N, aQ, q, O, z, P, A, Q, B, aR, aS, C, R, D int32
	var S, r, aT, aU, aV, E, aW, aX, T, F, G, U, aY, V, W, H int32
	var g, h, aZ, a0, a1, a2, X, a3, i, Y, a4, Z, a5, aa, a6, a7 int32
	var a8, a9, ab, ac, ba, I, bb, l, ad, ae, bc, bd, be, af, c, bf int32
	var ag, bg, ah, bh, bi, d, s, ai, bj, bk, J, K, aj, ak, al, am int32
	var n, an, j, ao, ap, e, aq, ar, as, at, L, bl, au, bm, av, bn int32
	var bo, aw, t, ax, ay, az, aA, aB, aC, aD, aE, f, aF, k, u, aG int32
	var aH, v, aI, aJ, o, w, bp, bq, br, x, aK, aL, y, aM, aN, aO int32
	var p int32
	var bs int64
	_, _ = aV, br
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bs = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+124861, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aO = m.G1
	Fn6546(m, aO+92966, 762, aO+2985)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+124861, b+32)
	a = m.M
	goto c
x:
	o = g + 2
	goto b
y:
	o = g + 3
	goto b
f:
	a3 = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a3 != Y {
		goto z
	}
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[131])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if aa == 0 {
		goto A
	}
	a6 = m.G5
	a7 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, i, Z, a6)
	a = m.M
	ab = a7
B:
	if 0 <= ab {
		goto g
	}
	f = 766
a:
	aF = m.G1
	Fn6546(m, aF+92966, f, aF+2985)
	a = m.M
	k = 0
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = k
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		p = k
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		p = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		H = l2
		goto C
	}
	F = l2
	G = b + 72 + l2<<2
	U = T
D:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if aY == 0 {
		o = F
		goto b
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		F = V
		G = G + 4
		U = W
		goto D
	}
	H = V
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 72 + H<<2
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aZ == 0 {
		o = g
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a0 != 0 {
		goto F
	}
	o = g + 1
	goto b
u:
	E = 0
	aW = m.G1
	aX = Fn6648(m, l3, O, b+56, E, b+72, l2, q, aW+94045, E)
	a = m.M
	if aX < E {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aR = m.G1
	aS = Fn6648(m, l3, O, b+56, B, b+72, l2, q, aR+94045, B)
	a = m.M
	if aS < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a2 == 0 {
		goto y
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto E
	}
	goto f
j:
	f = 768
	goto a
p:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto j
K:
	aC = 768
	if 1073741823 < s {
		f = aC
		goto a
	}
	aD = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		f = aC
		goto a
	}
	aE = c
	goto p
L:
	if 1073741823 < t {
		f = L
		goto a
	}
	aB = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB == 0 {
		aE = e
		goto p
	}
	f = L
	goto a
g:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		k = ay
		goto n
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	k = aA
	goto n
z:
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[132])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[133])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if l == 0 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		c = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	c = l
q:
	bf = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[134])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ah == 0 {
		goto N
	}
	bh = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = bh
O:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto K
	}
	if 1073741823 < s {
		goto r
	}
	ai = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G12
	if bj == bk {
		goto P
	}
	n = d
	an = b + 60
	j = 0
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ap = 0
	e = Fn6537(m, n, an, ao, ap)
	a = m.M
	if j == ap {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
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
	L = 768
	if e == 0 {
		f = L
		goto a
	}
	bl = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[131])))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if av == 0 {
		goto R
	}
	bn = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, i, au, e)
	a = m.M
	aw = bn
S:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw < 0 {
		goto L
	}
	if 1073741823 < t {
		goto g
	}
	ax = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
A:
	a8 = m.G5
	a9 = m.Env.PyObject_SetAttr(m, i, Z, a8)
	a = m.M
	ab = a9
	goto B
M:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto T
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ae, bd)
	a = m.M
	if be == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	af = Fn6549(m, I)
	a = m.M
	if af == 0 {
		goto j
	}
	c = af
	goto q
N:
	bi = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = bi
	goto O
P:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
U:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
V:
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
	n = J
	an = b + 56
	j = K
	ao = 2
	goto Q
R:
	bo = m.Env.PyObject_SetAttr(m, i, au, e)
	a = m.M
	aw = bo
	goto S
}
func Fn7004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, Q, aJ, q, R, B, S, C, T, aK, U, aL, D, V, E int32
	var W, r, aM, aN, aO, aP, X, aQ, Y, F, G, Z, aR, aa, ab, H int32
	var g, h, aS, aT, aU, aV, ac, aW, ad, ae, I, aX, af, aY, aZ, c int32
	var i, J, a0, ag, ah, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var s, ai, bc, K, t, aj, e, bd, be, L, d, N, bf, ak, al, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, u, br, v, O, am, f int32
	var P, bs, bt, bu, an, bv, bw, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, j, k, l, ay, n, w, az, aA, x, aB, aC, o, y, bx, by int32
	var bz, z, aD, aE, A, aF, aG, aH, p int32
	var bA int64
	_, _ = aO, bz
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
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
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 101016
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+124861, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aH = m.G1
	Fn6885(m, aH+100976, 54, aH+2570)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 101016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+124861, b+32)
	a = m.M
	goto b
w:
	o = g + 2
	goto a
x:
	o = g + 3
	goto a
e:
	aW = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[137])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if af == 0 {
		goto y
	}
	aY = m.T0[af].(func(*base.Module, int32, int32) int32)(m, I, ad)
	a = m.M
	c = aY
z:
	i = 0
	if c == i {
		j = i
		k = i
		l = i
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G27
	if J != a0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 1073741823 {
		goto B
	}
	e = c
h:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	d = Fn6891(m, be, b+68, -2147483647)
	a = m.M
	if d != 0 {
		goto C
	}
	j = 0
	k = e
	l = L
f:
	Fn6864(m, l)
	a = m.M
	Fn6864(m, k)
	a = m.M
	Fn6864(m, j)
	a = m.M
	ay = m.G1
	Fn6885(m, ay+100976, 57, ay+2570)
	a = m.M
	n = i
D:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = n
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		p = n
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		p = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = n
	goto d
m:
	Y = (2 - l2) & 3
	if Y == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 56 + l2<<2
	Z = Y
F:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if aR == 0 {
		o = F
		goto a
	}
	aa = F + 1
	ab = Z + -1
	if ab != 0 {
		F = aa
		G = G + 4
		Z = ab
		goto F
	}
	H = aa
E:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = H
	h = b + 56 + H<<2
G:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		o = g
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto H
	}
	o = g + 1
	goto a
t:
	aP = m.G1
	X = 0
	aQ = Fn6991(m, l3, R, b+64, b+56, l2, q, aP+101016, X)
	a = m.M
	if aQ < X {
		goto b
	}
	goto m
k:
	if l2 != 2 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto e
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aK = m.G1
	U = 0
	aL = Fn6991(m, l3, R, b+64, b+56, l2, q, aK+101016, U)
	a = m.M
	if aL < U {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
H:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto x
	}
	ac = g + 4
	if ac != 2 {
		g = ac
		h = h + 16
		goto G
	}
	goto e
y:
	aZ = m.Env.PyObject_GetAttr(m, I, ad)
	a = m.M
	c = aZ
	goto z
n:
	if 1073741823 < K {
		e = t
		goto h
	}
	aj = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		e = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = t
	goto h
A:
	a1 = m.G26
	if J != a1 {
		goto M
	}
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = a4
o:
	if s != 0 {
		goto N
	}
	ai = 0
	j = ai
	k = ai
	l = c
	goto f
B:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	K = ah
	t = c
	goto n
M:
	a5 = m.G10
	if J == a5 {
		a6 = m.G10
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = a8
		goto o
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[139])))
	bb = m.Env.PyObject_Format(m, c, ba)
	a = m.M
	s = bb
	goto o
N:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bc
	t = s
	goto n
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G27
	if N != bf {
		goto O
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= 1073741823 {
		goto P
	}
	f = d
j:
	P = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = 25
	aq = 31
	ar = 2
	as = 7
	at = Fn7005(m, b+64, 5, bv+bw+24, ao<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(ao)>>(uint(ar)%32))&as|(an<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(an)>>(uint(ar)%32))&as))
	a = m.M
	if at == 0 {
		j = f
		k = e
		l = L
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	n = at
	goto D
r:
	if 1073741823 < O {
		f = v
		goto j
	}
	am = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		f = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = v
	goto j
O:
	bg = m.G26
	if N != bg {
		goto Q
	}
	bh = m.G26
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = bj
s:
	if u != 0 {
		goto R
	}
	j = 0
	k = e
	l = d
	goto f
P:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	v = d
	O = al
	goto r
Q:
	bk = m.G10
	if N == bk {
		bl = m.G10
		bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
		bn = m.T0[bm].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = bn
		goto s
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[139])))
	bq = m.Env.PyObject_Format(m, d, bp)
	a = m.M
	u = bq
	goto s
R:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	v = u
	O = br
	goto r
}
func Fn7006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, I, aM, q, J, A, K, B, L, aN, N, aO, C, O, D int32
	var P, r, aP, aQ, aR, aS, Q, aT, R, E, F, S, aU, T, U, G int32
	var i, j, aV, aW, aX, aY, V, e, d, W, X, Y, aZ, a0, c, Z int32
	var aa, ab, s, ac, a1, ad, ae, f, a2, a3, af, ag, ah, ai, g, aj int32
	var a4, k, a5, a6, a7, a8, a9, l, ak, al, am, an, ba, bb, ao, ap int32
	var aq, ar, as, n, at, au, av, aw, ax, ay, az, aA, H, aB, t, u int32
	var aC, aD, h, v, aE, aF, o, w, bc, bd, be, x, aG, aH, y, aI int32
	var aJ, aK, p int32
	var bf, z int64
	_, _, _ = aR, a2, be
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	J = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 97532
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124861, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aK = m.G1
	Fn6885(m, aK+97492, 59, aK+2570)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 97532
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+124861, b+32)
	a = m.M
	goto c
x:
	o = i + 2
	goto a
y:
	o = i + 3
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
A:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if c == 0 {
		goto g
	}
	ab = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[146])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[147])))
	if ac < 1 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a1 != 32 {
		goto n
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[147]))) = ae
	f = *(*int32)(unsafe.Add(a, uint32(ad+1014404+ae<<2)+828))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	a2 = m.Env.PyObject_Init(m, f, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
C:
	a4 = m.G2
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	l = Fn6998(m, a5, a4+3750, a6, g, a7, a8, a9)
	a = m.M
	if l == 0 {
		n = g
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao == 0 {
		goto b
	}
	t = ao
	u = e
D:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		h = t
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		h = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = h
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = h
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = h
	goto e
s:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto E
	}
	E = l2
	F = b + 72 + l2<<2
	S = R
F:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if aU == 0 {
		o = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto F
	}
	G = T
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
G:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV == 0 {
		o = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aW != 0 {
		goto H
	}
	o = i + 1
	goto a
u:
	aS = m.G1
	Q = 0
	aT = Fn6991(m, l3, J, b+56, b+72, l2, q, aS+97532, Q)
	a = m.M
	if aT < Q {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aN = m.G1
	N = 0
	aO = Fn6991(m, l3, J, b+56, b+72, l2, q, aN+97532, N)
	a = m.M
	if aO < N {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
H:
	aX = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aX == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aY == 0 {
		goto y
	}
	V = i + 4
	if V != 2 {
		i = V
		j = j + 16
		goto G
	}
	goto f
b:
	aA = m.G1
	Fn6885(m, aA+97492, 60, aA+2570)
	a = m.M
	H = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == H {
		h = H
		goto j
	}
	t = H
	u = aB
	goto D
g:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if c == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
i:
	at = m.G1
	Fn6885(m, at+35501, 60, at+2570)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+152))
	af = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if af != 0 {
		g = af
		goto B
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		n = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	n = ai
	goto i
}
func Fn7161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, c, J, aL, b, v, K, L, n, N, aM, w, aN, aO, d, O int32
	var P, aP, Q, aQ, R, aR, q, aS, aT, aU, S, aV, e, x, T, aW int32
	var o, aX, aY, y, aZ, a0, a1, a2, j, a3, a4, a5, a6, a7, z, U int32
	var V, p, W, X, Y, Z, a8, a9, k, aa, ab, ba, bb, ac, bc, ad int32
	var bd, be, g, A, bf, ae, bg, af, bh, bi, f, r, ag, ah, bj, bk int32
	var ai, aj, B, ak, al, am, an, bl, ao, bm, ap, bn, bo, C, aq, ar int32
	var as, at, au, D, av, aw, ax, ay, az, aA, h, i, aB, E, F, bp int32
	var G, H, I, aC, s, t, aD, aE, aF, l, aG, aH, aI, aJ, u int32
	_ = aU
	aK = m.G0
	c = aK - 32
	m.G0 = c
	if l3 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto g
	}
	aL = m.G1
	Fn7155(m, aL+104148, l3)
	a = m.M
h:
	S = m.G1
	Fn7104(m, S+103072, 83, S+3592)
	a = m.M
	u = 0
e:
	m.G0 = c + 32
	return u
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		u = l
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		u = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = l
	goto e
v:
	aF = m.G1
	Fn7104(m, aF+103072, 84, aF+3592)
	a = m.M
	l = 0
	goto b
j:
	x = 0
	T = 85
	if e == x {
		h = x
		i = T
		goto a
	}
	aW = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[156])))
	aX = m.G5
	if o != aX {
		goto w
	}
	aY = m.G5
	if e != aY {
		goto c
	}
	p = 1
d:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if p == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
y:
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	k = m.Env.PyObject_VectorcallMethod(m, a9, c+24, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k != 0 {
		goto z
	}
	h = 0
	i = 86
a:
	aB = m.G1
	Fn7104(m, aB+103072, i, aB+3592)
	a = m.M
	E = 0
	F = h
m:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	G = E
	H = F
	I = bp
A:
	if 1073741823 < I {
		goto n
	}
	aC = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if H == 0 {
		l = G
		goto b
	}
	s = G
	t = H
B:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		l = s
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		l = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = s
	goto b
C:
	aV = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	e = aV
	goto j
g:
	if l2 != 2 {
		goto D
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		L = v
		goto E
	}
	K = v + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = K
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		w = L
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	w = aM
F:
	if 1073741823 < w {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	d = m.Env.PyObject_VectorcallMethod(m, aO, c+24, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if d == 0 {
		goto v
	}
	aP = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[155])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if R == 0 {
		goto C
	}
	aR = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	e = aR
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 104148
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+124861, c)
	a = m.M
	goto h
p:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = az
	i = aA
	goto a
H:
	if 1073741823 < r {
		h = k
		i = A
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	ax = 88
	if aw != 0 {
		h = k
		i = ax
		goto a
	}
	ay = g
	az = k
	aA = ax
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = x
		i = T
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	D = 0
	av = 85
	if au == D {
		ay = e
		az = D
		aA = av
		goto p
	}
	h = D
	i = av
	goto a
c:
	j = m.Env.PyObject_RichCompare(m, e, o, int32(2))
	a = m.M
	if j == 0 {
		goto q
	}
	a3 = m.G18
	if j == a3 {
		goto r
	}
	a4 = m.G17
	if j == a4 {
		goto r
	}
	a5 = m.G5
	if j != a5 {
		goto I
	}
r:
	a6 = m.G18
	z = base.B2i32(j == a6)
J:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if z < 0 {
		goto q
	}
	p = z
	goto d
w:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = m.G10
	if y == aZ {
		goto c
	}
	a0 = m.G26
	if y != a0 {
		goto K
	}
	if e != o {
		goto c
	}
	p = 1
	goto d
K:
	a1 = m.G27
	if y != a1 {
		goto c
	}
	if e == o {
		p = 1
		goto d
	}
	a2 = m.Env.PyUnicode_Equal(m, e, o)
	a = m.M
	p = base.B2i32(a2 != 0)
	goto d
I:
	a7 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	z = a7
	goto J
x:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	C = 0
	aq = m.Env.PyObject_VectorcallMethod(m, bo, c+24, int32(-2147483646), C)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	if aq != 0 {
		E = aq
		F = C
		goto m
	}
	h = C
	i = 91
	goto a
z:
	ba = m.G5
	if k == ba {
		goto M
	}
	bb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[160])))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ad == 0 {
		goto N
	}
	bd = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	g = bd
O:
	A = 88
	if g == 0 {
		h = k
		i = A
		goto a
	}
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[161])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto P
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	f = bh
Q:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto H
	}
	if 1073741823 < r {
		goto u
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ai = m.Env.PyObject_VectorcallMethod(m, bk, c+24, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto f
	}
	B = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		al = B
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto f
	}
	al = ak
S:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if ai == 0 {
		h = k
		i = A
		goto a
	}
	E = ai
	F = k
	goto m
M:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = m.G5
	if an <= 1073741823 {
		goto T
	}
	s = d
	t = bl
	goto B
N:
	be = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	g = be
	goto O
P:
	bi = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	f = bi
	goto Q
T:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	bm = m.G5
	G = d
	H = bm
	I = ao
	goto A
}
func Fn8273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, K, aP, s, L, B, N, C, O, aQ, aR, D, P, E, Q int32
	var t, aS, aT, aU, aV, aW, R, F, G, S, aX, T, U, H, k, l int32
	var aY, aZ, a0, a1, V, e, c, W, a2, X, a3, Y, a4, a5, d, a6 int32
	var a7, Z, aa, f, a8, a9, u, g, ab, ac, ad, ae, ba, af, I, bb int32
	var ag, h, o, ah, p, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, n, i, ax, ay, az, aA, aB, aC, aD, J, aE, v int32
	var w, aF, aG, j, x, aH, aI, q, y, bc, bd, be, z, aJ, aK, A int32
	var aL, aM, aN, r int32
	var bf int64
	_, _ = aU, be
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 39142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+124861, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aN = m.G1
	Fn8221(m, aN+39098, 117, aN+1717)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+124861, b+32)
	a = m.M
	goto b
z:
	q = k + 2
	goto a
A:
	q = k + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
B:
	a2 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[165])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Y == 0 {
		goto C
	}
	a4 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	d = a4
D:
	if d != 0 {
		goto E
	}
	n = c
	i = 0
h:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if d == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if i == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aD = m.G1
	Fn8221(m, aD+39098, 127, aD+1717)
	a = m.M
	J = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == J {
		j = J
		goto j
	}
	v = aE
	w = J
F:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		j = w
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		j = w
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = w
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = j
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		r = j
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		r = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = j
	goto d
o:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto G
	}
	F = l2
	G = b + 56 + l2<<2
	S = R
H:
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if aX == 0 {
		q = F
		goto a
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto H
	}
	H = T
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = H
	l = b + 56 + H<<2
I:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if aY == 0 {
		q = k
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aZ != 0 {
		goto J
	}
	q = k + 1
	goto a
w:
	aV = m.G1
	aW = Fn8266(m, l3, L, b+64, b+56, l2, s, aV+39142)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto e
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aQ = m.G1
	aR = Fn8266(m, l3, L, b+64, b+56, l2, s, aQ+39142)
	a = m.M
	if aR < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto m
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a0 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a1 == 0 {
		goto A
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto I
	}
	goto e
C:
	a5 = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	d = a5
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G27
	if a6 != a7 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		f = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	f = e
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G12
	if a8 != a9 {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ba = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[166])))
	if af == 0 {
		goto S
	}
	h = af
	o = u
	ah = b + 64
	p = g
	ai = 1
T:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
U:
	ak = m.Env.PyObject_Vectorcall(m, o, ah, ai, h)
	a = m.M
	if p == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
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
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if ak == 0 {
		goto f
	}
	v = c
	w = ak
	goto F
O:
	aa = m.Env.PyObject_Str(m, e)
	a = m.M
	if aa != 0 {
		f = aa
		goto p
	}
	n = c
	i = 0
	goto h
S:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	n = u
	i = f
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bb = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[166])))
	if ag == I {
		n = c
		i = f
		goto h
	}
	h = ag
	o = c
	ah = b + 68
	p = I
	ai = -2147483648
	goto T
}
func Fn8526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, X, aU, t, Y, G, Z, H, aa, I, aV, aW, J, ab, K int32
	var ac, u, aX, aY, aZ, L, a0, a1, ad, N, O, ae, a2, af, ag, P int32
	var i, j, a3, a4, a5, a6, ah, a7, ai, f, c, a8, aj, a9, ba, g int32
	var v, Q, ak, al, am, an, ao, ap, bb, aq, bc, ar, bd, be, o, bf int32
	var as, bg, at, bh, bi, w, d, bj, au, bk, av, bl, bm, p, aw, bn int32
	var ax, bo, ay, bp, bq, x, e, az, aA, k, aB, aC, aD, aE, aF, q int32
	var aG, aH, R, y, z, A, B, S, T, U, V, W, aI, aJ, l, n int32
	var aK, aL, h, C, aM, aN, r, D, br, bs, bt, E, aO, aP, F, aQ int32
	var aR, aS, s int32
	var bu int64
	_, _ = aZ, bt
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+124861, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aS = m.G1
	Fn8325(m, aS+100542, 1655, aS+2515)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+124861, b+32)
	a = m.M
	goto b
w:
	r = i + 2
	goto a
x:
	r = i + 3
	goto a
e:
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[169])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto y
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	g = a9
z:
	v = 1656
	Q = 0
	if g == Q {
		goto n
	}
	ak = m.Env.PyObject_IsInstance(m, f, g)
	a = m.M
	if ak == -1 {
		aG = g
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ak != 0 {
		goto A
	}
	an = m.G17
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		l = c
		n = an
		goto h
	}
	ap = m.G17
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	l = c
	n = ap
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		h = n
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		h = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = h
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		s = h
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = h
	goto d
q:
	ad = (2 - l2) & 3
	if ad == 0 {
		P = l2
		goto B
	}
	N = l2
	O = b + 72 + l2<<2
	ae = ad
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a2 == 0 {
		r = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		N = af
		O = O + 4
		ae = ag
		goto C
	}
	P = af
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = P
	j = b + 72 + P<<2
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		r = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto E
	}
	r = i + 1
	goto a
t:
	L = 0
	a0 = m.G1
	a1 = Fn8451(m, l3, Y, b+56, L, b+72, l2, t, a0+100969, L)
	a = m.M
	if a1 < L {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	aV = m.G1
	aW = Fn8451(m, l3, Y, b+56, I, b+72, l2, t, aV+100969, I)
	a = m.M
	if aW < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto x
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto D
	}
	goto e
y:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	g = ba
	goto z
j:
	Fn8281(m, T)
	a = m.M
	Fn8281(m, S)
	a = m.M
	Fn8281(m, V)
	a = m.M
	Fn8281(m, U)
	a = m.M
	aI = m.G1
	Fn8325(m, aI+100542, W, aI+2515)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		h = Q
		goto i
	}
	l = aJ
	n = Q
	goto h
f:
	S = y
	T = z
	U = 0
	V = A
	W = B
	goto j
n:
	R = 0
	y = R
	z = R
	A = R
	B = v
	goto f
o:
	aH = 0
	y = aH
	z = aG
	A = aH
	B = v
	goto f
A:
	bb = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[170])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ar == 0 {
		goto J
	}
	bd = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bd
K:
	if o == 0 {
		goto n
	}
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[171])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto L
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	w = bh
M:
	if w == 0 {
		aG = o
		goto o
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto N
	}
	y = w
	z = o
	A = 0
	B = v
	goto f
J:
	be = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = be
	goto K
L:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	w = bi
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	bj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[170])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if av == 0 {
		goto O
	}
	bl = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	p = bl
P:
	if p != 0 {
		goto Q
	}
	aw = 0
	az = aw
	aA = aw
R:
	S = az
	T = aA
	U = 0
	V = d
	W = 1657
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	p = bm
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	k = m.Env.PyObject_RichCompare(m, d, e, int32(2))
	a = m.M
	if k != 0 {
		goto T
	}
	aB = 0
	S = aB
	T = aB
	U = e
	V = d
	W = v
	goto j
Q:
	bn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[171])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ay == 0 {
		goto U
	}
	bp = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	x = bp
V:
	if x != 0 {
		goto W
	}
	y = p
	z = 0
	A = d
	B = 1658
	goto f
U:
	bq = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	x = bq
	goto V
W:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto S
	}
	az = p
	aA = x
	goto R
T:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	if q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	if q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = c
	n = k
	goto h
}
func Fn8721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 101865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27635
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+124861, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn8573(m, aO+101769, 794, aO+1635)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 101865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124861, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[174])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[175])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G12
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn8566(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn8573(m, aF+101769, 796, aF+1635)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn8678(m, l3, Q, b+56, b+72, l2, v, aW+101865)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn8678(m, l3, Q, b+56, b+72, l2, v, aR+101865)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn8573(m, ay+101769, 796, ay+1635)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn8576(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn8581(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn8582(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn9030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, J, aL, s, K, y, L, z, N, aM, aN, A, O, B, P int32
	var t, aO, aP, aQ, aR, aS, Q, C, D, R, aT, S, T, E, i, j int32
	var aU, aV, aW, aX, U, aY, V, F, c, aZ, W, a0, a1, d, X, a2 int32
	var k, a3, a4, G, a5, a6, a7, a8, f, a9, ba, bb, bc, bd, H, Y int32
	var Z, l, aa, ab, ac, ad, be, bf, ae, bg, bh, bi, e, af, n, ag int32
	var ah, bj, bk, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, g, aw, ax, ay, az, aA, I, o, p, aB, aC, h, u, aD, aE int32
	var q, v, bl, bm, bn, w, aF, aG, x, aH, aI, aJ, r int32
	var bo int64
	_, _ = aQ, bn
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bo = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 80360
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+124861, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aJ = m.G1
	Fn8765(m, aJ+80320, 1555, aJ+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 80360
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27635
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, v+124861, b+32)
	a = m.M
	goto c
B:
	q = i + 2
	goto b
C:
	q = i + 3
	goto b
f:
	aY = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[178])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if W == 0 {
		goto D
	}
	a0 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = a0
E:
	X = 1567
	if d == 0 {
		g = X
		goto a
	}
	a2 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[179])))
	a3 = m.G5
	if k != a3 {
		goto F
	}
	a4 = m.G5
	if d != a4 {
		goto g
	}
	l = 1
h:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
G:
	ad = *(*int32)(unsafe.Add(a, uint32(F)+4))
	be = m.G16
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[180])))
	if ad == be {
		goto H
	}
	bg = m.G35
	if ad != bg {
		goto I
	}
H:
	bh = Fn8924(m, F, ae)
	a = m.M
	e = bh
J:
	if e == 0 {
		goto n
	}
	if l != 0 {
		goto K
	}
	af = -1
L:
	n = Fn8897(m, e, af, 1)
	a = m.M
	if n == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if ai != 0 {
		o = c
		p = ai
		goto r
	}
	g = 1568
a:
	aw = m.G1
	Fn8765(m, aw+80320, g, aw+3787)
	a = m.M
	o = c
	p = 0
r:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		h = p
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		h = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		r = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		r = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = h
	goto e
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto M
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
N:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		q = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto N
	}
	E = S
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 72 + E<<2
O:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU == 0 {
		q = i
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aV != 0 {
		goto P
	}
	q = i + 1
	goto b
y:
	aR = m.G1
	aS = Fn8903(m, l3, K, b+56, b+72, l2, s, aR+80360)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aM = m.G1
	aN = Fn8903(m, l3, K, b+56, b+72, l2, s, aM+80360)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
P:
	aW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aW == 0 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aX == 0 {
		goto C
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto O
	}
	goto f
D:
	a1 = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = a1
	goto E
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8765(m, az+80320, ay, az+3787)
	a = m.M
	I = 0
	if aA == I {
		h = I
		goto j
	}
	o = aA
	p = I
	goto r
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	as = 1568
	if e == 0 {
		g = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		g = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = 1568
	if au == 0 {
		ax = e
		ay = av
		goto t
	}
	g = av
	goto a
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		g = X
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	ap = 1567
	if ao != 0 {
		g = ap
		goto a
	}
	ax = d
	ay = ap
	goto t
g:
	f = m.Env.PyObject_RichCompare(m, d, k, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	a9 = m.G18
	if f == a9 {
		goto w
	}
	ba = m.G17
	if f == ba {
		goto w
	}
	bb = m.G5
	if f != bb {
		goto U
	}
w:
	bc = m.G18
	H = base.B2i32(f == bc)
V:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto x
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if H < 0 {
		goto v
	}
	l = H
	goto h
F:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G10
	if G == a5 {
		goto g
	}
	a6 = m.G26
	if G != a6 {
		goto W
	}
	if d != k {
		goto g
	}
	l = 1
	goto h
W:
	a7 = m.G27
	if G != a7 {
		goto g
	}
	if d == k {
		l = 1
		goto h
	}
	a8 = m.Env.PyUnicode_Equal(m, d, k)
	a = m.M
	l = base.B2i32(a8 != 0)
	goto h
U:
	bd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	H = bd
	goto V
I:
	bi = m.Env.PyObject_GetItem(m, F, ae)
	a = m.M
	e = bi
	goto J
K:
	af = 0
	goto L
}
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aV, b, aW, K, L, X, aX, aY, g, z, aZ, a0, a1, A, Y int32
	var c, a2, Z, aa, B, ab, a3, ac, ad, p, a4, C, a5, a6, a7, ae int32
	var af, a8, ag, ah, ai, aj, ak, D, al, a9, am, an, h, ba, bb, ao int32
	var ap, aq, ar, as, at, i, au, bc, s, bd, be, bf, bg, bh, d, av int32
	var aw, bi, bj, ax, bk, t, E, ay, N, az, aA, aB, aC, bl, O, F int32
	var aD, aE, j, aF, bm, u, bn, bo, bp, bq, br, e, aG, aH, bs, bt int32
	var P, bu, bv, bw, v, G, aI, Q, aJ, aK, w, x, bx, by, R, S int32
	var f, aL, aM, T, bz, H, aN, aO, aP, aQ, k, l, n, aR, U, aS int32
	var o, q, bA, I, J, y, aT, r int32
	var bB, aU, V int64
	_, _, _, _, _ = a1, a4, a7, ba, by
	W = 0
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	aW = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == W {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 65830
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 125320
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, C+124861, b)
	a = m.M
b:
	aE = m.G1
	Fn8765(m, aE+65809, 2985, aE+3787)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
f:
	if 1073741823 < I {
		r = y
		goto d
	}
	aT = I + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	if aT != 0 {
		r = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = y
	goto d
c:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	I = bA
	J = o
	y = q
	goto f
a:
	Fn8733(m, k)
	a = m.M
	Fn8733(m, l)
	a = m.M
	aR = m.G1
	Fn8765(m, aR+65809, n, aR+3787)
	a = m.M
	U = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS == U {
		r = U
		goto d
	}
	o = aS
	q = U
	goto c
l:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	o = c
	q = aQ
	goto c
v:
	bx = m.G5
	by = Fn8783(m, e, bx, b+64)
	a = m.M
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(R)
	S = 2987
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if f == R {
		k = e
		l = R
		n = S
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	T = 0
	bz = m.Env.PyList_Sort(m, f)
	a = m.M
	if T <= bz {
		goto w
	}
	k = T
	l = f
	n = S
	goto a
e:
	k = 0
	l = w
	n = x
	goto a
g:
	G = 2987
	aI = m.G1
	Fn8765(m, aI+34461, G, aI+3787)
	a = m.M
	Q = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		w = Q
		x = G
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		w = Q
		x = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = Q
	x = G
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
x:
	bm = m.G2
	u = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[187])))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	e = Fn8906(m, bn, bm+4792, bo, j, bp, bq, br)
	a = m.M
	if e == 0 {
		v = j
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto o
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bt)
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if bs == P {
		goto v
	}
	bu = m.G1
	bv = m.G9
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+54900)
	a = m.M
	k = e
	l = P
	n = 2987
	goto a
y:
	if Z&33554432 == 0 {
		goto z
	}
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[183])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[184])))
	if al < 1 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if a9 != 28 {
		goto p
	}
	am = m.G1
	an = al + -1
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[184]))) = an
	h = *(*int32)(unsafe.Add(a, uint32(am+1033124+an<<2)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	ba = m.Env.PyObject_Init(m, h, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	i = h
A:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
B:
	bc = m.G2
	s = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	d = Fn8906(m, bd, bc+4791, be, i, bf, bg, bh)
	a = m.M
	if d == 0 {
		t = i
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G13
	if bi != bj {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bk
	J = c
	y = d
	goto f
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+152))
	ag = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if ag != 0 {
		j = ag
		goto n
	}
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		v = ah
		goto g
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	v = aj
	goto g
E:
	if g == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	if Z&536870912 == 0 {
		goto y
	}
	aa = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[192])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[193])))
	if ab < 1 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if a3 != 20 {
		goto r
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[193]))) = ad
	p = *(*int32)(unsafe.Add(a, uint32(ac+1033124+ad<<2)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(p))) = aU
	a4 = m.Env.PyObject_Init(m, p, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	j = p
	goto n
j:
	if l2 != 1 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	c = A
	goto i
k:
	aX = m.G1
	aY = Fn8903(m, l3, l1+l2<<2, b+64, b+76, l2, K, aX+65830)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY < 0 {
		goto E
	}
	if l2 != 0 {
		c = g
		goto i
	}
	if g != 0 {
		c = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 65830
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, z+124861, b+32)
	a = m.M
	goto b
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto k
s:
	if 1073741823 < O {
		o = c
		q = F
		goto c
	}
	aD = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD == 0 {
		aP = d
		aQ = F
		goto l
	}
	o = c
	q = F
	goto c
C:
	aC = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if aC != 0 {
		goto H
	}
	k = d
	l = 0
	n = 2989
	goto a
D:
	aB = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	O = aB
	F = d
	goto s
h:
	E = 2989
	ay = m.G1
	Fn8765(m, ay+34461, E, ay+3787)
	a = m.M
	N = 0
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		w = N
		x = E
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		w = N
		x = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = 0
	l = N
	n = E
	goto a
z:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as <= 1073741823 {
		goto I
	}
	r = c
	goto d
p:
	bb = *(*int32)(unsafe.Add(a, uint32(D)+152))
	ao = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if ao != 0 {
		i = ao
		goto A
	}
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		t = ap
		goto h
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	t = ar
	goto h
I:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	I = at
	J = c
	y = c
	goto f
H:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bl
	F = aC
	goto s
w:
	H = m.Env.PyList_AsTuple(m, f)
	a = m.M
	if H == 0 {
		k = T
		l = f
		n = S
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		o = c
		q = H
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		o = c
		q = H
		goto c
	}
	aP = f
	aQ = H
	goto l
}
func Fn9125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 101865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27635
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+124861, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn8765(m, aO+101829, 3227, aO+3787)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 101865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124861, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[197])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[198])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G12
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn8758(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn8765(m, aF+101829, 3228, aF+3787)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn8903(m, l3, Q, b+56, b+72, l2, v, aW+101865)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn8903(m, l3, Q, b+56, b+72, l2, v, aR+101865)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn8765(m, ay+101829, 3228, ay+3787)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn8768(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn8769(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn8770(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn9318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, T, aR, z, U, H, V, I, W, aS, aT, J, X, K, Y int32
	var A, aU, aV, aW, aX, aY, Z, L, N, aa, aZ, ab, ac, O, q, r int32
	var a0, a1, a2, a3, ad, ae, j, c, a4, P, a5, s, af, ag, a6, a7 int32
	var a8, ah, k, ai, aj, ak, al, am, an, Q, a9, ao, ba, ap, bb, bc int32
	var t, u, bd, aq, be, ar, bf, bg, B, as, at, d, bh, au, bi, av int32
	var bj, bk, v, aw, bl, ax, bm, ay, bn, bo, C, f, e, az, aA, aB int32
	var aC, aD, w, aE, R, l, n, o, p, aF, S, aG, g, h, aH, aI int32
	var i, D, aJ, aK, x, E, bp, bq, br, F, aL, aM, G, aN, aO, aP int32
	var y int32
	var bs int64
	_, _ = aW, br
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bs = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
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
	U = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27635
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, A+124861, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	aP = m.G1
	Fn9155(m, aP+100883, 1138, aP+2093)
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
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+124861, b+32)
	a = m.M
	goto d
v:
	x = q + 2
	goto c
w:
	x = q + 3
	goto c
g:
	ae = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[201])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[202])))
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a4, P, a5)
	a = m.M
	if s == 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
	k = s
l:
	ai = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	if ai == -1 {
		aE = k
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if ai != 0 {
		goto y
	}
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		Q = al
		goto z
	}
	an = m.G17
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	Q = an
z:
	if c != 0 {
		g = c
		h = Q
		goto b
	}
	i = Q
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		y = i
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		y = i
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = i
	goto f
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		O = l2
		goto A
	}
	L = l2
	N = b + 72 + l2<<2
	aa = Z
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if aZ == 0 {
		x = L
		goto c
	}
	ab = L + 1
	ac = aa + -1
	if ac != 0 {
		L = ab
		N = N + 4
		aa = ac
		goto B
	}
	O = ab
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = O
	r = b + 72 + O<<2
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 == 0 {
		x = q
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if a1 != 0 {
		goto D
	}
	x = q + 1
	goto c
s:
	aX = m.G1
	aY = Fn9212(m, l3, U, b+56, b+72, l2, z, aX+100969)
	a = m.M
	if aY < 0 {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	aS = m.G1
	aT = Fn9212(m, l3, U, b+56, b+72, l2, z, aS+100969)
	a = m.M
	if aT < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto k
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if a2 == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if a3 == 0 {
		goto w
	}
	ad = q + 4
	if ad != 2 {
		q = ad
		r = r + 16
		goto C
	}
	goto g
b:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		i = h
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		i = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto h
a:
	Fn9133(m, n)
	a = m.M
	Fn9133(m, l)
	a = m.M
	Fn9133(m, o)
	a = m.M
	Fn9133(m, p)
	a = m.M
	aF = m.G1
	Fn9155(m, aF+100883, 1139, aF+2093)
	a = m.M
	S = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == S {
		i = S
		goto h
	}
	g = aG
	h = S
	goto b
m:
	R = 0
	l = R
	n = aE
	o = R
	p = R
	goto a
p:
	aE = 0
	goto m
x:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto I
	}
	a6 = m.G22
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ag, a7)
	a = m.M
	if a8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ah = Fn9158(m, P)
	a = m.M
	if ah == 0 {
		goto p
	}
	k = ah
	goto l
y:
	a9 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[203])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ap == 0 {
		goto J
	}
	bb = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	t = bb
K:
	u = 0
	if t != 0 {
		goto L
	}
	as = 0
M:
	at = 0
	l = at
	n = as
	o = at
	p = u
	goto a
J:
	bc = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	t = bc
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
	bd = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[204])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ar == 0 {
		goto P
	}
	bf = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	B = bf
Q:
	if B != 0 {
		goto N
	}
	as = t
	goto M
P:
	bg = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	B = bg
	goto Q
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	bh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[203])))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if av == 0 {
		goto R
	}
	bj = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	v = bj
S:
	if v != 0 {
		goto T
	}
	aw = 0
	l = aw
	n = aw
	o = d
	p = u
	goto a
R:
	bk = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	v = bk
	goto S
T:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[204])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto U
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, j, ax)
	a = m.M
	C = bn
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
	bo = m.Env.PyObject_GetAttr(m, j, ax)
	a = m.M
	C = bo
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
		az = 0
		l = az
		n = az
		o = d
		p = f
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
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
func Fn9779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 101865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27635
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+124861, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn9657(m, aO+101723, 1006, aO+2429)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 101865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124861, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[207])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[208])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G12
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn9643(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn9657(m, aF+101723, 1008, aF+2429)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn9762(m, l3, Q, b+56, b+72, l2, v, aW+101865)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn9762(m, l3, Q, b+56, b+72, l2, v, aR+101865)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn9657(m, ay+101723, 1008, ay+2429)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn9660(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn9665(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn9666(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn9799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 101865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27635
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+124861, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn9657(m, aO+101621, 1522, aO+2429)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 101865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124861, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[207])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[208])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G12
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn9643(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn9657(m, aF+101621, 1524, aF+2429)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn9762(m, l3, Q, b+56, b+72, l2, v, aW+101865)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn9762(m, l3, Q, b+56, b+72, l2, v, aR+101865)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn9657(m, ay+101621, 1524, ay+2429)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn9660(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn9665(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn9666(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn9904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aF, b, H, n, I, u, J, v, K, w, L, aG, aH, x, N int32
	var y, O, z, P, o, aI, aJ, aK, aL, aM, Q, R, A, B, aN, C int32
	var D, f, g, aO, aP, aQ, aR, S, aS, T, d, h, aT, U, aU, aV int32
	var c, V, W, X, aW, aX, i, Y, Z, aY, aZ, e, aa, ab, ac, ad int32
	var ae, af, ag, ah, a0, a1, ai, aj, E, ak, al, am, an, F, ao, ap int32
	var aq, ar, j, as, at, au, av, p, aw, ax, k, q, a2, a3, a4, r int32
	var ay, az, s, aA, aB, t, aC, aD, aE, l int32
	var a5, a6 int64
	_, _ = aK, a4
	G = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == G {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 28057
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+124861, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aE = m.G1
	Fn9657(m, aE+28031, 2702, aE+2429)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 28057
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27635
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, q+124861, b+32)
	a = m.M
	goto c
w:
	k = g + 2
	goto b
x:
	k = g + 3
	goto b
y:
	k = l2 + B
	goto b
f:
	aS = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[211])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if U == 0 {
		goto z
	}
	aU = m.T0[U].(func(*base.Module, int32, int32) int32)(m, h, T)
	a = m.M
	c = aU
A:
	if c == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
B:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
C:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	i = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483647), X)
	a = m.M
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
	if i == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aZ, b+64, int32(-2147483646), int32(0))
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
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if e == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
E:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ai = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), ah)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto i
	}
	E = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		al = E
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
F:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if ai == 0 {
		goto a
	}
	j = ai
G:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if d == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		l = j
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		l = j
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = j
	goto e
s:
	Q = 3
	R = l2 & Q
	if R == Q {
		D = l2
		goto H
	}
	A = b + 80 + l2<<2
	B = 0
I:
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if aN == 0 {
		goto y
	}
	C = B + 1
	if R^C != 3 {
		A = A + 4
		B = C
		goto I
	}
	D = l2 + C
H:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + D<<2
	g = D
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		k = g
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	k = g + 1
	goto b
t:
	aL = m.G1
	aM = Fn9762(m, l3, I, b+64, b+80, l2, n, aL+28057)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto s
k:
	if l2 != 3 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto f
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	aG = m.G1
	aH = Fn9762(m, l3, I, b+64, b+80, l2, n, aG+28057)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto l
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto m
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = g + 4
	if S != 3 {
		f = f + 16
		g = S
		goto J
	}
	goto f
z:
	aV = m.Env.PyObject_GetAttr(m, h, T)
	a = m.M
	c = aV
	goto A
a:
	ar = m.G1
	Fn9657(m, ar+28031, 2711, ar+2429)
	a = m.M
	j = 0
	goto G
D:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto a
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		ap = F
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao
R:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, c, d, a3, a4, aa, H, a5, a6, a7, j, ab, a8, a9, ba, ac int32
	var bb, bc, ad, ae, af, I, t, J, bd, ag, ah, K, be, bf, b, s int32
	var u, k, bg, bh, ai, bi, L, aj, N, ak, al, O, P, am, an, bj int32
	var bk, bl, ao, ap, aq, ar, as, at, Q, v, au, av, bm, aw, R, bn int32
	var ax, bo, bp, f, ay, w, bq, br, bs, bt, az, aA, aB, aC, aD, bu int32
	var aE, S, bv, aF, bw, bx, h, x, by, aG, T, bz, aH, bA, bB, l int32
	var bC, bD, e, aI, aJ, U, bE, aK, aL, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, y, bQ, V, z, aM, g, aN, bR, bS, bT, aO, i int32
	var aP, aQ, bU, bV, bW, aR, aS, aT, aU, aV, aW, aX, A, aY, aZ, W int32
	var B, C, D, a0, E, F, X, n, o, p, q, r, Y, bX, a1, G int32
	var Z int32
	_ = ba
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a3 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		Z = 0
	}
k:
	m.G0 = c + 32
	return Z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10073(m, l0)
	a = m.M
	Z = G
	goto k
a:
	Fn10036(m, q)
	a = m.M
	Fn10036(m, n)
	a = m.M
	Fn10036(m, r)
	a = m.M
	Fn10036(m, p)
	a = m.M
	Y = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bX == Y {
		G = Y
		goto b
	}
	a1 = m.G1
	Fn10192(m)
	a = m.M
	Fn10060(m, a1+35888, o, a1+1596)
	a = m.M
	G = Y
	goto b
c:
	X = 0
	n = X
	o = E
	p = F
	q = X
	r = X
	goto a
d:
	a0 = 0
	n = a0
	o = B
	p = C
	q = D
	r = a0
	goto a
e:
	k = u
y:
	if s != 0 {
		goto z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg != bh {
		goto A
	}
	if ai <= k {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bi+k<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if aj < 1073741824 {
		al = aj
		O = L
		goto l
	}
	P = L
m:
	at = P
	Q = k + 1
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	if v == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	bm = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[214])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ax == 0 {
		goto C
	}
	bo = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, R, aw)
	a = m.M
	f = bo
D:
	ay = 182
	w = 0
	if f == w {
		B = ay
		C = w
		D = b
		goto d
	}
	bq = m.G18
	if f == bq {
		goto n
	}
	br = m.G17
	if f == br {
		goto n
	}
	bs = m.G5
	if f != bs {
		goto E
	}
n:
	bt = m.G18
	aB = base.B2i32(f == bt)
F:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if aB == 0 {
		k = Q
		goto y
	}
	bu = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[215])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aF == 0 {
		goto G
	}
	bw = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, S, aE)
	a = m.M
	h = bw
H:
	x = 180
	if h == 0 {
		B = x
		C = w
		D = b
		goto d
	}
	by = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[215])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aH == 0 {
		goto I
	}
	bA = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, T, aG)
	a = m.M
	l = bA
J:
	if l == 0 {
		W = w
		goto h
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	e = Fn10059(m, bD, c+20, -2147483647)
	a = m.M
	if e != 0 {
		goto K
	}
	n = h
	o = x
	p = 0
	q = b
	r = l
	goto a
x:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	if l2 == K {
		goto L
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = ah
	s = be
	u = bf
	goto e
w:
	a4 = m.G5
	if l2 == a4 {
		goto M
	}
	aa = 180
	H = 0
	if l2 == H {
		E = aa
		F = H
		goto c
	}
	a5 = m.G1
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.Env.PyErr_SetString(m, a7, a5+36591)
	a = m.M
	E = aa
	F = H
	goto c
M:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		ab = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = ab + 117444
		a8 = m.G41
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
		ba = m.Env.PyErr_Format(m, a9, ab+9038, c)
		a = m.M
		E = 181
		F = 0
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = m.G14
	if ac == bb {
		goto N
	}
	bc = m.G13
	if ac != bc {
		goto O
	}
N:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad <= 1073741823 {
		goto P
	}
	b = j
	s = 0
	u = 0
	goto e
O:
	af = 181
	I = 0
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if t == I {
		E = af
		F = I
		goto c
	}
	J = 0
	bd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if ag == J {
		n = J
		o = af
		p = I
		q = t
		r = J
		goto a
	}
	b = t
	s = ag
	u = -1
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	ae = 0
	b = j
	s = ae
	u = ae
	goto e
L:
	B = 180
	C = K
	D = ah
	goto d
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		G = aq
		goto b
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	G = as
	goto b
z:
	am = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if am != 0 {
		at = am
		Q = k
		goto B
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto f
	}
	bj = m.G25
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn10084(m, an, bk)
	a = m.M
	if bl != 0 {
		goto Q
	}
	B = 181
	C = 0
	D = b
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
	P = O
	goto m
A:
	if ai <= k {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+16+k<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		P = N
		goto m
	}
	al = ak
	O = N
	goto l
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
C:
	bp = m.Env.PyObject_GetAttr(m, R, aw)
	a = m.M
	f = bp
	goto D
E:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if az <= aA {
		aB = aA
		goto F
	}
	n = f
	o = ay
	p = 0
	q = b
	r = az
	goto a
G:
	bx = m.Env.PyObject_GetAttr(m, S, aE)
	a = m.M
	h = bx
	goto H
I:
	bB = m.Env.PyObject_GetAttr(m, T, aG)
	a = m.M
	l = bB
	goto J
h:
	n = h
	o = x
	p = W
	q = b
	r = 0
	goto a
K:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G27
	if U != bE {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto S
	}
	g = e
i:
	aN = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	bT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = Fn10200(m, c+16, 3, bT+18, aO<<25>>31+int32(uint32(aO)>>2)&7)
	a = m.M
	if i != 0 {
		goto T
	}
	n = h
	o = x
	p = 0
	q = b
	r = g
	goto a
r:
	if 1073741823 < V {
		g = z
		goto i
	}
	aM = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		g = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = z
	goto i
R:
	bF = m.G26
	if U != bF {
		goto U
	}
	bG = m.G26
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+44))
	bI = m.T0[bH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = bI
s:
	if y == 0 {
		W = e
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bQ
	z = y
	goto r
S:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	V = aL
	z = e
	goto r
U:
	bJ = m.G10
	if U == bJ {
		bK = m.G10
		bL = *(*int32)(unsafe.Add(a, uint32(bK)+44))
		bM = m.T0[bL].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		y = bM
		goto s
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[219])))
	bP = m.Env.PyObject_Format(m, e, bO)
	a = m.M
	y = bP
	goto s
T:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[220])))
	bW = m.Env.PyObject_GetOptionalAttr(m, h, bV, c+28)
	a = m.M
	if bW != 0 {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
W:
	aT = i
X:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Z = aT
	goto k
V:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aS == 0 {
		W = i
		goto h
	}
	aT = aS
	goto X
}
func Fn10224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aQ, b, aR, C, D, Q, aS, aT, o, v, aU, aV, aW, w, R int32
	var n, E, f, S, aX, aY, T, x, aZ, a0, a1, U, V, W, X, y int32
	var a2, Y, F, d, z, e, g, a3, a4, Z, a5, G, aa, H, ab, I int32
	var ac, J, ad, ae, a6, a7, a8, af, ag, ah, ai, A, c, aj, ak, a9 int32
	var ba, bb, bc, al, am, an, ao, bd, K, be, r, ap, aq, bf, bg, bh int32
	var ar, h, bi, bj, L, N, as, at, au, av, s, q, aw, ax, p, ay int32
	var az, aA, aB, bk, O, bl, bm, aC, aD, i, j, aE, aF, k, l, aG int32
	var aH, aI, aJ, aK, aL, aM, t, B, aN, aO, aP, u int32
	var bn int64
	_, _ = aW, a1
	P = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aR = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == P {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 17468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125320
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, x+124861, b)
	a = m.M
a:
	aP = m.G1
	Fn10060(m, aP+17439, 281, aP+1596)
	a = m.M
	u = 0
e:
	m.G0 = b + 64
	return u
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		u = t
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		u = t
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		u = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = t
	goto e
c:
	aM = m.G1
	Fn10060(m, aM+17439, 282, aM+1596)
	a = m.M
	t = E
	goto p
b:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if k == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if l == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
h:
	e = 0
	g = F
i:
	if z != 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G14
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 != a4 {
		goto E
	}
	if Z <= g {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(a5+g<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if aa < 1073741824 {
		I = G
		ac = aa
		goto r
	}
	J = G
s:
	A = g + 1
	c = J
F:
	if e == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	a9 = m.G18
	if c == a9 {
		goto t
	}
	ba = m.G17
	if c == ba {
		goto t
	}
	bb = m.G5
	if c != bb {
		goto G
	}
t:
	bc = m.G18
	an = base.B2i32(c == bc)
H:
	if an == 0 {
		e = c
		g = A
		goto i
	}
	ao = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[222])))
	K = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[223])))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bd, K, be)
	a = m.M
	if r == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		h = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	h = r
u:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = m.G12
	if bi == bj {
		goto J
	}
	s = h
	q = 0
	aw = -2147483647
	ax = b + 60
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	p = Fn10059(m, s, ax, aw)
	a = m.M
	if q == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if p != 0 {
		goto L
	}
	i = c
	j = 0
d:
	if i == 0 {
		k = d
		l = j
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		k = d
		l = j
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		k = d
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = d
	l = j
	goto b
M:
	X = 0
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto N
	}
	k = 0
	l = X
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	W = 0
	F = W
	d = n
	z = W
	goto h
P:
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
l:
	E = 0
	f = m.Env.PyList_New(m, E)
	a = m.M
	if f == E {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aX = m.G14
	if S == aX {
		goto Q
	}
	aY = m.G13
	if S != aY {
		goto M
	}
Q:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if T <= 1073741823 {
		goto O
	}
	F = 0
	d = n
	z = 0
	goto h
n:
	if l2 != 1 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	n = w
	goto l
o:
	aS = m.G1
	aT = Fn10181(m, l3, l1+l2<<2, b+56, b+52, l2, C, aS+17468)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < 0 {
		goto P
	}
	if l2 != 0 {
		n = o
		goto l
	}
	if o != 0 {
		n = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 17468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125320
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+124861, b+32)
	a = m.M
	goto a
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto o
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	if Y == 0 {
		k = y
		l = X
		goto b
	}
	F = -1
	d = y
	z = Y
	goto h
w:
	i = c
	j = p
	goto d
f:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto x
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if e == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	t = f
	goto p
D:
	ad = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ad != 0 {
		A = g
		c = ad
		goto F
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto f
	}
	a6 = m.G25
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = Fn10084(m, ae, a7)
	a = m.M
	if a8 != 0 {
		goto T
	}
	i = e
	j = 0
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	J = I
	goto s
E:
	if Z <= g {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		J = H
		goto s
	}
	I = H
	ac = ab
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
G:
	al = 0
	am = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if am < al {
		i = c
		j = al
		goto d
	}
	an = am
	goto H
I:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto y
	}
	bf = m.G22
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, aq, bg)
	a = m.M
	if bh != 0 {
		goto U
	}
	i = c
	j = 0
	goto d
y:
	ar = Fn10063(m, K)
	a = m.M
	if ar != 0 {
		h = ar
		goto u
	}
	i = c
	j = 0
	goto d
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
V:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
W:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	s = L
	q = N
	aw = 2
	ax = b + 56
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(bk <= O) {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = O + 1
		bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(bl+O<<2))) = p
		e = c
		g = A
		goto i
	}
	bm = m.Env.PyList_Append(m, f, p)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if bm == 0 {
		e = c
		g = A
		goto i
	}
	goto w
	goto w
}
func Fn10743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aO, b, aP, y, z, I, A, aQ, aR, f, u, aS, aT, aU, v int32
	var J, l, K, aV, B, aW, n, L, w, aX, aY, aZ, N, O, P, a0 int32
	var a1, a2, Q, c, R, a3, C, a4, o, S, T, a5, a6, a7, U, e int32
	var a8, V, a9, W, ba, bb, d, X, Y, bc, Z, bd, aa, be, bf, g int32
	var bg, bh, D, E, ab, ac, ad, ae, p, h, af, ag, ah, q, ai, aj int32
	var ak, al, am, an, ao, bi, bj, F, G, ap, aq, ar, as, r, i, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, j, k, aE, aF, aG, aH int32
	var aI, aJ, aK, s, x, aL, aM, aN, t int32
	var bk int64
	_, _ = aU, aZ
	H = 0
	aO = m.G0
	b = aO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aP = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == H {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 86607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125320
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+124861, b)
	a = m.M
b:
	aN = m.G1
	Fn10601(m, aN+86483, 271, aN+2275)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		t = s
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		t = s
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = s
	goto c
a:
	aK = m.G1
	Fn10601(m, aK+86483, 272, aK+2275)
	a = m.M
	s = 0
	goto k
d:
	R = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[225])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[227])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a3, C, a4)
	a = m.M
	if o == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		e = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	e = o
l:
	a8 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[227])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if W == 0 {
		goto A
	}
	ba = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	d = ba
B:
	if d == 0 {
		aD = e
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[228])))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aa == 0 {
		goto C
	}
	be = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	g = be
D:
	if g != 0 {
		goto E
	}
	j = d
	k = 0
o:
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
	if k == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	if j == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
F:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto G
	}
	a0 = m.G22
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, P, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Q = Fn10607(m, B)
	a = m.M
	if Q == 0 {
		goto a
	}
	c = Q
	goto d
H:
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
f:
	K = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[225])))
	B = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[226])))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aV, B, aW)
	a = m.M
	if n == 0 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	c = n
	goto d
i:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	l = v
	goto f
j:
	A = 0
	aQ = m.G1
	aR = Fn10720(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aQ+86607, A)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR < A {
		goto H
	}
	if l2 != 0 {
		l = f
		goto f
	}
	if f != 0 {
		l = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+124861, b+32)
	a = m.M
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
m:
	j = 0
	k = aD
	goto o
q:
	aD = 0
	goto m
z:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, T, a6)
	a = m.M
	if a7 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn10607(m, C)
	a = m.M
	if U == 0 {
		goto q
	}
	e = U
	goto l
A:
	bb = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	d = bb
	goto B
C:
	bf = m.Env.PyObject_GetAttr(m, l, Z)
	a = m.M
	g = bf
	goto D
E:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G12
	if bg == bh {
		goto L
	}
	p = d
	h = 0
	af = b + 60
	ag = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ah = 0
	q = Fn10598(m, p, af, ag, ah)
	a = m.M
	if h == ah {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if q != 0 {
		goto N
	}
	ao = 0
	j = ao
	k = ao
	goto o
L:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	p = D
	h = E
	af = b + 56
	ag = 2
	goto M
N:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G12
	if bi == bj {
		goto Q
	}
	r = c
	i = 0
	at = b + 60
	au = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	av = 0
	aw = Fn10598(m, r, at, au, av)
	a = m.M
	if i == av {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if aw != 0 {
		s = aw
		goto k
	}
	goto a
Q:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
T:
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
	r = F
	i = G
	at = b + 56
	au = 2
	goto R
}
func Fn10852(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn11769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, X, aU, t, Y, G, Z, H, aa, I, aV, aW, J, ab, K int32
	var ac, u, aX, aY, aZ, L, a0, a1, ad, N, O, ae, a2, af, ag, P int32
	var i, j, a3, a4, a5, a6, ah, a7, ai, f, c, a8, aj, a9, ba, g int32
	var v, Q, ak, al, am, an, ao, ap, bb, aq, bc, ar, bd, be, o, bf int32
	var as, bg, at, bh, bi, w, d, bj, au, bk, av, bl, bm, p, aw, bn int32
	var ax, bo, ay, bp, bq, x, e, az, aA, k, aB, aC, aD, aE, aF, q int32
	var aG, aH, R, y, z, A, B, S, T, U, V, W, aI, aJ, l, n int32
	var aK, aL, h, C, aM, aN, r, D, br, bs, bt, E, aO, aP, F, aQ int32
	var aR, aS, s int32
	var bu int64
	_, _ = aZ, bt
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+124861, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aS = m.G1
	Fn11546(m, aS+100582, 1214, aS+2541)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+124861, b+32)
	a = m.M
	goto b
w:
	r = i + 2
	goto a
x:
	r = i + 3
	goto a
e:
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[231])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto y
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	g = a9
z:
	v = 1215
	Q = 0
	if g == Q {
		goto n
	}
	ak = m.Env.PyObject_IsInstance(m, f, g)
	a = m.M
	if ak == -1 {
		aG = g
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ak != 0 {
		goto A
	}
	an = m.G17
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		l = c
		n = an
		goto h
	}
	ap = m.G17
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	l = c
	n = ap
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		h = n
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		h = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = h
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		s = h
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = h
	goto d
q:
	ad = (2 - l2) & 3
	if ad == 0 {
		P = l2
		goto B
	}
	N = l2
	O = b + 72 + l2<<2
	ae = ad
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a2 == 0 {
		r = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		N = af
		O = O + 4
		ae = ag
		goto C
	}
	P = af
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = P
	j = b + 72 + P<<2
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		r = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto E
	}
	r = i + 1
	goto a
t:
	L = 0
	a0 = m.G1
	a1 = Fn11665(m, l3, Y, b+56, L, b+72, l2, t, a0+100969, L)
	a = m.M
	if a1 < L {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	aV = m.G1
	aW = Fn11665(m, l3, Y, b+56, I, b+72, l2, t, aV+100969, I)
	a = m.M
	if aW < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto x
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto D
	}
	goto e
y:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	g = ba
	goto z
j:
	Fn11515(m, T)
	a = m.M
	Fn11515(m, S)
	a = m.M
	Fn11515(m, V)
	a = m.M
	Fn11515(m, U)
	a = m.M
	aI = m.G1
	Fn11546(m, aI+100582, W, aI+2541)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		h = Q
		goto i
	}
	l = aJ
	n = Q
	goto h
f:
	S = y
	T = z
	U = 0
	V = A
	W = B
	goto j
n:
	R = 0
	y = R
	z = R
	A = R
	B = v
	goto f
o:
	aH = 0
	y = aH
	z = aG
	A = aH
	B = v
	goto f
A:
	bb = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[232])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ar == 0 {
		goto J
	}
	bd = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bd
K:
	if o == 0 {
		goto n
	}
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[233])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto L
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	w = bh
M:
	if w == 0 {
		aG = o
		goto o
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto N
	}
	y = w
	z = o
	A = 0
	B = v
	goto f
J:
	be = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = be
	goto K
L:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	w = bi
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	bj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[232])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if av == 0 {
		goto O
	}
	bl = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	p = bl
P:
	if p != 0 {
		goto Q
	}
	aw = 0
	az = aw
	aA = aw
R:
	S = az
	T = aA
	U = 0
	V = d
	W = 1216
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	p = bm
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	k = m.Env.PyObject_RichCompare(m, d, e, int32(2))
	a = m.M
	if k != 0 {
		goto T
	}
	aB = 0
	S = aB
	T = aB
	U = e
	V = d
	W = v
	goto j
Q:
	bn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[233])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ay == 0 {
		goto U
	}
	bp = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	x = bp
V:
	if x != 0 {
		goto W
	}
	y = p
	z = 0
	A = d
	B = 1217
	goto f
U:
	bq = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	x = bq
	goto V
W:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto S
	}
	az = p
	aA = x
	goto R
T:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	if q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	if q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = c
	n = k
	goto h
}
func Fn11833(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
