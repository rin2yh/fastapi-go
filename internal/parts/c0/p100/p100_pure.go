//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p99"
	"unsafe"
)

func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a0, b, V, s, W, E, X, F, Y, G, Z, H, a1, a2, I int32
	var aa, J, ab, K, ac, t, a3, a4, a5, L, a6, a7, ad, ae, N, O int32
	var a8, P, Q, j, k, a9, ba, bb, bc, af, c, ag, bd, ah, be, R int32
	var bf, l, ai, aj, bg, bh, bi, ak, d, bj, bk, u, f, al, am, an int32
	var ao, bl, bm, ap, bn, S, bo, aq, g, n, o, ar, as, at, e, au int32
	var av, aw, ax, ay, az, aA, aB, aC, bp, bq, aD, aE, aF, aG, aH, v int32
	var T, aI, aJ, h, i, aK, p, w, aL, aM, x, aN, aO, y, aP, aQ int32
	var z, aR, aS, q, A, br, bs, bt, B, aT, aU, C, aV, aW, D, aX int32
	var aY, aZ, r int32
	var bu, bv int64
	_, _ = a5, bt
	U = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == U {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	W = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 57372
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+124823, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aZ = m.G1
	Fn389(m, aZ+57320, 4340, aZ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 57372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+124823, b+32)
	a = m.M
	goto c
C:
	q = k + 2
	goto b
D:
	q = k + 3
	goto b
E:
	q = l2 + O
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(R)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, be, R, bf)
	a = m.M
	if l == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		d = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	d = l
o:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G43
	if bj != bk {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
I:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
J:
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
	bl = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[4])))
	if ap == 0 {
		goto K
	}
	g = ap
	n = u
	o = f
	ar = b + 64
	as = 2
L:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
M:
	e = m.Env.PyObject_Vectorcall(m, n, ar, as, g)
	a = m.M
	if o == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if e != 0 {
		goto N
	}
	h = 4366
	i = c
a:
	aK = m.G1
	Fn389(m, aK+57320, h, aK+2451)
	a = m.M
	p = 0
	w = i
O:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		r = p
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		r = p
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = p
	goto e
t:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		Q = l2
		goto P
	}
	N = b + 80 + l2<<2
	O = 0
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a8 == 0 {
		goto E
	}
	P = O + 1
	if ae^P != 3 {
		N = N + 4
		O = P
		goto Q
	}
	Q = l2 + P
P:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + Q<<2
	k = Q
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 0 {
		q = k
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ba != 0 {
		goto S
	}
	q = k + 1
	goto b
z:
	L = 0
	a6 = m.G1
	a7 = Fn526(m, l3, W, b+64, L, b+80, l2, s, a6+57372, L)
	a = m.M
	if a7 < L {
		goto c
	}
	goto t
l:
	if l2 != 3 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	a1 = m.G1
	a2 = Fn526(m, l3, W, b+64, H, b+80, l2, s, a1+57372, H)
	a = m.M
	if a2 < H {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto m
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto n
S:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bc == 0 {
		goto D
	}
	af = k + 4
	if af != 3 {
		j = j + 16
		k = af
		goto R
	}
	goto f
G:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto u
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, aj, bh)
	a = m.M
	if bi != 0 {
		goto Z
	}
	h = 4366
	i = c
	goto a
u:
	ak = Fn411(m, R)
	a = m.M
	if ak != 0 {
		d = ak
		goto o
	}
	h = 4366
	i = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	T = 4366
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		h = T
		i = c
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		h = T
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = T
	i = c
	goto a
K:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	v = u
	goto v
H:
	bn = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	bo = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	if aq == S {
		v = d
		goto v
	}
	g = aq
	n = d
	o = S
	ar = b + 68
	as = -2147483647
	goto L
N:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aD = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if aD != 0 {
		p = aD
		w = e
		goto O
	}
	h = 4367
	i = e
	goto a
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a0, b, V, s, W, E, X, F, Y, G, Z, H, a1, a2, I int32
	var aa, J, ab, K, ac, t, a3, a4, a5, L, a6, a7, ad, ae, N, O int32
	var a8, P, Q, j, k, a9, ba, bb, bc, af, c, ag, bd, ah, be, R int32
	var bf, l, ai, aj, bg, bh, bi, ak, d, bj, bk, u, f, al, am, an int32
	var ao, bl, bm, ap, bn, S, bo, aq, g, n, o, ar, as, at, e, au int32
	var av, aw, ax, ay, az, aA, aB, aC, bp, bq, aD, aE, aF, aG, aH, v int32
	var T, aI, aJ, h, i, aK, p, w, aL, aM, x, aN, aO, y, aP, aQ int32
	var z, aR, aS, q, A, br, bs, bt, B, aT, aU, C, aV, aW, D, aX int32
	var aY, aZ, r int32
	var bu, bv int64
	_, _ = a5, bt
	U = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == U {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	W = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 65667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+124823, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aZ = m.G1
	Fn389(m, aZ+65611, 4369, aZ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 65667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+124823, b+32)
	a = m.M
	goto c
C:
	q = k + 2
	goto b
D:
	q = k + 3
	goto b
E:
	q = l2 + O
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(R)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, be, R, bf)
	a = m.M
	if l == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		d = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	d = l
o:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G43
	if bj != bk {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
I:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
J:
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
	bl = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[4])))
	if ap == 0 {
		goto K
	}
	g = ap
	n = u
	o = f
	ar = b + 64
	as = 2
L:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
M:
	e = m.Env.PyObject_Vectorcall(m, n, ar, as, g)
	a = m.M
	if o == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if e != 0 {
		goto N
	}
	h = 4375
	i = c
a:
	aK = m.G1
	Fn389(m, aK+65611, h, aK+2451)
	a = m.M
	p = 0
	w = i
O:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		r = p
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		r = p
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = p
	goto e
t:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		Q = l2
		goto P
	}
	N = b + 80 + l2<<2
	O = 0
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a8 == 0 {
		goto E
	}
	P = O + 1
	if ae^P != 3 {
		N = N + 4
		O = P
		goto Q
	}
	Q = l2 + P
P:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + Q<<2
	k = Q
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 0 {
		q = k
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ba != 0 {
		goto S
	}
	q = k + 1
	goto b
z:
	L = 0
	a6 = m.G1
	a7 = Fn526(m, l3, W, b+64, L, b+80, l2, s, a6+65667, L)
	a = m.M
	if a7 < L {
		goto c
	}
	goto t
l:
	if l2 != 3 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	a1 = m.G1
	a2 = Fn526(m, l3, W, b+64, H, b+80, l2, s, a1+65667, H)
	a = m.M
	if a2 < H {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto m
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto n
S:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bc == 0 {
		goto D
	}
	af = k + 4
	if af != 3 {
		j = j + 16
		k = af
		goto R
	}
	goto f
G:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto u
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, aj, bh)
	a = m.M
	if bi != 0 {
		goto Z
	}
	h = 4375
	i = c
	goto a
u:
	ak = Fn411(m, R)
	a = m.M
	if ak != 0 {
		d = ak
		goto o
	}
	h = 4375
	i = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	T = 4375
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		h = T
		i = c
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		h = T
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = T
	i = c
	goto a
K:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	v = u
	goto v
H:
	bn = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	bo = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	if aq == S {
		v = d
		goto v
	}
	g = aq
	n = d
	o = S
	ar = b + 68
	as = -2147483647
	goto L
N:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aD = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if aD != 0 {
		p = aD
		w = e
		goto O
	}
	h = 4376
	i = e
	goto a
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a0, b, V, s, W, E, X, F, Y, G, Z, H, a1, a2, I int32
	var aa, J, ab, K, ac, t, a3, a4, a5, L, a6, a7, ad, ae, N, O int32
	var a8, P, Q, j, k, a9, ba, bb, bc, af, c, ag, bd, ah, be, R int32
	var bf, l, ai, aj, bg, bh, bi, ak, d, bj, bk, u, f, al, am, an int32
	var ao, bl, bm, ap, bn, S, bo, aq, g, n, o, ar, as, at, e, au int32
	var av, aw, ax, ay, az, aA, aB, aC, bp, bq, aD, aE, aF, aG, aH, v int32
	var T, aI, aJ, h, i, aK, p, w, aL, aM, x, aN, aO, y, aP, aQ int32
	var z, aR, aS, q, A, br, bs, bt, B, aT, aU, C, aV, aW, D, aX int32
	var aY, aZ, r int32
	var bu, bv int64
	_, _ = a5, bt
	U = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == U {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	W = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 52216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+124823, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aZ = m.G1
	Fn389(m, aZ+52168, 4417, aZ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 52216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+124823, b+32)
	a = m.M
	goto c
C:
	q = k + 2
	goto b
D:
	q = k + 3
	goto b
E:
	q = l2 + O
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(R)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, be, R, bf)
	a = m.M
	if l == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		d = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	d = l
o:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G43
	if bj != bk {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
I:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
J:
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
	bl = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[4])))
	if ap == 0 {
		goto K
	}
	g = ap
	n = u
	o = f
	ar = b + 64
	as = 2
L:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
M:
	e = m.Env.PyObject_Vectorcall(m, n, ar, as, g)
	a = m.M
	if o == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if e != 0 {
		goto N
	}
	h = 4438
	i = c
a:
	aK = m.G1
	Fn389(m, aK+52168, h, aK+2451)
	a = m.M
	p = 0
	w = i
O:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		r = p
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		r = p
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = p
	goto e
t:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		Q = l2
		goto P
	}
	N = b + 80 + l2<<2
	O = 0
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a8 == 0 {
		goto E
	}
	P = O + 1
	if ae^P != 3 {
		N = N + 4
		O = P
		goto Q
	}
	Q = l2 + P
P:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + Q<<2
	k = Q
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 0 {
		q = k
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ba != 0 {
		goto S
	}
	q = k + 1
	goto b
z:
	L = 0
	a6 = m.G1
	a7 = Fn526(m, l3, W, b+64, L, b+80, l2, s, a6+52216, L)
	a = m.M
	if a7 < L {
		goto c
	}
	goto t
l:
	if l2 != 3 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	a1 = m.G1
	a2 = Fn526(m, l3, W, b+64, H, b+80, l2, s, a1+52216, H)
	a = m.M
	if a2 < H {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto m
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto n
S:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bc == 0 {
		goto D
	}
	af = k + 4
	if af != 3 {
		j = j + 16
		k = af
		goto R
	}
	goto f
G:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto u
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, aj, bh)
	a = m.M
	if bi != 0 {
		goto Z
	}
	h = 4438
	i = c
	goto a
u:
	ak = Fn411(m, R)
	a = m.M
	if ak != 0 {
		d = ak
		goto o
	}
	h = 4438
	i = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	T = 4438
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		h = T
		i = c
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		h = T
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = T
	i = c
	goto a
K:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	v = u
	goto v
H:
	bn = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	bo = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	if aq == S {
		v = d
		goto v
	}
	g = aq
	n = d
	o = S
	ar = b + 68
	as = -2147483647
	goto L
N:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aD = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if aD != 0 {
		p = aD
		w = e
		goto O
	}
	h = 4439
	i = e
	goto a
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a0, b, V, s, W, E, X, F, Y, G, Z, H, a1, a2, I int32
	var aa, J, ab, K, ac, t, a3, a4, a5, L, a6, a7, ad, ae, N, O int32
	var a8, P, Q, j, k, a9, ba, bb, bc, af, c, ag, bd, ah, be, R int32
	var bf, l, ai, aj, bg, bh, bi, ak, d, bj, bk, u, f, al, am, an int32
	var ao, bl, bm, ap, bn, S, bo, aq, g, n, o, ar, as, at, e, au int32
	var av, aw, ax, ay, az, aA, aB, aC, bp, bq, aD, aE, aF, aG, aH, v int32
	var T, aI, aJ, h, i, aK, p, w, aL, aM, x, aN, aO, y, aP, aQ int32
	var z, aR, aS, q, A, br, bs, bt, B, aT, aU, C, aV, aW, D, aX int32
	var aY, aZ, r int32
	var bu, bv int64
	_, _ = a5, bt
	U = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == U {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	W = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 52951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+124823, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aZ = m.G1
	Fn389(m, aZ+52900, 5471, aZ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 52951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+124823, b+32)
	a = m.M
	goto c
C:
	q = k + 2
	goto b
D:
	q = k + 3
	goto b
E:
	q = l2 + O
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(R)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, be, R, bf)
	a = m.M
	if l == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		d = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	d = l
o:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G43
	if bj != bk {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
I:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
J:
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
	bl = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[4])))
	if ap == 0 {
		goto K
	}
	g = ap
	n = u
	o = f
	ar = b + 64
	as = 2
L:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
M:
	e = m.Env.PyObject_Vectorcall(m, n, ar, as, g)
	a = m.M
	if o == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if e != 0 {
		goto N
	}
	h = 5492
	i = c
a:
	aK = m.G1
	Fn389(m, aK+52900, h, aK+2451)
	a = m.M
	p = 0
	w = i
O:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		r = p
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		r = p
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = p
	goto e
t:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		Q = l2
		goto P
	}
	N = b + 80 + l2<<2
	O = 0
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a8 == 0 {
		goto E
	}
	P = O + 1
	if ae^P != 3 {
		N = N + 4
		O = P
		goto Q
	}
	Q = l2 + P
P:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + Q<<2
	k = Q
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 0 {
		q = k
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ba != 0 {
		goto S
	}
	q = k + 1
	goto b
z:
	L = 0
	a6 = m.G1
	a7 = Fn526(m, l3, W, b+64, L, b+80, l2, s, a6+52951, L)
	a = m.M
	if a7 < L {
		goto c
	}
	goto t
l:
	if l2 != 3 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	a1 = m.G1
	a2 = Fn526(m, l3, W, b+64, H, b+80, l2, s, a1+52951, H)
	a = m.M
	if a2 < H {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto m
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto n
S:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bc == 0 {
		goto D
	}
	af = k + 4
	if af != 3 {
		j = j + 16
		k = af
		goto R
	}
	goto f
G:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto u
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, aj, bh)
	a = m.M
	if bi != 0 {
		goto Z
	}
	h = 5492
	i = c
	goto a
u:
	ak = Fn411(m, R)
	a = m.M
	if ak != 0 {
		d = ak
		goto o
	}
	h = 5492
	i = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	T = 5492
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		h = T
		i = c
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		h = T
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = T
	i = c
	goto a
K:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	v = u
	goto v
H:
	bn = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	bo = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	if aq == S {
		v = d
		goto v
	}
	g = aq
	n = d
	o = S
	ar = b + 68
	as = -2147483647
	goto L
N:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aD = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if aD != 0 {
		p = aD
		w = e
		goto O
	}
	h = 5493
	i = e
	goto a
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a5, b, a6, N, O, Y, a7, a8, f, y, a9, ba, bb, z, Z int32
	var t, u, l, aa, n, A, bc, P, g, bd, ab, Q, ac, R, ad, be int32
	var o, p, q, bf, ae, bg, af, bh, bi, d, bj, bk, ag, bl, ah, bm int32
	var bn, bo, bp, c, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, bq, br, av, bs, bt, bu, bv, S, aw, bw, B, bx, by, v, ax int32
	var bz, ay, az, w, r, s, aA, aB, T, U, aC, aD, h, e, C, D int32
	var aE, i, aF, aG, aH, aI, aJ, aK, aL, aM, aN, V, aO, E, aP, aQ int32
	var F, aR, aS, G, aT, aU, aV, W, H, I, J, aW, aX, j, k, aY int32
	var aZ, K, a0, a1, a2, a3, L, bA, bB, bC, a4, x int32
	var bD int64
	_, _ = bb, bC
	X = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	a6 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == X {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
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
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 43502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 125401
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, L+124823, b)
	a = m.M
a:
	a4 = m.G1
	Fn938(m, a4+43482, 54, a4+789)
	a = m.M
	x = 0
b:
	m.G0 = b + 80
	return x
z:
	if f == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	l = u
	aa = 1
	n = u
A:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)+92))
	P = bc
B:
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	if g == 0 {
		goto C
	}
	bd = m.G5
	if g != bd {
		goto D
	}
C:
	ab = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ab != 0 {
		P = ab
		goto B
	}
	Q = 0
	o = Q
	p = Q
	q = Q
E:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto F
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, t, ae)
	a = m.M
	d = bh
G:
	if d == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G20
	if bj != bk {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ag <= bl>>1 {
		goto I
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+ah<<2)))
	c = bn
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if c == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	if l == ak {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	if p == an {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G43
	if bq == br {
		goto K
	}
	h = c
	e = 0
	C = -2147483648
	D = b + 60
i:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = Fn963(m, h, D, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	if e == aE {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if i != 0 {
		goto L
	}
	V = c
	aO = 60
M:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	aV = m.G1
	Fn938(m, aV+43482, aO, aV+789)
	a = m.M
	W = 0
	if V == W {
		j = W
		k = n
		goto n
	}
	H = W
	I = V
	J = n
N:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		j = H
		k = J
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		j = H
		k = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	j = H
	k = J
n:
	if k == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		x = j
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		x = j
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	if a1 != 0 {
		x = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = j
	goto b
q:
	if l2 != 1 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	t = z
	goto d
r:
	a7 = m.G1
	a8 = Fn1071(m, l3, l1+l2<<2, b+56, b+52, l2, N, a7+43502)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a8 < 0 {
		goto z
	}
	if l2 != 0 {
		t = f
		goto d
	}
	if f != 0 {
		t = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 43502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125401
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b+32)
	a = m.M
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto r
w:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aN + 1
Q:
	H = i
	I = c
	J = i
	goto N
D:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
R:
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
S:
	be = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	o = g
	p = R
	q = be
	goto E
F:
	bi = m.Env.PyObject_GetAttr(m, t, ae)
	a = m.M
	d = bi
	goto G
K:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
T:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	T = 1
	U = b + 56
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		h = s
		e = r
		C = T
		D = U
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		h = s
		e = r
		C = T
		D = U
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = s
	e = r
	C = T
	D = U
	goto i
s:
	Fn914(m, d)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn914(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	bt = m.G54
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn1086(m, A, bu)
	a = m.M
	if bv != 0 {
		goto V
	}
	w = 57
c:
	Fn1087(m, A, p, o, q)
	a = m.M
	V = l
	aO = w
	goto M
H:
	bp = Fn1094(m, d)
	a = m.M
	c = bp
	goto t
I:
	bo = Fn1093(m, d)
	a = m.M
	c = bo
	goto t
V:
	S = m.G1
	Fn938(m, S+43482, 57, S+789)
	a = m.M
	Fn1082(m, A, b+72, b+76, b+68)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	bw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	B = 59
	bx = m.G54
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	v = Fn963(m, by, b+60, -2147483647)
	a = m.M
	if v == aw {
		w = B
		goto c
	}
	ax = 0
	bz = m.G5
	Fn972(m, v, ax, ax, bz)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		w = B
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		w = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = B
	goto c
L:
	if aa&1 != 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aM = m.G5
	if i == aM {
		l = c
		aa = aL
		n = aM
		goto A
	}
	goto w
	goto w
}
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, T, a2, s, U, F, V, G, W, a3, a4, H, X, I, Y int32
	var t, a5, a6, a7, a8, a9, Z, J, K, aa, ba, ab, ac, L, j, k int32
	var bb, bc, bd, be, ad, u, d, bf, v, bg, w, bh, bi, e, ae, af int32
	var ag, bj, bk, x, ah, N, ai, aj, ak, al, am, bl, bm, c, an, ao int32
	var ap, y, aq, bn, ar, as, h, bo, bp, at, au, av, aw, i, ax, bq int32
	var l, br, bs, bt, bu, bv, n, ay, az, bw, bx, z, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, o, p, aJ, aK, aL, aM, O, aN, aO, aP, f int32
	var aQ, P, by, aR, aS, Q, A, R, aT, g, B, aU, aV, q, C, bz int32
	var bA, bB, D, aW, aX, E, aY, aZ, a0, r int32
	var bC, S int64
	_, _, _ = a7, bo, bB
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bC = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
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
	U = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 115359
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+124823, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a0 = m.G1
	Fn938(m, a0+115339, 86, a0+789)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 115359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, C+124823, b+32)
	a = m.M
	goto c
y:
	q = j + 2
	goto b
z:
	q = j + 3
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if d != u {
		goto A
	}
	if w == 0 {
		goto B
	}
	bh = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	e = bh
C:
	ae = 88
	if e == 0 {
		f = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
D:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	x = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto j
	}
	N = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		aj = N
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai
E:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if x == 0 {
		f = ae
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am == 0 {
		aI = x
		goto n
	}
g:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		g = d
		goto h
	}
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	Q = aS
	A = d
	R = d
F:
	if 1073741823 < Q {
		g = A
		goto h
	}
	aT = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aT
	if aT != 0 {
		g = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	g = A
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		r = g
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		r = g
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	r = g
	goto e
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	aa = Z
H:
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if ba == 0 {
		q = J
		goto b
	}
	ab = J + 1
	ac = aa + -1
	if ac != 0 {
		J = ab
		K = K + 4
		aa = ac
		goto H
	}
	L = ab
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = L
	k = b + 72 + L<<2
I:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb == 0 {
		q = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bc != 0 {
		goto J
	}
	q = j + 1
	goto b
v:
	a8 = m.G1
	a9 = Fn1071(m, l3, U, b+56, b+72, l2, s, a8+115359)
	a = m.M
	if a9 < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a3 = m.G1
	a4 = Fn1071(m, l3, U, b+56, b+72, l2, s, a3+115359)
	a = m.M
	if a4 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto m
J:
	bd = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bd == 0 {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if be == 0 {
		goto z
	}
	ad = j + 4
	if ad != 2 {
		j = ad
		k = k + 16
		goto I
	}
	goto f
a:
	aQ = m.G1
	Fn938(m, aQ+115339, f, aQ+789)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		goto O
	}
	g = 0
	goto h
k:
	p = 90
	aJ = m.G1
	Fn938(m, aJ+33853, p, aJ+789)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		f = p
		goto a
	}
	O = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		aO = O
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		f = p
		goto a
	}
	aO = aN
P:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		f = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
	goto a
n:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto g
A:
	if w == 0 {
		goto Q
	}
	bl = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	c = bl
R:
	an = 90
	if c == 0 {
		f = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
S:
	ap = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[15])))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[16])))
	if aq < 1 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bn != 28 {
		goto q
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16]))) = as
	h = *(*int32)(unsafe.Add(a, uint32(ar+923540+as<<2)+1036))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(h))) = S
	bo = m.Env.PyObject_Init(m, h, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	i = h
T:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
U:
	bq = m.G2
	l = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	n = Fn1080(m, br, bq+428, bs, i, bt, bu, bv)
	a = m.M
	if n == 0 {
		o = i
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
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
	if z == 0 {
		f = an
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto g
	}
	aI = z
	goto n
B:
	bi = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	e = bi
	goto C
Q:
	bm = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	c = bm
	goto R
q:
	bp = *(*int32)(unsafe.Add(a, uint32(y)+152))
	at = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if at != 0 {
		i = at
		goto T
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		o = au
		goto k
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	o = aw
	goto k
O:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = by
	A = 0
	R = P
	goto F
}
func Fn1768(m *base.Module, l0 int32) {
	a := m.M
	var aD, aE, aF, aG, aH, aI, aJ, b, C, D, c, E, F, d, G, H int32
	var e, I, J, f, K, L, g, N, O, h, P, Q, i, R, S, j int32
	var T, U, k, V, W, l, X, Y, n, Z, aa, o, ab, ac, p, ad int32
	var ae, q, af, ag, r, ah, ai, s, aj, ak, t, al, am, u, an, ao int32
	var v, ap, aq, w, ar, as, x, at, au, y, av, aw, z, ax, ay, A int32
	var az, aA, aK, aB, B, aL, aC, aM int32
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+196))
	if aE == 0 {
		goto a
	}
	aF = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aF != 0 {
		goto a
	}
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if aI != aG+839 {
		goto a
	}
	aJ = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aJ != 0 {
		goto A
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23])))
	if 7 < B {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if aL != 108 {
		goto B
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[23]))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(aC+929412+B<<2+1176))) = l0
	return
A:
	return
B:
	aM = *(*int32)(unsafe.Add(a, uint32(aB)+160))
	m.T0[aM].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto A
}
func Fn4547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, O, a6, C, D, P, E, Q, a7, a8, R, a9, S, ba, T int32
	var F, bb, v, bc, bd, be, w, U, V, x, W, G, y, X, bf, Y int32
	var bg, Z, H, bh, i, aa, ab, bi, I, bj, p, ac, j, bk, ad, ae int32
	var af, bl, bm, bn, z, ag, ah, ai, aj, bo, bp, bq, ak, d, br, bs int32
	var J, K, al, am, an, ao, ap, q, k, aq, ar, c, as, at, au, av int32
	var aw, ax, bt, ay, az, bu, L, bv, r, aA, aB, bw, bx, by, aC, e int32
	var bz, aD, bA, aE, bB, bC, s, aF, aG, f, bD, h, aH, bE, bF, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, l, n, o, aS, N, aT, aU int32
	var aV, aW, aX, aY, aZ, g, a0, t, A, a1, a2, B, a3, a4, u int32
	var bG int64
	_, _, _ = be, bk, bn
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bG = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 20390
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ad = j + 6360
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 1 {
		goto G
	}
	ae = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	if l2 < 1 {
		goto I
	}
	af = j + 30796
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, j+124823, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	ai = m.G1
	Fn4395(m, ai+20371, 182, ai+1687)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		u = t
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		u = t
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		u = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = t
	goto c
a:
	a0 = m.G1
	Fn4395(m, a0+20371, g, a0+1687)
	a = m.M
	t = 0
	goto q
h:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = m.G43
	if br == bs {
		goto K
	}
	ap = b + 68
	q = d
	k = 0
	aq = -2147483648
L:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	c = Fn4386(m, q, ap, aq)
	a = m.M
	if k == ar {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aw = 196
	if c == 0 {
		g = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
M:
	bt = m.G5
	if i == bt {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		f = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
	f = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bD = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[29])))
	if h == 0 {
		goto O
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aH + 1
P:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[30])))
	aI = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483647), h)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if aI == 0 {
		g = aw
		goto a
	}
	t = aI
	goto q
Q:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto w
	}
	bo = m.G11
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aj, bp)
	a = m.M
	if bq != 0 {
		goto R
	}
	g = 196
	goto a
x:
	ab = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[27])))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bi, I, bj)
	a = m.M
	if p == 0 {
		goto Q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		d = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
	d = p
	goto h
j:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = bh
	aa = H
	goto x
n:
	switch l2 + -1 {
	case 0:
		G = 0
		goto y
	case 1:
		goto S
	default:
		goto D
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
o:
	a7 = m.G1
	a8 = Fn4519(m, l3, l1+l2<<2, b+64, b+56, l2, C, a7+20390)
	a = m.M
	if a8 < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R != 0 {
		F = R
		goto T
	}
	a9 = m.G30
	S = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < S {
		goto U
	}
	ba = m.G30
	*(*int32)(unsafe.Add(a, uint32(ba))) = S + 1
U:
	T = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	F = T
T:
	if l2 != 0 {
		H = F
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb != 0 {
		H = F
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 20390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125401
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+124823, b+32)
	a = m.M
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	goto o
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto p
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	if G != 0 {
		i = y
		aa = G
		goto x
	}
	bf = m.G30
	Y = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Y {
		goto Y
	}
	bg = m.G30
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y + 1
Y:
	Z = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	H = Z
	goto j
S:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	G = x
	goto y
E:
	ad = j + 7330
	goto F
G:
	ae = 1
	goto H
I:
	af = j + 125401
	goto J
w:
	ak = Fn4398(m, I)
	a = m.M
	if ak != 0 {
		d = ak
		goto h
	}
	g = 196
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
K:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
ab:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	ap = b + 64
	q = J
	k = K
	aq = 1
	goto L
k:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto l
	}
	N = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aU = N
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT
ac:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		goto m
	}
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
	if n == 0 {
		g = o
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		g = o
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
	goto a
A:
	aR = 0
	l = aR
	n = aR
	o = 197
	goto k
N:
	az = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[26])))
	L = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[28])))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bu, L, bv)
	a = m.M
	if r == 0 {
		goto ad
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		e = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
	e = r
B:
	bz = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[31])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aE == 0 {
		goto ae
	}
	bB = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	s = bB
af:
	if s != 0 {
		goto ag
	}
	l = e
	n = 0
	o = 197
	goto k
ad:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ah
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aB, bx)
	a = m.M
	if by == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aC = Fn4398(m, L)
	a = m.M
	if aC == 0 {
		goto A
	}
	e = aC
	goto B
ae:
	bC = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	s = bC
	goto af
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		f = s
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		f = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = s
	goto d
O:
	l = 0
	n = f
	o = 196
	goto k
}
func Fn5517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a6, b, B, l, X, C, Y, D, Z, E, aa, F, ab, G, ac int32
	var a7, ad, a8, H, ae, I, af, J, ag, K, ah, L, ai, n, a9, ba int32
	var bb, bc, aj, bd, ak, N, al, O, be, am, an, P, f, g, bf, bg int32
	var bh, bi, ao, ap, o, Q, R, S, T, U, aq, bj, ar, as, e, bk int32
	var bl, at, au, av, aw, c, ax, ay, az, aA, aB, bm, h, bn, bo, bp int32
	var bq, br, p, aC, aD, i, aE, aF, aG, aH, aI, aJ, d, q, aK, aL int32
	var r, aM, aN, s, aO, aP, t, aQ, aR, u, aS, aT, j, v, bs, bt int32
	var bu, w, aU, aV, x, aW, aX, y, aY, aZ, z, a0, a1, A, a2, a3 int32
	var a4, k int32
	var a5, bv, bw, bx, V int64
	_, _, _ = bb, bk, bu
	W = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	B = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == W {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto p
	}
	X = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 15738
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+124823, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a4 = m.G1
	Fn5252(m, a4+15704, 302, a4+2253)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 15738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30796
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+124823, b+32)
	a = m.M
	goto b
A:
	j = g + 2
	goto a
B:
	j = g + 3
	goto a
e:
	ap = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[35])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[36])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bj != 28 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[36]))) = as
	e = *(*int32)(unsafe.Add(a, uint32(ar+954404+as<<2)+2116))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	bk = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aA {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
H:
	bm = m.G2
	h = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	p = Fn5479(m, bn, bm+3313, bo, c, bp, bq, br)
	a = m.M
	if p == 0 {
		i = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = p
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		k = d
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		k = d
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = d
	goto d
w:
	ak = (1 - l2) & 3
	if ak == 0 {
		P = l2
		goto I
	}
	N = b + 96 + l2<<2
	al = ak
	O = l2
J:
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if be == 0 {
		j = O
		goto a
	}
	am = O + 1
	an = al + -1
	if an != 0 {
		N = N + 4
		al = an
		O = am
		goto J
	}
	P = am
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 96 + P<<2
	g = P
K:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		j = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto L
	}
	j = g + 1
	goto a
x:
	bc = m.G1
	aj = 0
	bd = Fn5469(m, l3, X, b+64, b+96, l2, l, bc+15738, aj)
	a = m.M
	if bd < aj {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	a7 = m.G1
	ad = 0
	a8 = Fn5469(m, l3, X, b+64, b+96, l2, l, a7+15738, ad)
	a = m.M
	if a8 < ad {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto B
	}
	ao = g + 4
	if ao != 5 {
		f = f + 16
		g = ao
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	d = aJ
	goto f
k:
	aE = m.G1
	Fn5252(m, aE+15704, 302, aE+2253)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		d = 0
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 0
	if aG != 0 {
		d = aH
		goto f
	}
	aI = i
	aJ = aH
	goto v
u:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+152))
	at = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if at != 0 {
		c = at
		goto C
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto k
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto k
}
func Fn8159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, a5, b, a6, T, U, ae, a7, a8, l, z, a9, ba, bb, A, af int32
	var q, c, ag, B, bc, bd, be, ah, ai, bf, aj, bg, ak, bh, bi, e int32
	var al, bj, bk, am, an, ao, ap, aq, C, bl, ar, bm, D, V, E, F int32
	var as, G, d, r, at, i, h, bn, bo, au, bp, W, av, X, aw, Y int32
	var ax, Z, ay, az, bq, br, bs, aA, aB, aC, aD, H, j, aE, aF, bt int32
	var aG, bu, aH, bv, bw, f, bx, I, by, J, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, aa, n, aI, aJ, aK, bI, bJ, bK, K, aL, aM, aN, L int32
	var ab, bL, bM, bN, aO, aP, bO, bP, bQ, g, aQ, aR, aS, aT, N, O int32
	var s, P, aU, aV, t, u, v, aW, aX, w, x, aY, bR, ac, Q, R int32
	var aZ, o, p, a0, a1, k, S, a2, a3, a4, y int32
	var bS int64
	_, _ = bb, be
	ad = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	a6 = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == ad {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 27864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125401
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, B+124823, b)
	a = m.M
b:
	a4 = m.G1
	Fn7979(m, a4+27439, 154, a4+2741)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		y = k
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a2 {
		y = k
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a3
	if a3 != 0 {
		y = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	y = k
	goto d
B:
	bf = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[43])))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ak == 0 {
		goto C
	}
	bh = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, q, aj)
	a = m.M
	e = bh
D:
	if e != 0 {
		goto E
	}
	w = 157
	x = 0
e:
	aY = m.G1
	Fn7979(m, aY+27439, w, aY+2741)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = bR
	Q = x
	R = 0
F:
	if 1073741823 < ac {
		o = Q
		p = R
		goto g
	}
	aZ = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		o = Q
		p = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = Q
	p = R
g:
	if o == 0 {
		k = p
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		k = p
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = p
	goto c
G:
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto B
	}
	ag = m.G1
	Fn7979(m, ag+27439, 156, ag+2741)
	a = m.M
	k = 0
	goto c
p:
	if l2 != 1 {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	q = A
	goto h
q:
	a7 = m.G1
	a8 = Fn8118(m, l3, l1+l2<<2, b+64, b+56, l2, T, a7+27864)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a8 < 0 {
		goto G
	}
	if l2 != 0 {
		q = l
		goto h
	}
	if l != 0 {
		q = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 27864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125401
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, z+124823, b+32)
	a = m.M
	goto b
z:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ae + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	goto q
C:
	bi = m.Env.PyObject_GetAttr(m, q, aj)
	a = m.M
	e = bi
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = m.G20
	if al == bj {
		goto J
	}
	bk = m.G21
	if al != bk {
		goto K
	}
J:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am <= 1073741823 {
		goto L
	}
	G = 0
	d = e
	r = 0
i:
	at = b + 68
	i = G
	h = 0
j:
	if r != 0 {
		goto M
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn != bo {
		goto N
	}
	if au <= i {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bp+i<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if av < 1073741824 {
		Y = W
		ax = av
		goto r
	}
	Z = W
s:
	H = i + 1
	j = Z
O:
	if h == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	bt = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[44])))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aH == 0 {
		goto P
	}
	bv = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, j, aG)
	a = m.M
	f = bv
Q:
	if f != 0 {
		goto R
	}
	t = 158
	u = j
	v = d
t:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		w = t
		x = u
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		w = t
		x = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = t
	x = u
	goto e
l:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if P == 0 {
		w = N
		x = O
		goto e
	}
	t = N
	u = O
	v = P
	goto t
v:
	if 1073741823 < V {
		G = D
		d = E
		r = F
		goto i
	}
	as = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		G = D
		d = E
		r = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	G = D
	d = E
	r = F
	goto i
K:
	ap = 0
	aq = 157
	C = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if C != 0 {
		goto S
	}
	N = aq
	O = ap
	s = e
	P = 0
	goto l
L:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	ao = 0
	D = ao
	V = an
	E = e
	F = ao
	goto v
S:
	bl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+112))
	if ar == 0 {
		N = aq
		O = ap
		s = e
		P = C
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	D = -1
	V = bm
	E = C
	F = ar
	goto v
T:
	N = 158
	O = j
	s = f
	P = d
	goto l
f:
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
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC <= 1073741823 {
		goto U
	}
	o = h
	p = c
	goto g
M:
	ay = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ay != 0 {
		H = i
		j = ay
		goto O
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto f
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = Fn8015(m, az, br)
	a = m.M
	if bs != 0 {
		goto V
	}
	t = 157
	u = h
	v = d
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
	Z = Y
	goto s
N:
	if au <= i {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		Z = X
		goto s
	}
	Y = X
	ax = aw
	goto r
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
U:
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	ac = aD
	Q = h
	R = c
	goto F
P:
	bw = m.Env.PyObject_GetAttr(m, j, aG)
	a = m.M
	f = bw
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	bx = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[45])))
	if I == 0 {
		goto W
	}
	by = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[46])))
	switch J + -128 {
	case 0:
		goto X
	case 1:
		aa = J
		goto m
	case 2:
		goto Y
	default:
	}
	if J != 8 {
		aa = J
		goto m
	}
	bz = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	g = bz
a:
	if g == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		i = H
		h = j
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		i = H
		h = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = H
	h = j
	goto j
n:
	goto T
X:
	bQ = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, b+60, 1)
	a = m.M
	g = bQ
	goto a
o:
	aN = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[48])))
	if ab != bL {
		goto Z
	}
	aO = 24
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(L+aO)))
	if aP == 0 {
		goto y
	}
	bO = m.T0[aP].(func(*base.Module, int32, int32, int32, int32) int32)(m, L, at, -2147483646, 0)
	a = m.M
	g = bO
	goto a
m:
	if aa&1 == 0 {
		goto o
	}
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[45])))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46]))))
	if bI&2 == 0 {
		goto ac
	}
	bJ = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, n, 0)
	a = m.M
	K = bJ
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		g = K
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		g = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = K
	goto a
W:
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47])))
	if bC != 0 {
		goto o
	}
	bD = Fn8160(m)
	a = m.M
	if bD < 0 {
		goto n
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[45])))
	if bF == 0 {
		goto o
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
	aa = bH
	goto m
Y:
	bA = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, b+60, 1, 0)
	a = m.M
	g = bA
	goto a
ac:
	bK = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	K = bK
	goto ad
y:
	bP = m.Env.PyObject_VectorcallDict(m, L, at, int32(-2147483646), int32(0))
	a = m.M
	g = bP
	goto a
Z:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+85)))
	if bM&8 == 0 {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	aO = bN
	goto aa
}
func Fn9058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a4, b, a5, F, G, O, H, P, t, a6, a7, Q, a8, R, a9 int32
	var I, S, J, T, ba, U, bb, u, bc, bd, be, v, V, W, w, X int32
	var Y, x, Z, aa, ab, ac, y, ad, z, K, L, ae, bf, af, ag, i int32
	var bg, bh, ah, ai, aj, ak, al, c, am, bi, bj, an, k, bk, bl, bm int32
	var bn, ao, l, bo, bp, bq, br, n, o, bs, bt, bu, bv, j, bw, bx int32
	var ap, aq, ar, e, by, bz, bA, bB, as, at, au, av, aw, ax, ay, p int32
	var bC, bD, bE, bF, az, aA, f, bG, bH, bI, bJ, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, A, aL, aM, aN, aO, B, aP, d, aQ, aR, aS int32
	var aT, q, r, aU, g, h, aV, aW, C, aX, aY, D, aZ, a0, E, a1 int32
	var a2, s int32
	var bK, a3 int64
	_, _ = be, bg
	N = 0
	a4 = m.G0
	b = a4 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	a5 = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	if l3 == N {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto b
	}
	if F == 0 {
		goto l
	}
	if l2 != 2 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	t = 0
	a6 = m.G1
	a7 = Fn8992(m, l3, l1+l2<<2, b+40, t, b+32, t, F, a6+77423, t)
	a = m.M
	if a7 < t {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q != 0 {
		y = Q
		goto B
	}
	a8 = m.G30
	R = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < R {
		goto f
	}
	a9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a9))) = R + 1
f:
	ac = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	y = ac
B:
	ad = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[50])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51])))
	if ae < 1 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bf != 20 {
		goto n
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[51]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+978756+ag<<2)+2088))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(i))) = a3
	bg = m.Env.PyObject_Init(m, i, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
D:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[52])))
	an = Fn8871(m, bj, b+44, -2147483648, 0)
	a = m.M
	if an != 0 {
		goto E
	}
	q = 452
	r = c
c:
	aU = m.G1
	Fn8873(m, aU+77343, q, aU+775)
	a = m.M
	g = 0
	h = r
d:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E == 0 {
		s = g
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		s = g
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = g
e:
	m.G0 = b + 48
	return s
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if x == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	ab = m.G1
	Fn8873(m, ab+77343, 436, ab+775)
	a = m.M
	s = 0
	goto e
A:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 77423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30796
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, u+124823, b)
	a = m.M
	goto b
l:
	if l2 != 2 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ba = m.G30
	U = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < U {
		goto f
	}
	bb = m.G30
	*(*int32)(unsafe.Add(a, uint32(bb))) = U + 1
	goto f
n:
	bh = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ah = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ah != 0 {
		c = ah
		goto C
	}
	ai = 436
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		q = ai
		r = aj
		goto c
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	q = ai
	r = al
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	k = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	ao = Fn8864(m, k+819136, 0, bk, c, bl, bm, bn)
	a = m.M
	if ao == 0 {
		q = 454
		r = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	l = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	n = Fn8864(m, l+819152, 0, bo, c, bp, bq, br)
	a = m.M
	if n == 0 {
		q = 477
		r = c
		goto c
	}
	o = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	j = Fn8864(m, o+819168, 0, bs, c, bt, bu, bv)
	a = m.M
	if j != 0 {
		goto H
	}
	B = 494
k:
	aP = m.G1
	Fn8873(m, aP+77343, B, aP+775)
	a = m.M
	d = 0
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if j == 0 {
		g = d
		h = c
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		g = d
		h = c
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		g = d
		h = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = d
	h = c
	goto d
H:
	bw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bw == bx {
		goto I
	}
	ap = m.G30
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		d = ap
		goto a
	}
	ar = m.G30
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	d = ar
	goto a
I:
	e = Fn9059(m, n, L, K)
	a = m.M
	if e == 0 {
		B = 511
		goto k
	}
	by = m.G31
	if e == by {
		goto q
	}
	bz = m.G30
	if e == bz {
		goto q
	}
	bA = m.G5
	if e != bA {
		goto J
	}
q:
	bB = m.G31
	at = base.B2i32(e == bB)
K:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if at != 0 {
		goto L
	}
	aw = m.G30
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		d = aw
		goto a
	}
	ay = m.G30
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	d = ay
	goto a
s:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	aO = m.G1
	Fn8873(m, aO+77343, aL, aO+775)
	a = m.M
	d = 0
	goto a
J:
	as = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= as {
		at = as
		goto K
	}
	A = e
	aL = 511
	goto s
L:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = m.G31
	if p == bC {
		goto u
	}
	bD = m.G30
	if p == bD {
		goto u
	}
	bE = m.G5
	if p != bE {
		goto M
	}
u:
	bF = m.G31
	aA = base.B2i32(p == bF)
N:
	if aA == 0 {
		goto v
	}
	f = Fn9060(m, j, L, K)
	a = m.M
	if f != 0 {
		goto O
	}
	B = 513
	goto k
M:
	az = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= az {
		aA = az
		goto N
	}
	B = 513
	goto k
v:
	aI = m.G31
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		d = aI
		goto a
	}
	aK = m.G31
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	d = aK
	goto a
O:
	bG = m.G31
	if f == bG {
		goto w
	}
	bH = m.G30
	if f == bH {
		goto w
	}
	bI = m.G5
	if f != bI {
		goto P
	}
w:
	bJ = m.G31
	aC = base.B2i32(f == bJ)
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if aC != 0 {
		goto v
	}
	aF = m.G30
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		d = aF
		goto a
	}
	aH = m.G30
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	d = aH
	goto a
P:
	aB = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto Q
	}
	A = f
	aL = 513
	goto s
}
func Fn9076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a6, b, d, S, a7, E, F, T, G, U, a8, a9, V, ba, s int32
	var W, H, bb, t, bc, bd, be, u, X, Y, v, Z, I, J, aa, bf int32
	var w, ab, x, ac, bg, K, bh, l, ad, h, bi, ae, af, ag, bj, bk int32
	var bl, ah, bm, bn, bo, ai, c, y, e, aj, bp, L, bq, n, ak, al int32
	var br, bs, bt, am, f, bu, bv, N, O, an, ao, ap, aq, o, ar, i int32
	var as, P, j, at, au, av, aw, p, bw, bx, Q, R, ax, ay, az, aA int32
	var q, k, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, g int32
	var aO, aP, aQ, aR, aS, aT, aU, z, A, aV, aW, B, aX, aY, aZ, a0 int32
	var C, a1, a2, a3, a4, a5, r int32
	var by int64
	_, _, _ = be, bi, bl
	D = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == D {
		r = D
		goto b
	}
	S = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	by = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 95816
	bi = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ae = h + 6360
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 1 {
		goto G
	}
	af = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	if l2 < 1 {
		goto I
	}
	ag = h + 30796
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, h+124823, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	a5 = m.G1
	Fn8873(m, a5+95803, 623, a5+775)
	a = m.M
	r = D
b:
	m.G0 = b + 80
	return r
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aZ {
		r = z
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		r = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
	goto b
a:
	aU = m.G1
	Fn8873(m, aU+95803, 624, aU+775)
	a = m.M
	z = 0
	goto r
j:
	y = 0
	e = m.Env.PySequence_List(m, x)
	a = m.M
	if e == y {
		g = y
		goto d
	}
	aj = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[55])))
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[65])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if n == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		f = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	f = n
s:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = m.G43
	if bu == bv {
		goto L
	}
	o = f
	ar = b + 68
	i = 0
	as = -2147483648
M:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	j = Fn8871(m, o, ar, as, P)
	a = m.M
	if i == P {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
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
	if j != 0 {
		goto N
	}
	g = 0
d:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if e == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if g == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	bm = m.G11
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ah, bn)
	a = m.M
	if bo == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn8880(m, K)
	a = m.M
	if ai == 0 {
		goto a
	}
	c = ai
	goto j
e:
	ac = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
	K = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[64])))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bg, K, bh)
	a = m.M
	if l == 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		c = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	c = l
	goto j
n:
	switch l2 + -1 {
	case 0:
		I = 0
		goto v
	case 1:
		goto Q
	default:
		goto D
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
o:
	a8 = m.G1
	a9 = Fn8992(m, l3, l1+l2<<2, b+64, d, b+56, l2, E, a8+95816, 1)
	a = m.M
	if a9 < 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		H = V
		goto R
	}
	ba = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[63])))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	H = s
R:
	if l2 != 0 {
		x = H
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb != 0 {
		x = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125401
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+124823, b+32)
	a = m.M
	goto f
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto p
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if I != 0 {
		x = I
		goto e
	}
	bf = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[63])))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = w
	goto e
Q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	I = v
	goto v
E:
	ae = h + 7330
	goto F
G:
	af = 1
	goto H
I:
	ag = h + 125401
	goto J
K:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Y
	}
	br = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, al, bs)
	a = m.M
	if bt == 0 {
		g = y
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	am = Fn8880(m, L)
	a = m.M
	if am == 0 {
		g = y
		goto d
	}
	f = am
	goto s
L:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	o = N
	ar = b + 64
	i = O
	as = 1
	goto M
N:
	p = m.Env.PyDict_Copy(m, d)
	a = m.M
	if p == 0 {
		g = j
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G43
	if bw == bx {
		goto ab
	}
	q = c
	k = 0
	aB = b + 68
	aC = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aD = m.Env.PyObject_VectorcallDict(m, q, aB, aC, p)
	a = m.M
	if k == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if aD != 0 {
		z = aD
		goto r
	}
	goto a
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + 1
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
ae:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	q = Q
	k = R
	aB = b + 64
	aC = 3
	goto ac
}
func Fn9543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, d, a6, j, a7, I, a8, a9, ba, bb, J, v, bc, K, bd, be int32
	var c, k, L, bf, N, w, bg, O, bh, bi, l, bj, bk, o, P, Q int32
	var R, S, T, U, V, W, bl, X, x, bm, Y, bn, bo, e, bp, bq int32
	var br, bs, Z, aa, y, ab, ac, ad, ae, af, ag, bt, ah, z, bu, ai int32
	var bv, bw, f, aj, ak, al, bx, by, p, am, A, an, ao, ap, aq, ar int32
	var bz, as, B, bA, at, bB, bC, n, au, av, bD, bE, aw, C, bF, ax int32
	var bG, bH, g, ay, az, aA, bI, bJ, q, aB, D, aC, aD, aE, aF, aG int32
	var bK, aH, E, bL, aI, bM, bN, h, bO, bP, bQ, bR, aJ, aK, aL, aM int32
	var bS, aN, F, bT, aO, bU, bV, i, aP, aQ, aR, bW, bX, r, aS, G int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, s, t, a1, a2, b, H, bY, a3 int32
	var u, a4 int32
	a5 = m.G0
	d = a5 - 16
	m.G0 = d
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a6 != 0 {
		a4 = 0
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = m.G5
	if l2 == a7 {
		goto u
	}
	I = 264
	if l2 == 0 {
		b = I
		goto a
	}
	a8 = m.G1
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+79133)
	a = m.M
	b = I
a:
	H = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bY == H {
		u = H
		goto b
	}
	a3 = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, a3+76148, b, a3+967)
	a = m.M
	u = H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	a4 = u
t:
	m.G0 = d + 16
	return a4
u:
	bb = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[66])))
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if K == 0 {
		goto v
	}
	bd = m.T0[K].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	c = bd
w:
	k = 265
	if c == 0 {
		b = k
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	bf = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[67])))
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if O == 0 {
		goto y
	}
	bh = m.T0[O].(func(*base.Module, int32, int32) int32)(m, w, N)
	a = m.M
	l = bh
z:
	if l == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	o = m.Env.PyObject_VectorcallMethod(m, bk, d+8, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if o == 0 {
		b = k
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	bl = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[69])))
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if Y == 0 {
		goto B
	}
	bn = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, x, X)
	a = m.M
	e = bn
C:
	if e != 0 {
		goto D
	}
	b = 266
	goto a
v:
	be = m.Env.PyObject_GetAttr(m, v, J)
	a = m.M
	c = be
	goto w
y:
	bi = m.Env.PyObject_GetAttr(m, w, N)
	a = m.M
	l = bi
	goto z
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		b = t
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		b = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = t
	goto a
n:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if ae == 0 {
		goto c
	}
	bt = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[66])))
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ai == 0 {
		goto E
	}
	bv = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, z, ah)
	a = m.M
	f = bv
F:
	aj = 267
	if f == 0 {
		b = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
G:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	p = m.Env.PyObject_VectorcallMethod(m, by, d+8, int32(-2147483647), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto d
	}
	A = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		ao = A
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto d
	}
	ao = an
H:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if p == 0 {
		b = aj
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	bz = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[71])))
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if at == 0 {
		goto I
	}
	bB = m.T0[at].(func(*base.Module, int32, int32) int32)(m, B, as)
	a = m.M
	n = bB
J:
	if n != 0 {
		goto K
	}
	b = 268
	goto a
A:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		b = k
		goto a
	}
	y = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ac = y
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		b = k
		goto a
	}
	ac = ab
L:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = k
	goto a
B:
	bo = m.Env.PyObject_GetAttr(m, x, X)
	a = m.M
	e = bo
	goto C
D:
	bp = m.G31
	if e == bp {
		goto p
	}
	bq = m.G30
	if e == bq {
		goto p
	}
	br = m.G5
	if e != br {
		goto M
	}
p:
	bs = m.G31
	ae = base.B2i32(e == bs)
	goto n
M:
	Z = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= Z {
		ae = Z
		goto n
	}
	s = e
	t = 266
	goto m
E:
	bw = m.Env.PyObject_GetAttr(m, z, ah)
	a = m.M
	f = bw
	goto F
I:
	bC = m.Env.PyObject_GetAttr(m, B, as)
	a = m.M
	n = bC
	goto J
K:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bD = m.G5
	if n == bD {
		goto e
	}
	bE = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[71])))
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ax == 0 {
		goto N
	}
	bG = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, C, aw)
	a = m.M
	g = bG
O:
	ay = 272
	if g == 0 {
		b = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
P:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	q = m.Env.PyObject_VectorcallMethod(m, bJ, d+8, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto f
	}
	D = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		aD = D
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC
Q:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if q == 0 {
		b = ay
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	bK = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[73])))
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aI == 0 {
		goto R
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, E, aH)
	a = m.M
	h = bM
S:
	if h != 0 {
		goto T
	}
	b = 273
	goto a
N:
	bH = m.Env.PyObject_GetAttr(m, C, aw)
	a = m.M
	g = bH
	goto O
R:
	bN = m.Env.PyObject_GetAttr(m, E, aH)
	a = m.M
	h = bN
	goto S
T:
	bO = m.G31
	if h == bO {
		goto r
	}
	bP = m.G30
	if h == bP {
		goto r
	}
	bQ = m.G5
	if h != bQ {
		goto U
	}
r:
	bR = m.G31
	aK = base.B2i32(h == bR)
V:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if aK == 0 {
		goto g
	}
	bS = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[67])))
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aO == 0 {
		goto W
	}
	bU = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, F, aN)
	a = m.M
	i = bU
X:
	aP = 274
	if i == 0 {
		b = aP
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
Y:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	r = m.Env.PyObject_VectorcallMethod(m, bX, d+8, int32(-2147483647), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto h
	}
	G = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		aU = G
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT
Z:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if r == 0 {
		b = aP
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		u = aY
		goto b
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	u = a0
	goto b
U:
	aJ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aJ {
		aK = aJ
		goto V
	}
	s = h
	t = 273
	goto m
W:
	bV = m.Env.PyObject_GetAttr(m, F, aN)
	a = m.M
	i = bV
	goto X
}
func Fn9639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a6, b, B, l, Z, C, aa, D, ab, E, ac, F, ad, G, ae int32
	var H, a7, a8, I, af, J, ag, K, ah, L, ai, N, aj, n, a9, ba int32
	var bb, O, bc, bd, ak, P, al, Q, be, am, an, R, f, g, bf, bg int32
	var bh, bi, ao, ap, o, S, T, U, V, W, aq, bj, ar, as, e, bk int32
	var bl, at, au, av, aw, c, ax, ay, az, aA, aB, bm, h, bn, bo, bp int32
	var bq, br, p, aC, aD, i, aE, aF, aG, aH, aI, aJ, d, q, aK, aL int32
	var r, aM, aN, s, aO, aP, t, aQ, aR, u, aS, aT, j, v, bs, bt int32
	var bu, w, aU, aV, x, aW, aX, y, aY, aZ, z, a0, a1, A, a2, a3 int32
	var a4, k int32
	var a5, bv, bw, bx, X int64
	_, _, _ = bb, bk, bu
	Y = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	B = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == Y {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto p
	}
	Z = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 69093
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+124823, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a4 = m.G1
	Fn9193(m, a4+69059, 963, a4+967)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 69093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30796
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+124823, b+32)
	a = m.M
	goto b
A:
	j = g + 2
	goto a
B:
	j = g + 3
	goto a
e:
	ap = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[78])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[79])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bj != 28 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[79]))) = as
	e = *(*int32)(unsafe.Add(a, uint32(ar+981428+as<<2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(e))) = X
	bk = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aB {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
H:
	bm = m.G2
	h = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	p = Fn9518(m, bn, bm+5777, bo, c, bp, bq, br)
	a = m.M
	if p == 0 {
		i = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = p
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		k = d
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		k = d
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = d
	goto d
w:
	ak = (1 - l2) & 3
	if ak == 0 {
		R = l2
		goto I
	}
	P = b + 96 + l2<<2
	al = ak
	Q = l2
J:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		j = Q
		goto a
	}
	am = Q + 1
	an = al + -1
	if an != 0 {
		P = P + 4
		al = an
		Q = am
		goto J
	}
	R = am
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 96 + R<<2
	g = R
K:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		j = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto L
	}
	j = g + 1
	goto a
x:
	O = 0
	bc = m.G1
	bd = Fn9492(m, l3, Z, b+64, O, b+96, l2, l, bc+69093, O)
	a = m.M
	if bd < O {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = 0
	a7 = m.G1
	a8 = Fn9492(m, l3, Z, b+64, H, b+96, l2, l, a7+69093, H)
	a = m.M
	if a8 < H {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto B
	}
	ao = g + 4
	if ao != 5 {
		f = f + 16
		g = ao
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	d = aJ
	goto f
k:
	aE = m.G1
	Fn9193(m, aE+69059, 963, aE+967)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		d = 0
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 0
	if aG != 0 {
		d = aH
		goto f
	}
	aI = i
	aJ = aH
	goto v
u:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+152))
	at = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if at != 0 {
		c = at
		goto C
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto k
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto k
}
func Fn9641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a6, b, C, n, Z, D, aa, E, ab, F, ac, G, ad, H, ae int32
	var I, a7, a8, J, af, K, ag, L, ah, N, ai, O, aj, o, a9, ba int32
	var bb, P, bc, bd, ak, Q, al, R, be, am, an, S, f, g, bf, bg int32
	var bh, bi, ao, ap, p, T, U, V, W, X, aq, bj, ar, as, d, bk int32
	var bl, at, au, av, aw, c, ax, ay, az, aA, aB, bm, i, bn, bo, bp int32
	var bq, br, q, aC, aD, j, aE, aF, aG, aH, aI, aJ, e, r, aK, aL int32
	var s, aM, aN, t, aO, aP, u, aQ, aR, v, aS, aT, k, w, bs, bt int32
	var bu, x, aU, aV, y, aW, aX, z, aY, aZ, A, a0, a1, B, a2, a3 int32
	var a4, l int32
	var a5, bv, bw, bx, h int64
	_, _, _ = bb, bk, bu
	Y = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	C = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == Y {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	Z = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60446
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+124823, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	a4 = m.G1
	Fn9193(m, a4+60412, 970, a4+967)
	a = m.M
	l = 0
d:
	m.G0 = b + 128
	return l
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 60446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+124823, b+32)
	a = m.M
	goto b
A:
	k = g + 2
	goto a
B:
	k = g + 3
	goto a
e:
	ap = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[86])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[87])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bj != 48 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[87]))) = as
	d = *(*int32)(unsafe.Add(a, uint32(ar+981428+as<<2)+uint32(_consts[88])))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	bk = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
H:
	bm = m.G2
	i = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	q = Fn9518(m, bn, bm+5778, bo, c, bp, bq, br)
	a = m.M
	if q == 0 {
		j = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		e = q
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = q
		goto v
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		l = e
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		l = e
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = e
	goto d
w:
	ak = (1 - l2) & 3
	if ak == 0 {
		S = l2
		goto I
	}
	Q = b + 96 + l2<<2
	al = ak
	R = l2
J:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		k = R
		goto a
	}
	am = R + 1
	an = al + -1
	if an != 0 {
		Q = Q + 4
		al = an
		R = am
		goto J
	}
	S = am
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 96 + S<<2
	g = S
K:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto L
	}
	k = g + 1
	goto a
x:
	P = 0
	bc = m.G1
	bd = Fn9492(m, l3, Z, b+64, P, b+96, l2, n, bc+60446, P)
	a = m.M
	if bd < P {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto e
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = 0
	a7 = m.G1
	a8 = Fn9492(m, l3, Z, b+64, I, b+96, l2, n, a7+60446, I)
	a = m.M
	if a8 < I {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto s
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	goto t
L:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto B
	}
	ao = g + 4
	if ao != 5 {
		f = f + 16
		g = ao
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	e = aJ
	goto f
k:
	aE = m.G1
	Fn9193(m, aE+60412, 970, aE+967)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		e = 0
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = 0
	if aG != 0 {
		e = aH
		goto f
	}
	aI = j
	aJ = aH
	goto v
u:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+152))
	at = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if at != 0 {
		c = at
		goto C
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		j = au
		goto k
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	j = aw
	goto k
}
func Fn9672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a6, b, B, l, Z, C, aa, D, ab, E, ac, F, ad, G, ae int32
	var H, a7, a8, I, af, J, ag, K, ah, L, ai, N, aj, n, a9, ba int32
	var bb, O, bc, bd, ak, P, al, Q, be, am, an, R, f, g, bf, bg int32
	var bh, bi, ao, ap, o, S, T, U, V, W, aq, bj, ar, as, e, bk int32
	var bl, at, au, av, aw, c, ax, ay, az, aA, aB, bm, h, bn, bo, bp int32
	var bq, br, p, aC, aD, i, aE, aF, aG, aH, aI, aJ, d, q, aK, aL int32
	var r, aM, aN, s, aO, aP, t, aQ, aR, u, aS, aT, j, v, bs, bt int32
	var bu, w, aU, aV, x, aW, aX, y, aY, aZ, z, a0, a1, A, a2, a3 int32
	var a4, k int32
	var a5, bv, bw, bx, X int64
	_, _, _ = bb, bk, bu
	Y = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	B = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == Y {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto p
	}
	Z = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 69333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+124823, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a4 = m.G1
	Fn9193(m, a4+69299, 1297, a4+967)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 69333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30796
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+124823, b+32)
	a = m.M
	goto b
A:
	j = g + 2
	goto a
B:
	j = g + 3
	goto a
e:
	ap = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[96])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bj != 28 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[96]))) = as
	e = *(*int32)(unsafe.Add(a, uint32(ar+981428+as<<2)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(e))) = X
	bk = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aB {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
H:
	bm = m.G2
	h = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	p = Fn9518(m, bn, bm+5787, bo, c, bp, bq, br)
	a = m.M
	if p == 0 {
		i = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = p
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		k = d
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		k = d
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = d
	goto d
w:
	ak = (1 - l2) & 3
	if ak == 0 {
		R = l2
		goto I
	}
	P = b + 96 + l2<<2
	al = ak
	Q = l2
J:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		j = Q
		goto a
	}
	am = Q + 1
	an = al + -1
	if an != 0 {
		P = P + 4
		al = an
		Q = am
		goto J
	}
	R = am
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 96 + R<<2
	g = R
K:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		j = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto L
	}
	j = g + 1
	goto a
x:
	O = 0
	bc = m.G1
	bd = Fn9492(m, l3, Z, b+64, O, b+96, l2, l, bc+69333, O)
	a = m.M
	if bd < O {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = 0
	a7 = m.G1
	a8 = Fn9492(m, l3, Z, b+64, H, b+96, l2, l, a7+69333, H)
	a = m.M
	if a8 < H {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto B
	}
	ao = g + 4
	if ao != 5 {
		f = f + 16
		g = ao
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	d = aJ
	goto f
k:
	aE = m.G1
	Fn9193(m, aE+69299, 1297, aE+967)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		d = 0
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 0
	if aG != 0 {
		d = aH
		goto f
	}
	aI = i
	aJ = aH
	goto v
u:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+152))
	at = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if at != 0 {
		c = at
		goto C
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto k
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto k
}
func Fn9689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a6, b, C, l, Z, D, aa, E, ab, F, ac, G, ad, H, ae int32
	var I, a7, a8, J, af, K, ag, L, ah, N, ai, O, aj, n, a9, ba int32
	var bb, P, bc, bd, ak, Q, al, R, be, am, an, S, f, g, bf, bg int32
	var bh, bi, ao, ap, o, T, U, V, W, X, aq, bj, ar, as, e, bk int32
	var bl, at, au, av, aw, c, ax, ay, az, aA, aB, bm, h, bn, bo, bp int32
	var bq, br, p, aC, aD, i, aE, aF, aG, aH, aI, aJ, d, q, aK, aL int32
	var r, aM, aN, s, aO, aP, t, aQ, aR, u, aS, aT, j, v, bs, bt int32
	var bu, w, aU, aV, x, aW, aX, y, aY, aZ, z, a0, a1, A, a2, a3 int32
	var a4, k int32
	var a5, bv, bw, bx, B int64
	_, _, _ = bb, bk, bu
	Y = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	C = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == Y {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto p
	}
	Z = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 48050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+124823, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a4 = m.G1
	Fn9193(m, a4+48016, 1532, a4+967)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 48050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30796
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+124823, b+32)
	a = m.M
	goto b
A:
	j = g + 2
	goto a
B:
	j = g + 3
	goto a
e:
	ap = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[104])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[105])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bj != 32 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[105]))) = as
	e = *(*int32)(unsafe.Add(a, uint32(ar+981428+as<<2)+uint32(_consts[106])))
	B = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	bk = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
H:
	bm = m.G2
	h = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	p = Fn9518(m, bn, bm+5793, bo, c, bp, bq, br)
	a = m.M
	if p == 0 {
		i = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = p
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		k = d
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		k = d
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = d
	goto d
w:
	ak = (1 - l2) & 3
	if ak == 0 {
		S = l2
		goto I
	}
	Q = b + 96 + l2<<2
	al = ak
	R = l2
J:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		j = R
		goto a
	}
	am = R + 1
	an = al + -1
	if an != 0 {
		Q = Q + 4
		al = an
		R = am
		goto J
	}
	S = am
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 96 + S<<2
	g = S
K:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		j = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto L
	}
	j = g + 1
	goto a
x:
	P = 0
	bc = m.G1
	bd = Fn9492(m, l3, Z, b+64, P, b+96, l2, l, bc+48050, P)
	a = m.M
	if bd < P {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto e
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = 0
	a7 = m.G1
	a8 = Fn9492(m, l3, Z, b+64, I, b+96, l2, l, a7+48050, I)
	a = m.M
	if a8 < I {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto s
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	goto t
L:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto B
	}
	ao = g + 4
	if ao != 5 {
		f = f + 16
		g = ao
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	d = aJ
	goto f
k:
	aE = m.G1
	Fn9193(m, aE+48016, 1532, aE+967)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		d = 0
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 0
	if aG != 0 {
		d = aH
		goto f
	}
	aI = i
	aJ = aH
	goto v
u:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+152))
	at = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if at != 0 {
		c = at
		goto C
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto k
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto k
}
func Fn9998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, aS, b, e, aT, aU, I, aV, aW, aX, aY, J, v, aZ, K, a0 int32
	var a1, l, L, N, a2, p, a3, q, a4, O, a5, a6, w, a7, P, a8 int32
	var a9, f, Q, R, S, ba, bb, T, U, x, V, W, X, bc, Y, y int32
	var bd, Z, be, bf, g, aa, ab, bg, bh, bi, r, ac, z, ad, ae, af int32
	var ag, ah, bj, ai, bk, s, aj, ak, al, A, am, bl, an, B, bm, ao int32
	var bn, bo, n, k, ap, bp, aq, C, bq, ar, br, bs, o, as, at, bt int32
	var bu, au, D, bv, av, bw, bx, h, aw, ax, by, bz, bA, t, ay, E int32
	var az, aA, aB, aC, aD, bB, bC, bD, bE, bF, bG, aE, aF, bH, bI, aG int32
	var F, bJ, aH, bK, bL, i, aI, aJ, bM, bN, bO, u, aK, G, aL, aM int32
	var aN, aO, aP, H, bP, bQ, bR, bS, bT, bU, c, d, bV, aQ, bW, aR int32
	j = 0
	aS = m.G0
	b = aS - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aT {
	case 0:
		goto r
	case 1:
		goto s
	default:
		aR = j
	}
t:
	m.G0 = b + 48
	return aR
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = bW
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9834(m, l0)
	a = m.M
	goto l
a:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bV == 0 {
		goto b
	}
	aQ = m.G1
	Fn9987(m)
	a = m.M
	Fn9822(m, aQ+14116, d, aQ+1085)
	a = m.M
	goto b
c:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9940(m, k, bP, bQ, bR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9800(m, bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9800(m, bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9800(m, bU)
	a = m.M
	c = k
	d = H
	goto a
u:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bH = m.G5
	if n == bH {
		goto d
	}
	bI = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[113])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aH == 0 {
		goto v
	}
	bK = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, F, aG)
	a = m.M
	i = bK
w:
	aI = 276
	if i == 0 {
		c = l1
		d = aI
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ + 1
x:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	u = m.Env.PyObject_VectorcallMethod(m, bO, b+12, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto e
	}
	G = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		aM = G
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL
y:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if u == 0 {
		c = l1
		d = aI
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	goto b
n:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn9989(m, k, b+28, b+24, b+20)
	a = m.M
	Fn9939(m, k, b+40, b+36, b+32)
	a = m.M
	bp = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[113])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ar == ap {
		goto z
	}
	br = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, C, aq)
	a = m.M
	o = br
A:
	if o != 0 {
		goto B
	}
	H = 275
	goto c
f:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[113])))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ao == am {
		goto C
	}
	bn = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, B, an)
	a = m.M
	n = bn
D:
	if n != 0 {
		goto u
	}
	c = l1
	d = 275
	goto a
s:
	if l2 == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < al {
		A = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	A = l2
	goto f
r:
	aU = m.G5
	if l2 == aU {
		goto E
	}
	I = 263
	if l2 == 0 {
		c = l1
		d = I
		goto a
	}
	aV = m.G1
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+79133)
	a = m.M
	c = l1
	d = I
	goto a
E:
	aY = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[110])))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if K == 0 {
		goto F
	}
	a0 = m.T0[K].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	l = a0
G:
	if l != 0 {
		goto H
	}
	c = l1
	d = 267
	goto a
F:
	a1 = m.Env.PyObject_GetAttr(m, v, J)
	a = m.M
	l = a1
	goto G
H:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	a2 = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if l == a2 {
		goto I
	}
	a4 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[110])))
	if q == 0 {
		goto J
	}
	a5 = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, O)
	a = m.M
	w = a5
K:
	if w != 0 {
		goto L
	}
	c = l1
	d = 268
	goto a
I:
	a7 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[111])))
	if q == 0 {
		goto M
	}
	a8 = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, P)
	a = m.M
	f = a8
N:
	Q = 270
	if f == 0 {
		c = l1
		d = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
O:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	T = m.Env.PyObject_VectorcallMethod(m, bb, b+12, int32(-2147483647), S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto g
	}
	x = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		W = x
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto g
	}
	W = V
P:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if T == 0 {
		c = l1
		d = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	bc = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[113])))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if Z == 0 {
		goto Q
	}
	be = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, y, Y)
	a = m.M
	g = be
R:
	aa = 271
	if g == 0 {
		c = l1
		d = aa
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
S:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	r = m.Env.PyObject_VectorcallMethod(m, bi, b+12, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	z = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		ae = z
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad
T:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if r == 0 {
		c = l1
		d = aa
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = Fn9986(m, l0, bj, b+44)
	a = m.M
	if ai == 1 {
		goto U
	}
	if ai != 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = bk
	goto f
J:
	a6 = m.Env.PyObject_GetAttr(m, p, O)
	a = m.M
	w = a6
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	goto b
M:
	a9 = m.Env.PyObject_GetAttr(m, p, P)
	a = m.M
	f = a9
	goto N
Q:
	bf = m.Env.PyObject_GetAttr(m, y, Y)
	a = m.M
	g = bf
	goto R
U:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
C:
	bo = m.Env.PyObject_GetAttr(m, B, an)
	a = m.M
	n = bo
	goto D
z:
	bs = m.Env.PyObject_GetAttr(m, C, aq)
	a = m.M
	o = bs
	goto A
B:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bt = m.G5
	if o == bt {
		goto j
	}
	bu = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[113])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if av == 0 {
		goto V
	}
	bw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, D, au)
	a = m.M
	h = bw
W:
	aw = 276
	if h == 0 {
		H = aw
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ax + 1
X:
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	t = m.Env.PyObject_VectorcallMethod(m, bA, b+12, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto k
	}
	E = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		aA = E
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto k
	}
	aA = az
Y:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if t == 0 {
		H = aw
		goto c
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
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9940(m, k, bB, bC, bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9850(m, k, bE, bF, bG)
	a = m.M
	c = k
	d = 273
	goto a
V:
	bx = m.Env.PyObject_GetAttr(m, D, au)
	a = m.M
	h = bx
	goto W
v:
	bL = m.Env.PyObject_GetAttr(m, F, aG)
	a = m.M
	i = bL
	goto w
}
func Fn10476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, aM, b, i, aN, aO, E, aP, aQ, aR, aS, F, w, aT, G, aU int32
	var aV, f, aW, aX, aY, aZ, H, I, J, K, a0, L, a1, a2, n, N int32
	var O, a3, a4, j, P, Q, R, S, T, a5, a6, U, V, x, W, X int32
	var Y, a7, Z, y, a8, aa, a9, ba, c, bb, bc, o, ab, r, ac, bd int32
	var be, bf, bg, s, ad, ae, af, ag, bh, ah, z, ai, aj, bi, ak, bj int32
	var al, bk, am, A, bl, an, bm, t, ao, ap, bn, g, aq, ar, bo, bp int32
	var bq, u, as, B, at, au, av, aw, ax, br, l, ay, bs, az, C, bt int32
	var aA, bu, bv, h, aB, bw, bx, by, v, aC, D, aD, aE, aF, aG, aH int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, p, q, aI, aJ int32
	var d, e, bL, aK, bM, aL int32
	k = 0
	aM = m.G0
	b = aM - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aN {
	case 0:
		goto v
	case 1:
		goto w
	default:
		aL = k
	}
x:
	m.G0 = b + 48
	return aL
j:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aL = bM
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10281(m, l0)
	a = m.M
	goto j
a:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bL == 0 {
		goto b
	}
	aK = m.G1
	Fn10451(m)
	a = m.M
	Fn10270(m, aK+14515, e, aK+1767)
	a = m.M
	goto b
e:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		d = l1
		e = q
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		d = l1
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = l1
	e = q
	goto a
k:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	Fn10463(m, l, b+20, b+16, b+12)
	a = m.M
	Fn10453(m, l, b+32, b+28, b+24)
	a = m.M
	bs = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[119])))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aA == ay {
		goto y
	}
	bu = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, C, az)
	a = m.M
	h = bu
z:
	if h == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
A:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	v = m.Env.PyObject_VectorcallMethod(m, by, b+40, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto f
	}
	D = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		aE = D
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD
B:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if v == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10464(m, l, bz, bA, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10298(m, l, bC, bD, bE)
	a = m.M
	d = l
	e = 213
	goto a
n:
	aq = 216
	if g == 0 {
		d = l1
		e = aq
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
C:
	bo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	u = m.Env.PyObject_VectorcallMethod(m, bq, b+40, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto g
	}
	B = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		au = B
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto g
	}
	au = at
D:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if u == 0 {
		d = l1
		e = aq
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	br = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	goto b
E:
	bn = m.Env.PyObject_GetAttr(m, A, am)
	a = m.M
	g = bn
	goto n
F:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
c:
	bi = m.G31
	ak = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ak {
		goto G
	}
	bj = m.G31
	*(*int32)(unsafe.Add(a, uint32(bj))) = ak + 1
G:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	bk = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[119])))
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if an == al {
		goto E
	}
	bm = m.T0[an].(func(*base.Module, int32, int32) int32)(m, A, am)
	a = m.M
	g = bm
	goto n
p:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto q
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if I == 0 {
		goto H
	}
	a0 = m.G31
	L = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < L {
		goto I
	}
	a1 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a1))) = L + 1
I:
	a2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	goto b
w:
	if l2 != 0 {
		goto c
	}
	goto k
v:
	aO = m.G5
	if l2 == aO {
		goto J
	}
	E = 200
	if l2 == 0 {
		d = l1
		e = E
		goto a
	}
	aP = m.G1
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+79133)
	a = m.M
	d = l1
	e = E
	goto a
J:
	aS = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[116])))
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if G == 0 {
		goto K
	}
	aU = m.T0[G].(func(*base.Module, int32, int32) int32)(m, w, F)
	a = m.M
	f = aU
L:
	if f != 0 {
		goto M
	}
	d = l1
	e = 207
	goto a
K:
	aV = m.Env.PyObject_GetAttr(m, w, F)
	a = m.M
	f = aV
	goto L
M:
	aW = m.G31
	if f == aW {
		goto r
	}
	aX = m.G30
	if f == aX {
		goto r
	}
	aY = m.G5
	if f != aY {
		goto N
	}
r:
	aZ = m.G31
	I = base.B2i32(f == aZ)
	goto p
N:
	H = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= H {
		I = H
		goto p
	}
	p = f
	q = 207
	goto e
H:
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
O:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	j = m.Env.PyObject_VectorcallMethod(m, a4, b+40, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto s
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	R = 210
	if j == 0 {
		d = l1
		e = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
P:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	U = m.Env.PyObject_VectorcallMethod(m, a6, b+40, int32(-2147483647), T)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto i
	}
	x = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if x != 0 {
		X = x
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto i
	}
	X = W
Q:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if U == 0 {
		d = l1
		e = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	a7 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[119])))
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aa == 0 {
		goto R
	}
	a9 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, y, Z)
	a = m.M
	c = a9
S:
	if c != 0 {
		goto T
	}
	d = l1
	e = 211
	goto a
R:
	ba = m.Env.PyObject_GetAttr(m, y, Z)
	a = m.M
	c = ba
	goto S
T:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G20
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bb != bc {
		goto U
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab <= r {
		goto t
	}
	if r <= ab>>1 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bd+r<<2))) = o
d:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = Fn10450(m, l0, bh, b+36)
	a = m.M
	if ah == 1 {
		goto F
	}
	if ah != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
U:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bg, b+40, int32(-2147483646), int32(0))
	a = m.M
	if s != 0 {
		goto W
	}
	p = c
	q = 211
	goto e
t:
	be = m.Env.PyList_Append(m, c, o)
	a = m.M
	if 0 <= be {
		goto d
	}
	p = c
	q = 211
	goto e
W:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
y:
	bv = m.Env.PyObject_GetAttr(m, C, az)
	a = m.M
	h = bv
	goto z
l:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10464(m, l, bF, bG, bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10236(m, bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10236(m, bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10236(m, bK)
	a = m.M
	d = l
	e = 216
	goto a
}
func Fn11244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aZ, b, P, Q, h, R, B, C, S, D, T, E, U, V, W int32
	var a0, a1, X, Y, F, G, a2, H, I, l, n, a3, a4, a5, a6, Z int32
	var J, aa, K, ab, L, ac, t, a7, a8, a9, i, c, ad, k, ba, bb int32
	var u, ae, af, ag, ah, bc, ai, bd, aj, be, bf, d, p, j, ak, al int32
	var am, e, an, ao, bg, ap, bh, bi, N, aq, bj, bk, bl, bm, O, ar int32
	var v, as, at, au, av, aw, ax, ay, az, aA, f, g, aB, aC, aD, aE int32
	var aF, aG, o, aH, q, aI, aJ, aK, aL, aM, aN, aO, aP, r, w, bn int32
	var bo, bp, x, aQ, aR, y, aS, aT, z, aU, aV, aW, aX, aY, s int32
	var bq, br int64
	_, _ = a9, bp
	A = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = 3
	if P < l2 {
		goto y
	}
	Q = P
z:
	h = m.Env.PyTuple_FromArray(m, l1+12, Q+-3)
	a = m.M
	if h == 0 {
		s = A
		goto c
	}
	R = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto m
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
A:
	V = 3
	if l2 < V {
		goto G
	}
	W = V
H:
	a0 = m.G1
	a1 = Fn11199(m, l3, l1+l2<<2, b+64, b+80, W, B, a0+42205)
	a = m.M
	if a1 < 0 {
		goto m
	}
	if 2 < l2 {
		goto d
	}
	X = 3
	Y = l2 & X
	if Y == X {
		I = l2
		goto I
	}
	F = b + 80 + l2<<2
	G = 0
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a2 == 0 {
		goto K
	}
	H = G + 1
	if Y^H != 3 {
		F = F + 4
		G = H
		goto J
	}
	I = l2 + H
I:
	if uint32(l2) < 3 {
		goto d
	}
	l = I
	n = b + 80 + I<<2
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a3 == 0 {
		r = l
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a4 != 0 {
		goto M
	}
	r = l + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 42205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+124823, b+32)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aY = m.G1
	Fn11032(m, aY+42159, 351, aY+933)
	a = m.M
	s = A
c:
	m.G0 = b + 96
	return s
y:
	Q = l2
	goto z
N:
	r = l + 2
	goto e
O:
	r = l + 3
	goto e
K:
	r = l2 + G
	goto e
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
P:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if u != 0 {
		goto Q
	}
	o = 353
a:
	aH = m.G1
	Fn11032(m, aH+42159, o, aH+933)
	a = m.M
	q = 0
p:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aO {
		s = q
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		s = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = q
	goto c
l:
	if l2 < 3 {
		goto R
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto d
G:
	W = l2
	goto H
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a5 == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a6 == 0 {
		goto O
	}
	Z = l + 4
	if Z != 3 {
		l = Z
		n = n + 16
		goto L
	}
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 42205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+124823, b)
	a = m.M
	goto f
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[125])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto V
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = be
W:
	p = 354
	if d == 0 {
		o = p
		goto a
	}
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j != 0 {
		goto X
	}
	ak = 0
	f = ak
	g = ak
b:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if f == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		o = p
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		o = p
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		o = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = p
	goto a
V:
	bf = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = bf
	goto W
X:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = k
	e = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	if e == 0 {
		f = j
		g = 0
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	if ap == 0 {
		goto aa
	}
	bh = m.G1
	bi = m.Env.Py_EnterRecursiveCall(m, bh+19531)
	a = m.M
	if bi == 0 {
		goto ab
	}
	f = 0
	g = e
	goto b
u:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		q = ay
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	q = aA
	goto p
aa:
	O = 0
	ar = m.Env.PyObject_Call(m, d, e, O)
	a = m.M
	if ar == O {
		f = O
		g = e
		goto b
	}
	v = ar
	goto u
ab:
	N = 0
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, e, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		v = aq
		goto u
	}
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj != 0 {
		f = N
		g = e
		goto b
	}
	bk = m.G1
	bl = m.G12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+56327)
	a = m.M
	f = N
	g = e
	goto b
}
func Fn12851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, a7, b, C, D, E, X, F, Y, G, Z, H, aa, I, ab, J int32
	var a8, a9, ac, ba, ad, bb, ae, g, af, bc, ag, bd, ah, h, be, K int32
	var bf, L, bg, p, ai, aj, q, ak, N, O, P, al, Q, am, R, an int32
	var bh, ao, bi, ap, S, bj, aq, bk, ar, i, bl, as, at, bm, bn, bo int32
	var d, e, au, bp, bq, br, bs, T, bt, j, av, aw, bu, bv, bw, ax int32
	var c, bx, by, U, V, ay, az, aA, aB, k, aC, f, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, l, r, aL, aM, s, aN, aO, t, aP, aQ, u, aR int32
	var aS, v, aT, aU, W, w, bz, bA, bB, x, aV, aW, y, aX, aY, z int32
	var aZ, a0, A, a1, a2, B, a3, a4, a5, n int32
	var a6, bC, bD, bE int64
	_, _, _ = bl, bo, bB
	o = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	C = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	if l3 == o {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8828
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30796
	bl = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto C
	}
	as = i + 6360
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 3 {
		goto E
	}
	at = 5
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, i+124823, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a5 = m.G1
	Fn12702(m, a5+8725, 190, a5+903)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, w+124823, b+32)
	a = m.M
	goto d
a:
	au = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[130])))
	bt = *(*int32)(unsafe.Add(a, uint32(T)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bs, T, bt)
	a = m.M
	if j == 0 {
		goto G
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		c = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
	c = j
u:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G43
	if bx == by {
		goto H
	}
	k = c
	aC = b + 96 | 4
	f = 0
	aD = -2147483643
I:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aE = 0
	aF = Fn12691(m, k, aC, aD, aE)
	a = m.M
	if f == aE {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aF != 0 {
		l = aF
		goto J
	}
w:
	aK = m.G1
	Fn12702(m, aK+8725, 192, aK+903)
	a = m.M
	l = 0
J:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		n = l
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		n = l
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto c
o:
	switch l2 + -3 {
	case 0:
		N = o
		O = 0
		goto x
	case 1:
		aj = o
		goto y
	case 2:
		goto K
	default:
		goto B
	}
p:
	J = 0
	a8 = m.G1
	a9 = Fn12822(m, l3, l1+l2<<2, b+96, J, b+64, l2, D, a8+8828, J)
	a = m.M
	if a9 < J {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		g = ac
		goto L
	}
	ba = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ad {
		goto M
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ad + 1
M:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	g = ae
L:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af != 0 {
		h = af
		goto N
	}
	bc = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ag {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ag + 1
O:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	h = ah
N:
	if 2 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if be != 0 {
		goto P
	}
	W = l2
	goto i
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto s
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto t
P:
	K = l2 + 1
	if K == 3 {
		d = h
		e = g
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bf == 0 {
		W = K
		goto i
	}
	L = l2 + 2
	if L == 3 {
		d = h
		e = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+64+L<<2)))
	if bg == 0 {
		W = L
		goto i
	}
	d = h
	e = g
	goto a
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	if O != 0 {
		S = O
		goto Y
	}
	bh = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ao {
		goto Z
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ao + 1
Z:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	S = ap
Y:
	if N != 0 {
		d = N
		e = S
		goto a
	}
	bj = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aq {
		goto aa
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aq + 1
aa:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	d = ar
	e = S
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	N = aj
	O = q
	goto x
K:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aj = p
	goto y
C:
	as = i + 7330
	goto D
E:
	at = 3
	goto F
G:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ad
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aw, bv)
	a = m.M
	if bw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ax = Fn12705(m, T)
	a = m.M
	if ax == 0 {
		goto w
	}
	c = ax
	goto u
H:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ae:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
af:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	k = U
	aC = b + 96
	f = V
	aD = 6
	goto I
}
func Fn12852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, a7, b, C, D, E, X, F, Y, G, Z, H, aa, I, ab, J int32
	var a8, a9, ac, ba, ad, bb, ae, g, af, bc, ag, bd, ah, h, be, K int32
	var bf, L, bg, p, ai, aj, q, ak, N, O, P, al, Q, am, R, an int32
	var bh, ao, bi, ap, S, bj, aq, bk, ar, i, bl, as, at, bm, bn, bo int32
	var d, e, au, bp, bq, br, bs, T, bt, j, av, aw, bu, bv, bw, ax int32
	var c, bx, by, U, V, ay, az, aA, aB, k, aC, f, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, l, r, aL, aM, s, aN, aO, t, aP, aQ, u, aR int32
	var aS, v, aT, aU, W, w, bz, bA, bB, x, aV, aW, y, aX, aY, z int32
	var aZ, a0, A, a1, a2, B, a3, a4, a5, n int32
	var a6, bC, bD, bE int64
	_, _, _ = bl, bo, bB
	o = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	C = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	if l3 == o {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8698
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30796
	bl = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto C
	}
	as = i + 6360
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 3 {
		goto E
	}
	at = 5
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, i+124823, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a5 = m.G1
	Fn12702(m, a5+8594, 194, a5+903)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8698
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, w+124823, b+32)
	a = m.M
	goto d
a:
	au = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[131])))
	bt = *(*int32)(unsafe.Add(a, uint32(T)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bs, T, bt)
	a = m.M
	if j == 0 {
		goto G
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		c = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
	c = j
u:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G43
	if bx == by {
		goto H
	}
	k = c
	aC = b + 96 | 4
	f = 0
	aD = -2147483643
I:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aE = 0
	aF = Fn12691(m, k, aC, aD, aE)
	a = m.M
	if f == aE {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aF != 0 {
		l = aF
		goto J
	}
w:
	aK = m.G1
	Fn12702(m, aK+8594, 196, aK+903)
	a = m.M
	l = 0
J:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		n = l
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		n = l
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto c
o:
	switch l2 + -3 {
	case 0:
		N = o
		O = 0
		goto x
	case 1:
		aj = o
		goto y
	case 2:
		goto K
	default:
		goto B
	}
p:
	J = 0
	a8 = m.G1
	a9 = Fn12822(m, l3, l1+l2<<2, b+96, J, b+64, l2, D, a8+8698, J)
	a = m.M
	if a9 < J {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		g = ac
		goto L
	}
	ba = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ad {
		goto M
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ad + 1
M:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	g = ae
L:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af != 0 {
		h = af
		goto N
	}
	bc = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ag {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ag + 1
O:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	h = ah
N:
	if 2 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if be != 0 {
		goto P
	}
	W = l2
	goto i
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto s
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto t
P:
	K = l2 + 1
	if K == 3 {
		d = h
		e = g
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bf == 0 {
		W = K
		goto i
	}
	L = l2 + 2
	if L == 3 {
		d = h
		e = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+64+L<<2)))
	if bg == 0 {
		W = L
		goto i
	}
	d = h
	e = g
	goto a
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	if O != 0 {
		S = O
		goto Y
	}
	bh = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ao {
		goto Z
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ao + 1
Z:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	S = ap
Y:
	if N != 0 {
		d = N
		e = S
		goto a
	}
	bj = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aq {
		goto aa
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aq + 1
aa:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	d = ar
	e = S
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	N = aj
	O = q
	goto x
K:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aj = p
	goto y
C:
	as = i + 7330
	goto D
E:
	at = 3
	goto F
G:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ad
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aw, bv)
	a = m.M
	if bw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ax = Fn12705(m, T)
	a = m.M
	if ax == 0 {
		goto w
	}
	c = ax
	goto u
H:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ae:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
af:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	k = U
	aC = b + 96
	f = V
	aD = 6
	goto I
}
func Fn12880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a6, b, C, n, Z, D, aa, E, ab, F, ac, G, ad, H, ae int32
	var I, a7, a8, J, af, K, ag, L, ah, N, ai, O, aj, o, a9, ba int32
	var bb, P, bc, bd, ak, Q, al, R, be, am, an, S, f, g, bf, bg int32
	var bh, bi, ao, ap, p, T, U, V, W, X, aq, bj, ar, as, d, bk int32
	var bl, at, au, av, aw, c, ax, ay, az, aA, aB, bm, h, bn, bo, bp int32
	var bq, br, q, aC, aD, i, aE, aF, aG, aH, aI, aJ, e, r, aK, aL int32
	var s, aM, aN, t, aO, aP, u, aQ, aR, v, aS, aT, j, w, bs, bt int32
	var bu, x, aU, aV, y, aW, aX, z, aY, aZ, A, a0, a1, B, a2, a3 int32
	var a4, k int32
	var a5, bv, bw, bx, l int64
	_, _, _ = bb, bk, bu
	Y = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	C = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == Y {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	Z = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69093
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+124823, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	a4 = m.G1
	Fn12702(m, a4+68994, 355, a4+903)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 69093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+124823, b+32)
	a = m.M
	goto b
A:
	j = g + 2
	goto a
B:
	j = g + 3
	goto a
e:
	ap = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[135])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[136])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bj != 44 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[136]))) = as
	d = *(*int32)(unsafe.Add(a, uint32(ar+1008980+as<<2)+2632))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	bk = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
C:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
H:
	bm = m.G2
	h = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	q = Fn12855(m, bn, bm+7867, bo, c, bp, bq, br)
	a = m.M
	if q == 0 {
		i = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		e = q
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = q
		goto v
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		k = e
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		k = e
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = e
	goto d
w:
	ak = (1 - l2) & 3
	if ak == 0 {
		S = l2
		goto I
	}
	Q = b + 96 + l2<<2
	al = ak
	R = l2
J:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		j = R
		goto a
	}
	am = R + 1
	an = al + -1
	if an != 0 {
		Q = Q + 4
		al = an
		R = am
		goto J
	}
	S = am
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 96 + S<<2
	g = S
K:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		j = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto L
	}
	j = g + 1
	goto a
x:
	P = 0
	bc = m.G1
	bd = Fn12822(m, l3, Z, b+64, P, b+96, l2, n, bc+69093, P)
	a = m.M
	if bd < P {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto e
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = 0
	a7 = m.G1
	a8 = Fn12822(m, l3, Z, b+64, I, b+96, l2, n, a7+69093, I)
	a = m.M
	if a8 < I {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto s
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	goto t
L:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto B
	}
	ao = g + 4
	if ao != 5 {
		f = f + 16
		g = ao
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	e = aJ
	goto f
k:
	aE = m.G1
	Fn12702(m, aE+68994, 355, aE+903)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		e = 0
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 0
	if aG != 0 {
		e = aH
		goto f
	}
	aI = i
	aJ = aH
	goto v
u:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+152))
	at = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if at != 0 {
		c = at
		goto C
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto k
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto k
}
func Fn12913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, T, a2, s, U, A, V, B, W, C, a3, a4, D, X, E int32
	var Y, t, a5, a6, a7, F, a8, a9, Z, G, H, aa, ba, ab, ac, I int32
	var h, i, bb, bc, bd, be, ad, bf, ae, bg, c, bh, af, bi, bj, bk int32
	var bl, ag, J, bm, ah, bn, ai, bo, bp, d, K, aj, bq, ak, br, al int32
	var bs, bt, j, bu, bv, u, am, an, ao, ap, aq, ar, as, at, bw, au int32
	var bx, av, by, bz, e, aw, bA, ax, bB, ay, bC, bD, k, bE, bF, v int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, L, N, O, P int32
	var aL, Q, R, aM, S, aN, l, n, aO, aP, f, aQ, aR, o, p, aS int32
	var aT, g, w, aU, aV, q, x, bG, bH, bI, y, aW, aX, z, aY, aZ int32
	var a0, r int32
	var bJ int64
	_, _ = a7, bI
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	T = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto k
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 74202
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+124823, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	a0 = m.G1
	Fn12702(m, a0+74159, 614, a0+903)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 74202
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30796
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, x+124823, b+32)
	a = m.M
	goto c
A:
	q = h + 2
	goto b
B:
	q = h + 3
	goto b
f:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[144])))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+76))
	if af == 0 {
		goto C
	}
	bi = m.G31
	bj = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, bi)
	a = m.M
	ag = bj
D:
	J = 0
	if J <= ag {
		goto E
	}
	f = 615
a:
	aQ = m.G1
	Fn12702(m, aQ+74159, f, aQ+903)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		g = J
		goto h
	}
	o = J
	p = aR
l:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		g = o
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		g = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = o
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = g
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		r = g
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = g
	goto e
m:
	Z = (2 - l2) & 3
	if Z == 0 {
		I = l2
		goto F
	}
	G = l2
	H = b + 56 + l2<<2
	aa = Z
G:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		q = G
		goto b
	}
	ab = G + 1
	ac = aa + -1
	if ac != 0 {
		G = ab
		H = H + 4
		aa = ac
		goto G
	}
	I = ab
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = I
	i = b + 56 + I<<2
H:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if bb == 0 {
		q = h
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bc != 0 {
		goto I
	}
	q = h + 1
	goto b
x:
	F = 0
	a8 = m.G1
	a9 = Fn12822(m, l3, U, b+64, F, b+56, l2, s, a8+74202, F)
	a = m.M
	if a9 < F {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto f
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = 0
	a3 = m.G1
	a4 = Fn12822(m, l3, U, b+64, C, b+56, l2, s, a3+74202, C)
	a = m.M
	if a4 < C {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto k
I:
	bd = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bd == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if be == 0 {
		goto B
	}
	ad = h + 4
	if ad != 2 {
		h = ad
		i = i + 16
		goto H
	}
	goto f
C:
	bk = m.G31
	bl = m.Env.PyObject_SetAttr(m, c, ae, bk)
	a = m.M
	ag = bl
	goto D
E:
	bm = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[145])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ai == 0 {
		goto N
	}
	bo = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bo
O:
	K = 616
	if d == 0 {
		f = K
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
P:
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[146])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if al == 0 {
		goto Q
	}
	bs = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	j = bs
R:
	if j == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if u == 0 {
		f = K
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[145])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if av == 0 {
		goto T
	}
	by = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	e = by
U:
	if e != 0 {
		goto V
	}
	f = 617
	goto a
N:
	bp = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = bp
	goto O
Q:
	bt = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	j = bt
	goto R
i:
	if l == 0 {
		f = n
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		f = n
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = n
	goto a
r:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN
	if aN != 0 {
		l = R
		n = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = R
	n = S
	goto i
s:
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		l = O
		n = P
		goto i
	}
	Q = N
	R = O
	aM = aL
	S = P
	goto r
S:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		f = K
		goto a
	}
	L = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L == 0 {
		goto W
	}
	Q = d
	R = 0
	aM = L
	S = 616
	goto r
T:
	bz = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	e = bz
	goto U
V:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
X:
	bA = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[148])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ay == 0 {
		goto Y
	}
	bC = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	k = bC
Z:
	if k != 0 {
		goto aa
	}
	N = e
	O = e
	P = 617
	goto s
Y:
	bD = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	k = bD
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	v = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483645), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if v == 0 {
		f = 617
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		o = aH
		p = c
		goto l
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	o = aJ
	p = c
	goto l
W:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = d
	O = 0
	P = 616
	goto s
}
func Fn13057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a1, b, O, B, C, P, a2, a3, Q, a4, q, R, D, S, a5 int32
	var T, a6, U, E, a7, r, a8, a9, ba, s, V, W, F, X, bb, t int32
	var Y, bc, Z, bd, aa, G, H, ab, be, bf, I, bg, l, ac, u, bh int32
	var bi, bj, v, ad, ae, w, af, ag, ah, ai, bk, bl, bm, aj, f, bn int32
	var ak, bo, al, bp, bq, c, am, an, ao, br, J, bs, n, ap, aq, bt int32
	var bu, bv, ar, g, bw, as, bx, at, by, bz, d, au, av, bA, bB, K int32
	var L, aw, ax, ay, az, h, e, aA, aB, bC, j, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, x, aO, aP, i, k, aQ, aR, aS, aT int32
	var aU, o, y, aV, aW, z, aX, aY, A, aZ, a0, p int32
	var bD, bE int64
	_, _ = ba, bj
	N = 0
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	O = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	if l3 == N {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 83955
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125401
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+124823, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	ah = m.G1
	Fn12972(m, ah+83948, 398, ah+3058)
	a = m.M
	p = 0
d:
	m.G0 = b + 112
	return p
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		p = o
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		p = o
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = o
	goto d
a:
	aU = m.G1
	Fn12972(m, aU+83948, 405, aU+3058)
	a = m.M
	o = 0
	goto p
j:
	bn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[155])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if al == 0 {
		goto C
	}
	bp = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, ak)
	a = m.M
	c = bp
D:
	if c == 0 {
		x = f
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ao = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[153])))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	bs = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, br, J, bs)
	a = m.M
	if n == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		g = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	g = n
s:
	bw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[156])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if at == 0 {
		goto F
	}
	by = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	d = by
G:
	if d == 0 {
		x = g
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G43
	if bA == bB {
		goto H
	}
	h = c
	e = 0
	aA = b + 80 | 4
	aB = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bC = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[157])))
	if j == 0 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
K:
	aD = m.Env.PyObject_Vectorcall(m, h, aA, aB, j)
	a = m.M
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
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if aD == 0 {
		goto a
	}
	o = aD
	goto p
L:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto M
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ai, bl)
	a = m.M
	if bm == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aj = Fn12978(m, I)
	a = m.M
	if aj == 0 {
		goto a
	}
	f = aj
	goto j
l:
	ab = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[153])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[154])))
	bg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bf, I, bg)
	a = m.M
	if l == 0 {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	f = l
	goto j
n:
	if l2 != 1 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[152])))
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	bc = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Z {
		goto P
	}
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z + 1
P:
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	G = t
	H = aa
	goto l
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
o:
	a2 = m.G1
	a3 = Fn13018(m, l3, l1+l2<<2, b+80, b+64, l2, B, a2+83955)
	a = m.M
	if a3 < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q != 0 {
		D = Q
		goto Q
	}
	a4 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[152])))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	D = q
Q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S != 0 {
		E = S
		goto S
	}
	a5 = m.G30
	T = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < T {
		goto T
	}
	a6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a6))) = T + 1
T:
	U = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	E = U
S:
	if l2 != 0 {
		G = D
		H = E
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a7 != 0 {
		G = D
		H = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 83955
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+124823, b+32)
	a = m.M
	goto e
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto o
C:
	bq = m.Env.PyObject_GetAttr(m, f, ak)
	a = m.M
	c = bq
	goto D
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if i == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
m:
	i = 0
	k = c
	goto b
q:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if c == 0 {
		goto a
	}
	goto m
E:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto V
	}
	bt = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, aq, bu)
	a = m.M
	if bv == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ar = Fn12978(m, J)
	a = m.M
	if ar == 0 {
		goto m
	}
	g = ar
	goto s
F:
	bz = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	d = bz
	goto G
H:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
W:
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
X:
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
	h = K
	e = L
	aA = b + 80
	aB = 2
	goto I
J:
	if e == 0 {
		i = d
		k = h
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		i = d
		k = h
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		i = d
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	k = h
	goto b
}
func Fn13400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a0, b, a1, E, F, Q, G, a2, a3, k, v, a4, a5, a6, w int32
	var R, d, S, T, a7, a8, e, U, V, x, a9, ba, bb, W, X, bc int32
	var bd, be, bf, Y, Z, aa, ab, y, bg, bh, g, bi, ac, bj, ad, bk int32
	var bl, h, z, ae, bm, bn, H, I, af, ag, ah, ai, l, aj, J, ak int32
	var bo, bp, n, al, am, an, ao, ap, aq, ar, bq, br, f, as, at, bs int32
	var bt, bu, bv, au, av, aw, ax, ay, az, A, bw, bx, i, by, aA, bz int32
	var aB, bA, bB, j, B, aC, bC, bD, K, L, aD, aE, aF, aG, o, aH int32
	var N, aI, bE, bF, p, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, C int32
	var D, aT, aU, q, r, c, aV, O, aW, s, t, aX, aY, aZ, u int32
	var bG int64
	_, _ = a6, bb
	P = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	a1 = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	if l3 == P {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59442
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125401
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+124823, b)
	a = m.M
b:
	aZ = m.G1
	Fn13344(m, aZ+59402, 24, aZ+1379)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
e:
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		u = s
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		u = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = s
	goto d
a:
	aV = m.G1
	Fn13344(m, aV+59402, c, aV+1379)
	a = m.M
	O = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aW == O {
		u = O
		goto d
	}
	s = O
	t = aW
	goto e
y:
	bc = m.G31
	if e == bc {
		goto i
	}
	bd = m.G30
	if e == bd {
		goto i
	}
	be = m.G5
	if e != be {
		goto z
	}
i:
	bf = m.G31
	Z = base.B2i32(e == bf)
A:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if Z != 0 {
		goto B
	}
	y = 26
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[161])))
	g = Fn13336(m, bh)
	a = m.M
	if g == 0 {
		c = y
		goto a
	}
	bi = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[162])))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ad == 0 {
		goto C
	}
	bk = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	h = bk
D:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto E
	}
	if 1073741823 < z {
		goto k
	}
	ae = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = m.G43
	if bm == bn {
		goto F
	}
	l = h
	aj = b + 60
	J = 0
	ak = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	n = Fn13347(m, l, aj, ak)
	a = m.M
	Fn13327(m, J)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		c = y
		goto a
	}
	Fn13392(m, n)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		c = y
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	ap = 26
	if ao == 0 {
		q = n
		r = ap
		goto c
	}
	c = ap
	goto a
H:
	if k == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
f:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
I:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, a8, b+56, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e != 0 {
		goto y
	}
	c = 25
	goto a
g:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	d = w
	goto f
h:
	G = 0
	a2 = m.G1
	a3 = Fn13391(m, l3, l1+l2<<2, b+56, G, b+52, l2, E, a2+59442, G)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < G {
		goto H
	}
	if l2 != 0 {
		d = k
		goto f
	}
	if k != 0 {
		d = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 59442
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125401
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+124823, b+32)
	a = m.M
	goto b
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto h
c:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = r
	goto a
n:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		c = D
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		c = D
		goto a
	}
	q = C
	r = D
	goto c
z:
	Y = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto A
	}
	C = e
	D = 25
	goto n
o:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if ax != 0 {
		goto L
	}
	A = 29
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[161])))
	i = Fn13336(m, bx)
	a = m.M
	if i == 0 {
		c = A
		goto a
	}
	by = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[162])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aB == 0 {
		goto M
	}
	bA = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, i, aA)
	a = m.M
	j = bA
N:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto O
	}
	if 1073741823 < B {
		goto q
	}
	aC = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bD = m.G43
	if bC == bD {
		goto P
	}
	o = j
	aH = b + 60
	N = 0
	aI = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	p = Fn13347(m, o, aH, aI)
	a = m.M
	Fn13327(m, N)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if p == 0 {
		c = A
		goto a
	}
	Fn13392(m, p)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		c = A
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	aN = 29
	if aM == 0 {
		q = p
		r = aN
		goto c
	}
	c = aN
	goto a
E:
	if 1073741823 < z {
		c = y
		goto a
	}
	av = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	aw = 26
	if av != 0 {
		c = aw
		goto a
	}
	q = g
	r = aw
	goto c
B:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
R:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, br, b+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if f != 0 {
		goto S
	}
	c = 28
	goto a
C:
	bl = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	h = bl
	goto D
F:
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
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
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	l = H
	aj = b + 56
	J = I
	ak = 2
	goto G
S:
	bs = m.G31
	if f == bs {
		goto u
	}
	bt = m.G30
	if f == bt {
		goto u
	}
	bu = m.G5
	if f != bu {
		goto V
	}
u:
	bv = m.G31
	ax = base.B2i32(f == bv)
	goto o
V:
	au = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= au {
		ax = au
		goto o
	}
	C = f
	D = 28
	goto n
O:
	if 1073741823 < B {
		c = A
		goto a
	}
	aR = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	aS = 29
	if aR == 0 {
		q = i
		r = aS
		goto c
	}
	c = aS
	goto a
L:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		s = aO
		t = d
		goto e
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	s = aQ
	t = d
	goto e
M:
	bB = m.Env.PyObject_GetAttr(m, i, aA)
	a = m.M
	j = bB
	goto N
P:
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aD + 1
W:
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	o = K
	aH = b + 56
	N = L
	aI = 2
	goto Q
}
func Fn13649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aV, b, aW, z, A, G, aX, H, aY, h, u, aZ, a0, a1, v int32
	var I, c, J, a2, B, a3, q, K, w, a4, a5, a6, L, N, O, a7 int32
	var a8, a9, P, Q, e, ba, R, bb, S, bc, bd, f, x, T, be, bf int32
	var C, D, U, V, W, X, r, Y, l, Z, aa, i, ab, ac, ad, ae int32
	var bg, af, bh, ag, bi, bj, ah, ai, aj, ak, bk, E, bl, s, al, am int32
	var bm, bn, bo, an, ao, ap, g, bp, aq, bq, ar, br, bs, as, at, au int32
	var bt, av, bu, aw, bv, bw, bx, by, ax, bz, ay, bA, az, bB, bC, bD int32
	var bE, aA, j, bF, aB, bG, aC, bH, bI, aD, aE, aF, k, bJ, aG, bK int32
	var aH, bL, bM, aI, aJ, aK, aL, aM, aN, n, o, aO, aP, aQ, aR, d int32
	var aS, p, y, aT, aU, t int32
	var bN int64
	_, _ = a1, a6
	F = 0
	aV = m.G0
	b = aV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aW = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == F {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125401
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+124823, b)
	a = m.M
b:
	Q = m.G1
	Fn13461(m, Q+103554, 323, Q+2597)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		t = p
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		t = p
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		t = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = p
	goto c
a:
	aS = m.G1
	Fn13461(m, aS+103554, d, aS+2597)
	a = m.M
	p = 0
	goto e
f:
	ba = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[168])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if S == 0 {
		goto x
	}
	bc = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	f = bc
y:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto z
	}
	if 1073741823 < x {
		goto l
	}
	T = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = m.G43
	if be == bf {
		goto A
	}
	r = f
	Y = b + 60
	l = 0
	Z = -2147483648
B:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	i = Fn13451(m, r, Y, Z)
	a = m.M
	if l == aa {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if i != 0 {
		goto C
	}
	d = 325
	goto a
D:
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
		goto E
	}
	d = 325
	goto a
F:
	if h == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	J = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[166])))
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[167])))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a2, B, a3)
	a = m.M
	if q == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		e = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
	e = q
	goto f
j:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = v
	goto h
k:
	aX = m.G1
	H = 0
	aY = Fn13583(m, l3, l1+l2<<2, b+56, b+52, l2, z, aX+104311, H)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY < H {
		goto F
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125401
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+124823, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto k
n:
	P = Fn13464(m, B)
	a = m.M
	if P != 0 {
		e = P
		goto f
	}
	d = 325
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
x:
	bd = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	f = bd
	goto y
o:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d = aQ
	goto a
d:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		d = n
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		d = n
		goto a
	}
	aQ = n
	aR = o
	goto o
i:
	bp = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[171])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if ar == 0 {
		goto I
	}
	br = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, g)
	a = m.M
	as = br
J:
	if 0 <= as {
		goto K
	}
	n = 326
	o = g
	goto d
z:
	if x <= 1073741823 {
		goto L
	}
	d = 325
	goto a
A:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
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
	r = C
	Y = b + 56
	l = D
	Z = 1
	goto B
C:
	bg = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[169])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bh)+76))
	if ag == 0 {
		goto O
	}
	bi = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, i)
	a = m.M
	ah = bi
P:
	if 0 <= ah {
		goto Q
	}
	n = 325
	o = i
	goto d
O:
	bj = m.Env.PyObject_SetAttr(m, c, af, i)
	a = m.M
	ah = bj
	goto P
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ak = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[166])))
	E = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[170])))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bk, E, bl)
	a = m.M
	if s == 0 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		g = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
	g = s
	goto i
R:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto r
	}
	bm = m.G11
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, am, bn)
	a = m.M
	if bo != 0 {
		goto S
	}
	d = 326
	goto a
r:
	an = Fn13464(m, E)
	a = m.M
	if an != 0 {
		g = an
		goto i
	}
	d = 326
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
L:
	ao = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = 325
	if ao != 0 {
		d = ap
		goto a
	}
	aQ = ap
	aR = e
	goto o
I:
	bs = m.Env.PyObject_SetAttr(m, c, aq, g)
	a = m.M
	as = bs
	goto J
K:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bt = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[172])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if aw == 0 {
		goto T
	}
	bv = m.G5
	bw = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, bv)
	a = m.M
	ax = bw
U:
	if 0 <= ax {
		goto V
	}
	d = 327
	goto a
T:
	bx = m.G5
	by = m.Env.PyObject_SetAttr(m, c, av, bx)
	a = m.M
	ax = by
	goto U
V:
	bz = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[173])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bA)+76))
	if az == 0 {
		goto W
	}
	bB = m.G5
	bC = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, bB)
	a = m.M
	aA = bC
X:
	if 0 <= aA {
		goto Y
	}
	d = 328
	goto a
W:
	bD = m.G5
	bE = m.Env.PyObject_SetAttr(m, c, ay, bD)
	a = m.M
	aA = bE
	goto X
Y:
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j == 0 {
		d = 329
		goto a
	}
	bF = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[174])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if aC == 0 {
		goto Z
	}
	bH = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, j)
	a = m.M
	aD = bH
aa:
	if 0 <= aD {
		goto ab
	}
	n = 329
	o = j
	goto d
Z:
	bI = m.Env.PyObject_SetAttr(m, c, aB, j)
	a = m.M
	aD = bI
	goto aa
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	k = m.Env.PyList_New(m, int32(0))
	a = m.M
	if k == 0 {
		d = 330
		goto a
	}
	bJ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[175])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bK)+76))
	if aH == 0 {
		goto ac
	}
	bL = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, k)
	a = m.M
	aI = bL
ad:
	if 0 <= aI {
		goto ae
	}
	n = 330
	o = k
	goto d
ac:
	bM = m.Env.PyObject_SetAttr(m, c, aG, k)
	a = m.M
	aI = bM
	goto ad
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		p = aL
		goto e
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	p = aN
	goto e
}
func Fn13798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, c, C, D, E, O, F, P, Q, a9, ba, R, bb, S, bc int32
	var v, T, G, H, U, bd, V, be, p, bf, W, X, Y, bg, bh, bi int32
	var w, Z, aa, x, ab, ac, ad, ae, af, ag, e, I, ah, bj, ai, q int32
	var bk, aj, ak, al, am, d, an, ao, ap, bl, J, bm, r, aq, ar, bn int32
	var bo, bp, as, h, bq, at, br, au, bs, bt, f, av, aw, bu, ax, bv int32
	var ay, bw, bx, l, by, bz, K, L, az, aA, aB, aC, i, g, aD, aE int32
	var bA, bB, n, aF, y, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, o, aV, aW, z, N, aX, aY, j, k, aZ, s, t int32
	var a0, a1, A, a2, a3, B, a4, a5, a6, a7, u int32
	_, _ = bf, bi
	a8 = m.G0
	b = a8 - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto D
	}
	u = 0
d:
	m.G0 = b + 48
	return u
D:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	if l3 == C {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D <= -1 {
		goto b
	}
	if D == 0 {
		goto l
	}
	switch l2 + -1 {
	case 0:
		goto m
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52110
	bf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	W = p + 6360
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto I
	}
	X = 2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto K
	}
	Y = p + 30796
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+124823, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	af = m.G1
	Fn13705(m, af+52074, 195, af+2899)
	a = m.M
	u = 0
	goto d
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
M:
	bj = m.G5
	if e == bj {
		goto N
	}
	ai = 200
	q = m.Env.PyDict_Copy(m, c)
	a = m.M
	if q != 0 {
		goto O
	}
	j = e
	k = ai
a:
	aZ = m.G1
	Fn13705(m, aZ+52074, k, aZ+2899)
	a = m.M
	s = j
	t = 0
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a6 {
		u = t
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		u = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = t
	goto d
e:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	e = ag
	goto g
P:
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
l:
	switch l2 + -1 {
	case 0:
		G = C
		goto q
	case 1:
		goto Q
	default:
		goto F
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	Q = 0
	a9 = m.G1
	ba = Fn13751(m, l3, l1+l2<<2, b+32, c, b+24, Q, D, a9+52110, 1)
	a = m.M
	if ba < Q {
		goto P
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R != 0 {
		e = R
		goto g
	}
	bb = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < S {
		goto e
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = S + 1
	goto e
E:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	goto m
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	if G != 0 {
		e = G
		goto g
	}
	bd = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < V {
		goto e
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = V + 1
	goto e
Q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	G = v
	goto q
G:
	W = p + 7330
	goto H
I:
	X = 1
	goto J
K:
	Y = p + 125401
	goto L
j:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ap = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[176])))
	J = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[177])))
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, J, bm)
	a = m.M
	if r == 0 {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		h = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	h = r
s:
	bq = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[178])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if au == 0 {
		goto W
	}
	bs = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	f = bs
X:
	if f == 0 {
		z = h
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bu = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[179])))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ay == 0 {
		goto Y
	}
	bw = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, I, ax)
	a = m.M
	l = bw
Z:
	if l == 0 {
		o = f
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = m.G43
	if by == bz {
		goto aa
	}
	i = f
	g = 0
	aD = b + 32 | 4
	aE = -2147483646
ab:
	bA = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	bB = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[180])))
	if n == 0 {
		goto ac
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
ad:
	y = m.Env.PyObject_Vectorcall(m, i, aD, aE, n)
	a = m.M
	if g == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if y != 0 {
		goto ae
	}
	j = d
	k = 201
	goto a
N:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
	d = c
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bk = m.G9
	aj = m.Env.PyObject_VectorcallDict(m, bk, b+36, int32(-2147483647), q)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if aj != 0 {
		d = aj
		goto j
	}
	j = e
	k = ai
	goto a
V:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto z
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ar, bo)
	a = m.M
	if bp != 0 {
		goto af
	}
	j = d
	k = 201
	goto a
z:
	as = Fn13707(m, J)
	a = m.M
	if as != 0 {
		h = as
		goto s
	}
	j = d
	k = 201
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
W:
	bt = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	f = bt
	goto X
t:
	N = 201
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		j = d
		k = N
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		j = d
		k = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = d
	k = N
	goto a
Y:
	bx = m.Env.PyObject_GetAttr(m, I, ax)
	a = m.M
	l = bx
	goto Z
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if l != 0 {
		z = l
		goto t
	}
	j = d
	k = 201
	goto a
aa:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	i = K
	g = L
	aD = b + 32
	aE = 3
	goto ab
ac:
	if g == 0 {
		o = i
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		o = i
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = i
	goto c
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		s = d
		t = aQ
		goto o
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	s = d
	t = aS
	goto o
}
func Fn14000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aZ, b, Q, D, E, R, F, S, G, T, a0, a1, U, a2, V int32
	var a3, W, q, a4, H, a5, r, X, I, J, Y, K, Z, a6, aa, a7 int32
	var ab, l, a8, ac, ad, a9, ba, bb, d, s, t, ae, bc, bd, be, bf int32
	var af, ag, bg, bh, bi, ah, bj, L, bk, n, ai, aj, bl, bm, bn, bo int32
	var bp, ak, e, bq, br, N, O, al, am, an, ao, o, i, ap, aq, ar int32
	var as, at, au, av, bs, bt, aw, bu, ax, bv, f, c, ay, az, bw, aA int32
	var bx, aB, by, bz, aC, aD, aE, aF, aG, bA, u, P, aH, j, k, aI int32
	var g, h, aJ, aK, v, aL, aM, w, aN, aO, x, aP, aQ, aR, y, bB int32
	var bC, bD, z, aS, aT, A, aU, aV, B, aW, aX, aY, p int32
	var bE, bF int64
	_, _, _ = a8, bb, bD
	C = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == C {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 86069
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	a8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ac = l + 6360
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 2 {
		goto E
	}
	ad = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, l+124823, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aY = m.G1
	Fn13916(m, aY+86031, 135, aY+1791)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 86069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+124823, b+32)
	a = m.M
	goto f
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[183])))
	if bd == 0 {
		goto q
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[184])))
	af = m.Env.PyObject_HasAttrWithError(m, t, bf)
	a = m.M
	if af == 0 {
		goto q
	}
	ag = 136
	if af == -1 {
		j = ag
		k = d
		goto b
	}
	bg = m.G23
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	Fn13978(m, bh, 0)
	a = m.M
	j = ag
	k = d
b:
	aI = m.G1
	Fn13916(m, aI+86031, j, aI+1791)
	a = m.M
	g = 0
	h = k
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		p = g
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		p = g
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		p = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = g
	goto d
l:
	switch l2 + -2 {
	case 0:
		I = C
		goto s
	case 1:
		goto H
	default:
		goto B
	}
m:
	a0 = m.G1
	a1 = Fn13962(m, l3, l1+l2<<2, b+64, b+80, l2, D, a0+86069)
	a = m.M
	if a1 < 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U != 0 {
		q = U
		goto I
	}
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < V {
		goto J
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + 1
J:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	q = W
I:
	if 1 < uint32(l2) {
		d = q
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a4 == 0 {
		aR = l2
		goto p
	}
	H = l2 + 1
	if H == 2 {
		d = q
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+H<<2)))
	if a5 == 0 {
		aR = H
		goto p
	}
	d = q
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto m
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto n
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto o
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if I != 0 {
		d = I
		goto a
	}
	a6 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aa {
		goto P
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	d = ab
	goto a
H:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	I = r
	goto s
C:
	ac = l + 7330
	goto D
E:
	ad = 2
	goto F
q:
	bi = m.G5
	if d != bi {
		f = d
		goto t
	}
	ah = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[185])))
	L = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[186])))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bj, L, bk)
	a = m.M
	if n == 0 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		e = n
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ai + 1
	e = n
u:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq == br {
		goto S
	}
	o = e
	i = 0
	ap = b + 68
	aq = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ar = Fn13911(m, o, ap, aq)
	a = m.M
	if i == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bs = m.G5
	if ar != 0 {
		goto U
	}
	j = 138
	k = bs
	goto b
t:
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c != 0 {
		goto V
	}
	j = 139
	k = f
	goto b
R:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto w
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.G5
	bo = m.Env.PyErr_GivenExceptionMatches(m, aj, bm)
	a = m.M
	if bo != 0 {
		goto W
	}
	j = 138
	k = bn
	goto b
w:
	bp = m.G5
	ak = Fn13918(m, L)
	a = m.M
	if ak != 0 {
		e = ak
		goto u
	}
	j = 138
	k = bp
	goto b
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
X:
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
Y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto x
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	o = N
	i = O
	ap = b + 64
	aq = 2
	goto T
U:
	bt = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aw {
		goto y
	}
	bu = m.G5
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ax
	if ax != 0 {
		goto y
	}
	bv = m.G5
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
y:
	f = ar
	goto t
V:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	bw = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[184])))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aB == 0 {
		goto ab
	}
	by = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, t, aA, c)
	a = m.M
	aC = by
ac:
	aD = 0
	if aC < aD {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto ae
	}
	g = c
	h = f
	goto e
ab:
	bz = m.Env.PyObject_SetAttr(m, t, aA, c)
	a = m.M
	aC = bz
	goto ac
z:
	if 1073741823 < P {
		g = u
		h = f
		goto e
	}
	aH = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		g = u
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
	h = f
	goto e
ad:
	aG = m.G1
	Fn13916(m, aG+86031, 140, aG+1791)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aD
	P = bA
	goto z
ae:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	u = c
	P = aF
	goto z
}
