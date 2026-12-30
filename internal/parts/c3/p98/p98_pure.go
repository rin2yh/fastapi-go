//go:build !arm64 && !amd64

package p98

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p97"
	"unsafe"
)

func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, O, aX, u, P, C, Q, D, R, aY, aZ, E, S, F, T int32
	var v, a0, a1, a2, a3, a4, U, G, H, V, a5, W, X, I, i, j int32
	var a6, a7, a8, a9, Y, Z, ba, k, bb, J, bc, q, aa, ab, bd, be int32
	var bf, ac, c, bg, ad, bh, ae, bi, bj, d, af, bk, ag, bl, ah, bm int32
	var bn, f, bo, bp, K, L, ai, aj, ak, al, l, e, am, an, bq, N int32
	var br, bs, g, ao, w, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, n, r, o, aG, aH, aI, aJ, aK, aL, h int32
	var aM, p, x, aN, aO, y, aP, aQ, s, z, bt, bu, bv, A, aR, aS int32
	var B, aT, aU, aV, t int32
	var bw int64
	_, _ = a2, bv
	aW = m.G0
	b = aW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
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
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+88888, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aV = m.G1
	Fn363(m, aV+81136, 887, aV+1587)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 18628
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+88888, b+32)
	a = m.M
	goto c
C:
	s = i + 2
	goto b
D:
	s = i + 3
	goto b
f:
	Z = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bb, J, bc)
	a = m.M
	if q == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
	c = q
n:
	bg = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ae == 0 {
		goto F
	}
	bi = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, k, ad)
	a = m.M
	d = bi
G:
	af = 0
	if d != 0 {
		goto H
	}
	n = 894
	r = c
	o = af
o:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if d == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if o == 0 {
		h = n
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		h = n
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = n
a:
	aM = m.G1
	Fn363(m, aM+81136, h, aM+1587)
	a = m.M
	p = 0
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = p
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		t = p
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		t = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = p
	goto e
r:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto I
	}
	G = l2
	H = b + 56 + l2<<2
	V = U
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a5 == 0 {
		s = G
		goto b
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto J
	}
	I = W
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		s = i
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto L
	}
	s = i + 1
	goto b
z:
	a3 = m.G1
	a4 = Fn574(m, l3, P, b+64, b+56, l2, u, a3+81547)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aY = m.G1
	aZ = Fn574(m, l3, P, b+64, b+56, l2, u, aY+81547)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto D
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto K
	}
	goto f
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto s
	}
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ab, be)
	a = m.M
	if bf != 0 {
		goto Q
	}
	h = 889
	goto a
s:
	ac = Fn366(m, J)
	a = m.M
	if ac != 0 {
		c = ac
		goto n
	}
	h = 889
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
F:
	bj = m.Env.PyObject_GetAttr(m, k, ad)
	a = m.M
	d = bj
	goto G
H:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto R
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, k, ag)
	a = m.M
	f = bm
S:
	if f != 0 {
		goto T
	}
	n = 895
	r = c
	o = af
	goto o
R:
	bn = m.Env.PyObject_GetAttr(m, k, ag)
	a = m.M
	f = bn
	goto S
T:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G28
	if bo == bp {
		goto U
	}
	l = c
	e = 0
	am = b + 64 | 4
	an = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	N = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	g = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	if g == 0 {
		goto W
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
X:
	w = m.Env.PyObject_Vectorcall(m, l, am, an, g)
	a = m.M
	if e == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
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
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if w != 0 {
		goto Y
	}
	h = 889
	goto a
U:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = K
	e = L
	am = b + 64
	an = 2
	goto V
W:
	if e == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	n = 889
	r = l
	o = f
	goto o
Y:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		p = aB
		goto q
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	p = aD
	goto q
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, O, aX, u, P, C, Q, D, R, aY, aZ, E, S, F, T int32
	var v, a0, a1, a2, a3, a4, U, G, H, V, a5, W, X, I, i, j int32
	var a6, a7, a8, a9, Y, Z, ba, k, bb, J, bc, q, aa, ab, bd, be int32
	var bf, ac, c, bg, ad, bh, ae, bi, bj, d, af, bk, ag, bl, ah, bm int32
	var bn, f, bo, bp, K, L, ai, aj, ak, al, l, e, am, an, bq, N int32
	var br, bs, g, ao, w, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, n, r, o, aG, aH, aI, aJ, aK, aL, h int32
	var aM, p, x, aN, aO, y, aP, aQ, s, z, bt, bu, bv, A, aR, aS int32
	var B, aT, aU, aV, t int32
	var bw int64
	_, _ = a2, bv
	aW = m.G0
	b = aW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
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
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+88888, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aV = m.G1
	Fn363(m, aV+81035, 931, aV+1587)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 18628
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+88888, b+32)
	a = m.M
	goto c
C:
	s = i + 2
	goto b
D:
	s = i + 3
	goto b
f:
	Z = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bb, J, bc)
	a = m.M
	if q == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
	c = q
n:
	bg = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ae == 0 {
		goto F
	}
	bi = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, k, ad)
	a = m.M
	d = bi
G:
	af = 0
	if d != 0 {
		goto H
	}
	n = 938
	r = c
	o = af
o:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if d == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if o == 0 {
		h = n
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		h = n
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = n
a:
	aM = m.G1
	Fn363(m, aM+81035, h, aM+1587)
	a = m.M
	p = 0
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = p
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		t = p
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		t = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = p
	goto e
r:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto I
	}
	G = l2
	H = b + 56 + l2<<2
	V = U
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a5 == 0 {
		s = G
		goto b
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto J
	}
	I = W
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		s = i
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto L
	}
	s = i + 1
	goto b
z:
	a3 = m.G1
	a4 = Fn574(m, l3, P, b+64, b+56, l2, u, a3+81547)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aY = m.G1
	aZ = Fn574(m, l3, P, b+64, b+56, l2, u, aY+81547)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto D
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto K
	}
	goto f
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto s
	}
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ab, be)
	a = m.M
	if bf != 0 {
		goto Q
	}
	h = 933
	goto a
s:
	ac = Fn366(m, J)
	a = m.M
	if ac != 0 {
		c = ac
		goto n
	}
	h = 933
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
F:
	bj = m.Env.PyObject_GetAttr(m, k, ad)
	a = m.M
	d = bj
	goto G
H:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto R
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, k, ag)
	a = m.M
	f = bm
S:
	if f != 0 {
		goto T
	}
	n = 939
	r = c
	o = af
	goto o
R:
	bn = m.Env.PyObject_GetAttr(m, k, ag)
	a = m.M
	f = bn
	goto S
T:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G28
	if bo == bp {
		goto U
	}
	l = c
	e = 0
	am = b + 64 | 4
	an = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	N = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	g = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	if g == 0 {
		goto W
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
X:
	w = m.Env.PyObject_Vectorcall(m, l, am, an, g)
	a = m.M
	if e == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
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
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if w != 0 {
		goto Y
	}
	h = 933
	goto a
U:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = K
	e = L
	am = b + 64
	an = 2
	goto V
W:
	if e == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	n = 933
	r = l
	o = f
	goto o
Y:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		p = aB
		goto q
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	p = aD
	goto q
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aY, b, S, s, T, D, U, E, V, F, W, aZ, a0, G, X int32
	var H, Y, I, Z, t, a1, a2, a3, a4, a5, aa, ab, J, K, a6, L int32
	var N, k, l, a7, a8, a9, ba, ac, ad, bb, bc, bd, be, O, bf, o int32
	var ae, af, bg, bh, bi, ag, e, bj, ah, bk, ai, bl, bm, c, aj, ak int32
	var al, f, bn, bo, P, Q, am, an, ao, ap, g, d, aq, ar, as, bp int32
	var h, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, i, n, aF int32
	var aG, aH, u, v, aI, aJ, j, aK, p, w, aL, aM, x, aN, aO, y int32
	var aP, aQ, q, z, bq, br, bs, A, aR, aS, B, aT, aU, C, aV, aW int32
	var aX, r int32
	var bt, bu int64
	_, _ = a3, bs
	R = 0
	aY = m.G0
	b = aY - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	if l3 == R {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto m
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 40360
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+88888, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aX = m.G1
	Fn762(m, aX+40341, 81, aX+2085)
	a = m.M
	r = 0
e:
	m.G0 = b + 112
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 40360
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 18628
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, z+88888, b+32)
	a = m.M
	goto c
B:
	q = l + 2
	goto b
C:
	q = l + 3
	goto b
D:
	q = l2 + K
	goto b
f:
	ad = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[11])))
	O = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, be, O, bf)
	a = m.M
	if o == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		e = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
	e = o
p:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[13])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto F
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	c = bl
G:
	if c != 0 {
		goto H
	}
	i = e
	n = 0
g:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aH = 84
	if n == 0 {
		j = aH
		goto a
	}
	u = aH
	v = n
I:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		j = u
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		j = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = u
a:
	aK = m.G1
	Fn762(m, aK+40341, j, aK+2085)
	a = m.M
	p = 0
J:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		r = p
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		r = p
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
r:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		N = l2
		goto K
	}
	J = b + 64 + l2<<2
	K = 0
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 == 0 {
		goto D
	}
	L = K + 1
	if ab^L != 3 {
		J = J + 4
		K = L
		goto L
	}
	N = l2 + L
K:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 64 + N<<2
	l = N
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		q = l
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto N
	}
	q = l + 1
	goto b
y:
	a4 = m.G1
	a5 = Fn860(m, l3, T, b+80, b+64, l2, s, a4+40360)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto r
m:
	if l2 != 3 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto f
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	aZ = m.G1
	a0 = Fn860(m, l3, T, b+80, b+64, l2, s, aZ+40360)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto r
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	goto n
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto o
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto C
	}
	ac = l + 4
	if ac != 3 {
		k = k + 16
		l = ac
		goto M
	}
	goto f
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, af, bh)
	a = m.M
	if bi != 0 {
		goto U
	}
	j = 84
	goto a
s:
	ag = Fn774(m, O)
	a = m.M
	if ag != 0 {
		e = ag
		goto p
	}
	j = 84
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
F:
	bm = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	c = bm
	goto G
H:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	al = 0
	f = m.Env.PySet_New(m, al)
	a = m.M
	if f == 0 {
		u = 89
		v = c
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G28
	if bn == bo {
		goto V
	}
	g = c
	d = al
	aq = b + 80 | 4
	ar = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	as = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	h = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[15])))
	if h == 0 {
		goto X
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
Y:
	au = m.Env.PyObject_Vectorcall(m, g, aq, ar, h)
	a = m.M
	if d == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if au != 0 {
		p = au
		goto J
	}
	j = 84
	goto a
V:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	g = P
	d = Q
	aq = b + 80
	ar = 2
	goto W
X:
	if d == 0 {
		i = f
		n = g
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		i = f
		n = g
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		i = f
		n = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = f
	n = g
	goto g
}
func Fn1115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, Y, a1, u, Z, F, aa, G, ab, H, a2, a3, I, ac, J int32
	var ad, v, a4, a5, a6, K, a7, a8, ae, L, N, af, a9, ag, ah, O int32
	var k, l, ba, bb, bc, bd, ai, q, n, g, be, P, j, bf, aj, Q int32
	var ak, R, al, bg, o, c, d, bh, bi, S, am, an, bj, bk, w, ao int32
	var T, ap, p, aq, x, ar, as, at, au, av, aw, ax, bl, bm, bn, U int32
	var bo, e, ay, az, aA, bp, aB, bq, V, aC, aD, W, aE, aF, X, aG int32
	var aH, br, bs, bt, bu, bv, y, z, aI, aJ, h, i, A, aK, aL, B int32
	var aM, aN, aO, aP, r, aQ, f, aR, aS, aT, aU, s, C, bw, bx, by int32
	var D, aV, aW, E, aX, aY, aZ, t int32
	var bz int64
	_, _ = a6, by
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bz = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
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
	Z = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 12011
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+88888, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	aZ = m.G1
	Fn956(m, aZ+11993, 181, aZ+1451)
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
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 12011
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 18628
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, C+88888, b+32)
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
	be = *(*int32)(unsafe.Add(a, uint32(g)+92))
	P = be
D:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto E
	}
	bf = m.G5
	if j != bf {
		goto F
	}
E:
	aj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aj != 0 {
		P = aj
		goto D
	}
	Q = 0
	o = Q
	c = Q
	d = Q
G:
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	if bi < 0 {
		goto H
	}
	S = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if am < 1073741824 {
		T = S
		ap = am
		goto p
	}
	p = S
q:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = o
	if x == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		f = p
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		f = p
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		f = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = p
b:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if q == 0 {
		t = f
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		t = f
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		t = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = f
	goto e
s:
	ae = (2 - l2) & 3
	if ae == 0 {
		O = l2
		goto I
	}
	L = l2
	N = b + 80 + l2<<2
	af = ae
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a9 == 0 {
		s = L
		goto a
	}
	ag = L + 1
	ah = af + -1
	if ah != 0 {
		L = ag
		N = N + 4
		af = ah
		goto J
	}
	O = ag
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = O
	l = b + 80 + O<<2
K:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if ba == 0 {
		s = k
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bb != 0 {
		goto L
	}
	s = k + 1
	goto a
y:
	K = 0
	a7 = m.G1
	a8 = Fn1094(m, l3, Z, b+64, K, b+80, l2, u, a7+12011, K)
	a = m.M
	if a8 < K {
		goto c
	}
	goto s
n:
	if l2 != 2 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	a2 = m.G1
	a3 = Fn1094(m, l3, Z, b+64, H, b+80, l2, u, a2+12011, H)
	a = m.M
	if a3 < H {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
L:
	bc = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bc == 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bd == 0 {
		goto C
	}
	ai = k + 4
	if ai != 2 {
		k = ai
		l = l + 16
		goto K
	}
	goto f
F:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
Q:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
R:
	bg = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	o = j
	c = R
	d = bg
	goto G
S:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = Fn1096(m, g, bm)
	a = m.M
	if bn != 0 {
		goto T
	}
	Fn1100(m, g, c, o, d)
	a = m.M
	h = 183
	i = ax
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if i == 0 {
		r = h
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		r = h
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		r = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = h
h:
	aQ = m.G1
	Fn956(m, aQ+11993, r, aQ+1451)
	a = m.M
	f = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
	p = T
	goto q
H:
	an = m.Env.PyObject_IsSubclass(m, n, q)
	a = m.M
	if an == -1 {
		goto S
	}
	bj = m.G12
	bk = m.G11
	if an != 0 {
		goto U
	}
	w = bj
V:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		p = w
		goto q
	}
	T = w
	ap = ao
	goto p
U:
	w = bk
	goto V
T:
	U = m.G1
	Fn956(m, U+11993, 183, U+1451)
	a = m.M
	Fn1097(m, g, b+64, b+92, b+88)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	e = Fn946(m, bo)
	a = m.M
	if e == 0 {
		goto t
	}
	ay = m.Env.PyObject_IsInstance(m, n, e)
	a = m.M
	if ay == -1 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if ay == 0 {
		goto W
	}
	bp = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aB {
		goto X
	}
	bq = m.G12
	*(*int32)(unsafe.Add(a, uint32(bq))) = aB + 1
X:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	Fn1100(m, g, c, o, d)
	a = m.M
	br = m.G12
	f = br
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn1100(m, g, c, o, d)
	a = m.M
	z = 185
	if y == 0 {
		h = z
		i = e
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		h = z
		i = e
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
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
	bs = m.Env.PyThreadState_Get(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn982(m, bs, bt, bu, bv)
	a = m.M
	Fn1100(m, g, c, o, d)
	a = m.M
	r = 187
	goto h
}
func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, T, aR, t, U, E, V, F, W, G, aS, aT, H, X, I int32
	var Y, u, aU, aV, aW, J, aX, aY, Z, K, L, aa, aZ, ab, ac, N int32
	var k, l, a0, a1, a2, a3, ad, f, n, c, o, a4, O, h, a5, ae int32
	var P, af, Q, ag, a6, v, i, j, a7, ah, a8, ai, a9, ba, d, bb int32
	var bc, bd, aj, be, bf, p, ak, al, am, w, an, ao, ap, aq, ar, as int32
	var bg, bh, bi, at, e, au, R, bj, bk, q, av, aw, ax, x, ay, az int32
	var bl, bm, bn, bo, bp, bq, S, aA, aB, y, z, aC, aD, A, aE, aF int32
	var aG, g, aH, aI, aJ, aK, r, B, br, bs, bt, C, aL, aM, D, aN int32
	var aO, aP, s int32
	var bu int64
	_, _ = aW, bt
	aQ = m.G0
	b = aQ - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bu = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto n
	}
	U = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 77611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 18628
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+88888, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	aP = m.G1
	Fn956(m, aP+77301, 433, aP+1451)
	a = m.M
	s = 0
d:
	m.G0 = b + 128
	return s
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 77611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 18628
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+88888, b+32)
	a = m.M
	goto b
y:
	r = k + 2
	goto a
z:
	r = k + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	O = a4
A:
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	if h == 0 {
		goto B
	}
	a5 = m.G5
	if h != a5 {
		goto C
	}
B:
	ae = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ae != 0 {
		O = ae
		goto A
	}
	P = 0
	v = P
	i = P
	j = P
D:
	a7 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[21])))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ai == 0 {
		goto E
	}
	a9 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, ah)
	a = m.M
	d = a9
F:
	if d == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&16 == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto q
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	p = be
G:
	if p == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(o)+92))
	w = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	if w == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if j == 0 {
		g = p
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		g = p
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		g = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
f:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if f == 0 {
		s = g
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		s = g
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		s = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = g
	goto d
t:
	Z = (2 - l2) & 3
	if Z == 0 {
		N = l2
		goto H
	}
	K = l2
	L = b + 80 + l2<<2
	aa = Z
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if aZ == 0 {
		r = K
		goto a
	}
	ab = K + 1
	ac = aa + -1
	if ac != 0 {
		K = ab
		L = L + 4
		aa = ac
		goto I
	}
	N = ab
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = N
	l = b + 80 + N<<2
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a0 == 0 {
		r = k
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a1 != 0 {
		goto K
	}
	r = k + 1
	goto a
v:
	J = 0
	aX = m.G1
	aY = Fn1094(m, l3, U, b+64, J, b+80, l2, t, aX+77611, J)
	a = m.M
	if aY < J {
		goto b
	}
	goto t
n:
	if l2 != 2 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	G = 0
	aS = m.G1
	aT = Fn1094(m, l3, U, b+64, G, b+80, l2, t, aS+77611, G)
	a = m.M
	if aT < G {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto o
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a2 == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a3 == 0 {
		goto z
	}
	ad = k + 4
	if ad != 2 {
		k = ad
		l = l + 16
		goto J
	}
	goto e
C:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
P:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Q:
	a6 = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	v = h
	i = Q
	j = a6
	goto D
E:
	ba = m.Env.PyObject_GetAttr(m, n, ah)
	a = m.M
	d = ba
	goto F
p:
	Fn926(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bg = m.G4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = Fn1096(m, o, bh)
	a = m.M
	if bi != 0 {
		goto R
	}
	Fn1100(m, o, i, v, j)
	a = m.M
	y = 435
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aG = m.G1
	Fn956(m, aG+77301, y, aG+1451)
	a = m.M
	g = 0
	goto f
q:
	bf = m.Env.PyObject_GetAttr(m, d, f)
	a = m.M
	p = bf
	goto G
R:
	at = m.G1
	Fn956(m, at+77301, 435, at+1451)
	a = m.M
	Fn1097(m, o, b+120, b+124, b+116)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	bj = m.G46
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	q = Fn949(m, bk, b+68, -2147483647, R)
	a = m.M
	if q == R {
		goto m
	}
	av = 0
	Fn992(m, q, av, av, e)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1099(m, x, b+100, b+96, b+92)
	a = m.M
	Fn1097(m, x, b+112, b+108, b+104)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1100(m, x, bl, bm, bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn982(m, x, bo, bp, bq)
	a = m.M
	Fn1100(m, o, i, v, j)
	a = m.M
	S = 437
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		y = S
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		y = S
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	y = S
	goto j
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a3, b, y, z, A, R, B, a4, a5, S, a6, T, a7, U, C int32
	var V, a8, W, a9, X, D, Y, ba, Z, bb, aa, E, ab, bc, ac, bd int32
	var ad, F, be, l, bf, bg, bh, n, ae, af, G, ag, bi, g, bj, ah int32
	var ai, bk, aj, bl, bm, ak, H, bn, bo, h, I, J, K, L, al, bp int32
	var bq, N, br, i, am, o, bs, bt, bu, p, an, ao, q, ap, aq, r int32
	var ar, as, s, at, au, av, aw, bv, bw, bx, ax, d, by, bz, O, P int32
	var ay, az, aA, aB, c, e, aC, aD, aE, bA, f, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, j, t, aS, aT, u, aU, aV, v int32
	var aW, aX, w, aY, aZ, x, a0, a1, k int32
	var a2, bB, bC, bD int64
	_, _ = bh, bu
	Q = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	y = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	if l3 == Q {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 62017
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, o+88888, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	av = m.G1
	Fn1783(m, av+61991, 1562, av+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		k = j
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = j
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = j
	goto c
a:
	aR = m.G1
	Fn1783(m, aR+61991, 1591, aR+2303)
	a = m.M
	j = 0
	goto s
m:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G28
	if by == bz {
		goto z
	}
	c = 0
	e = d
	aC = b + 96 | 4
	aD = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	f = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[26])))
	if f == 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
C:
	aG = m.Env.PyObject_Vectorcall(m, e, aC, aD, f)
	a = m.M
	if c == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aG == 0 {
		goto a
	}
	j = aG
	goto s
D:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto E
	}
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aw, bw)
	a = m.M
	if bx == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	ax = Fn1799(m, N)
	a = m.M
	if ax == 0 {
		goto a
	}
	d = ax
	goto m
o:
	al = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[27])))
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[28])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if i == 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
	d = i
	goto m
q:
	if l2 != 1 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bi = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	if g < 1073741824 {
		goto G
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
H:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = bk
I:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	if 1073741823 < H {
		goto v
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = H + 1
v:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	I = h
	J = h
	K = h
	L = h
	goto o
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
r:
	B = 0
	a4 = m.G1
	a5 = Fn1888(m, l3, l1+l2<<2, b+96, B, b+64, l2, z, a4+62017, B)
	a = m.M
	if a5 < B {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S != 0 {
		C = S
		goto J
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto K
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	C = U
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		D = V
		goto L
	}
	a8 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto M
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	D = X
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		E = Y
		goto N
	}
	ba = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Z {
		goto O
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	E = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab != 0 {
		F = ab
		goto P
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Q
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	F = ad
P:
	if l2 != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 62017
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, l+88888, b+32)
	a = m.M
	goto d
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	goto r
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if g < 1073741822 {
		goto T
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto v
G:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	if g != 1073741823 {
		goto S
	}
	goto H
T:
	bm = m.G5
	ak = g + 3
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	H = ak
	goto I
z:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
V:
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
	c = P
	e = O
	aC = b + 96
	aD = 1
	goto A
B:
	if c == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a3, b, y, z, A, R, B, a4, a5, S, a6, T, a7, U, C int32
	var V, a8, W, a9, X, D, Y, ba, Z, bb, aa, E, ab, bc, ac, bd int32
	var ad, F, be, l, bf, bg, bh, n, ae, af, G, ag, bi, g, bj, ah int32
	var ai, bk, aj, bl, bm, ak, H, bn, bo, h, I, J, K, L, al, bp int32
	var bq, N, br, i, am, o, bs, bt, bu, p, an, ao, q, ap, aq, r int32
	var ar, as, s, at, au, av, aw, bv, bw, bx, ax, d, by, bz, O, P int32
	var ay, az, aA, aB, c, e, aC, aD, aE, bA, f, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, j, t, aS, aT, u, aU, aV, v int32
	var aW, aX, w, aY, aZ, x, a0, a1, k int32
	var a2, bB, bC, bD int64
	_, _ = bh, bu
	Q = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	y = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	if l3 == Q {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60027
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, o+88888, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	av = m.G1
	Fn1783(m, av+60001, 1605, av+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		k = j
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = j
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = j
	goto c
a:
	aR = m.G1
	Fn1783(m, aR+60001, 1637, aR+2303)
	a = m.M
	j = 0
	goto s
m:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G28
	if by == bz {
		goto z
	}
	c = 0
	e = d
	aC = b + 96 | 4
	aD = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	f = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[26])))
	if f == 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
C:
	aG = m.Env.PyObject_Vectorcall(m, e, aC, aD, f)
	a = m.M
	if c == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aG == 0 {
		goto a
	}
	j = aG
	goto s
D:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto E
	}
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aw, bw)
	a = m.M
	if bx == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	ax = Fn1799(m, N)
	a = m.M
	if ax == 0 {
		goto a
	}
	d = ax
	goto m
o:
	al = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[27])))
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[28])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if i == 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
	d = i
	goto m
q:
	if l2 != 1 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bi = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	if g < 1073741824 {
		goto G
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
H:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = bk
I:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	if 1073741823 < H {
		goto v
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = H + 1
v:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	I = h
	J = h
	K = h
	L = h
	goto o
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
r:
	B = 0
	a4 = m.G1
	a5 = Fn1888(m, l3, l1+l2<<2, b+96, B, b+64, l2, z, a4+60027, B)
	a = m.M
	if a5 < B {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S != 0 {
		C = S
		goto J
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto K
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	C = U
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		D = V
		goto L
	}
	a8 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto M
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	D = X
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		E = Y
		goto N
	}
	ba = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Z {
		goto O
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	E = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab != 0 {
		F = ab
		goto P
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Q
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	F = ad
P:
	if l2 != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 60027
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, l+88888, b+32)
	a = m.M
	goto d
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	goto r
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if g < 1073741822 {
		goto T
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto v
G:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	if g != 1073741823 {
		goto S
	}
	goto H
T:
	bm = m.G5
	ak = g + 3
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	H = ak
	goto I
z:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
V:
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
	c = P
	e = O
	aC = b + 96
	aD = 1
	goto A
B:
	if c == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a3, b, y, z, A, R, B, a4, a5, S, a6, T, a7, U, C int32
	var V, a8, W, a9, X, D, Y, ba, Z, bb, aa, E, ab, bc, ac, bd int32
	var ad, F, be, l, bf, bg, bh, n, ae, af, G, ag, bi, g, bj, ah int32
	var ai, bk, aj, bl, bm, ak, H, bn, bo, h, I, J, K, L, al, bp int32
	var bq, N, br, i, am, o, bs, bt, bu, p, an, ao, q, ap, aq, r int32
	var ar, as, s, at, au, av, aw, bv, bw, bx, ax, d, by, bz, O, P int32
	var ay, az, aA, aB, c, e, aC, aD, aE, bA, f, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, j, t, aS, aT, u, aU, aV, v int32
	var aW, aX, w, aY, aZ, x, a0, a1, k int32
	var a2, bB, bC, bD int64
	_, _ = bh, bu
	Q = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	y = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	if l3 == Q {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 61831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, o+88888, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	av = m.G1
	Fn1783(m, av+61805, 3115, av+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		k = j
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = j
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = j
	goto c
a:
	aR = m.G1
	Fn1783(m, aR+61805, 3141, aR+2303)
	a = m.M
	j = 0
	goto s
m:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G28
	if by == bz {
		goto z
	}
	c = 0
	e = d
	aC = b + 96 | 4
	aD = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	f = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
	if f == 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
C:
	aG = m.Env.PyObject_Vectorcall(m, e, aC, aD, f)
	a = m.M
	if c == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aG == 0 {
		goto a
	}
	j = aG
	goto s
D:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto E
	}
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aw, bw)
	a = m.M
	if bx == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	ax = Fn1799(m, N)
	a = m.M
	if ax == 0 {
		goto a
	}
	d = ax
	goto m
o:
	al = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[27])))
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[28])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if i == 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
	d = i
	goto m
q:
	if l2 != 1 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bi = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	if g < 1073741824 {
		goto G
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
H:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = bk
I:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	if 1073741823 < H {
		goto v
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = H + 1
v:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	I = h
	J = h
	K = h
	L = h
	goto o
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
r:
	B = 0
	a4 = m.G1
	a5 = Fn1888(m, l3, l1+l2<<2, b+96, B, b+64, l2, z, a4+61831, B)
	a = m.M
	if a5 < B {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S != 0 {
		C = S
		goto J
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto K
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	C = U
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		D = V
		goto L
	}
	a8 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto M
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	D = X
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		E = Y
		goto N
	}
	ba = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Z {
		goto O
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	E = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab != 0 {
		F = ab
		goto P
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Q
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	F = ad
P:
	if l2 != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 61831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, l+88888, b+32)
	a = m.M
	goto d
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	goto r
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if g < 1073741822 {
		goto T
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto v
G:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	if g != 1073741823 {
		goto S
	}
	goto H
T:
	bm = m.G5
	ak = g + 3
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	H = ak
	goto I
z:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
V:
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
	c = P
	e = O
	aC = b + 96
	aD = 1
	goto A
B:
	if c == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aT, b, c, P, q, Q, A, R, B, S, C, T, aU, aV, D int32
	var U, E, V, F, W, r, aW, aX, aY, aZ, a0, X, Y, G, H, a1 int32
	var I, J, f, g, a2, a3, a4, a5, Z, aa, a6, a7, a8, a9, K, ba int32
	var k, ab, ac, bb, bc, bd, ad, d, e, ae, af, be, bf, bg, L, bh int32
	var bi, bj, bk, bl, bm, ag, ah, bn, bo, N, O, ai, aj, ak, al, l int32
	var h, am, an, ao, ap, aq, ar, as, at, au, i, j, av, aw, ax, ay int32
	var az, aA, aB, s, t, aC, aD, u, aE, aF, v, aG, aH, aI, aJ, n int32
	var w, bp, bq, br, x, aK, aL, y, aM, aN, z, aO, aP, aQ, aR, aS int32
	var o int32
	var bs, bt int64
	_, _ = aY, br
	p = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == p {
		o = p
		goto c
	}
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 32893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+88888, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aS = m.G1
	Fn1783(m, aS+32867, 5031, aS+2303)
	a = m.M
	o = p
c:
	m.G0 = b + 96
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 32893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 18628
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+88888, b+32)
	a = m.M
	goto d
C:
	n = g + 2
	goto b
D:
	n = g + 3
	goto b
E:
	n = l2 + H
	goto b
f:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a9, K, ba)
	a = m.M
	if k == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto G
	}
	ae = 0
	i = ae
	j = ae
s:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if i == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if j == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	aB = m.G1
	Fn1783(m, aB+32867, 5033, aB+2303)
	a = m.M
	s = 0
H:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		o = s
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		o = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = s
	goto c
u:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto I
	}
	G = b + 80 + l2<<2
	H = 0
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		goto E
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto J
	}
	J = l2 + I
I:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 == 0 {
		n = g
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a3 != 0 {
		goto L
	}
	n = g + 1
	goto b
z:
	aZ = m.G1
	a0 = Fn1888(m, l3, Q, b+64, c, b+80, l2, q, aZ+32893, 1)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto u
n:
	if l2 != 3 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aU = m.G1
	aV = Fn1888(m, l3, Q, b+64, c, b+80, l2, q, aU+32893, 1)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto o
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto p
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a4 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a5 == 0 {
		goto D
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto K
	}
	goto f
F:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ac, bc)
	a = m.M
	if bd == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn1799(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	d = ad
	goto r
G:
	af = 0
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[38])))
	bg = m.Env.PyDict_SetItem(m, e, bf, a7)
	a = m.M
	if !(af <= bg) {
		i = af
		j = e
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+84))
	bi = m.G22
	if L == bi {
		goto v
	}
	if bh&536870912 != 0 {
		goto v
	}
	bj = m.G22
	bk = m.Env.PyType_IsSubtype(m, L, bj)
	a = m.M
	if bk == 0 {
		goto T
	}
v:
	bl = Fn2016(m, e, c)
	a = m.M
	ag = bl
U:
	ah = 0
	if ah <= ag {
		goto V
	}
	i = e
	j = ah
	goto s
T:
	bm = Fn2017(m, e, c)
	a = m.M
	ag = bm
	goto U
V:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G28
	if bn == bo {
		goto W
	}
	l = d
	h = 0
	am = b + 68
	an = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ao = m.Env.PyObject_VectorcallDict(m, l, am, an, e)
	a = m.M
	if h == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if ao != 0 {
		s = ao
		goto H
	}
	goto a
W:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	l = N
	h = O
	am = b + 64
	an = 3
	goto X
}
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aT, b, c, P, q, Q, A, R, B, S, C, T, aU, aV, D int32
	var U, E, V, F, W, r, aW, aX, aY, aZ, a0, X, Y, G, H, a1 int32
	var I, J, f, g, a2, a3, a4, a5, Z, aa, a6, a7, a8, a9, K, ba int32
	var k, ab, ac, bb, bc, bd, ad, d, e, ae, af, be, bf, bg, L, bh int32
	var bi, bj, bk, bl, bm, ag, ah, bn, bo, N, O, ai, aj, ak, al, l int32
	var h, am, an, ao, ap, aq, ar, as, at, au, i, j, av, aw, ax, ay int32
	var az, aA, aB, s, t, aC, aD, u, aE, aF, v, aG, aH, aI, aJ, n int32
	var w, bp, bq, br, x, aK, aL, y, aM, aN, z, aO, aP, aQ, aR, aS int32
	var o int32
	var bs, bt int64
	_, _ = aY, br
	p = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == p {
		o = p
		goto c
	}
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 32186
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+88888, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aS = m.G1
	Fn1783(m, aS+32160, 5041, aS+2303)
	a = m.M
	o = p
c:
	m.G0 = b + 96
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 32186
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 18628
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+88888, b+32)
	a = m.M
	goto d
C:
	n = g + 2
	goto b
D:
	n = g + 3
	goto b
E:
	n = l2 + H
	goto b
f:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[39])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a9, K, ba)
	a = m.M
	if k == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto G
	}
	ae = 0
	i = ae
	j = ae
s:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if i == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if j == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	aB = m.G1
	Fn1783(m, aB+32160, 5043, aB+2303)
	a = m.M
	s = 0
H:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		o = s
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		o = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = s
	goto c
u:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto I
	}
	G = b + 80 + l2<<2
	H = 0
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		goto E
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto J
	}
	J = l2 + I
I:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 == 0 {
		n = g
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a3 != 0 {
		goto L
	}
	n = g + 1
	goto b
z:
	aZ = m.G1
	a0 = Fn1888(m, l3, Q, b+64, c, b+80, l2, q, aZ+32186, 1)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto u
n:
	if l2 != 3 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aU = m.G1
	aV = Fn1888(m, l3, Q, b+64, c, b+80, l2, q, aU+32186, 1)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto o
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto p
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a4 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a5 == 0 {
		goto D
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto K
	}
	goto f
F:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ac, bc)
	a = m.M
	if bd == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn1799(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	d = ad
	goto r
G:
	af = 0
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[38])))
	bg = m.Env.PyDict_SetItem(m, e, bf, a7)
	a = m.M
	if !(af <= bg) {
		i = af
		j = e
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+84))
	bi = m.G22
	if L == bi {
		goto v
	}
	if bh&536870912 != 0 {
		goto v
	}
	bj = m.G22
	bk = m.Env.PyType_IsSubtype(m, L, bj)
	a = m.M
	if bk == 0 {
		goto T
	}
v:
	bl = Fn2016(m, e, c)
	a = m.M
	ag = bl
U:
	ah = 0
	if ah <= ag {
		goto V
	}
	i = e
	j = ah
	goto s
T:
	bm = Fn2017(m, e, c)
	a = m.M
	ag = bm
	goto U
V:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G28
	if bn == bo {
		goto W
	}
	l = d
	h = 0
	am = b + 68
	an = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ao = m.Env.PyObject_VectorcallDict(m, l, am, an, e)
	a = m.M
	if h == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if ao != 0 {
		s = ao
		goto H
	}
	goto a
W:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	l = N
	h = O
	am = b + 64
	an = 3
	goto X
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aT, b, c, P, q, Q, A, R, B, S, C, T, aU, aV, D int32
	var U, E, V, F, W, r, aW, aX, aY, aZ, a0, X, Y, G, H, a1 int32
	var I, J, f, g, a2, a3, a4, a5, Z, aa, a6, a7, a8, a9, K, ba int32
	var k, ab, ac, bb, bc, bd, ad, d, e, ae, af, be, bf, bg, L, bh int32
	var bi, bj, bk, bl, bm, ag, ah, bn, bo, N, O, ai, aj, ak, al, l int32
	var h, am, an, ao, ap, aq, ar, as, at, au, i, j, av, aw, ax, ay int32
	var az, aA, aB, s, t, aC, aD, u, aE, aF, v, aG, aH, aI, aJ, n int32
	var w, bp, bq, br, x, aK, aL, y, aM, aN, z, aO, aP, aQ, aR, aS int32
	var o int32
	var bs, bt int64
	_, _ = aY, br
	p = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == p {
		o = p
		goto c
	}
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 32419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+88888, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aS = m.G1
	Fn1783(m, aS+32393, 5051, aS+2303)
	a = m.M
	o = p
c:
	m.G0 = b + 96
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 32419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 18628
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+88888, b+32)
	a = m.M
	goto d
C:
	n = g + 2
	goto b
D:
	n = g + 3
	goto b
E:
	n = l2 + H
	goto b
f:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[40])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a9, K, ba)
	a = m.M
	if k == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto G
	}
	ae = 0
	i = ae
	j = ae
s:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if i == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if j == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	aB = m.G1
	Fn1783(m, aB+32393, 5055, aB+2303)
	a = m.M
	s = 0
H:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		o = s
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		o = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = s
	goto c
u:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto I
	}
	G = b + 80 + l2<<2
	H = 0
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		goto E
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto J
	}
	J = l2 + I
I:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 == 0 {
		n = g
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a3 != 0 {
		goto L
	}
	n = g + 1
	goto b
z:
	aZ = m.G1
	a0 = Fn1888(m, l3, Q, b+64, c, b+80, l2, q, aZ+32419, 1)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto u
n:
	if l2 != 3 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aU = m.G1
	aV = Fn1888(m, l3, Q, b+64, c, b+80, l2, q, aU+32419, 1)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto o
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto p
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a4 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a5 == 0 {
		goto D
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto K
	}
	goto f
F:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ac, bc)
	a = m.M
	if bd == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn1799(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	d = ad
	goto r
G:
	af = 0
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[38])))
	bg = m.Env.PyDict_SetItem(m, e, bf, a7)
	a = m.M
	if !(af <= bg) {
		i = af
		j = e
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+84))
	bi = m.G22
	if L == bi {
		goto v
	}
	if bh&536870912 != 0 {
		goto v
	}
	bj = m.G22
	bk = m.Env.PyType_IsSubtype(m, L, bj)
	a = m.M
	if bk == 0 {
		goto T
	}
v:
	bl = Fn2016(m, e, c)
	a = m.M
	ag = bl
U:
	ah = 0
	if ah <= ag {
		goto V
	}
	i = e
	j = ah
	goto s
T:
	bm = Fn2017(m, e, c)
	a = m.M
	ag = bm
	goto U
V:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G28
	if bn == bo {
		goto W
	}
	l = d
	h = 0
	am = b + 68
	an = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ao = m.Env.PyObject_VectorcallDict(m, l, am, an, e)
	a = m.M
	if h == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if ao != 0 {
		s = ao
		goto H
	}
	goto a
W:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	l = N
	h = O
	am = b + 64
	an = 3
	goto X
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, aa, a4, D, ab, N, ac, O, ad, a5, a6, P, ae, Q, af int32
	var E, a7, a8, a9, ba, bb, ag, R, S, ah, bc, ai, aj, T, q, r int32
	var bd, be, bf, bg, ak, al, j, d, bh, U, bi, u, am, an, bj, bk int32
	var bl, ao, k, ap, aq, ar, bm, as, bn, at, bo, bp, g, s, t, bq int32
	var au, br, av, bs, bt, l, c, aw, ax, ay, az, bu, bv, bw, bx, aA int32
	var aB, by, F, aC, aD, n, aE, bz, aF, bA, aG, bB, bC, h, bD, aH int32
	var bE, aI, bF, bG, o, aJ, i, aK, aL, aM, aN, v, V, W, X, Y int32
	var aO, Z, aP, aQ, aR, aS, w, x, y, z, A, aT, bH, G, H, e int32
	var f, aU, aV, p, I, aW, aX, B, J, bI, bJ, bK, K, aY, aZ, L int32
	var a0, a1, a2, C int32
	var bL int64
	_, _ = a9, bK
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	bL = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto j
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto k
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 18628
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, E+88888, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	a2 = m.G1
	Fn2215(m, a2+76487, 378, a2+741)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 18628
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, J+88888, b+32)
	a = m.M
	goto c
E:
	B = q + 2
	goto b
F:
	B = q + 3
	goto b
f:
	al = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[43])))
	U = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[44])))
	bi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bh, U, bi)
	a = m.M
	if u == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		k = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	k = u
l:
	ap = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	if ap != -1 {
		goto H
	}
	W = k
	X = 0
	Y = 379
m:
	aO = 0
	w = W
	x = aO
	y = X
	z = aO
	A = Y
g:
	Fn2183(m, w)
	a = m.M
	Fn2183(m, y)
	a = m.M
	Fn2183(m, x)
	a = m.M
	Fn2183(m, z)
	a = m.M
	aT = m.G1
	Fn2215(m, aT+76487, A, aT+741)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = 0
	H = bH
n:
	if H == 0 {
		p = G
		goto i
	}
	e = G
	f = H
a:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		p = e
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		p = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = e
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		C = p
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		C = p
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		C = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = p
	goto e
o:
	ag = (2 - l2) & 3
	if ag == 0 {
		T = l2
		goto I
	}
	R = l2
	S = b + 72 + l2<<2
	ah = ag
J:
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if bc == 0 {
		B = R
		goto b
	}
	ai = R + 1
	aj = ah + -1
	if aj != 0 {
		R = ai
		S = S + 4
		ah = aj
		goto J
	}
	T = ai
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = T
	r = b + 72 + T<<2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if bd == 0 {
		B = q
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if be != 0 {
		goto L
	}
	B = q + 1
	goto b
B:
	ba = m.G1
	bb = Fn2322(m, l3, ab, b+56, b+72, l2, D, ba+76573)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto f
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	a5 = m.G1
	a6 = Fn2322(m, l3, ab, b+56, b+72, l2, D, a5+76573)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto k
L:
	bf = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bg == 0 {
		goto F
	}
	ak = q + 4
	if ak != 2 {
		q = ak
		r = r + 16
		goto K
	}
	goto f
p:
	w = 0
	x = aP
	y = aQ
	z = aR
	A = aS
	goto g
q:
	Z = 0
	aP = Z
	aQ = Z
	aR = Z
	aS = 379
	goto p
G:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto Q
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, an, bk)
	a = m.M
	if bl == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ao = Fn2218(m, U)
	a = m.M
	if ao == 0 {
		goto q
	}
	k = ao
	goto l
H:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if ap == 0 {
		goto R
	}
	bm = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[45])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if at == 0 {
		goto S
	}
	bo = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	g = bo
T:
	s = 380
	t = 0
	if g == t {
		goto s
	}
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[45])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if av == 0 {
		goto U
	}
	bs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	l = bs
V:
	if l == 0 {
		W = t
		X = g
		Y = s
		goto m
	}
	c = Fn2356(m, g, l)
	a = m.M
	if c != 0 {
		goto W
	}
	w = t
	x = l
	y = g
	z = 0
	A = s
	goto g
s:
	W = t
	X = 0
	Y = s
	goto m
t:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == 0 {
		goto X
	}
	if 1073741823 < n {
		goto u
	}
	aE = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bz = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[46])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aG == 0 {
		goto Y
	}
	bB = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	h = bB
Z:
	if h == 0 {
		goto s
	}
	bD = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[46])))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aI == 0 {
		goto aa
	}
	bF = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	o = bF
ab:
	if o != 0 {
		goto ac
	}
	aJ = 0
	w = t
	x = aJ
	y = aJ
	z = h
	A = s
	goto g
R:
	by = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[47])))
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		G = F
		H = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aC + 1
	G = F
	H = d
	goto n
S:
	bp = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	g = bp
	goto T
U:
	bt = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	l = bt
	goto V
W:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	bu = m.G11
	if c == bu {
		goto x
	}
	bv = m.G12
	if c == bv {
		goto x
	}
	bw = m.G5
	if c != bw {
		goto ad
	}
x:
	bx = m.G11
	aD = base.B2i32(c == bx)
	goto t
ad:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aD = aB
		goto t
	}
	aP = 0
	aQ = aA
	aR = c
	aS = s
	goto p
y:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	e = V
	f = d
	goto a
aa:
	bG = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	o = bG
	goto ab
X:
	if 1073741823 < n {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		V = c
		goto y
	}
	e = c
	f = d
	goto a
Y:
	bC = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	h = bC
	goto Z
ac:
	i = Fn2356(m, h, o)
	a = m.M
	if i == 0 {
		w = t
		x = o
		y = 0
		z = h
		A = s
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	if v == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		e = i
		f = d
		goto a
	}
	V = i
	goto y
}
func Fn3876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, bm, e, j, aa, bn, L, bo, w, ab, ac, bp, bq, br, ad, k int32
	var bs, ae, bt, af, bu, bv, l, ag, ah, bw, bx, N, O, ai, aj, ak int32
	var al, s, am, x, an, ao, d, ap, aq, ar, as, D, at, by, bz, au int32
	var av, aw, E, bA, ax, bB, P, F, G, H, ay, I, b, y, c, n int32
	var bC, bD, az, bE, Q, aA, R, aB, aC, S, T, aD, aE, bF, bG, bH int32
	var aF, aG, aH, aI, U, o, J, aJ, aK, aL, bI, V, bJ, z, aM, aN int32
	var bK, bL, bM, aO, i, aP, bN, W, bO, A, aQ, aR, bP, bQ, bR, aS int32
	var t, bS, bT, X, Y, aT, aU, aV, aW, B, aX, u, aY, v, aZ, a0 int32
	var a1, a2, a3, a4, a5, bU, a6, a7, a8, p, q, r, a9, ba, bb, bc int32
	var Z, f, g, h, bd, be, bf, bg, bh, bi, bj, bk, bl, C int32
	K = 0
	bm = m.G0
	e = bm - 16
	m.G0 = e
	j = m.Env.PySet_New(m, K)
	a = m.M
	if j == K {
		goto b
	}
	aa = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[48])))
	L = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bn, L, bo)
	a = m.M
	if w == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		k = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	k = w
m:
	bs = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[50])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if af == 0 {
		goto F
	}
	bu = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	l = bu
G:
	if l == 0 {
		bb = k
		goto n
	}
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
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bx = m.G28
	if bw == bx {
		goto H
	}
	s = 0
	am = e + 8
	x = l
	an = -2147483648
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	d = Fn3774(m, x, am, an)
	a = m.M
	if s == ao {
		goto f
	}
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
f:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	D = 0
	if d == D {
		bb = D
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = m.G20
	if at == by {
		goto J
	}
	bz = m.G21
	if at != bz {
		goto K
	}
J:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au <= 1073741823 {
		goto L
	}
	I = 0
	b = d
	y = 0
g:
	c = 0
	n = I
h:
	if y != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G20
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bC != bD {
		goto N
	}
	if az <= n {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bE+n<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aA < 1073741824 {
		aC = aA
		S = Q
		goto q
	}
	T = Q
r:
	o = T
	J = n + 1
O:
	if c == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	aL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[48])))
	V = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[51])))
	bJ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bI, V, bJ)
	a = m.M
	if z == 0 {
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		i = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
	i = z
s:
	aP = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[48])))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[52])))
	bO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, W, bO)
	a = m.M
	if A == 0 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	t = A
t:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = m.G28
	if bS == bT {
		goto R
	}
	B = i
	aX = -2147483646
	u = 0
	aY = e + 8
S:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	v = Fn3774(m, B, aY, aX)
	a = m.M
	if u == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	a5 = 0
	if v != 0 {
		goto T
	}
	p = a5
	q = 0
	r = o
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		f = p
		g = q
		h = b
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		f = p
		g = q
		h = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = p
	g = q
	h = b
a:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if g == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	bl = m.G1
	Fn3775(m, bl+39966, 78, bl+1996)
	a = m.M
	C = K
e:
	m.G0 = e + 16
	return C
x:
	Z = 0
	f = Z
	g = Z
	h = Z
	goto a
E:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto U
	}
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ac, bq)
	a = m.M
	if br == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ad = Fn3778(m, L)
	a = m.M
	if ad == 0 {
		goto x
	}
	k = ad
	goto m
F:
	bv = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	l = bv
	goto G
n:
	bc = 0
	f = bb
	g = bc
	h = bc
	goto a
H:
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
V:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
W:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	s = O
	am = e + 4
	x = N
	an = 1
	goto I
z:
	if 1073741823 < P {
		I = F
		b = G
		y = H
		goto g
	}
	ay = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		I = F
		b = G
		y = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = F
	b = G
	y = H
	goto g
K:
	E = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if E != 0 {
		goto X
	}
	f = D
	g = d
	h = 0
	goto a
L:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 0
	P = av
	F = aw
	G = d
	H = aw
	goto z
X:
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if ax == 0 {
		f = D
		g = d
		h = E
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bB
	F = -1
	G = E
	H = ax
	goto z
A:
	a8 = 0
	p = a8
	q = a8
	r = o
	goto d
Y:
	p = i
	q = 0
	r = o
	goto d
Z:
	U = 0
	if c != 0 {
		p = U
		q = U
		r = c
		goto d
	}
	f = 0
	g = U
	h = b
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	if c != 0 {
		goto aa
	}
	C = j
	goto e
M:
	aD = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aD != 0 {
		o = aD
		J = n
		goto O
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto c
	}
	bF = m.G37
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn3797(m, aE, bG)
	a = m.M
	if bH == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
	T = S
	goto r
N:
	if az <= n {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+16+n<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aB {
		T = R
		goto r
	}
	aC = aB
	S = R
	goto q
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aH <= 1073741823) {
		C = j
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		C = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = j
	goto e
P:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ab
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aN, bL)
	a = m.M
	if bM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aO = Fn3778(m, V)
	a = m.M
	if aO == 0 {
		goto A
	}
	i = aO
	goto s
C:
	goto Y
Q:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ac
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aR, bQ)
	a = m.M
	if bR == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aS = Fn3778(m, W)
	a = m.M
	if aS == 0 {
		goto C
	}
	t = aS
	goto t
R:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aU + 1
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	B = X
	aX = 3
	u = Y
	aY = e + 4
	goto S
T:
	bU = m.Env.PySet_Add(m, j, v)
	a = m.M
	if bU != 0 {
		p = a5
		q = v
		r = o
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		c = o
		n = J
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		c = o
		n = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = o
	n = J
	goto h
}
func Fn3878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, bm, e, j, aa, bn, L, bo, w, ab, ac, bp, bq, br, ad, k int32
	var bs, ae, bt, af, bu, bv, l, ag, ah, bw, bx, N, O, ai, aj, ak int32
	var al, s, am, x, an, ao, d, ap, aq, ar, as, D, at, by, bz, au int32
	var av, aw, E, bA, ax, bB, P, F, G, H, ay, I, b, y, c, n int32
	var bC, bD, az, bE, Q, aA, R, aB, aC, S, T, aD, aE, bF, bG, bH int32
	var aF, aG, aH, aI, U, o, J, aJ, aK, aL, bI, V, bJ, z, aM, aN int32
	var bK, bL, bM, aO, i, aP, bN, W, bO, A, aQ, aR, bP, bQ, bR, aS int32
	var t, bS, bT, X, Y, aT, aU, aV, aW, B, aX, u, aY, v, aZ, a0 int32
	var a1, a2, a3, a4, a5, bU, a6, a7, a8, p, q, r, a9, ba, bb, bc int32
	var Z, f, g, h, bd, be, bf, bg, bh, bi, bj, bk, bl, C int32
	K = 0
	bm = m.G0
	e = bm - 16
	m.G0 = e
	j = m.Env.PySet_New(m, K)
	a = m.M
	if j == K {
		goto b
	}
	aa = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[48])))
	L = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bn, L, bo)
	a = m.M
	if w == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		k = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	k = w
m:
	bs = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[53])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if af == 0 {
		goto F
	}
	bu = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	l = bu
G:
	if l == 0 {
		bb = k
		goto n
	}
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
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bx = m.G28
	if bw == bx {
		goto H
	}
	s = 0
	am = e + 8
	x = l
	an = -2147483648
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	d = Fn3774(m, x, am, an)
	a = m.M
	if s == ao {
		goto f
	}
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
f:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	D = 0
	if d == D {
		bb = D
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = m.G20
	if at == by {
		goto J
	}
	bz = m.G21
	if at != bz {
		goto K
	}
J:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au <= 1073741823 {
		goto L
	}
	I = 0
	b = d
	y = 0
g:
	c = 0
	n = I
h:
	if y != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G20
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bC != bD {
		goto N
	}
	if az <= n {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bE+n<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aA < 1073741824 {
		aC = aA
		S = Q
		goto q
	}
	T = Q
r:
	o = T
	J = n + 1
O:
	if c == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	aL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[48])))
	V = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[51])))
	bJ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bI, V, bJ)
	a = m.M
	if z == 0 {
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		i = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
	i = z
s:
	aP = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[48])))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[52])))
	bO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, W, bO)
	a = m.M
	if A == 0 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	t = A
t:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = m.G28
	if bS == bT {
		goto R
	}
	B = i
	aX = -2147483646
	u = 0
	aY = e + 8
S:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	v = Fn3774(m, B, aY, aX)
	a = m.M
	if u == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	a5 = 0
	if v != 0 {
		goto T
	}
	p = a5
	q = 0
	r = o
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		f = p
		g = q
		h = b
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		f = p
		g = q
		h = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = p
	g = q
	h = b
a:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if g == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	bl = m.G1
	Fn3775(m, bl+14427, 91, bl+1996)
	a = m.M
	C = K
e:
	m.G0 = e + 16
	return C
x:
	Z = 0
	f = Z
	g = Z
	h = Z
	goto a
E:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto U
	}
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ac, bq)
	a = m.M
	if br == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ad = Fn3778(m, L)
	a = m.M
	if ad == 0 {
		goto x
	}
	k = ad
	goto m
F:
	bv = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	l = bv
	goto G
n:
	bc = 0
	f = bb
	g = bc
	h = bc
	goto a
H:
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
V:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
W:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	s = O
	am = e + 4
	x = N
	an = 1
	goto I
z:
	if 1073741823 < P {
		I = F
		b = G
		y = H
		goto g
	}
	ay = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		I = F
		b = G
		y = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = F
	b = G
	y = H
	goto g
K:
	E = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if E != 0 {
		goto X
	}
	f = D
	g = d
	h = 0
	goto a
L:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 0
	P = av
	F = aw
	G = d
	H = aw
	goto z
X:
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if ax == 0 {
		f = D
		g = d
		h = E
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bB
	F = -1
	G = E
	H = ax
	goto z
A:
	a8 = 0
	p = a8
	q = a8
	r = o
	goto d
Y:
	p = i
	q = 0
	r = o
	goto d
Z:
	U = 0
	if c != 0 {
		p = U
		q = U
		r = c
		goto d
	}
	f = 0
	g = U
	h = b
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	if c != 0 {
		goto aa
	}
	C = j
	goto e
M:
	aD = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aD != 0 {
		o = aD
		J = n
		goto O
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto c
	}
	bF = m.G37
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn3797(m, aE, bG)
	a = m.M
	if bH == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
	T = S
	goto r
N:
	if az <= n {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+16+n<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aB {
		T = R
		goto r
	}
	aC = aB
	S = R
	goto q
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aH <= 1073741823) {
		C = j
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		C = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = j
	goto e
P:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ab
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aN, bL)
	a = m.M
	if bM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aO = Fn3778(m, V)
	a = m.M
	if aO == 0 {
		goto A
	}
	i = aO
	goto s
C:
	goto Y
Q:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ac
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aR, bQ)
	a = m.M
	if bR == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aS = Fn3778(m, W)
	a = m.M
	if aS == 0 {
		goto C
	}
	t = aS
	goto t
R:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aU + 1
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	B = X
	aX = 3
	u = Y
	aY = e + 4
	goto S
T:
	bU = m.Env.PySet_Add(m, j, v)
	a = m.M
	if bU != 0 {
		p = a5
		q = v
		r = o
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		c = o
		n = J
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		c = o
		n = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = o
	n = J
	goto h
}
func Fn4515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, a2, b, c, N, O, e, P, Q, R, a3, A, B, S, C, T int32
	var U, V, a4, a5, W, D, E, X, a6, Y, Z, F, k, l, a7, a8 int32
	var a9, ba, aa, G, ab, H, ac, s, bb, bc, bd, be, ad, I, d, bf int32
	var ae, bg, bh, af, ag, bi, ah, bj, ai, bk, bl, aj, bm, ak, bn, al int32
	var bo, bp, am, an, bq, J, br, o, ao, ap, bs, bt, bu, aq, f, bv int32
	var bw, K, L, ar, as, at, au, p, n, av, aw, h, ax, ay, az, aA int32
	var t, bx, aB, by, aC, bz, bA, aD, u, aE, aF, aG, aH, aI, g, aJ int32
	var q, v, aK, aL, w, aM, aN, aO, aP, aQ, aR, aS, r, x, bB, bC int32
	var bD, y, aT, aU, z, aV, aW, aX, aY, aZ, a0, a1, i int32
	var bE int64
	_, _ = bd, bD
	j = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == j {
		i = j
		goto b
	}
	N = 2
	if N < l2 {
		goto v
	}
	O = N
w:
	e = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if e != 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		i = j
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == 0 {
		aS = j
		goto k
	}
	i = j
b:
	m.G0 = b + 80
	return i
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a1 = m.G1
	Fn4422(m, a1+66057, 13, a1+2210)
	a = m.M
	i = j
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+88888, b+32)
	a = m.M
	goto g
y:
	r = l + 2
	goto d
z:
	r = l + 3
	goto d
k:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = aS
	goto b
x:
	R = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bE = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto g
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
A:
	U = 2
	if l2 < U {
		goto E
	}
	V = U
F:
	a4 = m.G1
	a5 = Fn4516(m, l3, l1+l2<<2, b+56, c, b+72, V, A, a4+68419, 1)
	a = m.M
	if a5 < 0 {
		goto g
	}
	if 1 < l2 {
		goto e
	}
	W = (2 - l2) & 3
	if W == 0 {
		F = l2
		goto G
	}
	D = b + 72 + l2<<2
	E = l2
	X = W
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a6 == 0 {
		r = E
		goto d
	}
	Y = E + 1
	Z = X + -1
	if Z != 0 {
		D = D + 4
		E = Y
		X = Z
		goto H
	}
	F = Y
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = b + 72 + F<<2
	l = F
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		r = l
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto J
	}
	r = l + 1
	goto d
v:
	O = l2
	goto w
e:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[56])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ae == 0 {
		goto K
	}
	bg = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, d, ad, I)
	a = m.M
	af = bg
L:
	ag = 0
	if ag <= af {
		goto M
	}
	g = 14
a:
	aJ = m.G1
	Fn4422(m, aJ+66057, g, aJ+2210)
	a = m.M
	q = ag
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		i = q
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		i = q
		goto b
	}
	aS = q
	goto k
n:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto e
E:
	V = l2
	goto F
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto z
	}
	aa = l + 4
	if aa != 2 {
		k = k + 16
		l = aa
		goto I
	}
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+88888, b)
	a = m.M
	goto c
K:
	bh = m.Env.PyObject_SetAttr(m, d, ad, I)
	a = m.M
	af = bh
	goto L
M:
	bi = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[57])))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if ai == 0 {
		goto Q
	}
	bk = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, d, ah, e)
	a = m.M
	aj = bk
R:
	if 0 <= aj {
		goto S
	}
	g = 15
	goto a
Q:
	bl = m.Env.PyObject_SetAttr(m, d, ah, e)
	a = m.M
	aj = bl
	goto R
S:
	bm = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[58])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if al == 0 {
		goto T
	}
	bo = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, d, ak, c)
	a = m.M
	am = bo
U:
	if 0 <= am {
		goto V
	}
	g = 16
	goto a
T:
	bp = m.Env.PyObject_SetAttr(m, d, ak, c)
	a = m.M
	am = bp
	goto U
V:
	an = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[59])))
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[60])))
	br = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bq, J, br)
	a = m.M
	if o == 0 {
		goto W
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		f = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
	f = o
q:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = m.G28
	if bv == bw {
		goto X
	}
	p = f
	n = 0
	av = b + 60
	aw = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	h = Fn4416(m, p, av, aw)
	a = m.M
	if n == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	t = 17
	if h == 0 {
		g = t
		goto a
	}
	bx = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[61])))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aC == 0 {
		goto Z
	}
	bz = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, aB, h)
	a = m.M
	aD = bz
aa:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD < 0 {
		goto ab
	}
	if 1073741823 < u {
		goto s
	}
	aE = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		q = aF
		goto o
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	q = aH
	goto o
W:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto t
	}
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ap, bt)
	a = m.M
	if bu != 0 {
		goto ac
	}
	g = 17
	goto a
t:
	aq = Fn4425(m, J)
	a = m.M
	if aq != 0 {
		f = aq
		goto q
	}
	g = 17
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
X:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
ad:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
ae:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	p = K
	n = L
	av = b + 56
	aw = 2
	goto Y
Z:
	bA = m.Env.PyObject_SetAttr(m, d, aB, h)
	a = m.M
	aD = bA
	goto aa
ab:
	if 1073741823 < u {
		g = t
		goto a
	}
	aI = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = t
	goto a
}
func Fn4888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, aT, b, aU, N, O, Y, P, aV, aW, q, w, aX, aY, aZ, x int32
	var Z, c, a0, aa, a1, ab, a2, y, a3, a4, a5, ac, ad, a6, h, r int32
	var a7, ae, a8, af, a9, ba, d, z, ag, ah, Q, bb, ai, aj, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, A, B, bn, R, C, ak, e int32
	var bo, al, bp, am, bq, br, s, S, bs, D, bt, bu, bv, an, f, ao int32
	var ap, bw, aq, bx, ar, by, bz, t, bA, E, bB, bC, bD, as, g, at int32
	var au, bE, av, bF, aw, bG, bH, i, ax, bI, F, bJ, bK, bL, ay, j int32
	var az, aA, G, bM, bN, bO, bP, aB, bQ, bR, bS, bT, H, I, J, K int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, T, U, V, aO int32
	var W, k, l, n, o, p, aP, u, L, aQ, aR, aS, v int32
	var bU int64
	_, _ = aZ, a5
	X = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	aU = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == X {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 89434
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, y+88888, b)
	a = m.M
b:
	aS = m.G1
	Fn4649(m, aS+74467, 502, aS+1526)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
h:
	r = 0
	if h == r {
		k = r
		l = r
		n = r
		o = r
		p = r
		goto a
	}
	a7 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[64])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if af == 0 {
		goto y
	}
	a9 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	d = a9
z:
	if d != 0 {
		goto A
	}
	z = 0
	k = z
	l = z
	n = z
	o = z
	p = h
a:
	Fn4624(m, p)
	a = m.M
	Fn4624(m, l)
	a = m.M
	Fn4624(m, k)
	a = m.M
	Fn4624(m, n)
	a = m.M
	Fn4624(m, o)
	a = m.M
	aP = m.G1
	Fn4649(m, aP+74467, 503, aP+1526)
	a = m.M
	u = r
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		v = u
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		v = u
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	if aR != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	v = u
	goto c
C:
	a6 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	h = a6
	goto h
D:
	if q == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
d:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[63])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto C
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	h = a2
	goto h
f:
	if l2 != 1 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto d
g:
	P = 0
	aV = m.G1
	aW = Fn4767(m, l3, l1+l2<<2, b+64, P, b+60, l2, N, aV+74669, P)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW < P {
		goto D
	}
	if l2 != 0 {
		c = q
		goto d
	}
	if q != 0 {
		c = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 89434
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+88888, b+32)
	a = m.M
	goto b
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto g
y:
	ba = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	d = ba
	goto z
A:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G10
	if Q != bb {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai <= 1073741823 {
		goto H
	}
	e = d
e:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[66])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if am == 0 {
		goto I
	}
	bq = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	s = bq
J:
	if s != 0 {
		goto K
	}
	S = 0
	T = S
	U = S
	V = S
j:
	k = T
	l = 0
	n = U
	o = V
	p = e
	goto a
k:
	if 1073741823 < R {
		e = C
		goto e
	}
	ak = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		e = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = C
	goto e
G:
	bc = m.G26
	if Q != bc {
		goto L
	}
	bd = m.G26
	be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = bf
l:
	if A != 0 {
		goto M
	}
	B = 0
	k = B
	l = d
	n = B
	o = B
	p = B
	goto a
H:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	R = aj
	C = d
	goto k
L:
	bg = m.G27
	if Q == bg {
		bh = m.G27
		bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
		bj = m.T0[bi].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		A = bj
		goto l
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[65])))
	bm = m.Env.PyObject_Format(m, d, bl)
	a = m.M
	A = bm
	goto l
M:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	R = bn
	C = A
	goto k
I:
	br = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	s = br
	goto J
m:
	W = 0
	k = W
	l = s
	n = W
	o = W
	p = e
	goto a
n:
	aO = 0
	k = f
	l = t
	n = aO
	o = aO
	p = e
	goto a
K:
	bs = m.G1
	D = m.Env.PyObject_Repr(m, s)
	a = m.M
	if D == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[65])))
	bu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bv = m.G10
	if bu == bv {
		f = D
		goto N
	}
	an = Fn4827(m, D, bt)
	a = m.M
	if an == 0 {
		goto m
	}
	f = an
N:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bw = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[67])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ar == 0 {
		goto O
	}
	by = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	t = by
P:
	if t != 0 {
		goto Q
	}
	ax = 0
R:
	T = f
	U = ax
	V = 0
	goto j
O:
	bz = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	t = bz
	goto P
S:
	bI = m.G1
	F = m.Env.PyObject_Repr(m, i)
	a = m.M
	if F != 0 {
		goto T
	}
	k = f
	l = i
	n = g
	o = 0
	p = e
	goto a
Q:
	bA = m.G1
	E = m.Env.PyObject_Repr(m, t)
	a = m.M
	if E == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[65])))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bD = m.G10
	if bC == bD {
		g = E
		goto U
	}
	as = Fn4827(m, E, bB)
	a = m.M
	if as == 0 {
		goto n
	}
	g = as
U:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[68])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aw == 0 {
		goto V
	}
	bG = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	i = bG
W:
	if i != 0 {
		goto S
	}
	ax = g
	goto R
V:
	bH = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	i = bH
	goto W
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[65])))
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bL = m.G10
	if bK == bL {
		j = F
		goto q
	}
	ay = Fn4827(m, F, bJ)
	a = m.M
	if ay != 0 {
		j = ay
		goto q
	}
	k = f
	l = i
	n = g
	o = 0
	p = e
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	G = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = 25
	I = 31
	J = 2
	K = 7
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aF = Fn4774(m, b+64, 8, bQ+bR+bS+bT+28, aB<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aB)>>(uint(J)%32))&K|(aC<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aC)>>(uint(J)%32))&K)|(aD<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aD)>>(uint(J)%32))&K)|(aE<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aE)>>(uint(J)%32))&K))
	a = m.M
	if aF == 0 {
		T = f
		U = g
		V = j
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	u = aF
	goto B
}
func Fn5147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, B, a0, q, R, C, S, D, T, E, U, F, V, a1, a2 int32
	var G, W, H, X, I, Y, J, Z, r, a3, a4, a5, a6, a7, aa, ab int32
	var K, ac, L, a8, ad, ae, N, h, i, a9, ba, bb, bc, af, ag, bd int32
	var ah, be, bf, ai, c, bg, aj, bh, bi, d, ak, O, bj, P, bk, n int32
	var bl, j, al, am, e, an, ao, ap, aq, bm, ar, bn, as, bo, bp, at int32
	var s, au, av, aw, ax, bq, br, bs, bt, bu, f, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, Q, k, l, aH, aI, g, t, aJ, aK, u, aL, aM int32
	var v, aN, aO, o, w, bv, bw, bx, x, aP, aQ, y, aR, aS, z, aT int32
	var aU, A, aV, aW, aX, p int32
	var aY, by, bz int64
	_, _, _ = a5, bu, bx
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	B = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	by = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	if l3 == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 56364
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 18628
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, r+88888, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	aX = m.G1
	Fn5010(m, aX+56263, 191, aX+1176)
	a = m.M
	p = 0
e:
	m.G0 = b + 128
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 56364
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 18628
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, w+88888, b+48)
	a = m.M
	goto c
C:
	o = i + 2
	goto b
D:
	o = i + 3
	goto b
f:
	bd = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[76])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aj == 0 {
		goto E
	}
	bh = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bh
F:
	if d == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if O == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bj == 0 {
		goto s
	}
	P = 0
	bk = m.G5
	n = m.Env.PySlice_New(m, bf, be, bk)
	a = m.M
	if n == P {
		f = P
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ai, n)
	a = m.M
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
	if j == 0 {
		f = P
		goto j
	}
	e = Fn5124(m, d, j)
	a = m.M
	if e != 0 {
		goto G
	}
	f = j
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
	if f == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto a
	}
	aE = f
H:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5010(m, aF+56263, 192, aF+1176)
	a = m.M
	Q = 0
	if aG == Q {
		g = Q
		goto k
	}
	k = aG
	l = Q
l:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		g = l
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		g = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = l
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		p = g
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		p = g
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = g
	goto e
v:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		N = l2
		goto I
	}
	K = b + 112 + l2<<2
	ac = ab
	L = l2
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a8 == 0 {
		o = L
		goto b
	}
	ad = L + 1
	ae = ac + -1
	if ae != 0 {
		K = K + 4
		ac = ae
		L = ad
		goto J
	}
	N = ad
I:
	if uint32(l2+-1) < 3 {
		goto f
	}
	h = b + 112 + N<<2
	i = N
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a9 == 0 {
		o = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ba != 0 {
		goto L
	}
	o = i + 1
	goto b
z:
	a6 = m.G1
	a7 = Fn5114(m, l3, R, b+80, b+112, l2, q, a6+56364)
	a = m.M
	if a7 < 0 {
		goto c
	}
	goto v
o:
	if l2 != 4 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	goto f
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn5114(m, l3, R, b+80, b+112, l2, q, a1+56364)
	a = m.M
	if a2 < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto v
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto q
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto r
L:
	bb = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bc == 0 {
		goto D
	}
	af = 4
	ag = i + af
	if ag != af {
		h = h + 16
		i = ag
		goto K
	}
	goto f
E:
	bi = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = bi
	goto F
a:
	aD = m.G1
	Fn5010(m, aD+56263, 192, aD+1176)
	a = m.M
	k = c
	l = 0
	goto l
U:
	if 1073741823 < s {
		goto a
	}
	aC = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC == 0 {
		aE = e
		goto H
	}
	goto a
s:
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = m.G1
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+52105, b)
	a = m.M
	f = 0
	goto j
G:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[76])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if as == 0 {
		goto V
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, e)
	a = m.M
	at = bo
W:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if at < 0 {
		goto U
	}
	if 1073741823 < s {
		goto y
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		k = c
		l = av
		goto l
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	k = c
	l = ax
	goto l
V:
	bp = m.Env.PyObject_SetAttr(m, c, ar, e)
	a = m.M
	at = bp
	goto W
}
func Fn5148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, B, a0, q, R, C, S, D, T, E, U, F, V, a1, a2 int32
	var G, W, H, X, I, Y, J, Z, r, a3, a4, a5, a6, a7, aa, ab int32
	var K, ac, L, a8, ad, ae, N, h, i, a9, ba, bb, bc, af, ag, bd int32
	var ah, be, bf, ai, c, bg, aj, bh, bi, d, ak, O, bj, P, bk, n int32
	var bl, j, al, am, e, an, ao, ap, aq, bm, ar, bn, as, bo, bp, at int32
	var s, au, av, aw, ax, bq, br, bs, bt, bu, f, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, Q, k, l, aH, aI, g, t, aJ, aK, u, aL, aM int32
	var v, aN, aO, o, w, bv, bw, bx, x, aP, aQ, y, aR, aS, z, aT int32
	var aU, A, aV, aW, aX, p int32
	var aY, by, bz int64
	_, _, _ = a5, bu, bx
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	B = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	by = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	if l3 == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 42013
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 18628
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, r+88888, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	aX = m.G1
	Fn5010(m, aX+41912, 194, aX+1176)
	a = m.M
	p = 0
e:
	m.G0 = b + 128
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 42013
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 18628
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, w+88888, b+48)
	a = m.M
	goto c
C:
	o = i + 2
	goto b
D:
	o = i + 3
	goto b
f:
	bd = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[77])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aj == 0 {
		goto E
	}
	bh = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bh
F:
	if d == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if O == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bj == 0 {
		goto s
	}
	P = 0
	bk = m.G5
	n = m.Env.PySlice_New(m, bf, be, bk)
	a = m.M
	if n == P {
		f = P
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ai, n)
	a = m.M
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
	if j == 0 {
		f = P
		goto j
	}
	e = Fn5124(m, d, j)
	a = m.M
	if e != 0 {
		goto G
	}
	f = j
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
	if f == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto a
	}
	aE = f
H:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5010(m, aF+41912, 195, aF+1176)
	a = m.M
	Q = 0
	if aG == Q {
		g = Q
		goto k
	}
	k = aG
	l = Q
l:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		g = l
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		g = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = l
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		p = g
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		p = g
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = g
	goto e
v:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		N = l2
		goto I
	}
	K = b + 112 + l2<<2
	ac = ab
	L = l2
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a8 == 0 {
		o = L
		goto b
	}
	ad = L + 1
	ae = ac + -1
	if ae != 0 {
		K = K + 4
		ac = ae
		L = ad
		goto J
	}
	N = ad
I:
	if uint32(l2+-1) < 3 {
		goto f
	}
	h = b + 112 + N<<2
	i = N
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a9 == 0 {
		o = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ba != 0 {
		goto L
	}
	o = i + 1
	goto b
z:
	a6 = m.G1
	a7 = Fn5114(m, l3, R, b+80, b+112, l2, q, a6+42013)
	a = m.M
	if a7 < 0 {
		goto c
	}
	goto v
o:
	if l2 != 4 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	goto f
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn5114(m, l3, R, b+80, b+112, l2, q, a1+42013)
	a = m.M
	if a2 < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto v
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto q
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto r
L:
	bb = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bc == 0 {
		goto D
	}
	af = 4
	ag = i + af
	if ag != af {
		h = h + 16
		i = ag
		goto K
	}
	goto f
E:
	bi = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = bi
	goto F
a:
	aD = m.G1
	Fn5010(m, aD+41912, 195, aD+1176)
	a = m.M
	k = c
	l = 0
	goto l
U:
	if 1073741823 < s {
		goto a
	}
	aC = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC == 0 {
		aE = e
		goto H
	}
	goto a
s:
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = m.G1
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+52105, b)
	a = m.M
	f = 0
	goto j
G:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[77])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if as == 0 {
		goto V
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, e)
	a = m.M
	at = bo
W:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if at < 0 {
		goto U
	}
	if 1073741823 < s {
		goto y
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		k = c
		l = av
		goto l
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	k = c
	l = ax
	goto l
V:
	bp = m.Env.PyObject_SetAttr(m, c, ar, e)
	a = m.M
	at = bp
	goto W
}
func Fn6600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, U, aZ, z, V, G, W, H, X, I, a0, a1, J, Y, K int32
	var Z, A, a2, a3, a4, L, a5, a6, aa, N, O, ab, a7, ac, ad, P int32
	var t, u, a8, a9, ba, bb, ae, af, k, d, bc, Q, bd, v, ag, ah int32
	var be, bf, bg, ai, l, aj, ak, al, am, an, ao, R, bh, ap, bi, aq int32
	var bj, bk, g, B, bl, ar, bm, as, bn, bo, n, c, at, au, av, aw int32
	var bp, bq, br, bs, ax, ay, az, o, aA, bt, aB, bu, aC, bv, bw, h int32
	var bx, aD, by, aE, bz, bA, p, aF, i, aG, aH, aI, aJ, w, S, aK int32
	var aL, aM, q, r, s, aN, T, aO, e, f, aP, aQ, j, C, aR, aS int32
	var x, D, bB, bC, bD, E, aT, aU, F, aV, aW, aX, y int32
	var bE int64
	_, _ = a4, bD
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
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
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto k
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 18628
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, A+88888, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aX = m.G1
	Fn6328(m, aX+76353, 379, aX+2057)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, D+88888, b+32)
	a = m.M
	goto d
B:
	x = t + 2
	goto c
C:
	x = t + 3
	goto c
g:
	af = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[80])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[81])))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bc, Q, bd)
	a = m.M
	if v == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		l = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	l = v
l:
	aj = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aj == -1 {
		aL = l
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if aj != 0 {
		goto E
	}
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		R = am
		goto F
	}
	ao = m.G12
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	R = ao
F:
	if d != 0 {
		e = R
		f = d
		goto a
	}
	j = R
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		y = j
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		y = j
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		y = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = j
	goto f
o:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto G
	}
	N = l2
	O = b + 72 + l2<<2
	ab = aa
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a7 == 0 {
		x = N
		goto c
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto H
	}
	P = ac
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = P
	u = b + 72 + P<<2
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8 == 0 {
		x = t
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if a9 != 0 {
		goto J
	}
	x = t + 1
	goto c
y:
	L = 0
	a5 = m.G1
	a6 = Fn6525(m, l3, V, b+56, L, b+72, l2, z, a5+76573, L)
	a = m.M
	if a6 < L {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	a0 = m.G1
	a1 = Fn6525(m, l3, V, b+56, I, b+72, l2, z, a0+76573, I)
	a = m.M
	if a1 < I {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
J:
	ba = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ba == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bb == 0 {
		goto C
	}
	ae = t + 4
	if ae != 2 {
		t = ae
		u = u + 16
		goto I
	}
	goto g
a:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		j = e
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		j = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	goto h
b:
	Fn6289(m, r)
	a = m.M
	Fn6289(m, q)
	a = m.M
	Fn6289(m, s)
	a = m.M
	aN = m.G1
	Fn6328(m, aN+76353, 380, aN+2057)
	a = m.M
	T = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == T {
		j = T
		goto h
	}
	e = T
	f = aO
	goto a
m:
	aM = 0
	q = aM
	r = aL
	s = aM
	goto b
p:
	aL = 0
	goto m
D:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto O
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ah, bf)
	a = m.M
	if bg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ai = Fn6335(m, Q)
	a = m.M
	if ai == 0 {
		goto p
	}
	l = ai
	goto l
E:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[82])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto P
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	g = bj
Q:
	B = 0
	if g == B {
		goto q
	}
	bl = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[82])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if as == 0 {
		goto R
	}
	bn = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	n = bn
S:
	if n != 0 {
		goto T
	}
	q = 0
	r = g
	s = B
	goto b
P:
	bk = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	g = bk
	goto Q
q:
	aK = 0
	q = aK
	r = aK
	s = B
	goto b
R:
	bo = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	n = bo
	goto S
T:
	c = Fn6588(m, g, n)
	a = m.M
	if c == 0 {
		q = n
		r = g
		s = B
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bp = m.G11
	if c == bp {
		goto t
	}
	bq = m.G12
	if c == bq {
		goto t
	}
	br = m.G5
	if c != br {
		goto U
	}
t:
	bs = m.G11
	az = base.B2i32(c == bs)
V:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == 0 {
		goto W
	}
	if 1073741823 < o {
		goto u
	}
	aA = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bt = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[83])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aC == 0 {
		goto X
	}
	bv = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	h = bv
Y:
	if h == 0 {
		goto q
	}
	bx = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[83])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aE == 0 {
		goto Z
	}
	bz = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	p = bz
aa:
	if p != 0 {
		goto ab
	}
	aF = 0
	q = aF
	r = aF
	s = h
	goto b
U:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ax <= ay {
		az = ay
		goto V
	}
	q = 0
	r = ax
	s = c
	goto b
v:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = S
	f = d
	goto a
Z:
	bA = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	p = bA
	goto aa
W:
	if 1073741823 < o {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		S = c
		goto v
	}
	e = c
	f = d
	goto a
X:
	bw = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	h = bw
	goto Y
ab:
	i = Fn6588(m, h, p)
	a = m.M
	if i == 0 {
		q = p
		r = 0
		s = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		e = i
		f = d
		goto a
	}
	S = i
	goto v
}
func Fn6613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, U, aZ, z, V, G, W, H, X, I, a0, a1, J, Y, K int32
	var Z, A, a2, a3, a4, L, a5, a6, aa, N, O, ab, a7, ac, ad, P int32
	var t, u, a8, a9, ba, bb, ae, af, k, d, bc, Q, bd, v, ag, ah int32
	var be, bf, bg, ai, l, aj, ak, al, am, an, ao, R, bh, ap, bi, aq int32
	var bj, bk, g, B, bl, ar, bm, as, bn, bo, n, c, at, au, av, aw int32
	var bp, bq, br, bs, ax, ay, az, o, aA, bt, aB, bu, aC, bv, bw, h int32
	var bx, aD, by, aE, bz, bA, p, aF, i, aG, aH, aI, aJ, w, S, aK int32
	var aL, aM, q, r, s, aN, T, aO, e, f, aP, aQ, j, C, aR, aS int32
	var x, D, bB, bC, bD, E, aT, aU, F, aV, aW, aX, y int32
	var bE int64
	_, _ = a4, bD
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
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
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto k
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 18628
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, A+88888, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aX = m.G1
	Fn6328(m, aX+76137, 480, aX+2057)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, D+88888, b+32)
	a = m.M
	goto d
B:
	x = t + 2
	goto c
C:
	x = t + 3
	goto c
g:
	af = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[80])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[84])))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bc, Q, bd)
	a = m.M
	if v == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		l = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	l = v
l:
	aj = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aj == -1 {
		aL = l
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if aj != 0 {
		goto E
	}
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		R = am
		goto F
	}
	ao = m.G12
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	R = ao
F:
	if d != 0 {
		e = R
		f = d
		goto a
	}
	j = R
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		y = j
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		y = j
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		y = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = j
	goto f
o:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto G
	}
	N = l2
	O = b + 72 + l2<<2
	ab = aa
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a7 == 0 {
		x = N
		goto c
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto H
	}
	P = ac
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = P
	u = b + 72 + P<<2
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8 == 0 {
		x = t
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if a9 != 0 {
		goto J
	}
	x = t + 1
	goto c
y:
	L = 0
	a5 = m.G1
	a6 = Fn6525(m, l3, V, b+56, L, b+72, l2, z, a5+76573, L)
	a = m.M
	if a6 < L {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	a0 = m.G1
	a1 = Fn6525(m, l3, V, b+56, I, b+72, l2, z, a0+76573, I)
	a = m.M
	if a1 < I {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
J:
	ba = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ba == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bb == 0 {
		goto C
	}
	ae = t + 4
	if ae != 2 {
		t = ae
		u = u + 16
		goto I
	}
	goto g
a:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		j = e
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		j = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	goto h
b:
	Fn6289(m, r)
	a = m.M
	Fn6289(m, q)
	a = m.M
	Fn6289(m, s)
	a = m.M
	aN = m.G1
	Fn6328(m, aN+76137, 481, aN+2057)
	a = m.M
	T = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == T {
		j = T
		goto h
	}
	e = T
	f = aO
	goto a
m:
	aM = 0
	q = aM
	r = aL
	s = aM
	goto b
p:
	aL = 0
	goto m
D:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto O
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ah, bf)
	a = m.M
	if bg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ai = Fn6335(m, Q)
	a = m.M
	if ai == 0 {
		goto p
	}
	l = ai
	goto l
E:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[82])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto P
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	g = bj
Q:
	B = 0
	if g == B {
		goto q
	}
	bl = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[82])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if as == 0 {
		goto R
	}
	bn = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	n = bn
S:
	if n != 0 {
		goto T
	}
	q = 0
	r = g
	s = B
	goto b
P:
	bk = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	g = bk
	goto Q
q:
	aK = 0
	q = aK
	r = aK
	s = B
	goto b
R:
	bo = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	n = bo
	goto S
T:
	c = Fn6588(m, g, n)
	a = m.M
	if c == 0 {
		q = n
		r = g
		s = B
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bp = m.G11
	if c == bp {
		goto t
	}
	bq = m.G12
	if c == bq {
		goto t
	}
	br = m.G5
	if c != br {
		goto U
	}
t:
	bs = m.G11
	az = base.B2i32(c == bs)
V:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == 0 {
		goto W
	}
	if 1073741823 < o {
		goto u
	}
	aA = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bt = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[85])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aC == 0 {
		goto X
	}
	bv = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	h = bv
Y:
	if h == 0 {
		goto q
	}
	bx = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[85])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aE == 0 {
		goto Z
	}
	bz = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	p = bz
aa:
	if p != 0 {
		goto ab
	}
	aF = 0
	q = aF
	r = aF
	s = h
	goto b
U:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ax <= ay {
		az = ay
		goto V
	}
	q = 0
	r = ax
	s = c
	goto b
v:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = S
	f = d
	goto a
Z:
	bA = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	p = bA
	goto aa
W:
	if 1073741823 < o {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		S = c
		goto v
	}
	e = c
	f = d
	goto a
X:
	bw = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	h = bw
	goto Y
ab:
	i = Fn6588(m, h, p)
	a = m.M
	if i == 0 {
		q = p
		r = 0
		s = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		e = i
		f = d
		goto a
	}
	S = i
	goto v
}
func Fn6906(m *base.Module) int32 {
	a := m.M
	var aa, b, A, c, l, ab, ac, ad, ae, af, B, n, ag, ah, ai, aj int32
	var ak, C, h, al, am, an, ao, ap, aq, ar, D, o, as, at, au, av int32
	var aw, ax, E, p, ay, az, aA, aB, aC, aD, F, d, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, G, u, aM, aN, aO, aP, aQ, H, v, aR, aS, aT int32
	var aU, aV, I, w, aW, aX, aY, aZ, a0, J, q, a1, a2, a3, a4, a5 int32
	var a6, K, r, a7, a8, a9, ba, bb, bc, L, e, bd, be, bf, bg, bh int32
	var bi, bj, bk, N, i, bl, bm, bn, bo, bp, bq, br, O, s, bs, bt int32
	var bu, bv, bw, bx, P, f, by, bz, bA, bB, bC, bD, bE, bF, Q, j int32
	var bG, bH, bI, bJ, bK, bL, bM, R, g, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, S, t, bV, bW, bX, bY, bZ, b0, T, k, b1, b2, b3, b4, b5 int32
	var b6, b7, U, V, W, y, X, z, Y, Z, x int32
	var b8, b9 int64
	aa = m.G0
	b = aa - 96
	m.G0 = b
	A = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		x = A
		goto b
	}
	l = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	b8 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = b8
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	B = Fn6934(m, b+76, b+80, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92]))) = B
	if B == 0 {
		goto a
	}
	n = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	b9 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = b9
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	C = Fn6934(m, b+72, b+80, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	D = Fn6934(m, b+68, b+80, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102]))) = D
	if D == 0 {
		goto a
	}
	o = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	E = Fn6934(m, b+64, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	F = Fn6934(m, b+60, b+80, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	G = Fn6934(m, b+56, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116]))) = G
	if G == 0 {
		goto a
	}
	u = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	H = Fn6934(m, b+52, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120]))) = H
	if H == 0 {
		goto a
	}
	v = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	I = Fn6934(m, b+48, b+80, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124]))) = I
	if I == 0 {
		goto a
	}
	w = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[126])))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	J = Fn6934(m, b+44, b+80, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127]))) = J
	if J == 0 {
		goto a
	}
	q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	K = Fn6934(m, b+40, b+80, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132]))) = K
	if K == 0 {
		goto a
	}
	r = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89])))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135])))
	L = Fn6934(m, b+36, b+80, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	N = Fn6934(m, b+32, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	O = Fn6934(m, b+28, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	P = Fn6934(m, b+24, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151]))) = P
	if P == 0 {
		goto a
	}
	f = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	Q = Fn6934(m, b+20, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	R = Fn6934(m, b+16, b+80, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	S = Fn6934(m, b+12, b+80, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163]))) = S
	if S == 0 {
		goto a
	}
	t = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[165])))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[166])))
	T = Fn6934(m, b+8, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[167]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	U = Fn6934(m, b+4, b+80, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169]))) = U
	if U == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		x = 0
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	y = 0
	if W == y {
		Z = y
		goto c
	}
	x = y
b:
	m.G0 = b + 96
	return x
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = Z
	goto b
a:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		x = A
		goto b
	}
	z = -1
	Y = X + z
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		x = z
		goto b
	}
	Z = z
	goto c
}
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bG, g, c, bH, bI, al, bJ, bK, bL, bM, P, j, bN, am, Q int32
	var an, R, ao, bO, S, T, U, ap, aq, ar, as, at, au, k, l, n int32
	var o, av, aw, bP, bQ, u, ax, ay, az, aA, aB, bR, F, aC, aD, p int32
	var V, W, X, G, aE, aF, bS, aG, aH, aI, aJ, bT, bU, aK, aL, aM int32
	var v, e, f, i, aN, w, aO, x, aP, h, b, aQ, bV, Y, bW, y int32
	var aR, aS, bX, bY, bZ, aT, d, b0, b1, b2, b3, aU, b4, aV, Z, aW int32
	var aa, ab, aX, aY, ac, aZ, b5, z, a0, ad, ae, a1, b6, a2, af, q int32
	var b7, b8, b9, H, ag, a3, ah, a4, ca, a5, ai, a6, cb, a7, A, aj int32
	var cc, I, a8, a9, cd, ce, J, ba, bb, bc, bd, be, bf, ak, K, bg int32
	var bh, bi, bj, L, bk, bl, bm, bn, bo, bp, bq, br, cf, B, C, D int32
	var E, bs, N, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, O int32
	var r, cg, bF, ch, s int32
	_ = ce
	t = 0
	bG = m.G0
	g = bG - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bH {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		s = t
	}
b:
	m.G0 = g + 16
	return s
A:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = ch
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6947(m, l0)
	a = m.M
	goto A
a:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == 0 {
		goto f
	}
	Fn7141(m, 1)
	a = m.M
	bF = m.G1
	Fn6933(m, bF+3820, r, bF+944)
	a = m.M
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	s = O
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	if i != 0 {
		goto M
	}
	aN = 0
	h = aN
	b = aN
h:
	aQ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[170])))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[171])))
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bV, Y, bW)
	a = m.M
	if y == 0 {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		d = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
	d = y
C:
	if b == d {
		I = 1
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if -1 < b1 {
		goto j
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if b2&64 == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	if -1 < aU {
		goto D
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if b4&64 == 0 {
		goto D
	}
	aV = 1
	if b == d {
		z = aV
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Z == 0 {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if 1 <= aW {
		goto P
	}
	a0 = 0
Q:
	I = a0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cd == h {
		goto F
	}
	ce = m.Env.PyException_SetTraceback(m, i, h)
	a = m.M
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	if J == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if b == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if I != 0 {
		goto R
	}
	ak = 0
	B = ak
	C = ak
	D = ak
	E = 153
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = v
	if N == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if D == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C == 0 {
		r = E
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		r = E
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		r = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = E
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bS = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[172])))
	if aG == 0 {
		goto T
	}
	aH = m.G1
	aI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[172]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+811844+aI<<2+1620)))
	m.Env.X_Py_NewReference(m, aJ)
	a = m.M
	O = aJ
	goto B
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
U:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	u = m.Env.PyObject_VectorcallMethod(m, bQ, g+4, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto G
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if u == 0 {
		v = k
		e = l
		f = n
		goto g
	}
	az = Fn7139(m, l0, u, g+12)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto H
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if az == 1 {
		goto V
	}
	if az != 0 {
		v = k
		e = l
		f = n
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = bR
	V = k
	W = l
	X = n
	goto s
L:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	if l2 == au {
		v = ar
		e = as
		f = at
		goto g
	}
	k = ar
	l = as
	n = at
	goto u
K:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	if l2 == ap {
		v = S
		e = T
		f = U
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		p = l2
		V = S
		W = T
		X = U
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	p = l2
	V = S
	W = T
	X = U
	goto s
J:
	bI = m.G5
	if l2 == bI {
		goto W
	}
	al = 150
	if l2 == 0 {
		r = al
		goto a
	}
	bJ = m.G1
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+22567)
	a = m.M
	r = al
	goto a
W:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	P = bM
X:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto Y
	}
	bN = m.G5
	if j != bN {
		goto Z
	}
Y:
	am = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if am != 0 {
		P = am
		goto X
	}
	Q = 0
	k = Q
	l = Q
	n = Q
	goto u
Z:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
aa:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ab:
	bO = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = R
	n = bO
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
T:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[173])))
	aK = m.Env.X_PyObject_GC_New(m, bU)
	a = m.M
	if aK != 0 {
		O = aK
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		s = t
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		s = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = t
	goto b
M:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
ac:
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if x == 0 {
		h = 0
		b = w
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		h = x
		b = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	h = x
	b = w
	goto h
N:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ad
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aS, bY)
	a = m.M
	if bZ == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aT = Fn6936(m, Y)
	a = m.M
	if aT != 0 {
		d = aT
		goto C
	}
ae:
	B = i
	C = h
	D = b
	E = 154
	goto S
j:
	cc = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	I = cc
	goto i
D:
	if aU&67108864 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ad {
		goto af
	}
	aj = 0
I:
	I = aj
	goto i
c:
	a0 = z
	goto Q
O:
	ac = b
ag:
	if ac == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if aZ != d {
		ac = aZ
		goto ag
	}
	z = aV
	goto c
P:
	aa = Z + 16
	ab = aW + -1
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	aY = base.B2i32(aX == d)
	if aX == d {
		z = aY
		goto c
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab + -1
		goto ai
	}
	z = aY
	goto c
ah:
	b5 = m.G18
	z = base.B2i32(d == b5)
	goto c
af:
	ae = d + 16
	a1 = ad
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b == b6 {
		goto ak
	}
	a2 = a1 + -1
	if a2 != 0 {
		ae = ae + 4
		a1 = a2
		goto aj
	}
	af = 0
al:
	q = *(*int32)(unsafe.Add(a, uint32(d+16+af<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if b9&64 == 0 {
		goto d
	}
	H = 1
	if b == q {
		A = H
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ag == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if a3 < 1 {
		goto d
	}
	ah = ag + 16
	a4 = a3
an:
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca == q {
		A = H
		goto e
	}
	a5 = a4 + -1
	if a5 == 0 {
		goto d
	}
	ah = ah + 4
	a4 = a5
	goto an
ak:
	aj = 1
	goto I
e:
	aj = A
	goto I
ao:
	A = 0
	goto e
d:
	a7 = af + 1
	if a7 != ad {
		af = a7
		goto al
	}
	goto ao
am:
	ai = b
ap:
	if ai == 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if a6 != q {
		ai = a6
		goto ap
	}
	A = H
	goto e
aq:
	cb = m.G18
	if q == cb {
		A = H
		goto e
	}
	goto d
R:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bg
	if K == bg {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = v
	if L == 0 {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		goto f
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = br + 1
	goto f
}
func Fn7171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bG, g, c, bH, bI, al, bJ, bK, bL, bM, P, j, bN, am, Q int32
	var an, R, ao, bO, S, T, U, ap, aq, ar, as, at, au, k, l, n int32
	var o, av, aw, bP, bQ, u, ax, ay, az, aA, aB, bR, F, aC, aD, p int32
	var V, W, X, G, aE, aF, bS, aG, aH, aI, aJ, bT, bU, aK, aL, aM int32
	var v, e, f, i, aN, w, aO, x, aP, h, b, aQ, bV, Y, bW, y int32
	var aR, aS, bX, bY, bZ, aT, d, b0, b1, b2, b3, aU, b4, aV, Z, aW int32
	var aa, ab, aX, aY, ac, aZ, b5, z, a0, ad, ae, a1, b6, a2, af, q int32
	var b7, b8, b9, H, ag, a3, ah, a4, ca, a5, ai, a6, cb, a7, A, aj int32
	var cc, I, a8, a9, cd, ce, J, ba, bb, bc, bd, be, bf, ak, K, bg int32
	var bh, bi, bj, L, bk, bl, bm, bn, bo, bp, bq, br, cf, B, C, D int32
	var E, bs, N, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, O int32
	var r, cg, bF, ch, s int32
	_ = ce
	t = 0
	bG = m.G0
	g = bG - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bH {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		s = t
	}
b:
	m.G0 = g + 16
	return s
A:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = ch
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6947(m, l0)
	a = m.M
	goto A
a:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == 0 {
		goto f
	}
	Fn7141(m, 1)
	a = m.M
	bF = m.G1
	Fn6933(m, bF+16167, r, bF+944)
	a = m.M
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	s = O
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	if i != 0 {
		goto M
	}
	aN = 0
	h = aN
	b = aN
h:
	aQ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[170])))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[171])))
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bV, Y, bW)
	a = m.M
	if y == 0 {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		d = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
	d = y
C:
	if b == d {
		I = 1
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if -1 < b1 {
		goto j
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if b2&64 == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	if -1 < aU {
		goto D
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if b4&64 == 0 {
		goto D
	}
	aV = 1
	if b == d {
		z = aV
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Z == 0 {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if 1 <= aW {
		goto P
	}
	a0 = 0
Q:
	I = a0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cd == h {
		goto F
	}
	ce = m.Env.PyException_SetTraceback(m, i, h)
	a = m.M
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	if J == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if b == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if I != 0 {
		goto R
	}
	ak = 0
	B = ak
	C = ak
	D = ak
	E = 160
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = v
	if N == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if D == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C == 0 {
		r = E
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		r = E
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		r = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = E
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bS = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[172])))
	if aG == 0 {
		goto T
	}
	aH = m.G1
	aI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[172]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+811844+aI<<2+1620)))
	m.Env.X_Py_NewReference(m, aJ)
	a = m.M
	O = aJ
	goto B
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
U:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	u = m.Env.PyObject_VectorcallMethod(m, bQ, g+4, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto G
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if u == 0 {
		v = k
		e = l
		f = n
		goto g
	}
	az = Fn7139(m, l0, u, g+12)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto H
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if az == 1 {
		goto V
	}
	if az != 0 {
		v = k
		e = l
		f = n
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = bR
	V = k
	W = l
	X = n
	goto s
L:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	if l2 == au {
		v = ar
		e = as
		f = at
		goto g
	}
	k = ar
	l = as
	n = at
	goto u
K:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	if l2 == ap {
		v = S
		e = T
		f = U
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		p = l2
		V = S
		W = T
		X = U
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	p = l2
	V = S
	W = T
	X = U
	goto s
J:
	bI = m.G5
	if l2 == bI {
		goto W
	}
	al = 157
	if l2 == 0 {
		r = al
		goto a
	}
	bJ = m.G1
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+22567)
	a = m.M
	r = al
	goto a
W:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	P = bM
X:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto Y
	}
	bN = m.G5
	if j != bN {
		goto Z
	}
Y:
	am = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if am != 0 {
		P = am
		goto X
	}
	Q = 0
	k = Q
	l = Q
	n = Q
	goto u
Z:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
aa:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ab:
	bO = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = R
	n = bO
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
T:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[173])))
	aK = m.Env.X_PyObject_GC_New(m, bU)
	a = m.M
	if aK != 0 {
		O = aK
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		s = t
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		s = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = t
	goto b
M:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
ac:
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if x == 0 {
		h = 0
		b = w
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		h = x
		b = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	h = x
	b = w
	goto h
N:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ad
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aS, bY)
	a = m.M
	if bZ == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aT = Fn6936(m, Y)
	a = m.M
	if aT != 0 {
		d = aT
		goto C
	}
ae:
	B = i
	C = h
	D = b
	E = 161
	goto S
j:
	cc = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	I = cc
	goto i
D:
	if aU&67108864 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ad {
		goto af
	}
	aj = 0
I:
	I = aj
	goto i
c:
	a0 = z
	goto Q
O:
	ac = b
ag:
	if ac == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if aZ != d {
		ac = aZ
		goto ag
	}
	z = aV
	goto c
P:
	aa = Z + 16
	ab = aW + -1
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	aY = base.B2i32(aX == d)
	if aX == d {
		z = aY
		goto c
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab + -1
		goto ai
	}
	z = aY
	goto c
ah:
	b5 = m.G18
	z = base.B2i32(d == b5)
	goto c
af:
	ae = d + 16
	a1 = ad
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b == b6 {
		goto ak
	}
	a2 = a1 + -1
	if a2 != 0 {
		ae = ae + 4
		a1 = a2
		goto aj
	}
	af = 0
al:
	q = *(*int32)(unsafe.Add(a, uint32(d+16+af<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if b9&64 == 0 {
		goto d
	}
	H = 1
	if b == q {
		A = H
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ag == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if a3 < 1 {
		goto d
	}
	ah = ag + 16
	a4 = a3
an:
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca == q {
		A = H
		goto e
	}
	a5 = a4 + -1
	if a5 == 0 {
		goto d
	}
	ah = ah + 4
	a4 = a5
	goto an
ak:
	aj = 1
	goto I
e:
	aj = A
	goto I
ao:
	A = 0
	goto e
d:
	a7 = af + 1
	if a7 != ad {
		af = a7
		goto al
	}
	goto ao
am:
	ai = b
ap:
	if ai == 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if a6 != q {
		ai = a6
		goto ap
	}
	A = H
	goto e
aq:
	cb = m.G18
	if q == cb {
		A = H
		goto e
	}
	goto d
R:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bg
	if K == bg {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = v
	if L == 0 {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		goto f
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = br + 1
	goto f
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bG, g, c, bH, bI, al, bJ, bK, bL, bM, P, j, bN, am, Q int32
	var an, R, ao, bO, S, T, U, ap, aq, ar, as, at, au, k, l, n int32
	var o, av, aw, bP, bQ, u, ax, ay, az, aA, aB, bR, F, aC, aD, p int32
	var V, W, X, G, aE, aF, bS, aG, aH, aI, aJ, bT, bU, aK, aL, aM int32
	var v, e, f, i, aN, w, aO, x, aP, h, b, aQ, bV, Y, bW, y int32
	var aR, aS, bX, bY, bZ, aT, d, b0, b1, b2, b3, aU, b4, aV, Z, aW int32
	var aa, ab, aX, aY, ac, aZ, b5, z, a0, ad, ae, a1, b6, a2, af, q int32
	var b7, b8, b9, H, ag, a3, ah, a4, ca, a5, ai, a6, cb, a7, A, aj int32
	var cc, I, a8, a9, cd, ce, J, ba, bb, bc, bd, be, bf, ak, K, bg int32
	var bh, bi, bj, L, bk, bl, bm, bn, bo, bp, bq, br, cf, B, C, D int32
	var E, bs, N, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, O int32
	var r, cg, bF, ch, s int32
	_ = ce
	t = 0
	bG = m.G0
	g = bG - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bH {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		s = t
	}
b:
	m.G0 = g + 16
	return s
A:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = ch
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6947(m, l0)
	a = m.M
	goto A
a:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == 0 {
		goto f
	}
	Fn7141(m, 1)
	a = m.M
	bF = m.G1
	Fn6933(m, bF+31207, r, bF+944)
	a = m.M
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	s = O
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	if i != 0 {
		goto M
	}
	aN = 0
	h = aN
	b = aN
h:
	aQ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[170])))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[171])))
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bV, Y, bW)
	a = m.M
	if y == 0 {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		d = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
	d = y
C:
	if b == d {
		I = 1
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if -1 < b1 {
		goto j
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if b2&64 == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	if -1 < aU {
		goto D
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if b4&64 == 0 {
		goto D
	}
	aV = 1
	if b == d {
		z = aV
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Z == 0 {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if 1 <= aW {
		goto P
	}
	a0 = 0
Q:
	I = a0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cd == h {
		goto F
	}
	ce = m.Env.PyException_SetTraceback(m, i, h)
	a = m.M
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	if J == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if b == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if I != 0 {
		goto R
	}
	ak = 0
	B = ak
	C = ak
	D = ak
	E = 167
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = v
	if N == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if D == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C == 0 {
		r = E
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		r = E
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		r = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = E
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bS = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[172])))
	if aG == 0 {
		goto T
	}
	aH = m.G1
	aI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[172]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+811844+aI<<2+1620)))
	m.Env.X_Py_NewReference(m, aJ)
	a = m.M
	O = aJ
	goto B
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
U:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	u = m.Env.PyObject_VectorcallMethod(m, bQ, g+4, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto G
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if u == 0 {
		v = k
		e = l
		f = n
		goto g
	}
	az = Fn7139(m, l0, u, g+12)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto H
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if az == 1 {
		goto V
	}
	if az != 0 {
		v = k
		e = l
		f = n
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = bR
	V = k
	W = l
	X = n
	goto s
L:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	if l2 == au {
		v = ar
		e = as
		f = at
		goto g
	}
	k = ar
	l = as
	n = at
	goto u
K:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	if l2 == ap {
		v = S
		e = T
		f = U
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		p = l2
		V = S
		W = T
		X = U
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	p = l2
	V = S
	W = T
	X = U
	goto s
J:
	bI = m.G5
	if l2 == bI {
		goto W
	}
	al = 164
	if l2 == 0 {
		r = al
		goto a
	}
	bJ = m.G1
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+22567)
	a = m.M
	r = al
	goto a
W:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	P = bM
X:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto Y
	}
	bN = m.G5
	if j != bN {
		goto Z
	}
Y:
	am = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if am != 0 {
		P = am
		goto X
	}
	Q = 0
	k = Q
	l = Q
	n = Q
	goto u
Z:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
aa:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ab:
	bO = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = R
	n = bO
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
T:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[173])))
	aK = m.Env.X_PyObject_GC_New(m, bU)
	a = m.M
	if aK != 0 {
		O = aK
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		s = t
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		s = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = t
	goto b
M:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
ac:
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if x == 0 {
		h = 0
		b = w
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		h = x
		b = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	h = x
	b = w
	goto h
N:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ad
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aS, bY)
	a = m.M
	if bZ == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aT = Fn6936(m, Y)
	a = m.M
	if aT != 0 {
		d = aT
		goto C
	}
ae:
	B = i
	C = h
	D = b
	E = 168
	goto S
j:
	cc = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	I = cc
	goto i
D:
	if aU&67108864 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ad {
		goto af
	}
	aj = 0
I:
	I = aj
	goto i
c:
	a0 = z
	goto Q
O:
	ac = b
ag:
	if ac == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if aZ != d {
		ac = aZ
		goto ag
	}
	z = aV
	goto c
P:
	aa = Z + 16
	ab = aW + -1
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	aY = base.B2i32(aX == d)
	if aX == d {
		z = aY
		goto c
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab + -1
		goto ai
	}
	z = aY
	goto c
ah:
	b5 = m.G18
	z = base.B2i32(d == b5)
	goto c
af:
	ae = d + 16
	a1 = ad
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b == b6 {
		goto ak
	}
	a2 = a1 + -1
	if a2 != 0 {
		ae = ae + 4
		a1 = a2
		goto aj
	}
	af = 0
al:
	q = *(*int32)(unsafe.Add(a, uint32(d+16+af<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if b9&64 == 0 {
		goto d
	}
	H = 1
	if b == q {
		A = H
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ag == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if a3 < 1 {
		goto d
	}
	ah = ag + 16
	a4 = a3
an:
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca == q {
		A = H
		goto e
	}
	a5 = a4 + -1
	if a5 == 0 {
		goto d
	}
	ah = ah + 4
	a4 = a5
	goto an
ak:
	aj = 1
	goto I
e:
	aj = A
	goto I
ao:
	A = 0
	goto e
d:
	a7 = af + 1
	if a7 != ad {
		af = a7
		goto al
	}
	goto ao
am:
	ai = b
ap:
	if ai == 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if a6 != q {
		ai = a6
		goto ap
	}
	A = H
	goto e
aq:
	cb = m.G18
	if q == cb {
		A = H
		goto e
	}
	goto d
R:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bg
	if K == bg {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = v
	if L == 0 {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		goto f
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = br + 1
	goto f
}
func Fn7754(m *base.Module) int32 {
	a := m.M
	var U, b, w, c, s, V, W, X, Y, Z, x, d, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, y, p, ar int32
	var as, at, au, av, aw, z, i, ax, ay, az, aA, aB, aC, aD, aE, A int32
	var j, aF, aG, aH, aI, aJ, aK, aL, aM, B, e, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, C, aW, aX, aY, aZ, D, f, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, E, q, bd, be, bf, bg, bh, bi int32
	var F, o, bj, bk, bl, bm, bn, bo, bp, G, r, bq, br, bs, bt, bu int32
	var bv, H, k, bw, bx, by, bz, bA, bB, bC, bD, I, l, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, J, n, bM, bN, bO, bP, bQ, bR, bS, bT, K int32
	var g, bU, bV, bW, bX, bY, bZ, L, b0, b1, b2, b3, N, h, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, O, P, Q, u, R, v, S, T, t int32
	var cd int64
	U = m.G0
	b = U - 128
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	s = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	X = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	x = Fn7767(m, b+60, b+64, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	y = Fn7767(m, b+56, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[176])))
	av = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	z = Fn7767(m, b+52, b+64, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	A = Fn7767(m, b+48, b+64, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	B = Fn7767(m, b+44, b+64, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	D = Fn7767(m, b+40, b+64, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	E = Fn7767(m, b+36, b+64, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231]))) = E
	if E == 0 {
		goto a
	}
	q = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176])))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234])))
	F = Fn7767(m, b+32, b+64, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237])))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	G = Fn7767(m, b+28, b+64, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[239]))) = G
	if G == 0 {
		goto a
	}
	r = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[241])))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	H = Fn7767(m, b+24, b+64, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243]))) = H
	if H == 0 {
		goto a
	}
	k = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[237])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[247])))
	I = Fn7767(m, b+20, b+64, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[248]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241])))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[250])))
	J = Fn7767(m, b+16, b+64, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[251]))) = J
	if J == 0 {
		goto a
	}
	n = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176])))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253])))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	K = Fn7767(m, b+12, b+64, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255]))) = K
	if K == 0 {
		goto a
	}
	g = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	cd = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bZ
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[261])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	N = Fn7767(m, b+8, b+64, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[263]))) = N
	if N == 0 {
		goto a
	}
	h = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	O = Fn7767(m, b+4, b+64, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270]))) = O
	if O == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		t = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	u = 0
	if Q == u {
		T = u
		goto c
	}
	t = u
b:
	m.G0 = b + 128
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = T
	goto b
a:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		t = w
		goto b
	}
	v = -1
	S = R + v
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		t = v
		goto b
	}
	T = v
	goto c
}
func Fn8409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, i, b, ak, al, s, am, an, ao, e, D, ap, aq, ar, j, as int32
	var at, E, F, k, l, G, H, I, au, f, t, c, av, J, aw, u int32
	var K, v, L, N, w, x, ax, O, P, g, y, Q, R, ay, az, aA int32
	var h, S, T, U, V, W, X, z, Y, Z, n, aa, ab, o, A, ac int32
	var aB, ad, aC, B, ae, aD, aE, af, p, ag, ah, d, q, aF, ai, r int32
	var C int32
	_ = ar
	aj = m.G0
	i = aj - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ak {
	case 0:
		goto m
	case 1:
		goto n
	default:
		C = 0
	}
g:
	m.G0 = i + 16
	return C
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8306(m, l0)
	a = m.M
	C = r
	goto g
a:
	Fn8270(m, d)
	a = m.M
	q = 0
	Fn8270(m, q)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == q {
		r = q
		goto b
	}
	ai = m.G1
	Fn8411(m)
	a = m.M
	Fn8293(m, ai+22065, 214, ai+1768)
	a = m.M
	r = q
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	if n == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		d = z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		ad = A
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = aB
o:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ad
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ae {
		af = B
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	af = aE
p:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = o
	goto g
c:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		r = U
		goto b
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	r = W
	goto b
j:
	Q = m.T0[y].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Q != 0 {
		X = P
		z = g
		Y = y
		Z = Q
		goto h
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		h = g
		goto c
	}
	ay = m.G37
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = Fn8319(m, R, az)
	a = m.M
	if aA == 0 {
		d = g
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = g
	goto c
q:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	if O == 0 {
		d = k
		goto a
	}
	P = -1
	g = k
	y = O
	goto j
f:
	av = m.G20
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != av {
		goto r
	}
	if J <= f {
		h = c
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aw+f<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K < 1073741824 {
		N = K
		w = u
		goto k
	}
	x = u
l:
	X = f + 1
	z = c
	Y = 0
	Z = x
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	if l2 == G {
		d = l
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 0 {
		P = H
		g = l
		y = I
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = H
	t = au
	c = l
	goto f
m:
	al = m.G5
	if l2 == al {
		goto s
	}
	s = 0
	if l2 == s {
		d = s
		goto a
	}
	am = m.G1
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	m.Env.PyErr_SetString(m, ao, am+22475)
	a = m.M
	d = s
	goto a
s:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(i))) = D + 82728
		ap = m.G42
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		ar = m.Env.PyErr_Format(m, aq, D+6390, i)
		a = m.M
		d = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = m.G20
	if j == as {
		goto t
	}
	at = m.G21
	if j != at {
		goto u
	}
t:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		f = E
		t = j
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	f = E
	t = j
	c = e
	goto f
u:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto q
	}
	d = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
	x = w
	goto l
r:
	if J <= f {
		h = c
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		x = v
		goto l
	}
	N = L
	w = v
	goto k
}
func Fn8692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, bf, b, ad, u, O, P, ae, Q, af, R, ag, S, bg, bh, ah int32
	var v, ai, T, aj, w, ak, U, bi, x, bj, bk, bl, y, al, am, z int32
	var an, ao, A, ap, V, W, X, aq, B, ar, Y, C, as, i, j, at int32
	var D, Z, au, bm, av, aw, p, bn, k, bo, ax, ay, az, bp, bq, br int32
	var E, aA, aB, F, aC, aD, aE, aa, bs, aF, aG, aH, aI, aJ, c, aK int32
	var aL, aM, G, aN, bt, aO, aP, g, bu, bv, aQ, aR, aS, aT, e, aU int32
	var aV, bw, q, bx, by, bz, bA, bB, d, aW, aX, bC, bD, aY, r, H int32
	var aZ, ab, a0, a1, a2, a3, bE, I, ac, a4, l, n, o, a5, h, f int32
	var a6, a7, J, a8, a9, K, ba, bb, L, bc, bd, s int32
	var bF, bG, be, N int64
	_, _, _, _, _ = bl, bn, bo, br, bu
	t = 0
	bf = m.G0
	b = bf - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ad = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == t {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 14740
	bo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	ax = k + 4318
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 1 {
		goto B
	}
	ay = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	if l2 < 1 {
		goto D
	}
	az = k + 18628
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, k+88888, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aE = m.G1
	Fn8555(m, aE+14727, 113, aE+2168)
	a = m.M
	s = 0
d:
	m.G0 = b + 96
	return s
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		s = f
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		s = f
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		s = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	s = f
	goto d
a:
	Fn8517(m, l)
	a = m.M
	a5 = m.G1
	Fn8555(m, a5+14727, o, a5+2168)
	a = m.M
	h = n
	f = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
G:
	aM = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[275])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[276])))
	if aN < 1 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bt != 32 {
		goto r
	}
	aO = m.G1
	aP = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[276]))) = aP
	g = *(*int32)(unsafe.Add(a, uint32(aO+827732+aP<<2)+2940))
	N = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	bu = m.Env.PyObject_Init(m, g, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
J:
	bw = m.G2
	q = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[277])))
	by = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[278])))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[279])))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[280])))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[281])))
	d = Fn8694(m, bx, bw+4707, by, e, bz, bA, bB)
	a = m.M
	if d == 0 {
		r = e
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = m.G21
	if bC != bD {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if aY <= 1073741823 {
		goto L
	}
	h = c
	f = d
	goto b
t:
	aa = 0
	bs = *(*int32)(unsafe.Add(a, uint32(D)+152))
	aF = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, D, aa)
	a = m.M
	if aF != 0 {
		c = aF
		goto q
	}
	aG = 113
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		l = aa
		n = aH
		o = aG
		goto a
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	l = aa
	n = aJ
	o = aG
	goto a
e:
	at = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[273])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[274])))
	if au < 1 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bm != 16 {
		goto t
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[274]))) = aw
	p = *(*int32)(unsafe.Add(a, uint32(av+827732+aw<<2)+2904))
	be = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(p))) = be
	bn = m.Env.PyObject_Init(m, p, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto q
l:
	switch l2 + -1 {
	case 0:
		V = 0
		W = t
		goto u
	case 1:
		ao = t
		goto v
	case 2:
		goto M
	default:
		goto y
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
m:
	S = 0
	bg = m.G1
	bh = Fn8685(m, l3, l1+l2<<2, b+64, S, b+80, l2, O, bg+14740, S)
	a = m.M
	if bh < S {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah != 0 {
		T = ah
		goto N
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ai + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	T = v
N:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj != 0 {
		U = aj
		goto P
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	U = w
P:
	if l2 != 0 {
		i = T
		j = U
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bi != 0 {
		i = T
		j = U
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 14740
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 89434
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, x+88888, b+32)
	a = m.M
	goto f
n:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	goto m
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	goto n
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto o
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if V != 0 {
		Y = V
		goto V
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	Y = B
V:
	if W != 0 {
		i = Y
		j = W
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+12))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	i = Y
	j = C
	goto e
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	V = A
	W = ao
	goto u
M:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	ao = z
	goto v
z:
	ax = k + 5029
	goto A
B:
	ay = 1
	goto C
D:
	az = k + 89434
	goto E
w:
	if 1073741823 < ac {
		h = c
		f = I
		goto b
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		h = c
		f = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = c
	f = I
	goto b
K:
	a3 = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if a3 == 0 {
		l = d
		n = c
		o = 115
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	I = a3
	ac = bE
	goto w
L:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	I = d
	ac = a2
	goto w
k:
	H = 115
	aZ = m.G1
	Fn8555(m, aZ+20625, H, aZ+2168)
	a = m.M
	ab = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		l = ab
		n = c
		o = H
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		l = ab
		n = c
		o = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = ab
	n = c
	o = H
	goto a
r:
	bv = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aQ = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aQ != 0 {
		e = aQ
		goto H
	}
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		r = aR
		goto k
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	r = aT
	goto k
}
func Fn8797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, a5, b, T, E, F, U, G, V, H, W, I, a6, a7, X, a8 int32
	var n, Y, J, Z, a9, o, aa, K, ba, p, bb, bc, bd, q, ab, ac int32
	var r, ad, ae, s, af, L, N, O, ag, be, t, ah, P, bf, u, ai int32
	var v, w, d, aj, bg, ak, bh, al, bi, f, bj, am, an, ao, bk, bl int32
	var bm, x, ap, aq, y, ar, as, at, bn, c, bo, au, bp, av, bq, br int32
	var aw, bs, bt, bu, bv, ax, ay, z, az, aA, aB, aC, aD, bw, Q, bx int32
	var h, aE, aF, by, bz, bA, aG, e, bB, bC, R, S, aH, aI, aJ, aK int32
	var i, aL, g, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, A, j int32
	var aX, aY, B, aZ, a0, C, a1, a2, D, a3, a4, k int32
	var bD, bE int64
	_, _, _ = bd, bj, bm
	l = 0
	a5 = m.G0
	b = a5 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	if l3 == l {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 10527
	bj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	am = f + 4318
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto E
	}
	an = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto G
	}
	ao = f + 18628
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, f+88888, b)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	at = m.G1
	Fn8555(m, at+10514, 983, at+2168)
	a = m.M
	k = 0
b:
	m.G0 = b + 96
	return k
p:
	if c == 0 {
		goto g
	}
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[286])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+64))
	if av == 0 {
		goto I
	}
	bq = m.G1
	br = m.Env.Py_EnterRecursiveCall(m, bq+9520)
	a = m.M
	if br != 0 {
		goto h
	}
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aw != 0 {
		z = aw
		goto q
	}
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs != 0 {
		goto h
	}
	bt = m.G1
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+36487)
	a = m.M
h:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	aU = d
	aV = 989
J:
	aW = m.G1
	Fn8555(m, aW+10514, aV, aW+2168)
	a = m.M
	A = aU
	j = 0
K:
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		k = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		k = j
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = j
	goto b
L:
	bn = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	c = bn
	goto p
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
M:
	bg = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[285])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if al == 0 {
		goto L
	}
	bi = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	c = bi
	goto p
l:
	switch l2 + -1 {
	case 0:
		L = l
		N = 0
		goto s
	case 1:
		ae = l
		goto t
	case 2:
		goto N
	default:
		goto B
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	I = 0
	a6 = m.G1
	a7 = Fn8685(m, l3, l1+l2<<2, b+80, I, b+64, l2, E, a6+10527, I)
	a = m.M
	if a7 < I {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X != 0 {
		J = X
		goto O
	}
	a8 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[284])))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	J = n
O:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		K = Z
		goto Q
	}
	a9 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[285])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	K = o
Q:
	if l2 != 0 {
		v = K
		w = J
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ba != 0 {
		v = K
		w = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 10527
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 89434
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, p+88888, b+32)
	a = m.M
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	goto m
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	goto n
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	goto o
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	if N != 0 {
		P = N
		goto W
	}
	be = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[284])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	P = t
W:
	if L != 0 {
		v = L
		w = P
		goto c
	}
	bf = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[285])))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = u
	w = P
	goto c
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	L = ae
	N = s
	goto s
N:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = r
	goto t
C:
	am = f + 5029
	goto D
E:
	an = 1
	goto F
G:
	ao = f + 89434
	goto H
q:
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
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aD = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[287])))
	Q = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[288])))
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bw, Q, bx)
	a = m.M
	if h == 0 {
		goto ab
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		e = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aE + 1
	e = h
w:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = m.G28
	if bB == bC {
		goto ac
	}
	i = e
	aL = b + 80 | 4
	g = 0
	aM = -2147483645
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aN = Fn8545(m, i, aL, aM)
	a = m.M
	if g == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if aN != 0 {
		A = z
		j = aN
		goto K
	}
y:
	aU = z
	aV = 990
	goto J
I:
	ax = 0
	ay = m.Env.PyObject_Call(m, c, au, ax)
	a = m.M
	if ay == ax {
		goto h
	}
	z = ay
	goto q
ab:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ae
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, aF, bz)
	a = m.M
	if bA == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aG = Fn8562(m, Q)
	a = m.M
	if aG == 0 {
		goto y
	}
	e = aG
	goto w
ac:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
af:
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	i = R
	aL = b + 80
	g = S
	aM = 4
	goto ad
}
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aX, b, R, q, S, A, T, B, U, C, V, D, aY, aZ, E int32
	var W, F, X, G, Y, r, a0, a1, a2, H, a3, a4, Z, aa, I, J int32
	var a5, K, L, f, g, a6, a7, a8, a9, ab, ac, ba, ad, h, bb, N int32
	var bc, l, ae, af, bd, be, bf, ag, c, bg, ah, bh, ai, bi, bj, i int32
	var bk, bl, O, P, aj, ak, al, am, n, j, an, ao, ap, d, aq, ar int32
	var as, at, au, av, bm, aw, bn, ax, bo, bp, e, bq, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, s, aH, aI, aJ, k, t, aK, aL, u, aM, aN int32
	var v, aO, aP, o, w, br, bs, bt, x, aQ, aR, y, aS, aT, z, aU int32
	var aV, aW, p int32
	var bu, bv int64
	_, _ = a2, bt
	Q = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	R = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	if l3 == Q {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	S = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 77211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, r+88888, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aW = m.G1
	Fn9206(m, aW+77041, 138, aW+2134)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 77211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 18628
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+88888, b+32)
	a = m.M
	goto c
C:
	o = g + 2
	goto b
D:
	o = g + 3
	goto b
E:
	o = l2 + J
	goto b
f:
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[291])))
	N = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[292])))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bb, N, bc)
	a = m.M
	if l == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		c = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	c = l
o:
	bg = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[293])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ai == 0 {
		goto G
	}
	bi = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, h, ah)
	a = m.M
	i = bi
H:
	if i == 0 {
		s = c
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G28
	if bk == bl {
		goto I
	}
	n = c
	j = 0
	an = b + 80 | 4
	ao = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	ap = 0
	d = Fn9204(m, n, an, ao, ap)
	a = m.M
	if j == ap {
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
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if d == 0 {
		goto a
	}
	bm = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[294])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ax == 0 {
		goto K
	}
	bo = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, h, aw)
	a = m.M
	e = bo
L:
	if e == 0 {
		goto s
	}
	bq = m.Env.PyObject_SetItem(m, e, ad, d)
	a = m.M
	if bq < 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		k = aC
		goto v
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	k = aE
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		p = k
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		p = k
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		p = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto e
w:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		L = l2
		goto M
	}
	I = b + 64 + l2<<2
	J = 0
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a5 == 0 {
		goto E
	}
	K = J + 1
	if aa^K != 3 {
		I = I + 4
		J = K
		goto N
	}
	L = l2 + K
M:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 64 + L<<2
	g = L
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6 == 0 {
		o = g
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a7 != 0 {
		goto P
	}
	o = g + 1
	goto b
z:
	H = 0
	a3 = m.G1
	a4 = Fn9333(m, l3, S, b+80, H, b+64, l2, q, a3+77211, H)
	a = m.M
	if a4 < H {
		goto c
	}
	goto w
l:
	if l2 != 3 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = 0
	aY = m.G1
	aZ = Fn9333(m, l3, S, b+80, D, b+64, l2, q, aY+77211, D)
	a = m.M
	if aZ < D {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto m
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	goto n
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a8 == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a9 == 0 {
		goto D
	}
	ab = g + 4
	if ab != 3 {
		f = f + 16
		g = ab
		goto O
	}
	goto f
a:
	aJ = m.G1
	Fn9206(m, aJ+77041, 139, aJ+2134)
	a = m.M
	k = 0
	goto v
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto W
	}
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, af, be)
	a = m.M
	if bf == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ag = Fn9209(m, N)
	a = m.M
	if ag == 0 {
		goto a
	}
	c = ag
	goto o
G:
	bj = m.Env.PyObject_GetAttr(m, h, ah)
	a = m.M
	i = bj
	goto H
p:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
I:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
X:
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
Y:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	n = O
	j = P
	an = b + 80
	ao = 4
	goto J
K:
	bp = m.Env.PyObject_GetAttr(m, h, aw)
	a = m.M
	e = bp
	goto L
s:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if e == 0 {
		goto a
	}
	s = e
	goto p
}
func Fn9420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a3, b, P, Q, g, R, a4, A, B, S, C, T, U, V, a5 int32
	var W, a6, X, D, E, Y, a7, Z, aa, F, j, k, a8, a9, ba, bb int32
	var ab, G, ac, H, ad, t, bc, bd, be, bf, ae, bg, I, bh, af, bi int32
	var bj, e, bk, ag, bl, ah, bm, bn, c, ai, aj, ak, bo, J, bp, o int32
	var al, am, bq, br, bs, an, f, bt, bu, K, L, ao, ap, aq, ar, as int32
	var p, l, at, au, N, av, aw, ax, ay, i, d, az, aA, bv, aB, bw int32
	var bx, aC, by, bz, bA, bB, aD, aE, u, aF, aG, aH, aI, h, aJ, aK int32
	var q, aL, aM, aN, aO, aP, n, v, aQ, aR, w, aS, aT, aU, aV, r int32
	var x, bC, bD, bE, y, aW, aX, z, aY, aZ, a0, a1, a2, s int32
	var bF int64
	_, _ = be, bE
	O = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = 2
	if P < l2 {
		goto y
	}
	Q = P
z:
	g = m.Env.PyTuple_FromArray(m, l1+8, Q+-2)
	a = m.M
	if g == 0 {
		s = O
		goto c
	}
	R = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	bF = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto n
	}
	if A == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
A:
	U = 2
	if l2 < U {
		goto E
	}
	V = U
F:
	a5 = m.G1
	W = 0
	a6 = Fn9333(m, l3, l1+l2<<2, b+56, 0, b+72, V, A, a5+29715, W)
	a = m.M
	if a6 < W {
		goto n
	}
	if 1 < l2 {
		goto d
	}
	X = (2 - l2) & 3
	if X == 0 {
		F = l2
		goto G
	}
	D = b + 72 + l2<<2
	E = l2
	Y = X
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a7 == 0 {
		r = E
		goto e
	}
	Z = E + 1
	aa = Y + -1
	if aa != 0 {
		D = D + 4
		E = Z
		Y = aa
		goto H
	}
	F = Z
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	j = b + 72 + F<<2
	k = F
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == 0 {
		r = k
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a9 != 0 {
		goto J
	}
	r = k + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 29715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, x+88888, b+32)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	a2 = m.G1
	Fn9206(m, a2+29618, 404, a2+2134)
	a = m.M
	s = O
c:
	m.G0 = b + 80
	return s
y:
	Q = l2
	goto z
K:
	r = k + 2
	goto e
L:
	r = k + 3
	goto e
d:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[294])))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if af == 0 {
		goto M
	}
	bi = m.T0[af].(func(*base.Module, int32, int32) int32)(m, I, ae)
	a = m.M
	e = bi
N:
	if e == 0 {
		goto a
	}
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[297])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto O
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	c = bm
P:
	if c == 0 {
		h = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ak = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[291])))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[298])))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bo, J, bp)
	a = m.M
	if o == 0 {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		f = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
	f = o
q:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = m.G28
	if bt == bu {
		goto R
	}
	as = b + 60
	p = f
	l = 0
	at = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	au = 0
	N = Fn9204(m, p, as, at, au)
	a = m.M
	if l == au {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if N == 0 {
		goto i
	}
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		h = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	d = m.Env.PyNumber_Add(m, i, g)
	a = m.M
	if d == 0 {
		q = i
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bv)+64))
	if aB == 0 {
		goto U
	}
	bw = m.G1
	bx = m.Env.Py_EnterRecursiveCall(m, bw+9520)
	a = m.M
	if bx != 0 {
		h = d
		goto b
	}
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, d, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aC != 0 {
		u = aC
		goto t
	}
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by != 0 {
		h = d
		goto b
	}
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+36487)
	a = m.M
	h = d
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if c == 0 {
		goto a
	}
i:
	q = 0
T:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if q == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a:
	aP = m.G1
	Fn9206(m, aP+29618, 405, aP+2134)
	a = m.M
	n = 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= aU {
		s = n
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		s = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = n
	goto c
m:
	if l2 < 2 {
		goto V
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto d
E:
	V = l2
	goto F
J:
	ba = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ba == 0 {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bb == 0 {
		goto L
	}
	ab = k + 4
	if ab != 2 {
		j = j + 16
		k = ab
		goto I
	}
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 29715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+88888, b)
	a = m.M
	goto f
M:
	bj = m.Env.PyObject_GetAttr(m, I, ae)
	a = m.M
	e = bj
	goto N
O:
	bn = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	c = bn
	goto P
Q:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto Y
	}
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, am, br)
	a = m.M
	if bs == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	an = Fn9209(m, J)
	a = m.M
	if an == 0 {
		goto i
	}
	f = an
	goto q
R:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	as = b + 56
	p = K
	l = L
	at = 2
	goto S
t:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		n = u
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		n = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = u
	goto j
U:
	aD = 0
	aE = m.Env.PyObject_Call(m, c, d, aD)
	a = m.M
	if aE == aD {
		h = d
		goto b
	}
	u = aE
	goto t
}
