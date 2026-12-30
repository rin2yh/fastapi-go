//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p99"
	"unsafe"
)

func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 30175
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+30156, 4210, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 30175
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4228
a:
	aK = m.G1
	Fn388(m, aK+30156, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+30175, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+30175, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4228
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4228
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4228
	goto c
V:
	i = d
	j = d
	k = 4229
	goto c
G:
	R = 4228
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4229
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 42198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+42156, 4522, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 42198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4543
a:
	aK = m.G1
	Fn388(m, aK+42156, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+42198, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+42198, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4543
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4543
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4543
	goto c
V:
	i = d
	j = d
	k = 4544
	goto c
G:
	R = 4543
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[7])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4544
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 57182
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+57134, 4635, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 57182
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4655
a:
	aK = m.G1
	Fn388(m, aK+57134, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+57182, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+57182, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4655
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4655
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4655
	goto c
V:
	i = d
	j = d
	k = 4656
	goto c
G:
	R = 4655
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4656
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 57121
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+57070, 4706, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 57121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4725
a:
	aK = m.G1
	Fn388(m, aK+57070, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+57121, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+57121, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4725
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4725
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4725
	goto c
V:
	i = d
	j = d
	k = 4726
	goto c
G:
	R = 4725
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[9])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4726
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 51012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+50971, 4745, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 51012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4764
a:
	aK = m.G1
	Fn388(m, aK+50971, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+51012, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+51012, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4764
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4764
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4764
	goto c
V:
	i = d
	j = d
	k = 4765
	goto c
G:
	R = 4764
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[10])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4765
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 116170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+116126, 4767, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 116170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4792
a:
	aK = m.G1
	Fn388(m, aK+116126, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+116170, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+116170, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4792
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4792
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4792
	goto c
V:
	i = d
	j = d
	k = 4793
	goto c
G:
	R = 4792
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[11])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4793
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 92832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+92789, 4795, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 92832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4818
a:
	aK = m.G1
	Fn388(m, aK+92789, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+92832, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+92832, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4818
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4818
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4818
	goto c
V:
	i = d
	j = d
	k = 4819
	goto c
G:
	R = 4818
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[12])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4819
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 9313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+9260, 4848, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 9313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4864
a:
	aK = m.G1
	Fn388(m, aK+9260, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+9313, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+9313, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4864
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4864
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4864
	goto c
V:
	i = d
	j = d
	k = 4865
	goto c
G:
	R = 4864
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[13])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4865
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 20384
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+20365, 5009, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 20384
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5023
a:
	aK = m.G1
	Fn388(m, aK+20365, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+20384, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+20384, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5023
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5023
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5023
	goto c
V:
	i = d
	j = d
	k = 5024
	goto c
G:
	R = 5023
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[14])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5024
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 20354
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+20305, 5058, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 20354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5075
a:
	aK = m.G1
	Fn388(m, aK+20305, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+20354, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+20354, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5075
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5075
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5075
	goto c
V:
	i = d
	j = d
	k = 5076
	goto c
G:
	R = 5075
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[15])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5076
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 20438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+20390, 5078, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 20438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5095
a:
	aK = m.G1
	Fn388(m, aK+20390, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+20438, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+20438, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5095
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5095
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5095
	goto c
V:
	i = d
	j = d
	k = 5096
	goto c
G:
	R = 5095
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[16])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5096
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 67503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+67455, 5133, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 67503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5154
a:
	aK = m.G1
	Fn388(m, aK+67455, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+67503, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+67503, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5154
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5154
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5154
	goto c
V:
	i = d
	j = d
	k = 5155
	goto c
G:
	R = 5154
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[17])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5155
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 23534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+23483, 5157, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 23534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5204
a:
	aK = m.G1
	Fn388(m, aK+23483, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+23534, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+23534, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5204
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5204
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5204
	goto c
V:
	i = d
	j = d
	k = 5205
	goto c
G:
	R = 5204
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[18])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5205
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 20467
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+20448, 5207, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 20467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5221
a:
	aK = m.G1
	Fn388(m, aK+20448, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+20467, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+20467, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5221
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5221
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5221
	goto c
V:
	i = d
	j = d
	k = 5222
	goto c
G:
	R = 5221
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[19])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5222
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 7474
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+7431, 5544, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 7474
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5573
a:
	aK = m.G1
	Fn388(m, aK+7431, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+7474, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+7474, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5573
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5573
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5573
	goto c
V:
	i = d
	j = d
	k = 5574
	goto c
G:
	R = 5573
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[20])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5574
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 63037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+62985, 5599, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 63037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5624
a:
	aK = m.G1
	Fn388(m, aK+62985, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+63037, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+63037, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5624
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5624
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5624
	goto c
V:
	i = d
	j = d
	k = 5625
	goto c
G:
	R = 5624
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[21])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5625
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 62971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+62952, 5627, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 62971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5632
a:
	aK = m.G1
	Fn388(m, aK+62952, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+62971, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+62971, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5632
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5632
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5632
	goto c
V:
	i = d
	j = d
	k = 5633
	goto c
G:
	R = 5632
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[22])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5633
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 19730
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+19674, 5635, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 19730
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5662
a:
	aK = m.G1
	Fn388(m, aK+19674, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+19730, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+19730, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5662
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5662
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5662
	goto c
V:
	i = d
	j = d
	k = 5663
	goto c
G:
	R = 5662
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[23])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5663
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 69585
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+123345, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn388(m, aV+69529, 5665, aV+2422)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 69585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5691
a:
	aK = m.G1
	Fn388(m, aK+69529, n, aK+2422)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn524(m, l3, T, b+64, K, b+56, l2, x, a3+69585, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn524(m, l3, T, b+64, H, b+56, l2, x, aY+69585, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5691
	goto a
s:
	ah = Fn410(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5691
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5691
	goto c
V:
	i = d
	j = d
	k = 5692
	goto c
G:
	R = 5691
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[24])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5692
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn2978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, bb, b, u, bc, bd, Q, be, bf, bg, R, bh, D, bi, v, S int32
	var T, bj, bk, bl, U, V, g, bm, W, bn, X, bo, bp, c, Y, Z int32
	var aa, bq, E, br, w, ab, ac, bs, bt, bu, ad, h, bv, ae, bw, af int32
	var bx, by, i, ag, ah, bz, ai, bA, aj, bB, bC, e, ak, al, bD, bE int32
	var F, G, am, an, ao, ap, f, j, aq, ar, bF, bG, n, as, x, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, bH, B, aF, aG, H int32
	var I, aH, bI, k, bJ, bK, J, K, aI, aJ, aK, aL, s, aM, o, aN int32
	var bL, p, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, C, aZ, a0 int32
	var a1, a2, l, t, a3, a4, L, N, O, y, z, A, a5, a6, q, r int32
	var a7, a8, d, bM, a9, bN, ba int32
	var bO int64
	P = 0
	bb = m.G0
	b = bb - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bc {
	case 0:
		goto B
	case 1:
		goto C
	default:
		ba = P
	}
D:
	m.G0 = b + 16
	return ba
k:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = bN
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto k
a:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bM == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	a9 = m.G1
	Fn2373(m, a9+84432, d, a9+2299)
	a = m.M
	goto b
d:
	if q == 0 {
		d = r
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		d = r
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = r
	goto a
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		q = y
		r = z
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		q = y
		r = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = y
	r = z
	goto d
l:
	y = 0
	z = 577
	A = c
	goto e
m:
	if O == 0 {
		q = L
		r = N
		goto d
	}
	y = L
	z = N
	A = O
	goto e
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	L = 0
	N = 577
	O = t
	goto m
E:
	if f == 0 {
		l = e
		t = j
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		l = e
		t = j
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		l = e
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = e
	t = j
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = H
	I = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		k = I
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
	bI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k = bI
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = m.G43
	if bJ == bK {
		goto G
	}
	s = k
	aM = -2147483647
	o = 0
	aN = b + 4
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	bO = *(*int64)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bO, int64(32))
	bL = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[30])))
	if p == 0 {
		aX = s
		aY = o
		goto I
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aO + 1
J:
	aP = m.Env.PyObject_Vectorcall(m, s, aN, aM, p)
	a = m.M
	if o == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if aP != 0 {
		goto K
	}
	aW = 0
	aX = aW
	aY = aW
I:
	L = aX
	N = 578
	O = aY
	goto m
h:
	bm = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[27])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if X == 0 {
		goto L
	}
	bo = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = bo
M:
	if c != 0 {
		goto N
	}
	l = g
	t = 0
	goto c
C:
	if l2 != 0 {
		goto O
	}
	d = 577
	goto a
B:
	bd = m.G5
	if l2 == bd {
		goto P
	}
	Q = 575
	if l2 == 0 {
		d = Q
		goto a
	}
	be = m.G1
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+78268)
	a = m.M
	d = Q
	goto a
P:
	R = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
	bi = *(*int32)(unsafe.Add(a, uint32(D)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bh, D, bi)
	a = m.M
	if v == 0 {
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		g = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
	g = v
	goto h
Q:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto q
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, T, bk)
	a = m.M
	if bl != 0 {
		goto R
	}
	d = 577
	goto a
q:
	U = Fn2376(m, D)
	a = m.M
	if U != 0 {
		g = U
		goto h
	}
	d = 577
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
O:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < V {
		H = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + 1
	H = l2
	goto f
L:
	bp = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = bp
	goto M
N:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aa = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[28])))
	br = *(*int32)(unsafe.Add(a, uint32(E)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bq, E, br)
	a = m.M
	if w == 0 {
		goto S
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		h = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	h = w
s:
	bv = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[29])))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if af == 0 {
		goto T
	}
	bx = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	i = bx
U:
	if i == 0 {
		l = h
		t = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bz = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[31])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aj == 0 {
		goto V
	}
	bB = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, i, ai)
	a = m.M
	e = bB
W:
	if e != 0 {
		goto X
	}
	y = i
	z = 577
	A = c
	goto e
S:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto Y
	}
	bs = m.G11
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ac, bt)
	a = m.M
	if bu == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ad = Fn2376(m, E)
	a = m.M
	if ad == 0 {
		goto l
	}
	h = ad
	goto s
T:
	by = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	i = by
	goto U
V:
	bC = m.Env.PyObject_GetAttr(m, i, ai)
	a = m.M
	e = bC
	goto W
X:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G43
	if bD == bE {
		goto Z
	}
	f = 0
	j = c
	aq = b + 4
	ar = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF
	bG = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[30])))
	if n == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
ab:
	x = m.Env.PyObject_Vectorcall(m, j, aq, ar, n)
	a = m.M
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
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aB = 577
	if x == 0 {
		d = aB
		goto a
	}
	aC = Fn2879(m, l0, x, b+12)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if aC == 1 {
		goto ac
	}
	if aC != 0 {
		d = aB
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	H = bH
	goto f
Z:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
ad:
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto z
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	f = G
	j = F
	aq = b
	ar = 2
	goto aa
ac:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
G:
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ + 1
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	s = J
	aM = 2
	o = K
	aN = b
	goto H
K:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	if C == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
}
func Fn2995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, bb, b, u, bc, bd, Q, be, bf, bg, R, bh, D, bi, v, S int32
	var T, bj, bk, bl, U, V, g, bm, W, bn, X, bo, bp, c, Y, Z int32
	var aa, bq, E, br, w, ab, ac, bs, bt, bu, ad, h, bv, ae, bw, af int32
	var bx, by, i, ag, ah, bz, ai, bA, aj, bB, bC, e, ak, al, bD, bE int32
	var F, G, am, an, ao, ap, f, j, aq, ar, bF, bG, n, as, x, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, bH, B, aF, aG, H int32
	var I, aH, bI, k, bJ, bK, J, K, aI, aJ, aK, aL, s, aM, o, aN int32
	var bL, p, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, C, aZ, a0 int32
	var a1, a2, l, t, a3, a4, L, N, O, y, z, A, a5, a6, q, r int32
	var a7, a8, d, bM, a9, bN, ba int32
	var bO int64
	P = 0
	bb = m.G0
	b = bb - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bc {
	case 0:
		goto B
	case 1:
		goto C
	default:
		ba = P
	}
D:
	m.G0 = b + 16
	return ba
k:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = bN
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto k
a:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bM == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	a9 = m.G1
	Fn2373(m, a9+78806, d, a9+2299)
	a = m.M
	goto b
d:
	if q == 0 {
		d = r
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		d = r
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = r
	goto a
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		q = y
		r = z
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		q = y
		r = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = y
	r = z
	goto d
l:
	y = 0
	z = 664
	A = c
	goto e
m:
	if O == 0 {
		q = L
		r = N
		goto d
	}
	y = L
	z = N
	A = O
	goto e
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	L = 0
	N = 664
	O = t
	goto m
E:
	if f == 0 {
		l = e
		t = j
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		l = e
		t = j
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		l = e
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = e
	t = j
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		k = I
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
	bI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k = bI
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = m.G43
	if bJ == bK {
		goto G
	}
	s = k
	aM = -2147483647
	o = 0
	aN = b + 4
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	bO = *(*int64)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bO
	bL = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[30])))
	if p == 0 {
		aX = s
		aY = o
		goto I
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aO + 1
J:
	aP = m.Env.PyObject_Vectorcall(m, s, aN, aM, p)
	a = m.M
	if o == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if aP != 0 {
		goto K
	}
	aW = 0
	aX = aW
	aY = aW
I:
	L = aX
	N = 665
	O = aY
	goto m
h:
	bm = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[27])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if X == 0 {
		goto L
	}
	bo = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = bo
M:
	if c != 0 {
		goto N
	}
	l = g
	t = 0
	goto c
C:
	if l2 != 0 {
		goto O
	}
	d = 664
	goto a
B:
	bd = m.G5
	if l2 == bd {
		goto P
	}
	Q = 662
	if l2 == 0 {
		d = Q
		goto a
	}
	be = m.G1
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+78268)
	a = m.M
	d = Q
	goto a
P:
	R = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
	bi = *(*int32)(unsafe.Add(a, uint32(D)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bh, D, bi)
	a = m.M
	if v == 0 {
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		g = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
	g = v
	goto h
Q:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto q
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, T, bk)
	a = m.M
	if bl != 0 {
		goto R
	}
	d = 664
	goto a
q:
	U = Fn2376(m, D)
	a = m.M
	if U != 0 {
		g = U
		goto h
	}
	d = 664
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
O:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < V {
		H = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + 1
	H = l2
	goto f
L:
	bp = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = bp
	goto M
N:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aa = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[28])))
	br = *(*int32)(unsafe.Add(a, uint32(E)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bq, E, br)
	a = m.M
	if w == 0 {
		goto S
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		h = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	h = w
s:
	bv = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[29])))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if af == 0 {
		goto T
	}
	bx = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	i = bx
U:
	if i == 0 {
		l = h
		t = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bz = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[32])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aj == 0 {
		goto V
	}
	bB = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, i, ai)
	a = m.M
	e = bB
W:
	if e != 0 {
		goto X
	}
	y = i
	z = 664
	A = c
	goto e
S:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto Y
	}
	bs = m.G11
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ac, bt)
	a = m.M
	if bu == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ad = Fn2376(m, E)
	a = m.M
	if ad == 0 {
		goto l
	}
	h = ad
	goto s
T:
	by = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	i = by
	goto U
V:
	bC = m.Env.PyObject_GetAttr(m, i, ai)
	a = m.M
	e = bC
	goto W
X:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G43
	if bD == bE {
		goto Z
	}
	f = 0
	j = c
	aq = b + 4
	ar = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF
	bG = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[30])))
	if n == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
ab:
	x = m.Env.PyObject_Vectorcall(m, j, aq, ar, n)
	a = m.M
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
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aB = 664
	if x == 0 {
		d = aB
		goto a
	}
	aC = Fn2879(m, l0, x, b+12)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if aC == 1 {
		goto ac
	}
	if aC != 0 {
		d = aB
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	H = bH
	goto f
Z:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
ad:
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto z
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	f = G
	j = F
	aq = b
	ar = 2
	goto aa
ac:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
G:
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ + 1
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	s = J
	aM = 2
	o = K
	aN = b
	goto H
K:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	if C == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
}
func Fn3878(m *base.Module, l0 int32) {
	a := m.M
	var a4, a5, a6, a7, a8, a9, ba, b, L, N, c, O, P, d, Q, R int32
	var e, S, T, f, U, V, g, W, X, h, Y, Z, i, aa, ab, j int32
	var ac, ad, k, ae, af, l, ag, ah, n, ai, aj, o, ak, al, p, am int32
	var an, q, ao, ap, r, aq, ar, s, as, at, t, au, av, u, aw, ax int32
	var v, ay, az, w, aA, aB, x, aC, aD, y, aE, aF, z, aG, aH, A int32
	var aI, aJ, B, aK, aL, C, aM, aN, D, aO, aP, E, aQ, aR, F, aS int32
	var aT, G, aU, aV, H, aW, aX, I, aY, aZ, J, a0, a1, bb, a2, K int32
	var bc, a3, bd int32
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+196))
	if a5 == 0 {
		goto a
	}
	a6 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a6 != 0 {
		goto a
	}
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if a9 != a7+2301 {
		goto a
	}
	ba = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ba != 0 {
		goto J
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	bb = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[33])))
	if 7 < K {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if bc != 144 {
		goto K
	}
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[33]))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(a3+928996+K<<2+628))) = l0
	return
J:
	return
K:
	bd = *(*int32)(unsafe.Add(a, uint32(a2)+160))
	m.T0[bd].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto J
}
func Fn5718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, a4, b, y, a5, a6, L, a7, a8, a9, N, ba, z, bb, p, O int32
	var P, bc, bd, be, Q, R, d, S, bf, A, bg, q, T, U, bh, bi int32
	var bj, V, f, bk, W, bl, X, bm, bn, g, Y, Z, aa, bo, B, bp int32
	var r, ab, ac, bq, br, bs, ad, h, bt, ae, bu, af, bv, bw, j, ag int32
	var ah, bx, by, C, D, ai, aj, ak, al, s, k, am, an, bz, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, bA, E, bB, t, ay, az, bC, bD int32
	var bE, aA, i, bF, bG, F, G, aB, aC, aD, aE, aF, u, l, aG, aH int32
	var e, aI, aJ, aK, aL, H, aM, bH, bI, bJ, v, aN, I, aO, aP, aQ int32
	var aR, aS, aT, w, aU, aV, J, n, o, aW, aX, aY, aZ, x, a0, a1 int32
	var c, bK, a2, bL, a3 int32
	K = 0
	a4 = m.G0
	b = a4 - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a5 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		a3 = K
	}
D:
	m.G0 = b + 32
	return a3
j:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = bL
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5508(m, l0)
	a = m.M
	goto j
a:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bK == 0 {
		goto b
	}
	a2 = m.G1
	Fn5697(m)
	a = m.M
	Fn5495(m, a2+16541, c, a2+1056)
	a = m.M
	goto b
c:
	S = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[36])))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bf, A, bg)
	a = m.M
	if q == 0 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		f = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	f = q
k:
	bk = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[37])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if X == 0 {
		goto F
	}
	bm = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	g = bm
G:
	if g != 0 {
		goto H
	}
	n = f
	o = 0
l:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if n == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	x = 367
	if o == 0 {
		c = x
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		c = x
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = x
	goto a
C:
	if l2 != 0 {
		goto I
	}
	c = 368
	goto a
B:
	a6 = m.G5
	if l2 == a6 {
		goto J
	}
	L = 352
	if l2 == 0 {
		c = L
		goto a
	}
	a7 = m.G1
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+78268)
	a = m.M
	c = L
	goto a
J:
	N = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	z = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[35])))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, z, bb)
	a = m.M
	if p == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		d = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	d = p
	goto c
K:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto n
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, P, bd)
	a = m.M
	if be != 0 {
		goto L
	}
	c = 367
	goto a
n:
	Q = Fn5498(m, z)
	a = m.M
	if Q != 0 {
		d = Q
		goto c
	}
	c = 367
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
I:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
e:
	n = 0
	o = J
	goto l
o:
	J = 0
	goto e
E:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto N
	}
	bh = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, U, bi)
	a = m.M
	if bj == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	V = Fn5498(m, A)
	a = m.M
	if V == 0 {
		goto o
	}
	f = V
	goto k
F:
	bn = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	g = bn
	goto G
H:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aa = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	bp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bo, B, bp)
	a = m.M
	if r == 0 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		h = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab + 1
	h = r
q:
	bt = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[38])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if af == 0 {
		goto P
	}
	bv = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	j = bv
Q:
	if j == 0 {
		n = h
		o = g
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = m.G43
	if bx == by {
		goto R
	}
	s = d
	k = 0
	am = b | 4
	an = -2147483645
S:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	bz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	ao = Fn5487(m, s, am, an)
	a = m.M
	if k == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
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
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if ao != 0 {
		goto T
	}
	c = 367
	goto a
O:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto U
	}
	bq = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ac, br)
	a = m.M
	if bs == 0 {
		J = g
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ad = Fn5498(m, B)
	a = m.M
	if ad == 0 {
		J = g
		goto e
	}
	h = ad
	goto q
P:
	bw = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	j = bw
	goto Q
R:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
V:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aj + 1
W:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	s = C
	k = D
	am = b
	an = 4
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ao
	ax = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[34])))
	E = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bA, E, bB)
	a = m.M
	if t == 0 {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		i = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	i = t
w:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bG = m.G43
	if bF == bG {
		goto Y
	}
	aF = b + 4
	u = i
	l = 0
	aG = -2147483648
Z:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = Fn5487(m, u, aF, aG)
	a = m.M
	if l == aH {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	H = 368
	if e == 0 {
		c = H
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	v = m.Env.PyObject_VectorcallMethod(m, bJ, b, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto h
	}
	I = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		aP = I
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO
ab:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if v == 0 {
		c = H
		goto a
	}
	aR = Fn5696(m, l0, v, b+28)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if aR == 1 {
		goto ac
	}
	if aR != 0 {
		c = H
		goto a
	}
	goto b
X:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto z
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, az, bD)
	a = m.M
	if bE != 0 {
		goto ad
	}
	c = 368
	goto a
z:
	aA = Fn5498(m, E)
	a = m.M
	if aA != 0 {
		i = aA
		goto w
	}
	c = 368
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Y:
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aB + 1
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aF = b
	u = F
	l = G
	aG = 1
	goto Z
ac:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
}
func Fn6205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, q, ae, r, s, y, t, z, u, af, ag, A, ah, B, ai int32
	var C, e, aj, ak, D, al, am, an, v, ao, w, E, x, F, ap, f int32
	var aq, G, ar, H, g, as, at, au, c, av, I, aw, h, J, K, i int32
	var L, N, O, P, ax, j, Q, ay, R, az, aA, S, k, aB, aC, aD int32
	var l, T, U, n, V, W, o, X, Y, p, Z, aa, ab, d int32
	var ac, aE, aF int64
	_, _ = au, aD
	ad = m.G0
	b = ad - 112
	m.G0 = b
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	q = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30434
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, g+123345, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ab = m.G1
	Fn6074(m, ab+58069, 118, ab+1687)
	a = m.M
	d = 0
b:
	m.G0 = b + 112
	return d
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 58142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, k+123345, b+32)
	a = m.M
	goto d
c:
	av = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < I {
		goto r
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = I + 1
r:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ax = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		d = ax
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = m.G5
	if 1073741823 < Q {
		d = ay
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	az = m.G5
	if R != 0 {
		d = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aA = m.G5
	d = aA
	goto b
j:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	ap = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(ap)))
	if f < 1073741824 {
		goto u
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
o:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	c = H
	goto c
k:
	u = 0
	af = m.G1
	ag = Fn6186(m, l3, l1+l2<<2, b+64, u, b+96, l2, r, af+58142, u)
	a = m.M
	if ag < u {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A != 0 {
		e = A
		goto v
	}
	ah = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < B {
		goto w
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = B + 1
w:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	e = C
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		goto x
	}
	ak = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < D {
		goto y
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = D + 1
y:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
x:
	if 1 < uint32(l2) {
		c = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if an == 0 {
		S = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		c = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+96+v<<2)))
	if ao == 0 {
		S = v
		goto m
	}
	c = e
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	goto k
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	goto l
u:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	if f == 1073741823 {
		goto o
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = f + 2
	goto o
}
func Fn6517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a3, b, B, k, W, C, X, D, Y, E, Z, F, aa, G, ab int32
	var a4, a5, H, ac, I, ad, J, ae, K, af, L, ag, l, a6, a7, a8 int32
	var a9, ba, ah, N, ai, O, bb, aj, ak, P, e, f, bc, bd, be, bf int32
	var al, am, n, Q, R, S, T, U, an, bg, ao, ap, o, bh, bi, aq int32
	var ar, as, at, c, au, av, aw, ax, ay, bj, g, bk, bl, bm, bn, bo int32
	var p, az, aA, h, aB, aC, aD, aE, aF, aG, d, q, aH, aI, r, aJ int32
	var aK, s, aL, aM, t, aN, aO, u, aP, aQ, i, v, bp, bq, br, w int32
	var aR, aS, x, aT, aU, y, aV, aW, z, aX, aY, A, aZ, a0, a1, j int32
	var a2, bs, bt, bu int64
	_, _, _ = a8, bh, br
	V = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	B = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == V {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto p
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 92245
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, l+123345, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a1 = m.G1
	Fn6319(m, a1+92212, 242, a1+2770)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92245
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, v+123345, b+32)
	a = m.M
	goto b
A:
	i = f + 2
	goto a
B:
	i = f + 3
	goto a
e:
	am = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[47])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[48])))
	if an < 1 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bg != 80 {
		goto u
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[48]))) = ap
	o = *(*int32)(unsafe.Add(a, uint32(ao+945252+ap<<2)+1932))
	base.MemoryFill(m, o, int32(0), int32(80))
	bh = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
C:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = U
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
H:
	bj = m.G2
	g = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	p = Fn6493(m, bk, bj+3993, bl, c, bm, bn, bo)
	a = m.M
	if p == 0 {
		h = c
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		d = p
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA == 0 {
		aF = c
		aG = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		j = d
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		j = d
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto d
w:
	ah = (1 - l2) & 3
	if ah == 0 {
		P = l2
		goto I
	}
	N = b + 96 + l2<<2
	ai = ah
	O = l2
J:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if bb == 0 {
		i = O
		goto a
	}
	aj = O + 1
	ak = ai + -1
	if ak != 0 {
		N = N + 4
		ai = ak
		O = aj
		goto J
	}
	P = aj
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	e = b + 96 + P<<2
	f = P
K:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if bc == 0 {
		i = f
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bd != 0 {
		goto L
	}
	i = f + 1
	goto a
x:
	a9 = m.G1
	ba = Fn6475(m, l3, W, b+64, b+96, l2, k, a9+92245)
	a = m.M
	if ba < 0 {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	a4 = m.G1
	a5 = Fn6475(m, l3, W, b+64, b+96, l2, k, a4+92245)
	a = m.M
	if a5 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	be = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if be == 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bf == 0 {
		goto B
	}
	al = f + 4
	if al != 5 {
		e = e + 16
		f = al
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	d = aG
	goto f
k:
	aB = m.G1
	Fn6319(m, aB+92212, 242, aB+2770)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		d = 0
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	aE = 0
	if aD != 0 {
		d = aE
		goto f
	}
	aF = h
	aG = aE
	goto v
u:
	bi = *(*int32)(unsafe.Add(a, uint32(n)+152))
	aq = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if aq != 0 {
		c = aq
		goto C
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		h = ar
		goto k
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	h = at
	goto k
}
func Fn8826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, V, a2, t, W, H, X, I, Y, J, a3, a4, K, Z, L int32
	var aa, u, a5, a6, a7, N, a8, a9, ab, O, P, ac, ba, ad, ae, Q int32
	var j, k, bb, bc, bd, be, af, bf, ag, v, w, bg, ah, bh, bi, d int32
	var ai, bj, aj, bk, ak, bl, bm, f, al, am, bn, bo, n, x, an, bp int32
	var ao, bq, ap, br, bs, e, bt, aq, ar, as, at, c, au, av, aw, bu int32
	var bv, o, p, ax, ay, R, S, az, aA, h, g, y, z, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, A, T, aL, aM, aN, B, l, q, U int32
	var aO, aP, aQ, aR, i, C, aS, aT, D, aU, aV, r, E, bw, bx, by int32
	var F, aW, aX, G, aY, aZ, a0, s int32
	var bz int64
	_, _ = a7, by
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bz = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 12131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30434
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+123345, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	a0 = m.G1
	Fn8628(m, a0+12115, 538, a0+775)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 12131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30434
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, E+123345, b+32)
	a = m.M
	goto b
A:
	r = j + 2
	goto a
B:
	r = j + 3
	goto a
e:
	bf = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[56])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ah == 0 {
		goto C
	}
	bh = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, w, ag)
	a = m.M
	d = bh
D:
	if d != 0 {
		goto E
	}
	ai = m.G1
	Fn8628(m, ai+12115, 540, ai+775)
	a = m.M
	i = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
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
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		s = i
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		s = i
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = i
	goto d
n:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto F
	}
	O = l2
	P = b + 72 + l2<<2
	ac = ab
G:
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if ba == 0 {
		r = O
		goto a
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto G
	}
	Q = ad
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = Q
	k = b + 72 + Q<<2
H:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb == 0 {
		r = j
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bc != 0 {
		goto I
	}
	r = j + 1
	goto a
x:
	N = 0
	a8 = m.G1
	a9 = Fn8746(m, l3, W, b+56, N, b+72, l2, t, a8+12131, N)
	a = m.M
	if a9 < N {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto e
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	a3 = m.G1
	a4 = Fn8746(m, l3, W, b+56, J, b+72, l2, t, a3+12131, J)
	a = m.M
	if a4 < J {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto m
I:
	bd = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bd == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if be == 0 {
		goto B
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto H
	}
	goto e
C:
	bi = m.Env.PyObject_GetAttr(m, w, ag)
	a = m.M
	d = bi
	goto D
E:
	bj = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[57])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ak == 0 {
		goto N
	}
	bl = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, aj)
	a = m.M
	f = bl
O:
	if f != 0 {
		goto P
	}
	aK = 540
	A = d
	T = 0
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	aN = m.G1
	Fn8628(m, aN+12115, aK, aN+775)
	a = m.M
	B = 0
	if T == B {
		i = B
		goto g
	}
	l = B
	q = T
	U = B
p:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if l == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	i = U
	goto g
N:
	bm = m.Env.PyObject_GetAttr(m, d, aj)
	a = m.M
	f = bm
	goto O
P:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[58])))
	n = m.Env.PyNumber_Add(m, bo, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto R
	}
	if 1073741823 < x {
		goto s
	}
	an = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[59])))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ap == 0 {
		goto S
	}
	br = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, v, ao)
	a = m.M
	e = br
T:
	if e != 0 {
		goto U
	}
	aH = 0
	aI = 541
V:
	aJ = m.G1
	Fn8628(m, aJ+12115, aI, aJ+775)
	a = m.M
	l = aH
	q = n
	U = 0
	goto p
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
W:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G43
	if bu == bv {
		goto X
	}
	h = c
	g = 0
	y = b + 60
	z = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aB = 0
	aC = Fn8626(m, h, y, z, aB)
	a = m.M
	if g == aB {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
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
	if aC == 0 {
		goto Y
	}
	l = c
	q = n
	U = aC
	goto p
R:
	if 1073741823 < x {
		goto w
	}
	as = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	at = m.G1
	Fn8628(m, at+12115, 540, at+775)
	a = m.M
	i = 0
	goto g
S:
	bs = m.Env.PyObject_GetAttr(m, v, ao)
	a = m.M
	e = bs
	goto T
U:
	bt = m.Env.PyObject_GetOptionalAttr(m, v, n, b+56)
	a = m.M
	if bt != 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
aa:
	c = e
	goto t
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar != 0 {
		c = ar
		goto t
	}
	aK = 541
	A = e
	T = n
	goto Q
X:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
ac:
	R = 2
	S = b + 56
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		h = o
		g = p
		y = S
		z = R
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = o
		g = p
		y = S
		z = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = o
	g = p
	y = S
	z = R
	goto j
Y:
	aH = c
	aI = 542
	goto V
}
func Fn10224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a6, b, a7, L, N, W, a8, a9, k, y, ba, bb, bc, z, X int32
	var g, bd, Y, be, Z, bf, A, bg, bh, bi, aa, ab, bj, h, bk, bl int32
	var bm, bn, ac, ad, ae, af, ag, bo, ah, bp, ai, bq, br, bs, bt, aj int32
	var O, bu, ak, bv, al, bw, bx, e, am, by, bz, an, ao, ap, aq, P int32
	var B, bA, ar, bB, Q, C, D, E, as, F, d, t, f, i, bC, bD int32
	var at, bE, R, au, S, av, T, aw, U, ax, ay, bF, bG, bH, az, aA int32
	var c, u, aB, aC, aD, aE, bI, bJ, j, aF, aG, bK, bL, bM, bN, aH int32
	var aI, aJ, aK, aL, bO, bP, bQ, G, aM, aN, aO, aP, v, aQ, aR, aS int32
	var aT, aU, aV, H, w, I, J, aW, aX, o, p, q, aY, aZ, l, n int32
	var a0, r, s, a1, a2, K, a3, a4, a5, x int32
	var bR int64
	_, _ = bc, bi
	V = 0
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	a7 = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == V {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 14963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 123923
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+123345, b)
	a = m.M
a:
	a5 = m.G1
	Fn10022(m, a5+14832, 182, a5+1738)
	a = m.M
	x = 0
c:
	m.G0 = b + 64
	return x
o:
	if h != 0 {
		goto D
	}
	l = 0
	n = 187
b:
	a0 = m.G1
	Fn10022(m, a0+14832, n, a0+1738)
	a = m.M
	r = l
	s = 0
p:
	if r == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		x = s
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		x = s
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		x = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = s
	goto c
E:
	bj = m.Env.PyObject_GetAttr(m, g, Y)
	a = m.M
	h = bj
	goto o
F:
	if k == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	bd = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[61])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if Z == 0 {
		goto E
	}
	bf = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, Y)
	a = m.M
	h = bf
	goto o
m:
	if l2 != 1 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	g = z
	goto i
n:
	a8 = m.G1
	a9 = Fn10194(m, l3, l1+l2<<2, b+56, b+52, l2, L, a8+14963)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 < 0 {
		goto F
	}
	if l2 != 0 {
		g = k
		goto i
	}
	if k != 0 {
		g = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 14963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 123923
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+123345, b+32)
	a = m.M
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto n
D:
	bk = m.G31
	if h == bk {
		goto q
	}
	bl = m.G30
	if h == bl {
		goto q
	}
	bm = m.G5
	if h != bm {
		goto I
	}
q:
	bn = m.G31
	ae = base.B2i32(h == bn)
J:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ae != 0 {
		v = 0
		goto d
	}
	bo = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[61])))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+76))
	if ai == 0 {
		goto K
	}
	bq = m.G31
	br = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, g, ah, bq)
	a = m.M
	aj = br
L:
	O = 0
	if O <= aj {
		goto M
	}
	l = O
	n = 188
	goto b
e:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		l = o
		n = p
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		l = o
		n = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = o
	n = p
	goto b
j:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if J == 0 {
		l = H
		n = I
		goto b
	}
	o = H
	p = I
	q = J
	goto e
t:
	H = aT
	w = aU
	I = aV
	J = 0
	goto j
I:
	ac = 0
	ad = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ac <= ad {
		ae = ad
		goto J
	}
	aT = ac
	aU = h
	aV = 187
	goto t
d:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		r = v
		s = aQ
		goto p
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	r = v
	s = aS
	goto p
K:
	bs = m.G31
	bt = m.Env.PyObject_SetAttr(m, g, ah, bs)
	a = m.M
	aj = bt
	goto L
M:
	bu = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[62])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if al == 0 {
		goto N
	}
	bw = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	e = bw
O:
	if e != 0 {
		goto P
	}
	l = O
	n = 190
	goto b
N:
	bx = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	e = bx
	goto O
P:
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G20
	if am == by {
		goto Q
	}
	bz = m.G21
	if am != bz {
		goto R
	}
Q:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an <= 1073741823 {
		goto S
	}
	F = 0
	d = e
	t = 0
k:
	f = 0
	i = F
f:
	if t != 0 {
		goto T
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bC != bD {
		goto U
	}
	if at <= i {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(bE+i<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if au < 1073741824 {
		T = R
		aw = au
		goto u
	}
	U = R
v:
	c = U
	u = i + 1
V:
	if f == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
W:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if j != 0 {
		goto X
	}
	o = c
	p = 191
	q = d
	goto e
x:
	if 1073741823 < Q {
		F = C
		d = D
		t = E
		goto k
	}
	as = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		F = C
		d = D
		t = E
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = C
	d = D
	t = E
	goto k
R:
	aq = 190
	P = 0
	B = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if B == P {
		aT = P
		aU = e
		aV = aq
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if ar == 0 {
		H = P
		w = e
		I = aq
		J = B
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bB
	C = -1
	D = B
	E = ar
	goto x
S:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = 0
	Q = ao
	C = ap
	D = e
	E = ap
	goto x
g:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		v = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		v = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = f
	goto d
T:
	ax = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ax != 0 {
		c = ax
		u = i
		goto V
	}
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto g
	}
	bF = m.G22
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn10056(m, ay, bG)
	a = m.M
	if bH != 0 {
		goto Y
	}
	o = f
	p = 190
	q = d
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
	U = T
	goto v
U:
	if at <= i {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		U = S
		goto v
	}
	T = S
	aw = av
	goto u
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
X:
	bK = m.G31
	if j == bK {
		goto y
	}
	bL = m.G30
	if j == bL {
		goto y
	}
	bM = m.G5
	if j != bM {
		goto Z
	}
y:
	bN = m.G31
	aI = base.B2i32(j == bN)
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if aI != 0 {
		f = c
		i = u
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
ab:
	bO = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if G != 0 {
		goto ac
	}
	o = c
	p = 192
	q = d
	goto e
Z:
	aH = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto aa
	}
	H = c
	w = j
	I = 191
	J = d
	goto j
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		f = c
		i = u
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		f = c
		i = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = c
	i = u
	goto f
}
func Fn12570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a4, b, a5, J, K, Y, L, a6, a7, l, w, a8, a9, ba, x int32
	var Z, g, i, bb, N, n, bc, aa, O, y, bd, be, bf, ab, ac, ad int32
	var P, ae, bg, z, c, d, af, bh, Q, bi, q, ag, ah, bj, bk, bl int32
	var ai, f, bm, aj, bn, ak, bo, bp, h, A, al, bq, br, r, s, am int32
	var an, R, S, ao, ap, j, o, B, C, aq, t, ar, as, at, au, av int32
	var D, aw, ax, ay, az, aA, aB, aC, u, bs, p, k, bt, aD, bu, bv int32
	var bw, bx, by, T, aE, aF, U, bz, aG, V, aH, bA, bB, W, bC, E int32
	var aI, F, aJ, aK, aL, aM, G, aN, aO, aP, aQ, aR, aS, aT, H, aU int32
	var aV, aW, aX, aY, aZ, a0, e, I, a1, a2, a3, v int32
	var bD int64
	_, _ = ba, bf
	X = 0
	a4 = m.G0
	b = a4 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	a5 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == X {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 82517
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 123923
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, y+123345, b)
	a = m.M
b:
	a3 = m.G1
	Fn12445(m, a3+82497, 44, a3+903)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
t:
	af = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[66])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[67])))
	bi = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, Q, bi)
	a = m.M
	if q == 0 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		f = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
	f = q
u:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[68])))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto C
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, f, aj)
	a = m.M
	h = bo
D:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto E
	}
	if 1073741823 < A {
		goto v
	}
	al = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G43
	if bq == br {
		goto F
	}
	j = 0
	o = h
	B = b + 60
	C = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aq = 0
	t = Fn12434(m, o, B, C, aq)
	a = m.M
	if j == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if t == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+92))
	D = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = z
	if D == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if c == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		e = t
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		e = t
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = t
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		v = e
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		v = e
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		v = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	v = e
	goto d
G:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
H:
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
I:
	bg = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	z = n
	c = P
	d = bg
	goto t
J:
	if l == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
k:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(i)+92))
	N = bb
K:
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if n == 0 {
		goto L
	}
	bc = m.G5
	if n != bc {
		goto G
	}
L:
	aa = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aa != 0 {
		N = aa
		goto K
	}
	O = 0
	z = O
	c = O
	d = O
	goto t
r:
	if l2 != 1 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	g = x
	goto k
s:
	L = 0
	a6 = m.G1
	a7 = Fn12564(m, l3, l1+l2<<2, b+56, L, b+52, l2, J, a6+82517, L)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a7 < L {
		goto J
	}
	if l2 != 0 {
		g = l
		goto k
	}
	if l != 0 {
		g = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 82517
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 123923
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+123345, b+32)
	a = m.M
	goto b
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto s
c:
	u = *(*int32)(unsafe.Add(a, uint32(i)+88))
	bs = m.G25
	if u == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bs)))
	if p != k {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = 0
	F = u
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+92))
	G = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = z
	if G == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d != 0 {
		goto R
	}
	e = g
	goto a
B:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto S
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ah, bk)
	a = m.M
	if bl == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ai = Fn12448(m, Q)
	a = m.M
	if ai == 0 {
		goto c
	}
	f = ai
	goto u
C:
	bp = m.Env.PyObject_GetAttr(m, f, aj)
	a = m.M
	h = bp
	goto D
E:
	if 1073741823 < A {
		goto c
	}
	aC = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
F:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
T:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
U:
	R = 2
	S = b + 56
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = s
		o = r
		B = S
		C = R
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = s
		o = r
		B = S
		C = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = s
	o = r
	B = S
	C = R
	goto g
e:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+92))
	H = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = z
	if H == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	a0 = m.G1
	Fn12445(m, a0+82497, 46, a0+903)
	a = m.M
	e = 0
	goto a
O:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bt)+84))
	if aD&67108864 == 0 {
		goto V
	}
	bu = Fn12571(m, p, k)
	a = m.M
	W = bu
x:
	if W == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)+88))
	E = bC
y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aI
	if E == aI {
		goto l
	}
	F = E
	goto P
V:
	bv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	if -1 < bw {
		goto f
	}
	if -1 < aD {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bx&1073741824 == 0 {
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if by&64 == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if T == 0 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if aE < 1 {
		goto e
	}
	aF = aE
	U = T + 16
X:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if bz == k {
		E = u
		goto y
	}
	aG = aF + -1
	if aG == 0 {
		goto e
	}
	aF = aG
	U = U + 4
	goto X
f:
	bB = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	W = bB
	goto x
W:
	V = p
Y:
	if V == 0 {
		goto Z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(V)+128))
	if aH != k {
		V = aH
		goto Y
	}
	E = u
	goto y
Z:
	bA = m.G14
	W = base.B2i32(k == bA)
	goto x
R:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aR <= 1073741823) {
		e = g
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = g
	goto a
}
func Fn14114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bp, b, c, bq, br, af, bs, bt, bu, bv, ag, J, bw, ah, bx int32
	var by, ai, K, bz, aj, L, bA, ak, bB, bC, al, bD, am, N, bE, an int32
	var bF, bG, ao, bH, O, l, bI, ap, P, aq, Q, ar, bJ, d, e, f int32
	var as, bK, R, bL, u, at, au, bM, bN, bO, S, j, bP, av, T, bQ int32
	var aw, bR, bS, n, q, ax, ay, az, aA, aB, aC, aD, aE, bT, A, aF int32
	var aG, U, V, W, aH, aI, X, r, Y, s, aJ, B, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, v, w, x, o, C, p, aT, D, aU, aV, aW int32
	var aX, bU, aY, k, g, bV, aZ, bW, bX, bY, bZ, b0, a0, Z, a1, aa int32
	var ab, a2, a3, ac, a4, b1, y, a5, b2, ad, ae, a6, b3, E, b4, b5 int32
	var z, a7, b6, a8, a9, h, ba, F, bb, bc, bd, be, bf, bg, i, G int32
	var bh, bi, H, bj, bk, I, bl, bm, b7, bn, b8, bo int32
	t = 0
	bp = m.G0
	b = bp - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bq {
	case 0:
		goto x
	case 1:
		goto y
	default:
		bo = t
	}
z:
	m.G0 = b + 32
	return bo
r:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bo = b8
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13817(m, l0)
	a = m.M
	goto r
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if I == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b7 == 0 {
		goto b
	}
	Fn14073(m, 0)
	a = m.M
	bn = m.G1
	Fn13806(m, bn+108988, i, bn+2798)
	a = m.M
	goto b
f:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D == aT {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bU = m.G63
	aY = 276
	if aX == aW {
		h = aY
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	if k == g {
		goto A
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if aZ&67108864 == 0 {
		goto B
	}
	bW = Fn14108(m, k, g)
	a = m.M
	ad = bW
s:
	if ad == 0 {
		h = aY
		goto c
	}
A:
	ae = m.G1
	Fn13806(m, ae+108306, 276, ae+2798)
	a = m.M
	Fn14074(m, l1, b+24, b+20, b+16)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	E = 278
	b4 = m.G6
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	z = Fn13804(m, b5, b+12, -2147483647)
	a = m.M
	if z == a6 {
		h = E
		goto c
	}
	a7 = 0
	b6 = m.G5
	Fn13839(m, z, a7, a7, b6)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		h = E
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		h = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = E
c:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	F = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if F == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if p == 0 {
		i = h
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		i = h
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		i = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = h
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = v
	C = w
	p = x
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		o = d
		C = e
		p = f
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		o = d
		C = e
		p = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = d
	C = e
	p = f
	goto f
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Y
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	if B == aK {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if s == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
y:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	if l2 == aH {
		v = V
		w = U
		x = W
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aI {
		X = l2
		r = V
		Y = U
		s = W
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI + 1
	X = l2
	r = V
	Y = U
	s = W
	goto n
x:
	br = m.G5
	if l2 == br {
		goto D
	}
	af = 271
	if l2 == 0 {
		i = af
		goto a
	}
	bs = m.G1
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.Env.PyErr_SetString(m, bu, bs+78268)
	a = m.M
	i = af
	goto a
D:
	bv = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[70])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ah == 0 {
		goto E
	}
	bx = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, J, ag, 0)
	a = m.M
	ai = bx
F:
	K = 274
	if ai < 0 {
		i = K
		goto a
	}
	bz = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[71])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+76))
	if ak == 0 {
		goto G
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, L, aj, 0)
	a = m.M
	al = bB
H:
	if al < 0 {
		i = K
		goto a
	}
	bD = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[72])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bE)+76))
	if an == 0 {
		goto I
	}
	bF = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, N, am, 0)
	a = m.M
	ao = bF
J:
	if ao < 0 {
		i = K
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	O = bH
K:
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	if l == 0 {
		goto L
	}
	bI = m.G5
	if l != bI {
		goto M
	}
L:
	ap = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ap != 0 {
		O = ap
		goto K
	}
	P = 0
	d = P
	e = P
	f = P
N:
	as = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73])))
	R = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[74])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bK, R, bL)
	a = m.M
	if u == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	j = u
Q:
	bP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[75])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aw == 0 {
		goto R
	}
	bR = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, T, av)
	a = m.M
	n = bR
S:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	q = Fn13804(m, j, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	if q == aB {
		v = d
		w = e
		x = f
		goto d
	}
	aC = Fn14083(m, l0, q, b+28)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if aC == 1 {
		goto T
	}
	if aC != 0 {
		v = d
		w = e
		x = f
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = bT
	r = d
	Y = e
	s = f
	goto n
E:
	by = m.Env.PyObject_SetAttr(m, J, ag, int32(0))
	a = m.M
	ai = by
	goto F
G:
	bC = m.Env.PyObject_SetAttr(m, L, aj, int32(0))
	a = m.M
	al = bC
	goto H
I:
	bG = m.Env.PyObject_SetAttr(m, N, am, int32(0))
	a = m.M
	ao = bG
	goto J
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
U:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
V:
	bJ = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	d = Q
	e = l
	f = bJ
	goto N
O:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto w
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, au, bN)
	a = m.M
	if bO != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	v = d
	w = e
	x = f
	goto d
w:
	S = Fn13809(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	if S == 0 {
		v = d
		w = e
		x = f
		goto d
	}
	j = S
	goto Q
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
R:
	bS = m.Env.PyObject_GetAttr(m, T, av)
	a = m.M
	n = bS
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto r
B:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if -1 < bY {
		goto g
	}
	if -1 < aZ {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if bZ&1073741824 == 0 {
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if b0&64 == 0 {
		goto g
	}
	a0 = 1
	if k == g {
		y = a0
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if Z == 0 {
		goto X
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if 1 <= a1 {
		goto Y
	}
	a5 = 0
Z:
	ad = a5
	goto s
g:
	b2 = m.Env.PyErr_GivenExceptionMatches(m, k, g)
	a = m.M
	ad = b2
	goto s
e:
	a5 = y
	goto Z
X:
	ac = k
aa:
	if ac == 0 {
		goto ab
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if a4 != g {
		ac = a4
		goto aa
	}
	y = a0
	goto e
Y:
	aa = Z + 16
	ab = a1 + -1
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = base.B2i32(a2 == g)
	if a2 == g {
		y = a3
		goto e
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab + -1
		goto ac
	}
	y = a3
	goto e
ab:
	b1 = m.G14
	y = base.B2i32(g == b1)
	goto e
}
func Fn14131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, F, a4, u, X, G, Y, H, Z, I, aa, J, ab, K, a5 int32
	var a6, L, ac, N, ad, O, ae, P, af, v, a7, a8, a9, Q, ba, bb int32
	var ag, ah, R, ai, S, bc, aj, ak, T, i, j, bd, be, bf, bg, al int32
	var am, an, f, bh, U, bi, k, ao, ap, bj, bk, bl, aq, d, bm, ar int32
	var bn, as, bo, bp, e, V, at, bq, au, br, av, bs, bt, c, bu, bv int32
	var aw, bw, ax, bx, by, bz, bA, g, ay, az, bB, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, w, l, n, o, p, aJ, W, aK, q, r, aL, aM int32
	var h, x, aN, aO, y, aP, aQ, z, aR, aS, s, A, bC, bD, bE, B int32
	var aT, aU, C, aV, aW, D, aX, aY, E, aZ, a0, a1, t int32
	var a2, bF, bG int64
	_, _ = a9, bE
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	F = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bF = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30434
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+123345, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a1 = m.G1
	Fn13806(m, a1+98425, 469, a1+2798)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30434
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+123345, b+32)
	a = m.M
	goto b
C:
	s = j + 2
	goto a
D:
	s = j + 3
	goto a
e:
	an = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[73])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[79])))
	bi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bh, U, bi)
	a = m.M
	if k == 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		d = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
	d = k
q:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[80])))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if as == 0 {
		goto F
	}
	bo = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	e = bo
G:
	V = 0
	if e != 0 {
		goto H
	}
	at = 0
	l = at
	n = at
	o = d
	p = V
f:
	Fn13761(m, o)
	a = m.M
	Fn13761(m, n)
	a = m.M
	Fn13761(m, l)
	a = m.M
	Fn13761(m, p)
	a = m.M
	aJ = m.G1
	Fn13806(m, aJ+98425, 470, aJ+2798)
	a = m.M
	W = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aK == W {
		h = W
		goto j
	}
	q = W
	r = aK
r:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		h = q
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		h = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = q
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		t = h
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		t = h
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		t = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = h
	goto d
s:
	ag = 0
	ah = (ag - l2) & 3
	if ah == ag {
		T = l2
		goto I
	}
	R = b + 96 + l2<<2
	ai = ah
	S = l2
J:
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if bc == 0 {
		s = S
		goto a
	}
	aj = S + 1
	ak = ai + -1
	if ak != 0 {
		R = R + 4
		ai = ak
		S = aj
		goto J
	}
	T = aj
I:
	if uint32(l2+-1) < 3 {
		goto e
	}
	i = b + 96 + T<<2
	j = T
K:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if bd == 0 {
		s = j
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if be != 0 {
		goto L
	}
	s = j + 1
	goto a
z:
	Q = 0
	ba = m.G1
	bb = Fn14062(m, l3, X, b+64, Q, b+96, l2, u, ba+98671, Q)
	a = m.M
	if bb < Q {
		goto b
	}
	goto s
m:
	if l2 != 4 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto e
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	K = 0
	a5 = m.G1
	a6 = Fn14062(m, l3, X, b+64, K, b+96, l2, u, a5+98671, K)
	a = m.M
	if a6 < K {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto o
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto p
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bf == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bg == 0 {
		goto D
	}
	al = 4
	am = j + al
	if am != al {
		i = i + 16
		j = am
		goto K
	}
	goto e
t:
	w = 0
	l = w
	n = w
	o = w
	p = w
	goto f
E:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto U
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ap, bk)
	a = m.M
	if bl == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aq = Fn13809(m, U)
	a = m.M
	if aq == 0 {
		goto t
	}
	d = aq
	goto q
F:
	bp = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	e = bp
	goto G
H:
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[81])))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if av == 0 {
		goto V
	}
	bs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	c = bs
W:
	if c != 0 {
		goto X
	}
	l = 0
	n = e
	o = d
	p = V
	goto f
V:
	bt = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	c = bt
	goto W
X:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G20
	if bu != bv {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aw <= bw>>1 {
		goto Z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = *(*int32)(unsafe.Add(a, uint32(bx+ax<<2)))
	g = by
u:
	if g == 0 {
		l = c
		n = e
		o = d
		p = V
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bB = m.Env.PyObject_SetAttr(m, d, e, g)
	a = m.M
	if bB != -1 {
		goto aa
	}
	l = 0
	n = e
	o = d
	p = g
	goto f
Y:
	bA = Fn14133(m, c)
	a = m.M
	g = bA
	goto u
Z:
	bz = Fn14132(m, c)
	a = m.M
	g = bz
	goto u
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		q = aG
		r = f
		goto r
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	q = aI
	r = f
	goto r
}
